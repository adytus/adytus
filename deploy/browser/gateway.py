import asyncio
import ipaddress
import os
import socket
from contextlib import asynccontextmanager

import aiohttp
from aiohttp import web
from aiohttp.abc import AbstractResolver
from yarl import URL

from common import MAX_RESOURCE, MAX_RESULT, authenticated_app, authorization


def is_public_ipv4(address):
    return address.version == 4 and address.is_global and not address.is_multicast


def public_url(raw):
    if not isinstance(raw, str) or len(raw) > 2048:
        raise ValueError("invalid page URL")
    url = URL(raw).with_fragment(None)
    port = {"http": 80, "https": 443}.get(url.scheme)
    if port is None or not url.raw_host or url.user is not None or url.password is not None or url.port != port:
        raise ValueError("expected a public HTTP or HTTPS URL")
    # aiohttp bypasses the resolver when a URL has a numeric host.
    try:
        address = ipaddress.ip_address(url.raw_host)
    except ValueError:
        return url
    if not is_public_ipv4(address):
        raise ValueError("expected a public IPv4 address")
    return url


class PublicResolver(AbstractResolver):
    async def resolve(self, host, port=0, family=socket.AF_INET):
        addresses = await asyncio.get_running_loop().getaddrinfo(
            host, port, family=socket.AF_INET, type=socket.SOCK_STREAM
        )
        # The connector connects to these exact IPs and still validates TLS
        # against the hostname in the URL.
        result = []
        for family, _, proto, _, sockaddr in addresses:
            address = sockaddr[0]
            if not is_public_ipv4(ipaddress.ip_address(address)):
                raise OSError("non-public DNS answer")
            result.append(dict(hostname=host, host=address, port=port, family=family,
                               proto=proto, flags=socket.AI_NUMERICHOST))
        return result

    async def close(self):
        pass


async def fetch_public(session, raw):
    url = public_url(raw)
    for _ in range(6):
        async with session.get(url, allow_redirects=False) as response:
            location = response.headers.get("Location")
            if response.status in (301, 302, 303, 307, 308) and location:
                url = public_url(str(url.join(URL(location))))
                continue
            if response.status != 200:
                raise ValueError("site did not return a readable response")
            if response.headers.get("Content-Encoding", "identity").lower() != "identity":
                raise ValueError("expected an uncompressed resource")
            chunks = bytearray()
            async for chunk in response.content.iter_chunked(64 * 1024):
                chunks.extend(chunk)
                if len(chunks) > MAX_RESOURCE:
                    raise ValueError("resource is too large")
            headers = {"X-Page-URL": str(url), "Content-Type": response.headers.get(
                "Content-Type", "application/octet-stream"
            )}
            return web.Response(body=bytes(chunks), headers=headers)
    raise ValueError("too many redirects")


@asynccontextmanager
async def services():
    auth = authorization()
    upstream = os.environ.get("BROWSER_RENDERER_URL", "http://browser:8765")
    connector = aiohttp.TCPConnector(resolver=PublicResolver(), family=socket.AF_INET,
                                     use_dns_cache=False, limit=16)
    async with (
        aiohttp.ClientSession(connector=connector, cookie_jar=aiohttp.DummyCookieJar(),
                              auto_decompress=False, headers={"Accept-Encoding": "identity"},
                              timeout=aiohttp.ClientTimeout(total=7)) as public,
        aiohttp.ClientSession(timeout=aiohttp.ClientTimeout(total=25)) as renderer,
    ):
        async def fetch(request):
            try:
                data = await request.json()
                async with asyncio.timeout(8):
                    return await fetch_public(public, data["url"])
            except (ValueError, KeyError, TypeError, aiohttp.ClientError, OSError, TimeoutError):
                raise web.HTTPBadGateway(text="Public resource unavailable") from None

        async def open_page(request):
            try:
                data = await request.json()
                url = public_url(data["url"])
            except (ValueError, KeyError, TypeError):
                raise web.HTTPBadRequest(text="Expected a public page URL") from None
            try:
                async with renderer.post(f"{upstream}/open", json={"url": str(url)},
                                         headers={"Authorization": auth}, allow_redirects=False) as response:
                    # Only the renderer can write the JSON returned to Adytus.
                    if response.status != 200:
                        return web.Response(status=response.status)
                    body = await response.read()
                    if len(body) > MAX_RESULT:
                        raise ValueError("renderer response is too large")
                    return web.Response(body=body, content_type="application/json")
            except (aiohttp.ClientError, TimeoutError, ValueError):
                raise web.HTTPBadGateway(text="Page renderer unavailable") from None

        api = authenticated_app(auth)
        api.router.add_post("/open", open_page)
        egress = authenticated_app(auth)
        egress.router.add_post("/fetch", fetch)
        yield ((api, 8765), (egress, 8766))


async def main():
    host = os.environ.get("BROWSER_WORKER_HOST", "0.0.0.0")
    async with services() as apps:
        runners = []
        try:
            for app, port in apps:
                runner = web.AppRunner(app, access_log=None, handler_cancellation=True)
                await runner.setup()
                runners.append(runner)
                await web.TCPSite(runner, host, port).start()
            await asyncio.Event().wait()
        finally:
            for runner in reversed(runners):
                await runner.cleanup()


if __name__ == "__main__":
    asyncio.run(main())
