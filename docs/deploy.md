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

## Ebook campaign

The campaign page is at `https://adytus.ai/ebook`. Add `lang=ja` or `lang=en`
to set the initial page language. Pass campaign attribution as
`utm_source=instagram&utm_campaign=story`, using the actual source and placement.

Upload the supplied PDF to a private R2 bucket or to the API's existing S3 bucket.
Set `EBOOK_PDF_KEY` and `EBOOK_PRIVACY_URL` on the Railway API service. Add the
`EBOOK_R2_*` variables when using R2. The Resend, Polar, and case study variables
enable the optional Day 3 and Day 7 marketing emails.

| Variable | Value |
| --- | --- |
| `EBOOK_PDF_KEY` | Private PDF object key in the ebook R2 bucket, or in `S3_BUCKET` when R2 is unset |
| `EBOOK_R2_ENDPOINT` | Optional private Cloudflare R2 S3 endpoint, e.g. `https://<account-id>.r2.cloudflarestorage.com` |
| `EBOOK_R2_BUCKET` | Existing private bucket containing the PDF |
| `EBOOK_R2_ACCESS_KEY_ID` | Bucket-scoped R2 Access Key ID with Object Read permission |
| `EBOOK_R2_SECRET_ACCESS_KEY` | Corresponding R2 Secret Access Key, stored as a secret |
| `EBOOK_RESEND_API_KEY` | Resend sending key, stored as a secret |
| `EBOOK_FROM` | Verified sender, e.g. `Adytus <ebooks@adytus.ai>` |
| `EBOOK_SITE_URL` | HTTPS web origin used in signed-up readers' email links. Defaults to `https://adytus.ai`. |
| `EBOOK_PRIVACY_URL` | Approved privacy policy URL |
| `EBOOK_POLAR_TRIAL_URL` | Polar checkout URL for the two-week trial |
| `EBOOK_CASE_STUDIES` | Comma-separated `industry=https://…` pairs for `law`, `accounting`, `finance`, `hr`, `agency` and `other` |

The API checks the email syntax and the domain's mail routing before serving the
PDF directly. With R2 configured, upload the PDF through the Cloudflare dashboard.
The API authenticates the object read and sends the PDF through its own download
response. Postgres stores signups and schedules opted-in readers for
follow-ups after 72 and 168 hours. The form records country when Vercel supplies
the IP-derived country header.

Before sharing the URL, confirm the PDF downloads with a valid address and that
an address with a nonexistent domain gets a validation error. If follow-ups are
enabled, confirm that only the opted-in signup has Day 3 and Day 7 jobs and
that unsubscribing suppresses future sends.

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
