# Architecture Notes

Started as notes on the brief; decisions that have been implemented are marked.

## Stack

| Area | Choice |
| --- | --- |
| Backend | Go, Fiber, validator lib |
| Go libs | guregu/null, pressly/goose, joomcode/errorx |
| Database | Postgres (local dev: pgsqlite, see caveats) |
| Object storage | S3-compatible (SeaweedFS locally) |
| Frontend | Svelte, Bun |
| LLM | OpenRouter (single backend key), Ollama for local mock, both through Eino |

## Encryption model

Implemented primitives live in `apps/api/internal/crypto`: Argon2id (one run, split into an auth key and the KEK; only `sha256(auth key)` is stored), XChaCha20-Poly1305 for all sealing and key wrapping, with the owning row's ID as associated data.


Key hierarchy:

1. **Password** -> KDF (e.g. Argon2id) -> **KEK** (key-encryption key).
2. On signup the backend generates a random **master key (MK)** and stores it wrapped with the KEK. Password change only re-wraps the MK.
3. Each object (chat, message blob, file) gets its own random **object key (DEK)**, stored wrapped with the MK.
4. Object data is encrypted with its DEK (e.g. AES-256-GCM / XChaCha20-Poly1305).

Sessions as decrypt hosts:

- While a user is connected, the in-memory session holds the cookie-sealed MK and unwraps DEKs in volatile server RAM only for active requests, zeroing keys on handler exit.
- Encryption and decryption run in the Go API (zero-knowledge at rest: DB and S3 hold only ciphertext and wrapped keys; plaintext is never persisted unencrypted).
- **Decided: offline decryption is opt-in per object.** By default a DEK is wrapped only with the MK, so nothing is readable while the user is offline. When the user opts an object in (e.g. for background title generation or file processing), its DEK is also wrapped with the server key (`SERVER_KEY`) and stored in `objects.server_wrapped_dek`. Clearing that column revokes access. The UI must make clear which objects are opted in, since those are readable by whoever holds the server key.
- Prompts must reach OpenRouter in plaintext, so the backend sees them in memory during a request but must never persist them unencrypted.

## Open questions

- Password recovery: with a single secret password and no admin access, a lost password means lost data. Do we offer a recovery key?
- Streaming responses: encrypt-on-write after the stream completes vs per-chunk.
- Token counting: tokenizer per model vs trusting OpenRouter usage fields; budget accounting in the ledger.
- OpenRouter provider routing: enforce per-request provider restrictions (no data collection / zero data retention) in addition to the model whitelist.

## Local dev notes

- **pgsqlite** is a SQLite-backed Postgres wire-protocol proxy. Its README lists no `BYTEA` and no explicit `ON CONFLICT` / `TIMESTAMPTZ` support, which is a poor fit for encrypted blob storage. Prefer a real Postgres (docker compose or a local install) and treat pgsqlite as a fallback; verify before committing to it.
- **Mockable chat API (decided)**: the backend talks to models through [Eino](https://github.com/cloudwego/eino)'s `ToolCallingChatModel`, using the eino-ext OpenAI adapter for both OpenRouter and Ollama. Eino also brings tool calling and agents (ReAct, graphs), so we don't maintain our own tool-calling stack. The streaming tool loop is the one exception: Eino's ReAct agent stops at the first text chunk, so models that write a sentence before calling a tool (DeepSeek, Claude) silently lose the call. `server.reply` runs the loop instead, streaming that preamble and then the call.
- **Payments** are crypto only (see below). There is no free or simulated credit: an account has no tokens until a deposit is confirmed.

## Model calls and billing (implemented)

- **Metering per call.** `internal/meter` wraps the Eino model. Every `Generate`/`Stream` call reserves a hold (estimated prompt plus the catalog's max output), forces the catalog's upstream model and output limit, and settles what the call used. An agent loop therefore pays step by step and stops at the first step the user can't afford. The chat handler reserves the first call's hold before responding, so a lack of credit is a plain 402.
- **What gets billed.** OpenRouter's reported `usage.cost` when present (read off the HTTP stream, since Eino's adapter drops it), else provider-reported token counts at catalog prices, else (a stream cut off before usage arrived) our pessimistic estimate. A call that produced nothing is released, not billed.
- **Token credits.** Users see balances and charges in whole token credits, where 1 token = 1,000 micro-USD (so $10 buys 10,000 tokens). The ledger still stores micro-USD; holds and settlements round up to the next whole token.
- **Images.** Vision models accept image attachments. Images are downscaled to 1024px and re-encoded as JPEG before sending, which also strips metadata; the catalog's `image_tokens` is the per-image allowance used for holds.
- **Recovery code (product decision).** Signup and password change issue a recovery code that also wraps the MK; it's the only way back in after a lost password.
- **Sessions are in memory**, so restarting the API signs everyone out. Fine for one instance; several instances would need a shared session store.
- **Backoffice.** `users.is_admin` opens server-wide settings: the model catalog (`llm_models`) and provider URLs and keys (`llm_providers`, keys sealed with `SERVER_KEY`). Root admins are promoted in SQL (`admin_granted_by IS NULL`); admins promoted from the backoffice record `admin_granted_by`, forming a delegation tree where an admin can only revoke strictly downstream admins in their own chain (cascading to anyone granted through them), serialized with a transaction advisory lock. The live catalog and provider clients sit in an `llm.Registry` snapshot; each change is validated in its transaction (at least one enabled model, every used provider configured) and swapped in after commit. A reply keeps the snapshot it started with. Like sessions, the snapshot is per instance: several instances would need to reload on change.

## Crypto payments on Base (implemented)

Off unless `BASE_XPUB` is set. Users pay USDC or ETH on Base; both credit the same ledger as a `subscription` row.

- **Non-custodial.** Each user gets one deposit address, derived from the operator's extended public key at a per-user child index (`deposit_addresses.idx`). The server holds no private key, and an `xprv` in `BASE_XPUB` is refused. Funds are swept with keys kept offline. Attribution is by address, so there is no memo or exact amount to get wrong, and top-ups can be any amount over `CRYPTO_MIN_MICROS`.
- **USDC.** 1 USDC base unit is exactly 1 micro-USD, so the transferred amount is the credit. The watcher scans USDC `Transfer` logs to deposit addresses behind a cursor (`chain_cursors`) that trails the head by `CRYPTO_CONFIRMATIONS`. `(tx_hash, log_index)` is unique, so a transfer credits once.
- **ETH.** Detected by reading the address balance at the confirmed block and crediting the rise over `eth_accounted_wei`, not by scanning transactions, which would miss smart-contract wallets (Coinbase Smart Wallet is common on Base). A fall is a sweep and moves the mark down. Addresses with a quote from the last 24h are polled every tick; the rest every `CRYPTO_FULL_SCAN`. Sweeping an address in the same window as a deposit can hide that deposit, so sweep addresses with no open quote.
- **ETH pricing.** The Chainlink ETH/USD feed is read on-chain (`BASE_ETH_USD_FEED`); a round older than an hour is refused. A quote locks the rate for `CRYPTO_QUOTE_TTL`. A payment seen before the quote expires (plus a minute) is credited at the locked rate, and up to `CRYPTO_ETH_TOLERANCE_BPS` under the quoted amount still gets the full quoted USD. Later payments get the live rate. Payments under `CRYPTO_DUST_MICROS` aren't credited (USDC is recorded as `ignored`; ETH keeps accumulating).
- **Vouchers.** A voucher (`vouchers`) is a public percent-off code, reusable by any account until it expires. Payments carry no code, so applying one writes a `voucher_claims` row and every deposit is credited under it until it expires or is removed: paying (100-percent)% of a list price credits the whole list price, and the unpaid part is kept in `crypto_deposits.bonus_micros`. Deposits get 30 minutes past expiry, for payments already on their way. The discount comes out of the catalog margin.
- **Limits.** The USDC scan filters on all deposit addresses in batches of 100, and the ETH full scan makes one RPC call per address; both are fine for a prototype and would want batching or an indexer at scale. The cursor is per database, but the watcher is idempotent, so two instances only duplicate work.
- **Testing.** `internal/billing/deposits_test.go` runs the watcher against a scripted JSON-RPC node and a real Postgres (`TEST_DATABASE_URL`). For a live check use Base Sepolia (`BASE_CHAIN_ID=84532`, see `.env.example`).

## Crypto payments on NEAR (implemented)

Off until switched on in the backoffice (**Payments → NEAR**). Every setting lives in the `near_settings` row and is edited there; there are no NEAR environment variables. Users pay NEAR or USDC on NEAR, and both credit the same ledger as Base payments do.

- **One contract, one memo per user.** NEAR keys are ed25519, which can't derive child addresses from a public key, so there's no address per user. Users pay one deposit contract (`contracts/near-deposit`) with their memo (`near_memos`): `deposit(memo)` for NEAR, or `ft_transfer_call` with `msg = memo` for USDC. The contract has no owner and no withdraw method. Funds leave with the contract account's own key, kept offline, so the server holds no key here either.
- **Reading payments.** The contract appends every payment to an on-chain log. The watcher reads it in order through `deposits(from_index, limit)` at `final` finality (a couple of seconds, never reverted), behind a cursor per contract (`near_cursors`). A new contract is read from index 0. Each entry is keyed `contract:index` in `crypto_deposits.source_key`, so it credits once even if the log is replayed. A token payment records the token contract that called `ft_on_transfer`, so it can't be forged by calling the method directly. Only the configured USDC is credited, and only as 6-decimal micro-USD. Entries with an unknown memo or token are skipped, logged, and listed as "No user" in the backoffice.
- **NEAR pricing.** NEAR/USD is the median of Coinbase, Kraken and CoinGecko's public tickers (`price_url = exchanges`, the default). If two or more answer but differ by more than 3%, no price is given and the watcher retries rather than guessing. Pyth's public Hermes started refusing price requests without a key, so it's now an option for a Hermes server you can reach (`price_url`, `price_feed`; a price older than `max_price_age_secs` is refused). Quotes (`crypto_quotes`, shared with ETH) follow ETH's rules: the rate is locked for `quote_ttl_secs`, payments up to `tolerance_bps` short still get the full amount, and quote expiry is judged by the block timestamp, not when the watcher gets to it.
- **Settings changes.** The watcher re-reads the settings every tick, and saving wakes it. Switching on checks that the RPC serves the chosen network. **Test these settings** runs, without saving: RPC network, contract reachable, USDC accepted by the contract, contract registered with USDC (NEP-145; otherwise USDC payments bounce), and price readable.
- **Vouchers** apply on both chains. They need at least one chain switched on.
- **Testing.** `internal/near` has unit tests against a fake RPC and Hermes. `internal/billing/near_test.go` runs the watcher against a fake contract and a real Postgres (`TEST_DATABASE_URL`). The contract has its own unit tests (`cargo test` in `contracts/near-deposit`).
