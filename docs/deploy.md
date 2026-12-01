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
- **Web** (`apps/web`): Vercel, from the `ui` subtree.
- **NEAR deposit contract** (`contracts/near-deposit`): deployed by hand with near-cli-rs; see its README. Its account is then set in the backoffice under **Payments → NEAR**.

## Web browsing

Set `BROWSER_WORKER_TOKEN` in the environment used by Compose and start the optional browser services with `docker compose --profile browsing up -d --build browser browser-egress searxng`. On the API, set `BROWSER_WORKER_URL=http://127.0.0.1:8765`, the same `BROWSER_WORKER_TOKEN`, and `SEARXNG_URL=http://127.0.0.1:8888` for local development. Each configured tool is enabled by default for models that support tools. Users can turn either one off under **Settings → Tools**.

For a hosted API, point `SEARXNG_URL` at your search instance and `BROWSER_WORKER_URL` at the authenticated gateway on port 8765 over private networking or HTTPS. Keep the renderer on its own internal network with the gateway and keep the gateway’s fetch port 8766 internal. `BROWSER_RENDERER_URL` and `BROWSER_EGRESS_URL` override the default Compose service addresses for the gateway and renderer, respectively. The renderer uses a fresh browser context for each page and gets public HTTP(S) resources through the gateway, which checks redirects and pins connections to vetted public IPv4 addresses. The reader returns visible text from public pages with size and time limits.
