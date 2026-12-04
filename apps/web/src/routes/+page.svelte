<script lang="ts">
	import Wordmark from '#lib/components/Wordmark.svelte';
</script>

<svelte:head>
	<title>Adytus — AI is cool. But are you sure it's safe?</title>
	<meta
		name="description"
		content="Your confidential data stays private and secure, even while being processed by AI. Zero-RSA XChaCha20-Poly1305 vault storage, verifiable NEAR AI TEE receipts, and self-hosted Ollama."
	/>
</svelte:head>

<div class="lp">
	<div class="grain" aria-hidden="true"></div>
	<div class="slash slash-a" aria-hidden="true"></div>
	<div class="slash slash-b" aria-hidden="true"></div>

	<header class="nav">
		<a class="brand" href="/" aria-label="Adytus home"><Wordmark size={1.6} /></a>
		<nav class="links" aria-label="Primary">
			<a href="/whitepaper">Whitepaper</a>
			<a href="#architecture">Security</a>
			<a href="#deploy">Self-host</a>
			<a class="cta-sm" href="/login">Sign in</a>
		</nav>
	</header>

	<main>
		<section class="hero">
			<p class="kicker">ADYTUS 1.3 · PRIVATE AI WORKSPACE · NEAR AI HACKATHON FINALIST</p>
			<h1>
				AI IS COOL.<br />
				<span class="outline">BUT ARE YOU SURE</span><br />
				IT'S SAFE?
			</h1>
			<p class="lead">
				Your confidential data stays private and secure, even while being processed by AI.
				Sealed at rest with 256-bit XChaCha20-Poly1305, executed inside verifiable TEEs or your own local Ollama.
			</p>
			<div class="hero-actions">
				<a class="btn-bw solid" href="/login">LAUNCH WORKSPACE →</a>
				<a class="btn-bw ghost" href="/whitepaper">READ WHITEPAPER</a>
			</div>
		</section>

		<div class="ticker" aria-label="Security specifications">
			<span>ZERO RSA AT REST</span>
			<span>XCHACHA20-POLY1305 (256-BIT)</span>
			<span>ARGON2ID + HKDF-SHA256</span>
			<span>NEAR AI TEE RECEIPTS</span>
			<span>PYODIDE WASM SANDBOX</span>
			<span>GO 1.27 PQ TLS 1.3</span>
		</div>

		<section id="architecture" class="showcase">
			<div class="panel workspace">
				<div class="panel-bar">
					<span class="tag">SEALED WORKSPACE</span>
					<span class="mono">POWERED BY NEAR AI · TEE</span>
				</div>
				<div class="mock-q">
					<span class="mock-file">Q4-financial-model.xlsx</span>
					<p>Analyze regional margin compression and build an executive deck + chart workbook.</p>
					<small>Encrypted with per-object 256-bit DEK before storage.</small>
				</div>
				<div class="mock-a">
					<p>
						Generated a 4-sheet variance workbook with embedded margin charts and a 6-slide briefing deck in the
						isolated Pyodide WebAssembly sandbox.
					</p>
					<div class="mock-downloads">
						<span class="dl-chip">Q4-margin-analysis.xlsx · 42.8 KB · Download</span>
						<span class="dl-chip">Q4-board-deck.pptx · 118.4 KB · Download</span>
					</div>
					<div class="mock-receipt">
						<span>✓ Receipt verified <code>0xb98a…e779</code></span>
						<span>🔗 Proof</span>
					</div>
				</div>
			</div>

			<div class="panel proof">
				<div class="panel-bar">
					<span class="tag">VERIFIABLE RECEIPT</span>
					<span class="mono">PER-CALL CRYPTOGRAPHIC CHECK</span>
				</div>
				<ul class="checks">
					<li>
						<span class="mark">✓</span>
						<div>
							<strong>Enclave signature valid (EIP-191)</strong>
							<p>Recovered secp256k1 signer matches NEAR AI's reported enclave address.</p>
						</div>
					</li>
					<li>
						<span class="mark">✓</span>
						<div>
							<strong>Exact-byte SHA-256 hashes match</strong>
							<p>Signed text equals the exact wire-byte SHA-256 of prompt and completion.</p>
						</div>
					</li>
					<li>
						<span class="mark">✓</span>
						<div>
							<strong>Signer & fresh nonce in TDX report_data</strong>
							<p>Independent CLI verification available via <code>go run ./cmd/verify</code>.</p>
						</div>
					</li>
				</ul>
				<a class="inline-link" href="/whitepaper">Inspect full trust boundaries & PQ roadmap →</a>
			</div>
		</section>

		<section class="pillars">
			<article>
				<span class="num">01</span>
				<h2>NO RSA AT REST</h2>
				<p>
					Every chat, message, and S3 file receives a unique 256-bit key sealed with XChaCha20-Poly1305 and derived
					from Argon2id—quantum-resistant symmetric encryption with zero plaintext on disk.
				</p>
			</article>
			<article>
				<span class="num">02</span>
				<h2>ISOLATED DOCUMENT SANDBOX</h2>
				<p>
					Build real Excel charts, PowerPoint decks, and PDFs inside a network-less Deno + Pyodide WebAssembly
					sandbox. Outputs are encrypted immediately and attached at the bottom of each reply.
				</p>
			</article>
			<article>
				<span class="num">03</span>
				<h2>HONEST TRUST BOUNDARIES</h2>
				<p>
					Settings → Encryption status shows live Client, Server, Inference GPU, and Chat Storage posture—never
					hiding where plaintext is processed or what each attestation check proves.
				</p>
			</article>
		</section>

		<section id="deploy" class="paths">
			<div class="path-card">
				<span class="tag">HOSTED CLOUD</span>
				<h2>ADYTUS.AI</h2>
				<p>
					Instant access to frontier open-weight models running inside NEAR AI Cloud TEEs (Intel TDX + NVIDIA
					Confidential Computing), metered to the token with Base or NEAR top-ups.
				</p>
				<a class="btn-bw solid" href="/login">SIGN IN OR CREATE ACCOUNT</a>
			</div>
			<div class="path-card invert">
				<span class="tag">SELF-HOSTED</span>
				<h2>LOCAL + OLLAMA</h2>
				<p>
					Run Adytus on your own Linux machine with Docker Compose and local Ollama. Keep prompts strictly on your
					hardware with billing disabled.
				</p>
				<pre class="cmd">docker compose up -d
# Connect local Ollama or NEAR AI Cloud</pre>
				<a class="btn-bw ghost-inv" href="/whitepaper#deployment">DEPLOYMENT DETAILS</a>
			</div>
		</section>
	</main>

	<footer class="foot">
		<span>ADYTUS · VERSION 1.3</span>
		<div>
			<a href="/whitepaper">Whitepaper</a>
			<a href="/login">Sign in</a>
			<a href="/chat">Workspace</a>
		</div>
	</footer>
</div>

<style>
	.lp {
		--bg: #070707;
		--fg: #f5f5f2;
		--dim: #a1a19a;
		--line: #272725;
		--card: #101010;
		position: relative;
		min-height: 100dvh;
		background: var(--bg);
		color: var(--fg);
		overflow-x: hidden;
		font-family: 'Inter', system-ui, -apple-system, sans-serif;
	}
	.grain {
		position: fixed;
		inset: 0;
		pointer-events: none;
		opacity: 0.06;
		background-image: radial-gradient(#ffffff 0.75px, transparent 0.75px);
		background-size: 4px 4px;
		z-index: 0;
	}
	.slash {
		position: fixed;
		pointer-events: none;
		z-index: 0;
		border-top: 1px solid rgba(255, 255, 255, 0.12);
		width: 160vw;
		left: -30vw;
	}
	.slash-a {
		top: 22vh;
		transform: rotate(-11deg);
	}
	.slash-b {
		top: 68vh;
		transform: rotate(-11deg);
	}
	header,
	main,
	footer {
		position: relative;
		z-index: 1;
		max-width: 78rem;
		margin: 0 auto;
		padding-left: 1.5rem;
		padding-right: 1.5rem;
	}
	.nav {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding-top: 1.25rem;
		padding-bottom: 1.25rem;
		border-bottom: 1px solid var(--line);
	}
	.brand {
		color: var(--fg);
		text-decoration: none;
	}
	.links {
		display: flex;
		align-items: center;
		gap: 1.25rem;
		font-size: 0.875rem;
		font-weight: 700;
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}
	.links a {
		color: var(--dim);
		text-decoration: none;
	}
	.links a:hover {
		color: var(--fg);
	}
	.links .cta-sm {
		background: var(--fg);
		color: var(--bg);
		padding: 0.45rem 0.9rem;
		border-radius: 2px;
	}
	.hero {
		padding: 4.5rem 0 3.5rem;
	}
	.kicker {
		margin: 0 0 1.25rem;
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.75rem;
		letter-spacing: 0.14em;
		color: var(--dim);
	}
	h1 {
		margin: 0;
		font-size: clamp(3rem, 9.5vw, 7.5rem);
		line-height: 0.88;
		font-weight: 900;
		font-stretch: 75%;
		letter-spacing: -0.04em;
		text-transform: uppercase;
	}
	.outline {
		color: transparent;
		-webkit-text-stroke: 2px var(--fg);
	}
	.lead {
		margin: 1.75rem 0 0;
		max-width: 40rem;
		font-size: 1.125rem;
		line-height: 1.55;
		color: var(--dim);
	}
	.hero-actions {
		margin-top: 2rem;
		display: flex;
		flex-wrap: wrap;
		gap: 0.875rem;
	}
	.btn-bw {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		padding: 0.875rem 1.5rem;
		font-size: 0.875rem;
		font-weight: 800;
		letter-spacing: 0.08em;
		text-decoration: none;
		border: 2px solid var(--fg);
		border-radius: 2px;
		transition: transform 0.12s ease, background 0.12s ease, color 0.12s ease;
	}
	.btn-bw.solid {
		background: var(--fg);
		color: var(--bg);
	}
	.btn-bw.ghost {
		background: transparent;
		color: var(--fg);
	}
	.btn-bw.ghost-inv {
		background: transparent;
		color: var(--bg);
		border-color: var(--bg);
	}
	.btn-bw:hover {
		transform: translateY(-2px);
	}
	@media (prefers-reduced-motion: reduce) {
		.btn-bw {
			transition: none;
		}
		.btn-bw:hover {
			transform: none;
		}
	}
	.ticker {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem 1.5rem;
		padding: 0.9rem 1.1rem;
		border-top: 2px solid var(--fg);
		border-bottom: 1px solid var(--line);
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.75rem;
		font-weight: 700;
		letter-spacing: 0.08em;
		color: var(--fg);
	}
	.showcase {
		display: grid;
		grid-template-columns: 1.2fr 1fr;
		gap: 1.25rem;
		padding: 3rem 0;
	}
	.panel {
		background: var(--card);
		border: 1px solid var(--line);
		padding: 1.25rem;
		display: grid;
		gap: 1rem;
		align-content: start;
	}
	.panel-bar {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 0.5rem;
		border-bottom: 1px solid var(--line);
		padding-bottom: 0.75rem;
	}
	.tag {
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.6875rem;
		font-weight: 800;
		letter-spacing: 0.1em;
		padding: 0.2rem 0.5rem;
		background: var(--fg);
		color: var(--bg);
	}
	.mono {
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.75rem;
		color: var(--dim);
	}
	.mock-q {
		border: 1px solid var(--line);
		background: #171717;
		padding: 0.875rem 1rem;
		display: grid;
		gap: 0.4rem;
	}
	.mock-file {
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.75rem;
		color: var(--fg);
		text-decoration: underline;
	}
	.mock-q p,
	.mock-a p {
		margin: 0;
		font-size: 0.9375rem;
		line-height: 1.5;
	}
	.mock-q small {
		color: var(--dim);
		font-size: 0.75rem;
	}
	.mock-a {
		display: grid;
		gap: 0.75rem;
	}
	.mock-downloads {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}
	.dl-chip {
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.75rem;
		padding: 0.45rem 0.65rem;
		border: 1px solid var(--fg);
		background: var(--bg);
	}
	.mock-receipt {
		display: flex;
		justify-content: space-between;
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.75rem;
		color: var(--dim);
		padding-top: 0.5rem;
		border-top: 1px solid var(--line);
	}
	.checks {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: 0.875rem;
	}
	.checks li {
		display: flex;
		gap: 0.75rem;
		align-items: start;
	}
	.mark {
		display: inline-grid;
		place-items: center;
		width: 1.35rem;
		height: 1.35rem;
		background: var(--fg);
		color: var(--bg);
		font-weight: 900;
		font-size: 0.75rem;
		flex: none;
	}
	.checks p {
		margin: 0.2rem 0 0;
		font-size: 0.8125rem;
		color: var(--dim);
		line-height: 1.45;
	}
	.inline-link {
		color: var(--fg);
		font-size: 0.8125rem;
		font-weight: 700;
	}
	.pillars {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 1.25rem;
		padding: 1.5rem 0 3.5rem;
		border-top: 1px solid var(--line);
	}
	.pillars article {
		display: grid;
		gap: 0.5rem;
		align-content: start;
	}
	.num {
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.75rem;
		color: var(--dim);
	}
	.pillars h2,
	.path-card h2 {
		margin: 0;
		font-size: 1.5rem;
		font-weight: 900;
		font-stretch: 80%;
		letter-spacing: -0.02em;
	}
	.pillars p,
	.path-card p {
		margin: 0;
		font-size: 0.9375rem;
		line-height: 1.55;
		color: var(--dim);
	}
	.paths {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 1.25rem;
		padding-bottom: 4rem;
	}
	.path-card {
		border: 2px solid var(--fg);
		padding: 2rem;
		display: grid;
		gap: 1rem;
		align-content: start;
	}
	.path-card.invert {
		background: var(--fg);
		color: var(--bg);
	}
	.path-card.invert .tag {
		background: var(--bg);
		color: var(--fg);
	}
	.path-card.invert p {
		color: #333330;
	}
	.cmd {
		margin: 0;
		padding: 0.75rem 0.9rem;
		background: #111111;
		color: #f5f5f2;
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.8125rem;
		overflow-x: auto;
	}
	.foot {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 1rem;
		padding-top: 1.5rem;
		padding-bottom: 2.5rem;
		border-top: 1px solid var(--line);
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.75rem;
		color: var(--dim);
	}
	.foot div {
		display: flex;
		gap: 1.25rem;
	}
	.foot a {
		color: var(--fg);
		text-decoration: none;
	}
	@media (max-width: 860px) {
		.showcase,
		.pillars,
		.paths {
			grid-template-columns: 1fr;
		}
		.links a:not(.cta-sm) {
			display: none;
		}
	}
</style>
