<script lang="ts">
	import FooterTextLoop from '#lib/components/FooterTextLoop.svelte';
	import HeroCollage from '#lib/components/HeroCollage.svelte';
	import HeroEffects from '#lib/components/HeroEffects.svelte';
	import WorkspaceFlow from '#lib/components/WorkspaceFlow.svelte';
	import Wordmark from '#lib/components/Wordmark.svelte';
	import displayFont from '#lib/assets/barlow-condensed-bold-latin.woff2';
	import questionFont from '#lib/assets/instrument-serif-italic-latin.woff2';

	let scrolled = $state(false);

	function onScroll() {
		scrolled = window.scrollY > 24;
	}
</script>

<svelte:window onscroll={onScroll} />

<svelte:head>
	<title>Adytus — Private AI workspace</title>
	<link rel="preload" href={displayFont} as="font" type="font/woff2" crossorigin="anonymous" />
	<link rel="preload" href={questionFont} as="font" type="font/woff2" crossorigin="anonymous" />
	<meta
		name="description"
		content="Chat with files, create documents, and inspect inference receipts on supported NEAR AI models in the Adytus workspace."
	/>
</svelte:head>

<div class="homepage">
	<a class="skip" href="#main">Skip to content</a>
	<header class="navbar" class:scrolled>
		<div class="masthead frame">
		<a class="brand" href="/" aria-label="Adytus home"><Wordmark size={1.75} /></a>
		<nav aria-label="Primary">
			<a href="#workspace">Workspace</a>
			<a href="#security">Security</a>
			<a href="/changelog">Changelog</a>
		</nav>
		<a class="sign-in" href="/login">Sign in <span aria-hidden="true">↗</span></a>
		</div>
	</header>

	<main id="main">
		<section class="hero-band" aria-labelledby="hero-title">
			<HeroEffects />
			<div class="hero frame">
				<div class="hero-copy">
					<a class="release-pill" href="/changelog/v1-5">
						<span class="pill-tag">DEC 2026</span>
						<span>See what's new in Adytus 1.5</span>
						<span class="pill-arrow" aria-hidden="true">→</span>
					</a>
					<h1 id="hero-title">
						<span class="hero-statement">AI can help you work faster.</span>
						<em class="hero-question">Can it keep your data secure?</em>
					</h1>
					<p class="lede">
						Adytus is a private AI workspace for chatting with files, making documents, and
						checking how your requests are handled.
					</p>
					<div class="hero-actions">
						<a class="ghost-link" href="/ebook">Get free ebook</a>
						<a class="ghost-link" href="/whitepaper">Read whitepaper</a>
						<a class="block-link" href="/login">Open workspace <span aria-hidden="true">↗</span></a>
					</div>
				</div>
				<div class="hero-art">
					<HeroCollage />
					<p class="hero-credit">NEAR AI Hackathon finalist // Post-Quantum at rest // Verifiable TEE</p>
				</div>
			</div>
		</section>

		<section id="workspace" class="workspace">
			<div class="workspace-inner frame">
				<div class="workspace-intro">
					<h2>How Adytus works.</h2>
					<div>
						<p>Follow a file from upload to reply on a supported NEAR AI Private TEE model.</p>
						<a class="text-link" href="/login">Try the workspace <span aria-hidden="true">↗</span></a>
					</div>
				</div>
				<WorkspaceFlow />
			</div>
		</section>

		<section id="security" class="security frame">
			<div class="section-copy">
				<h2>See what protects your data.</h2>
				<p>
					Encryption and inference receipts answer different questions. Adytus gives you
					the details of both.
				</p>
				<a class="text-link" href="/whitepaper">Read the security whitepaper <span aria-hidden="true">↗</span></a>
			</div>
			<dl class="security-notes">
				<div>
					<dt>
						<span class="security-icon storage-icon" aria-hidden="true"><span></span></span>
						Stored chats and files
					</dt>
					<dd>Adytus encrypts chats and files before storage using XChaCha20-Poly1305.</dd>
				</div>
				<div>
					<dt>
						<span class="security-icon inference-icon" aria-hidden="true"><span></span></span>
						Hosted inference
					</dt>
					<dd>
						The Adytus server handles plaintext when it prepares a request. On supported
						NEAR AI models, you can inspect signed receipts and the checks against the
						request and response hashes.
					</dd>
				</div>
				<div>
					<dt>
						<span class="security-icon status-icon" aria-hidden="true"><span></span></span>
						Encryption status
					</dt>
					<dd>Settings shows what protections apply at the client, server, inference GPU, and chat storage.</dd>
				</div>
			</dl>
		</section>
	</main>

	<FooterTextLoop />
	<footer class="footer frame">
		<a class="brand" href="/" aria-label="Adytus home"><Wordmark size={1.35} /></a>
		<nav aria-label="Footer">
			<a href="/changelog">Changelog</a>
			<a href="/whitepaper">Whitepaper</a>
			<a href="/login">Sign in</a>
		</nav>
	</footer>
</div>

<style>
	@font-face {
		font-family: 'Barlow Condensed';
		src: url('../lib/assets/barlow-condensed-bold-latin.woff2') format('woff2');
		font-weight: 700;
		font-display: swap;
	}
	@font-face {
		font-family: 'Instrument Serif';
		src: url('../lib/assets/instrument-serif-italic-latin.woff2') format('woff2');
		font-style: italic;
		font-weight: 400;
		font-display: swap;
	}
	.homepage {
		--night: #111;
		--paper: #f5f5f5;
		--gray: #bdbdbd;
		--rule: #505050;
		--gutter: clamp(1.25rem, 4.4vw, 4.5rem);
		background: var(--night);
		color: var(--paper);
	}
	.homepage :focus-visible {
		outline: 2px solid currentColor;
		outline-offset: 4px;
	}
	.frame {
		max-width: 94rem;
		margin-inline: auto;
		padding-inline: var(--gutter);
	}
	.skip {
		position: absolute;
		z-index: 2;
		top: 0.75rem;
		left: var(--gutter);
		padding: 0.6rem 1rem;
		background: var(--paper);
		color: var(--night);
	}
	.skip:not(:focus) {
		clip-path: inset(50%);
	}
	.navbar {
		position: fixed;
		inset: 0 0 auto 0;
		z-index: 20;
		background: transparent;
		border: 0;
		outline: 0;
		transition: background 220ms ease, backdrop-filter 220ms ease;
	}
	.navbar.scrolled {
		background: rgba(8, 8, 8, 0.82);
		backdrop-filter: blur(12px);
		-webkit-backdrop-filter: blur(12px);
	}
	.masthead {
		display: grid;
		grid-template-columns: 1fr auto 1fr;
		align-items: center;
		min-height: 4.25rem;
		gap: 1rem;
	}
	.brand {
		justify-self: start;
		display: inline-flex;
		text-decoration: none;
	}
	nav {
		display: flex;
		align-items: center;
		gap: clamp(1rem, 2.7vw, 2.5rem);
		font-size: 0.875rem;
	}
	nav a,
	.sign-in {
		padding-block: 0.45rem;
		color: #fff;
		text-decoration: none;
		text-shadow: 0 1px 10px rgba(0, 0, 0, 0.9);
	}
	nav a:hover,
	.sign-in:hover {
		text-decoration: underline;
		text-underline-offset: 0.25em;
	}
	.sign-in {
		justify-self: end;
		display: inline-flex;
		gap: 0.6rem;
		align-items: center;
		font-size: 0.875rem;
		font-weight: 700;
		white-space: nowrap;
	}
	.hero-band {
		position: relative;
		isolation: isolate;
		overflow: clip;
		background: #080808;
	}
	.hero {
		position: relative;
		z-index: 2;
		color: #fff;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		text-align: center;
		gap: clamp(2rem, 4.2vw, 3.5rem);
		min-height: clamp(46rem, 100svh, 64rem);
		padding-block: calc(4.25rem + clamp(2.25rem, 5vw, 4.25rem)) clamp(2rem, 4vw, 3.25rem);
	}
	.hero-copy {
		position: relative;
		z-index: 3;
		display: flex;
		flex-direction: column;
		align-items: center;
		max-width: 72rem;
		padding: 1.25rem 2rem;
		background: radial-gradient(
			ellipse 78% 72% at 50% 48%,
			rgba(6, 6, 6, 0.74) 0%,
			rgba(6, 6, 6, 0.44) 52%,
			transparent 82%
		);
	}
	.release-pill {
		display: inline-flex;
		align-items: center;
		gap: 0.6rem;
		margin-bottom: 1.15rem;
		padding: 0.35rem 0.9rem 0.35rem 0.4rem;
		border-radius: 999px;
		border: 1px solid rgba(255, 255, 255, 0.32);
		background: rgba(8, 8, 8, 0.76);
		backdrop-filter: blur(10px);
		-webkit-backdrop-filter: blur(10px);
		box-shadow: 0 6px 22px rgba(0, 0, 0, 0.48);
		color: #fff;
		font-size: 0.8125rem;
		font-weight: 600;
		text-decoration: none;
		transition: transform 180ms cubic-bezier(0.23, 1, 0.32, 1), border-color 180ms ease, background 180ms ease;
	}
	.pill-tag {
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.65rem;
		font-weight: 800;
		letter-spacing: 0.08em;
		padding: 0.18rem 0.5rem;
		border-radius: 999px;
		background: #fff;
		color: #080808;
	}
	.pill-arrow {
		transition: transform 180ms cubic-bezier(0.23, 1, 0.32, 1);
	}
	@media (hover: hover) and (pointer: fine) {
		.release-pill:hover {
			transform: translateY(-1px);
			border-color: #fff;
			background: rgba(20, 20, 20, 0.92);
		}
		.release-pill:hover .pill-arrow {
			transform: translateX(3px);
		}
	}
	h1,
	h2 {
		margin: 0;
		font-family: 'Barlow Condensed', 'Arial Narrow', Arial, sans-serif;
		font-weight: 700;
	}
	h1 {
		color: #fff;
		font-size: clamp(2.4rem, 5vw, 4.75rem);
		line-height: 0.98;
		letter-spacing: -0.025em;
		text-wrap: balance;
		text-shadow: 0 4px 28px rgba(0, 0, 0, 0.85);
	}
	.hero-statement,
	.hero-question {
		display: block;
	}
	@media (min-width: 640px) {
		.hero-statement,
		.hero-question {
			white-space: nowrap;
		}
	}
	.hero-question {
		margin-top: 0.14em;
		color: #fff;
		font-family: 'Instrument Serif', Georgia, serif;
		font-size: 0.98em;
		font-style: italic;
		font-weight: 400;
		line-height: 1.02;
		letter-spacing: -0.02em;
	}
	.lede {
		margin: clamp(1rem, 1.8vw, 1.4rem) 0 0;
		max-width: 50ch;
		text-wrap: balance;
		color: #f0f0f0;
		font-size: clamp(1rem, 1.18vw, 1.125rem);
		font-weight: 450;
		line-height: 1.55;
		text-shadow: 0 2px 16px rgba(0, 0, 0, 0.95);
	}
	.hero-actions {
		display: flex;
		align-items: center;
		justify-content: center;
		flex-wrap: wrap;
		gap: 0.75rem 1rem;
		margin-top: 1.5rem;
	}
	.ghost-link {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-height: 2.95rem;
		padding: 0.625rem 1.3rem;
		border: 1px solid rgba(255, 255, 255, 0.72);
		border-radius: 999px;
		background: rgba(8, 8, 8, 0.84);
		backdrop-filter: blur(10px);
		-webkit-backdrop-filter: blur(10px);
		box-shadow: 0 6px 22px rgba(0, 0, 0, 0.5);
		color: #fff;
		font-size: 0.875rem;
		font-weight: 700;
		text-decoration: none;
		transition: background 180ms ease, border-color 180ms ease;
	}
	.ghost-link:hover {
		background: rgba(24, 24, 24, 0.95);
		border-color: #fff;
	}
	.block-link {
		display: inline-flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.85rem;
		min-height: 2.95rem;
		padding: 0.625rem 1.35rem;
		border: 1px solid #fff;
		border-radius: 999px;
		background: #fff;
		box-shadow: 0 6px 22px rgba(0, 0, 0, 0.45);
		color: #090909;
		font-size: 0.875rem;
		font-weight: 750;
		text-decoration: none;
		transition: background 180ms ease, border-color 180ms ease;
	}
	.block-link:focus-visible {
		outline-color: #fff;
	}
	.block-link:hover {
		background: #e2e2e2;
		border-color: #e2e2e2;
	}
	.text-link {
		width: fit-content;
		font-size: 0.9rem;
		font-weight: 700;
		text-decoration-thickness: 1px;
		text-underline-offset: 0.3em;
	}
	.text-link:hover {
		text-decoration-thickness: 2px;
	}
	.hero-art {
		position: relative;
		z-index: 2;
		width: 100%;
		min-width: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
	}
	.hero-credit {
		display: inline-block;
		margin: 1rem 0 0;
		padding: 0.4rem 0.95rem;
		border-radius: 999px;
		background: rgba(8, 8, 8, 0.72);
		border: 1px solid rgba(255, 255, 255, 0.18);
		backdrop-filter: blur(8px);
		-webkit-backdrop-filter: blur(8px);
		text-align: center;
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.72rem;
		font-weight: 600;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: #f5f5f5;
	}
	.workspace {
		background: var(--paper);
		color: var(--night);
	}
	.security {
		display: grid;
		grid-template-columns: minmax(0, 0.95fr) minmax(0, 1fr);
		align-items: start;
		gap: clamp(2rem, 6vw, 7rem);
		padding-block: clamp(3rem, 8vw, 7.5rem);
	}
	h2 {
		max-width: 12ch;
		font-size: clamp(2.6rem, 5.2vw, 5.25rem);
		line-height: 0.97;
		letter-spacing: -0.02em;
	}
	.section-copy p {
		max-width: 39ch;
		margin: 1rem 0 1.5rem;
		font-size: clamp(1rem, 1.5vw, 1.125rem);
		line-height: 1.55;
	}
	.workspace-inner {
		padding-block: clamp(3rem, 7vw, 6.5rem);
	}
	.workspace-intro {
		display: flex;
		align-items: flex-end;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 1rem 2rem;
		margin-bottom: clamp(1.75rem, 4vw, 3.25rem);
	}
	.workspace-intro p {
		max-width: 36ch;
		margin: 0 0 0.75rem;
		line-height: 1.55;
	}
	dl {
		margin: 0;
	}
	dt {
		font-weight: 750;
	}
	dd {
		margin: 0;
		line-height: 1.55;
	}
	.security p,
	.security-notes dd {
		color: var(--gray);
	}
	.security-notes > div {
		position: relative;
		padding: 1.05rem 0 1.15rem 3.1rem;
		border-top: 1px solid var(--rule);
	}
	.security-icon {
		position: absolute;
		inset: 1.05rem auto auto 0;
		display: grid;
		place-items: center;
		width: 2rem;
		aspect-ratio: 1;
		color: var(--paper);
	}
	.storage-icon span {
		position: relative;
		width: 1.25rem;
		height: 1.35rem;
		border: 1px solid currentColor;
		border-radius: 50% / 22%;
	}
	.storage-icon span::before,
	.storage-icon span::after {
		content: '';
		position: absolute;
		inset: 0 -1px auto;
		height: 0.42rem;
		border-bottom: 1px solid currentColor;
		border-radius: 50%;
	}
	.storage-icon span::after {
		top: 0.39rem;
	}
	.inference-icon {
		background:
			repeating-linear-gradient(90deg, currentColor 0 1px, transparent 1px 0.24rem) center / 0.74rem 1.5rem no-repeat,
			repeating-linear-gradient(currentColor 0 1px, transparent 1px 0.24rem) center / 1.5rem 0.74rem no-repeat;
	}
	.inference-icon span {
		display: grid;
		place-items: center;
		width: 1.1rem;
		aspect-ratio: 1;
		border: 1px solid currentColor;
		background: var(--night);
	}
	.inference-icon span::after {
		content: '';
		width: 0.42rem;
		aspect-ratio: 1;
		background: currentColor;
	}
	.status-icon span {
		position: relative;
		width: 1.5rem;
		height: 1rem;
		background: repeating-linear-gradient(0deg, transparent 0 0.2rem, currentColor 0.2rem calc(0.2rem + 1px), transparent calc(0.2rem + 1px) 0.5rem);
	}
	.status-icon span::before,
	.status-icon span::after {
		content: '';
		position: absolute;
		width: 0.36rem;
		aspect-ratio: 1;
		border: 1px solid currentColor;
		background: var(--night);
	}
	.status-icon span::before {
		top: 0.12rem;
		left: 0.3rem;
	}
	.status-icon span::after {
		top: 0.62rem;
		right: 0.3rem;
	}
	.security-notes dd {
		margin-top: 0.3rem;
	}
	.security-notes > div:last-child {
		border-bottom: 1px solid var(--rule);
	}
	.footer {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: center;
		gap: 0.75rem 1.5rem;
		padding-block: 1.25rem;
	}
	@media (max-width: 820px) {
		.security {
			grid-template-columns: minmax(0, 1fr);
		}
		.hero {
			min-height: auto;
			padding-block: calc(4.75rem + 1.5rem) 2rem;
		}
		h1 {
			font-size: clamp(2.5rem, 11vw, 4rem);
		}
		.hero-art {
			width: calc(100% + var(--gutter) * 2);
			margin-inline: calc(var(--gutter) * -1);
		}
	}
	@media (max-width: 470px) {
		.masthead {
			grid-template-columns: 1fr auto;
			padding-block: 0.85rem 0.25rem;
			gap: 0.35rem 1rem;
		}
		.masthead nav {
			grid-column: 1 / -1;
			grid-row: 2;
		}
	}
</style>
