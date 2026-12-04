# Self-hosted all-in-one Adytus image: Go API + static SvelteKit web UI +
# backoffice + Deno/Pyodide Python sandbox + PDFium document reader.
# Build from the repo root:
#   docker build -f deploy/selfhost/Dockerfile -t adytus-selfhost .

FROM oven/bun:1 AS web
WORKDIR /src/apps/web
COPY apps/web/package.json apps/web/bun.lock ./
RUN bun install --frozen-lockfile
COPY apps/web/ ./
RUN ADAPTER=static bun run build

FROM oven/bun:1 AS backoffice
WORKDIR /src/apps/backoffice
COPY apps/backoffice/package.json apps/backoffice/bun.lock ./
RUN bun install --frozen-lockfile
COPY apps/backoffice/ ./
COPY apps/web/src/lib /src/apps/web/src/lib
RUN bun run build

FROM golang:1.27-alpine AS api
WORKDIR /src/apps/api
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download
COPY apps/api/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM denoland/deno:debian-2.9.7 AS pyodide
USER root
COPY deploy/pyodide/fetch.ts /src/fetch.ts
RUN deno run --allow-net --allow-read --allow-write /src/fetch.ts /pyodide && rm -rf /pyodide/cache

FROM denoland/deno:bin-2.9.7 AS deno

FROM gcr.io/distroless/cc-debian12:nonroot
WORKDIR /app
COPY --from=deno /deno /usr/local/bin/deno
COPY --from=pyodide /pyodide /app/pyodide
COPY --from=api /out/api /app/api
COPY --from=api /src/apps/api/models.*.json /app/
COPY --from=backoffice /src/apps/backoffice/dist /app/backoffice
COPY --from=web /src/apps/web/build /app/web
ENV ADDR=:8080 \
    WEB_DIR=/app/web \
    BACKOFFICE_DIR=/app/backoffice \
    PYODIDE_DIR=/app/pyodide \
    BILLING_MODE=disabled \
    LLM_PROVIDER=ollama \
    MODELS_FILE=/app/models.ollama.json \
    SEARXNG_URL= \
    COOKIE_SECURE=false
EXPOSE 8080
USER nonroot
ENTRYPOINT ["/app/api"]
