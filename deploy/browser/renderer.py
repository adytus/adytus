import asyncio
import os

import aiohttp
from aiohttp import web
from camoufox.async_api import AsyncCamoufox
from playwright.async_api import Error as BrowserError, TimeoutError as BrowserTimeout

from common import authenticated_app, authorization

MAX_TEXT = 12_000
MAX_REQUESTS = 40
MAX_PAGE_BYTES = 12 * 1024 * 1024
RESOURCE_TYPES = {"script", "stylesheet", "fetch", "xhr"}
PAGE_TYPES = {"text/html", "application/xhtml+xml", "text/plain"}


async def read_page(browser, fetch, url):
    context = await browser.new_context(accept_downloads=False, service_workers="block")
    try:
        final_url, content_type, document = await fetch(url)
        if content_type.split(";", 1)[0].strip().lower() not in PAGE_TYPES:
            raise ValueError("expected a readable web page")
        request_count = 0
        remaining = MAX_PAGE_BYTES - len(document)

        async def handle_route(route):
            nonlocal request_count, remaining
            request = route.request
            if request_count == 0 and request.method == "GET" and request.resource_type == "document":
                request_count += 1
                await route.fulfill(status=200, body=document, content_type=content_type)
                return
            if request.method != "GET" or request.resource_type not in RESOURCE_TYPES or request_count >= MAX_REQUESTS:
                await route.abort()
                return
            request_count += 1
            try:
                _, mime, body = await fetch(request.url)
            except (aiohttp.ClientError, TimeoutError, ValueError):
                await route.abort()
                return
            if len(body) > remaining:
                await route.abort()
                return
            remaining -= len(body)
            await route.fulfill(status=200, body=body, content_type=mime)

        async def block_socket(socket):
            await socket.close()

        await context.route("**/*", handle_route)
        await context.route_web_socket("**/*", block_socket)
        page = await context.new_page()
        await page.goto(final_url, wait_until="domcontentloaded", timeout=13_000)
        try:
            await page.wait_for_load_state("networkidle", timeout=1700)
        except BrowserTimeout:
            pass
        text = await page.evaluate("""limit => {
            const main = document.querySelector('main, [role=main], article');
            const text = (main?.innerText.trim() || document.body?.innerText.trim() || '');
            return text.slice(0, limit + 1);
        }""", MAX_TEXT)
        if not text:
            raise ValueError("page contained no readable text")
        return {"url": final_url, "title": (await page.title())[:400],
                "text": text[:MAX_TEXT], "truncated": len(text) > MAX_TEXT}
    finally:
        await context.close()


async def main():
    app = authenticated_app(auth := authorization())
    gateway = os.environ.get("BROWSER_EGRESS_URL", "http://browser-egress:8766")
    host = os.environ.get("BROWSER_WORKER_HOST", "0.0.0.0")
    port = int(os.environ.get("BROWSER_RENDERER_PORT", "8765"))
    slots = asyncio.Semaphore(2)
    async with (
        aiohttp.ClientSession(timeout=aiohttp.ClientTimeout(total=9)) as client,
        AsyncCamoufox(headless=True, block_webrtc=True) as browser,
    ):
        async def fetch(url):
            async with client.post(f"{gateway}/fetch", json={"url": url},
                                   headers={"Authorization": auth}, allow_redirects=False) as response:
                response.raise_for_status()
                return response.headers["X-Page-URL"], response.headers["Content-Type"], await response.read()

        async def open_page(request):
            try:
                data = await request.json()
                url = data["url"]
                if not isinstance(url, str):
                    raise ValueError
            except (ValueError, KeyError, TypeError):
                raise web.HTTPBadRequest() from None
            if slots.locked():
                raise web.HTTPServiceUnavailable(text="Page reader busy")
            try:
                async with slots, asyncio.timeout(22):
                    return web.json_response(await read_page(browser, fetch, url))
            except (aiohttp.ClientError, BrowserError, TimeoutError, ValueError):
                raise web.HTTPBadGateway(text="Page could not be read") from None

        app.router.add_post("/open", open_page)
        runner = web.AppRunner(app, access_log=None, handler_cancellation=True)
        await runner.setup()
        try:
            await web.TCPSite(runner, host, port).start()
            await asyncio.Event().wait()
        finally:
            await runner.cleanup()


if __name__ == "__main__":
    asyncio.run(main())
