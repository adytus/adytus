<script lang="ts">
	import Wordmark from '#lib/components/Wordmark.svelte';
</script>

<svelte:head>
	<title>Security Whitepaper v1.3 — Adytus</title>
	<meta
		name="description"
		content="Adytus 1.3 technical whitepaper: post-quantum XChaCha20-Poly1305 vault encryption, NEAR AI TEE receipt verification, and confidential computing roadmap."
	/>
</svelte:head>

<div class="wp">
	<header class="top">
		<a class="brand" href="/" aria-label="Adytus home"><Wordmark size={1.4} /></a>
		<nav>
			<a href="/">Home</a>
			<a href="/login">Sign in</a>
			<a href="/chat">Workspace</a>
		</nav>
	</header>

	<article class="doc">
		<p class="eyebrow">TECHNICAL WHITEPAPER // VERSION 1.3</p>
		<h1>Adytus Security &amp; Encryption Architecture</h1>
		<p class="lede">
			Your confidential data stays private and secure, even while being processed by AI. This paper documents the
			exact cryptography, trust boundaries, attestation scope, and post-quantum roadmap shipping in Adytus 1.3.
		</p>

		<section>
			<h2>1. Data-Flow &amp; Honest Trust Boundaries</h2>
			<pre class="diagram">Browser (HTTPS, HttpOnly cookie)
   └─► Web Edge (Vercel / Local Loopback)
         └─► Go API (Volatile RAM only; keys zeroed per request)
               ├─► Postgres &amp; S3 (Ciphertext + wrapped DEKs; zero plaintext at rest)
               ├─► Pyodide WASM Sandbox (Deno, no network, ephemeral /work/in → /work/out)
               └─► Inference Route
                     ├─ NEAR AI Cloud TEE (Intel TDX + NVIDIA CC, signed per-call receipts)
                     ├─ Local Ollama (host-local, zero external egress)
                     └─ OpenRouter (data_collection=deny, zdr=true)</pre>
			<ul>
				<li><strong>Zero-knowledge at rest:</strong> Postgres and S3 store only authenticated ciphertext and wrapped object keys. Offline database or storage dumps cannot decrypt personal vaults.</li>
				<li><strong>Volatile server RAM:</strong> Master Keys are unwrapped in Go API RAM only while handling authenticated requests and zeroed on handler exit. Plaintext prompts and files are never written unencrypted to disk or logs.</li>
				<li><strong>No browser plaintext storage:</strong> Decrypted chats are never persisted in <code>localStorage</code>.</li>
			</ul>
		</section>

		<section>
			<h2>2. Key Hierarchy &amp; Post-Quantum Vault Cryptography</h2>
			<p>Adytus uses <strong>post-quantum symmetric cryptography</strong> at rest:</p>
			<ol>
				<li><strong>Password → Argon2id</strong> (<code>t=3, m=64 MiB, p=4</code>, 16-byte random salt) splits into a 32-byte <code>authKey</code> and 32-byte <code>KEK</code>. Only <code>SHA-256(authKey)</code> is stored.</li>
				<li><strong>Master Key (MK):</strong> Random 32-byte per-user key wrapped with <code>KEK</code> using <strong>XChaCha20-Poly1305</strong> (<code>AAD: user:&lt;uid&gt;:mk</code>).</li>
				<li><strong>Recovery Code:</strong> 160-bit Base32 code stretched via <code>HKDF-SHA256</code> wraps the same <code>MK</code>. Changing passwords re-wraps <code>MK</code> without re-encrypting objects.</li>
				<li><strong>Per-Object DEK:</strong> Every chat, message, and S3 file gets its own random 32-byte <code>DEK</code> wrapped with <code>MK</code>. Payloads and thumbnails are sealed with <strong>XChaCha20-Poly1305</strong>.</li>
				<li><strong>Cookie-Sealed Sessions:</strong> The 32-byte HttpOnly session cookie derives an <code>HKDF-SHA256</code> key that seals <code>MK</code> inside the API's in-memory session map.</li>
			</ol>
		</section>

		<section>
			<h2>3. Post-Quantum Posture</h2>
			<ul>
				<li><strong>At rest (quantum-resistant today):</strong> 256-bit symmetric AEAD (XChaCha20-Poly1305) and SHA-256/Argon2id are unaffected by Shor's algorithm; Grover's algorithm leaves ~128-bit effective security.</li>
				<li><strong>In transit (hybrid PQ TLS 1.3):</strong> Modern browsers negotiate hybrid ML-KEM (<code>X25519MLKEM768</code>) with edge TLS, and the Go 1.27 API enables <code>X25519MLKEM768</code> by default on outbound TLS 1.3 connections to peers that support it.</li>
			</ul>
		</section>

		<section>
			<h2>4. Per-Call Inference Receipts (NEAR AI TEE)</h2>
			<p>For models badged <strong>Powered by NEAR AI</strong>, every model call records a signed receipt verified on three concrete checks:</p>
			<ol>
				<li><strong>Enclave signature valid:</strong> EIP-191 secp256k1 recovery matches <code>signing_address</code>.</li>
				<li><strong>Exact-byte SHA-256 hashes match:</strong> <code>signed_text</code> equals <code>request_sha256:response_sha256</code> over the exact wire bytes.</li>
				<li><strong>Signer &amp; nonce in TDX <code>report_data</code>:</strong> <code>signing_address</code> and a fresh 32-byte nonce appear in NEAR AI's TDX v4 quote <code>report_data</code>.</li>
			</ol>
			<p>Verify independently without trusting our server:</p>
			<pre class="code">cd apps/api
go run ./cmd/verify https://adytus.ai &lt;reply-id&gt;</pre>
			<p class="note">
				Full Intel DCAP and NVIDIA GPU certificate-chain &amp; workload-measurement validation can be run against the
				raw attestation report using <a href="https://github.com/nearai/nearai-cloud-verifier" rel="noreferrer">NEAR AI's verifier</a>.
			</p>
		</section>

		<section id="deployment">
			<h2>5. Sandbox Isolation &amp; Roadmap</h2>
			<ul>
				<li><strong>Pyodide WASM Sandbox:</strong> One-shot Deno processes with empty environment, zero network access, memory and wall-time caps, and encrypted output persistence.</li>
				<li><strong>Direct Encrypted Enclave Requests:</strong> Evaluating NEAR AI's encrypted payload path so prompts stay encrypted across the API relay into the verified enclave.</li>
				<li><strong>Adytus-Operated Confidential Computing:</strong> Dedicated Intel TDX + NVIDIA CC inference nodes with fresh hardware attestation bound to approved workload measurements and ephemeral keys.</li>
				<li><strong>Organizations (v1.4):</strong> Server-wrapped per-org keys for shared files and <code>.pptx</code>/context templates—clearly separated in Settings → Encryption status from zero-knowledge personal vaults—plus Company OIDC SSO.</li>
			</ul>
		</section>
	</article>
</div>

<style>
	.wp {
		min-height: 100dvh;
		background: #070707;
		color: #f5f5f2;
		padding: 0 1.5rem 5rem;
	}
	.top {
		max-width: 52rem;
		margin: 0 auto;
		padding: 1.25rem 0;
		border-bottom: 1px solid #272725;
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	.brand {
		color: #f5f5f2;
		text-decoration: none;
	}
	nav {
		display: flex;
		gap: 1.25rem;
		font-size: 0.875rem;
		font-weight: 700;
	}
	nav a {
		color: #a1a19a;
		text-decoration: none;
	}
	nav a:hover {
		color: #f5f5f2;
	}
	.doc {
		max-width: 52rem;
		margin: 2.5rem auto 0;
		display: grid;
		gap: 1.75rem;
	}
	.eyebrow {
		margin: 0;
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.75rem;
		letter-spacing: 0.12em;
		color: #a1a19a;
	}
	h1 {
		margin: -1rem 0 0;
		font-size: clamp(2rem, 5vw, 3.25rem);
		line-height: 1.02;
		font-weight: 900;
		letter-spacing: -0.03em;
	}
	.lede {
		margin: 0;
		font-size: 1.0625rem;
		line-height: 1.6;
		color: #c8c8c0;
	}
	section {
		border-top: 1px solid #272725;
		padding-top: 1.5rem;
		display: grid;
		gap: 0.75rem;
	}
	h2 {
		margin: 0;
		font-size: 1.25rem;
		font-weight: 800;
	}
	p,
	li {
		margin: 0;
		font-size: 0.9375rem;
		line-height: 1.65;
		color: #c8c8c0;
	}
	ul,
	ol {
		margin: 0;
		padding-left: 1.25rem;
		display: grid;
		gap: 0.5rem;
	}
	.diagram,
	.code {
		margin: 0;
		padding: 1rem;
		background: #111111;
		border: 1px solid #272725;
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.8125rem;
		line-height: 1.5;
		overflow-x: auto;
		color: #f5f5f2;
	}
	.note {
		font-size: 0.875rem;
		color: #a1a19a;
	}
	a {
		color: #f5f5f2;
	}
</style>
