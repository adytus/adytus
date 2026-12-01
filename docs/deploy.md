# Deploy

Where each part of Adytus runs, and how the monorepo is published.

## Push targets

The monorepo is published to four remotes:

| Remote | Repository | Contents |
| --- | --- | --- |
| `origin` | `gecenterprises/adytus` | full monorepo |
| `backend` | `reaganiwadha/adytus-backend` | full monorepo mirror (Railway) |
| `adytus` | `adytus/adytus` | full monorepo mirror |
| `ui` | `reaganiwadha/adytus-ui` | `apps/web` subtree only (Vercel) |

```sh
git remote add backend https://github.com/reaganiwadha/adytus-backend
git remote add adytus https://github.com/adytus/adytus
git remote add ui https://github.com/reaganiwadha/adytus-ui

git push origin main
git push backend main
git push adytus main
git subtree push --prefix apps/web ui main
```

Never push the whole monorepo to `ui`: Vercel builds that repository as the web app, so it must hold only `apps/web`.

## Pieces

- **API** (`apps/api`, image from `deploy/api/Dockerfile`): Railway, from the `backend` mirror. It runs migrations on start and serves the backoffice bundle.
- **Browser gateway** (`deploy/browser/Dockerfile.gateway`): Railway, from the `backend` mirror. Authenticates the API and forwards page renders.
- **Browser renderer** (`deploy/browser/Dockerfile.renderer`): Railway, from the `backend` mirror. Runs Camoufox.
- **Search** (`deploy/searxng/Dockerfile`): Railway, from the `backend` mirror. Runs SearXNG for the search tool.
- **Web** (`apps/web`): Vercel, from the `ui` subtree.
- **NEAR deposit contract** (`contracts/near-deposit`): deployed by hand with near-cli-rs; see its README. Its account is then set in the backoffice under **Payments → NEAR**.

## Web search

On Railway, run `searxng` as a private service from `deploy/searxng/Dockerfile` with `SEARXNG_SECRET` set to a random value. Then set `SEARXNG_URL=http://searxng.railway.internal:8080` on the API. No public domain is needed. Locally, Compose provides it at `http://127.0.0.1:8888`.

## Web browsing

Set `BROWSER_WORKER_TOKEN` to turn on the Camoufox page reader. Each configured tool is enabled by default for models that support tools; users can turn browsing off under **Settings → Tools**.

On Railway, run the browser as two private services beside the API. Create both with the same token and no public domain:

| Service | Dockerfile | Variables |
| --- | --- | --- |
| `browser` | `deploy/browser/Dockerfile.renderer` | `BROWSER_WORKER_TOKEN`, `BROWSER_EGRESS_URL=http://browser-egress.railway.internal:8766` |
| `browser-egress` | `deploy/browser/Dockerfile.gateway` | `BROWSER_WORKER_TOKEN`, `BROWSER_RENDERER_URL=http://browser.railway.internal:8765` |

Then set `BROWSER_WORKER_URL=http://browser-egress.railway.internal:8765` and the same `BROWSER_WORKER_TOKEN` on the API service. Railway resolves the `*.railway.internal` names over private networking; keep the renderer's port 8765 and the gateway's fetch port 8766 off the public internet. The renderer needs roughly 1 GB of memory, more if pages are heavy.

For local development, set the same token in the environment Compose reads and start `docker compose --profile browsing up -d --build browser browser-egress searxng`. On the API, set `BROWSER_WORKER_URL=http://127.0.0.1:8765`, `SEARXNG_URL=http://127.0.0.1:8888`, and the same `BROWSER_WORKER_TOKEN`.

`BROWSER_RENDERER_URL` and `BROWSER_EGRESS_URL` override the default Compose service addresses for the gateway and renderer, respectively. The renderer uses a fresh browser context for each page and gets public HTTP(S) resources through the gateway, which checks redirects and pins connections to vetted public IPv4 addresses. The reader returns visible text from public pages with size and time limits.
