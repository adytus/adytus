# Adytus Security & Architecture Whitepaper (v1.3)

**Your confidential data stays private and secure, even while being processed by AI.**

This document describes the exact cryptographic primitives, key custody boundaries, inference verification checks, and post-quantum roadmap implemented in Adytus 1.3.

---

## 1. Data-Flow & Trust Boundaries

```
[Browser (HTTPS)]
    │  HttpOnly, SameSite=Strict cookie (seals MK in server RAM)
    ▼
[Web Edge (Vercel / Local Loopback)]
    │  TLS 1.3
    ▼
[Go API (Volatile RAM)] ──► [Pyodide WASM Sandbox (Deno, no network)]
    │                          └── /work/in (decrypted chat files) → /work/out (re-encrypted)
    ├──► [Postgres & S3]    (Ciphertext + wrapped DEKs only; zero plaintext at rest)
    └──► [Inference Route]
           ├── NEAR AI Cloud TEE (Intel TDX + NVIDIA CC, signed per-call receipts)
           ├── Local Ollama (host-local, zero external egress)
           └── OpenRouter (data_collection=deny, zdr=true)
```

### Honest Boundaries
- **Zero-knowledge at rest:** Postgres (`objects.ciphertext`, `objects.wrapped_dek`) and S3 (`u/<user_id>/<object_id>`) store only authenticated ciphertext. A database or object-storage dump cannot decrypt offline user vaults.
- **Server-in-RAM processing:** Encryption, decryption, document parsing (`read_document`), and Python sandbox execution occur inside the Go API process in volatile RAM during active requests. Keys are zeroed when handlers exit, and sessions are wiped on process restart. Plaintext is never written unencrypted to disk or logs.
- **No client-side plaintext cache:** The web app does not persist decrypted chat history in `localStorage`.

---

## 2. Key Hierarchy & Zero-RSA At-Rest Encryption

Adytus **does not use RSA** anywhere in its storage cryptography:

1. **Password / Passphrase → Argon2id (`t=3, m=64 MiB, p=4`, 16-byte random salt)** → split into 32-byte `authKey` and 32-byte `KEK`. Only `SHA-256(authKey)` is stored in `users.auth_verifier`.
2. **Master Key (`MK`):** Random 32-byte key generated per user at signup, wrapped with `KEK` via **XChaCha20-Poly1305** (`AAD: "user:<uid>:mk"`).
3. **Recovery Code:** 160-bit Base32 recovery code → `HKDF-SHA256` (`info="adytus recovery v1"`) wraps `MK` (`AAD: "user:<uid>:recovery"`). Password resets re-wrap `MK` without re-encrypting objects.
4. **Per-Object DEK (Envelope Encryption):** Every chat, message, and file receives a fresh random 32-byte `DEK`, wrapped with `MK` (`AAD: "obj:<id>:dek"`). Payloads and thumbnails are sealed with **XChaCha20-Poly1305** (`AAD: "obj:<id>"` / `"obj:<id>:part:thumb"`).
5. **Cookie-Sealed In-Memory Sessions:** Login returns a 32-byte random cookie token. `HKDF-SHA256(token, "adytus session v1")` seals `MK` inside the Go API's in-memory session map—so even a memory snapshot of the session map requires the browser's cookie to unwrap `MK`.

---

## 3. Post-Quantum Posture

- **At Rest (Quantum-Resistant Today):** Symmetric 256-bit AEAD (**XChaCha20-Poly1305**) and **SHA-256 / Argon2id** are not vulnerable to Shor's algorithm; Grover's algorithm reduces effective symmetric strength to ~128 bits, which remains unbroken.
- **In Transit (Hybrid Post-Quantum TLS 1.3):**
  - Browser → Vercel/Cloudflare edge negotiates hybrid ML-KEM (`X25519MLKEM768`) on modern browsers.
  - Go API → Model Providers uses Go 1.27's `crypto/tls`, which enables `X25519MLKEM768` by default in TLS 1.3 whenever the upstream peer supports it.
- **Roadmap:** Audit and benchmark every hop (Browser → Edge → Railway → Provider) for hybrid ML-KEM negotiation and downgrade resistance (NIST FIPS 203 / RFC 10024).

---

## 4. Inference Verification (NEAR AI TEEs)

For models badged **Powered by NEAR AI**, Adytus hashes the exact raw HTTP request and response bytes (`SHA-256`) and fetches NEAR AI's per-call signature:

1. **Enclave Signature Valid:** EIP-191 `personal_sign` secp256k1 recovery matches `signing_address`.
2. **Exact-Byte Hashes Match:** `signed_text == "<request_sha256>:<response_sha256>"`.
3. **Signer & Nonce in TDX `report_data`:** `signing_address` and a fresh 32-byte nonce appear in the Intel TDX v4 `report_data` field returned by NEAR AI's attestation endpoint.

Independent verification without trusting the Adytus server is available via:

```sh
cd apps/api
go run ./cmd/verify https://adytus.ai <reply-id>
```

*Scope note:* Adytus's built-in verifier checks signature recovery, exact-byte hashes, and TDX `report_data` binding. Full Intel DCAP and NVIDIA GPU certificate-chain & workload-measurement verification can be executed against the raw report using NEAR AI's open-source verifier.

---

## 5. Sandbox & Tool Isolation

- **Python (`Pyodide` in `Deno`):** Runs each tool call in a one-shot Deno process with empty environment, zero network access, read-only Pyodide runtime access, bounded resident memory (`PYTHON_MEMORY_MB`), and bounded wall time (`PYTHON_TIMEOUT`). Files written to `/work/out` are encrypted with fresh DEKs before storage.
- **Document Reader (`read_document`):** Parses PDFs via WebAssembly-sandboxed PDFium (`wazero`, no filesystem access, 256 MB WASM cap) and Office XML (`.docx`, `.xlsx`, `.pptx`) in Go.

---

## 6. Roadmap: End-to-End Attested Inference & Organizations

1. **Direct Encrypted Enclave Requests:** Evaluate NEAR AI's encrypted request path so prompts remain encrypted through the API relay until decrypted inside the verified TEE.
2. **Adytus-Operated Confidential Computing:** Deploy Adytus-managed Intel TDX + NVIDIA Confidential Computing inference nodes with fresh hardware attestation bound to approved workload measurements and ephemeral encryption keys.
3. **Organizations (1.4):** Server-wrapped per-org keys for shared files and `.pptx`/context templates (clearly distinguished in **Settings → Encryption status** from zero-knowledge personal vaults), plus Company OIDC SSO decoupled from personal vault passphrases.
