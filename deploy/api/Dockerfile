# The API with the backoffice UI, the Python sandbox (Deno and Pyodide), the
# document reader and an embedded Camoufox page reader. Build from the repo
# root:
#   docker build -f deploy/api/Dockerfile -t adytus-api .
# Web search still uses a separately configured SearXNG instance. The browser
# starts beside the API when BROWSER_WORKER_TOKEN is set; without it only the
# API runs.

FROM oven/bun:1 AS backoffice
WORKDIR /src/apps/backoffice
COPY apps/backoffice/package.json apps/backoffice/bun.lock ./
RUN bun install --frozen-lockfile
COPY apps/backoffice/ ./
# It imports shared components from the web app.
COPY apps/web/src/lib /src/apps/web/src/lib
RUN bun run build

FROM golang:1.27-alpine AS api
WORKDIR /src/apps/api
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download
COPY apps/api/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# Pyodide and its packages, checked against pinned hashes. The download
# cache stays in this stage.
FROM denoland/deno:debian-2.9.7 AS pyodide
USER root
COPY deploy/pyodide/fetch.ts /src/fetch.ts
RUN deno run --allow-net --allow-read --allow-write /src/fetch.ts /pyodide && rm -rf /pyodide/cache

FROM denoland/deno:bin-2.9.7 AS deno

# Deno and Camoufox both need glibc, and the page reader needs Python and
# Firefox's system libraries. The base stays slim but is no longer distroless.
FROM python:3.12-slim-bookworm

ENV PYTHONUNBUFFERED=1 \
    HOME=/home/app \
    ADDR=:8080 \
    BACKOFFICE_DIR=/app/backoffice \
    PYODIDE_DIR=/app/pyodide \
    SEARXNG_URL= \
    COOKIE_SECURE=true

# Playwright's Firefox dependencies pull in fonts and the GTK/X11 libraries
# headless Firefox needs. aiohttp is shared by the gateway and the renderer.
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates \
    && pip install --no-cache-dir aiohttp==3.14.5 camoufox==0.5.9 \
    && python -m playwright install-deps firefox \
    && rm -rf /var/lib/apt/lists/*

RUN useradd --create-home --uid 10001 --shell /usr/sbin/nologin app \
    && mkdir -p /app/browser \
    && mkdir -p /usr/local/lib/python3.12/site-packages/fpgen/data \
    && chown -R app:app /usr/local/lib/python3.12/site-packages/fpgen

WORKDIR /app
COPY --from=deno /deno /usr/local/bin/deno
COPY --from=pyodide /pyodide /app/pyodide
COPY --from=api /out/api /app/api
COPY --from=api /src/apps/api/models.*.json /app/
COPY --from=backoffice /src/apps/backoffice/dist /app/backoffice
COPY --chown=app:app deploy/browser/common.py deploy/browser/gateway.py deploy/browser/renderer.py /app/browser/
COPY --chown=app:app deploy/api/supervise.py /app/supervise.py

# Download Camoufox into the app user's home at build time, so the container
# never fetches a browser at run time.
USER app
RUN camoufox fetch

EXPOSE 8080
ENTRYPOINT ["python", "/app/supervise.py"]
