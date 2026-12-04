# Adytus Technical & Self-Hosted Changelog

For the user-facing product changelog, see `/changelog` on Adytus.

## v1.5 (December 2026)

### Self-Hosted Stack & Billing Modes
- Added a rerunnable Linux Docker Compose installer (`deploy/selfhost/install.sh`, `deploy/selfhost/compose.yaml`, `deploy/selfhost/Dockerfile`) serving the static web bundle, backoffice, Go API, and Deno/Pyodide sandbox from one loopback origin (`127.0.0.1:8080`) alongside Postgres 17, SeaweedFS S3, and bundled or external Ollama (`--ollama-url`).
- Added dual-adapter SvelteKit builds in `apps/web/vite.config.ts` (`ADAPTER=static` with `200.html` SPA fallback for Go `WEB_DIR` serving; `@sveltejs/adapter-vercel` default for Vercel).
- Added explicit `BILLING_MODE` (`prepaid` | `disabled`) with `meter.NoopLedger` so self-hosted deployments run without credit gating or payment watchers while keeping output limits, tool-result trimming, and token usage counting active.
- Refactored payment ingestion behind `internal/billing/adapter.go` (`PaymentAdapter`, `PaymentRegistry`, `SettleEvent`) and added Goose migration `00015_payment_adapters.sql` (`payment_intents`, `payment_events`) alongside existing Base and NEAR watchers.

### Organizations, Templates & Company OIDC SSO
- Added Goose migration `00016_organizations.sql` (`organizations`, `org_members`, `org_invites`, `email_outbox`, `templates`, `org_credit_ledger`, `org_credit_holds`, `org_oidc_configs`, `user_oidc_links`, `oidc_states`, `objects.org_id`).
- Added versioned per-org 32-byte keys wrapped with `SERVER_KEY` (`internal/vault/org.go`), RBAC with last-owner protection, single-use 7-day DB-outbox invitations, and dedicated `OrgLedger` / `OrgMeterLedger` prepaid wallets.
- Extended `internal/server/workspace.go` and `chats.go` to inject org policy + template instructions and mount encrypted template files (`.pptx`, spreadsheets) into Pyodide at `/work/in/template-<filename>`.
- Added per-org OIDC PKCE (S256) + single-use state/nonce authentication (`internal/server/oidc.go`) decoupled from personal vault passphrases.

### Security, Export & Web Engineering
- Added `GET /api/chats/:id/export` (authenticated private `.zip` archive with `Cache-Control: private, no-store`), `GET /api/security/status`, and server-derived `provider_badge` on `GET /api/models`.
- Fixed the `(app)/+layout.svelte` / `api.ts` auth-bootstrap `401` race by resolving `/api/me` before workspace fetches and removing competing `location.assign` aborts.
- Rewrote all landing page effects (`PixelSkyCanvas`, `StrandsCanvas`, `FooterTextLoop`) in native Svelte 5 + 2D Canvas/SVG and removed React, ReactDOM, and GSAP from `apps/web`.
- Added `.agents/rules/no-middle-dot.md` and `apps/web/scripts/no-middle-dot.mjs` enforced by `bun run check`.

## v1.2 (November 2026)

- Added NEAR AI Cloud provider (`nearai`), wire-byte SHA-256 receipt capture (`internal/llm/capture.go`), public `/verify/<id>` proof page, `cmd/verify` independent CLI, and `contracts/near-deposit` NEAR/USDC contract + watcher.

## v1.0 (October 2026)

- Initial release: Go Fiber v3 API, SvelteKit frontend, Argon2id + XChaCha20-Poly1305 per-object envelope encryption, Deno + Pyodide WASM Python sandbox, WASM PDFium document reader, Base USDC/ETH HD-derived deposits, and delegated backoffice admin chain.
