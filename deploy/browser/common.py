import hmac
import os

from aiohttp import web

MAX_RESOURCE = 2 * 1024 * 1024
MAX_REQUEST = 8192
MAX_RESULT = 96 * 1024


def authorization():
    token = os.environ.get("BROWSER_WORKER_TOKEN", "")
    if not token:
        raise RuntimeError("BROWSER_WORKER_TOKEN is required")
    return f"Bearer {token}"


def authenticated_app(auth):
    @web.middleware
    async def authenticate(request, handler):
        if not hmac.compare_digest(request.headers.get("Authorization", "").encode(), auth.encode()):
            raise web.HTTPUnauthorized()
        return await handler(request)

    return web.Application(client_max_size=MAX_REQUEST, middlewares=[authenticate])
