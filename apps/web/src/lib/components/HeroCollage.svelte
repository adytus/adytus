<script lang="ts">
	import files from '#lib/assets/hero-files.webp';
	import network from '#lib/assets/hero-network.webp';
	import servers from '#lib/assets/hero-servers.webp';
	import transformer from '#lib/assets/hero-transformer.webp';

	type PhotoCard = {
		id: string;
		kind: 'photo';
		index: string;
		label: string;
		alt: string;
		src: string;
		width: number;
		height: number;
		pos: number; // -3..3 from center
	};

	type SpecCard = {
		id: string;
		kind: 'spec';
		tone: 'dark' | 'light';
		index: string;
		kicker: string;
		title: string;
		metric: string;
		detail: string;
		pos: number;
	};

	const cards: (PhotoCard | SpecCard)[] = [
		{
			id: 'files',
			kind: 'photo',
			index: '01',
			label: 'SEALED FILES',
			alt: 'Business files',
			src: files,
			width: 520,
			height: 390,
			pos: -3
		},
		{
			id: 'vault',
			kind: 'spec',
			tone: 'light',
			index: '02',
			kicker: 'SEALED VAULT',
			title: 'XChaCha20-Poly1305',
			metric: 'POST-QUANTUM',
			detail: 'Per-object 256-bit key derived via Argon2id.',
			pos: -2
		},
		{
			id: 'servers',
			kind: 'photo',
			index: '03',
			label: 'ENCLAVE INFRA',
			alt: 'Servers',
			src: servers,
			width: 480,
			height: 480,
			pos: -1
		},
		{
			id: 'receipt',
			kind: 'spec',
			tone: 'dark',
			index: '04',
			kicker: 'NEAR AI TEE',
			title: 'Receipt Verified',
			metric: '0xb98a…e779',
			detail: 'EIP-191 enclave signature + exact-byte SHA-256.',
			pos: 0
		},
		{
			id: 'transformer',
			kind: 'photo',
			index: '05',
			label: 'FRONTIER MODEL',
			alt: 'Transformer model',
			src: transformer,
			width: 640,
			height: 480,
			pos: 1
		},
		{
			id: 'sandbox',
			kind: 'spec',
			tone: 'light',
			index: '06',
			kicker: 'WASM SANDBOX',
			title: 'Pyodide + Deno',
			metric: '.XLSX / .PPTX',
			detail: 'Zero-network execution for charts & decks.',
			pos: 2
		},
		{
			id: 'network',
			kind: 'photo',
			index: '07',
			label: 'PRIVATE GRAPH',
			alt: 'Neural network',
			src: network,
			width: 540,
			height: 540,
			pos: 3
		}
	];
</script>

<div class="arc-stage">
	<div class="arc-track">
		{#each cards as card (card.id)}
			{@const abs = Math.abs(card.pos)}
			<div
				class="slot"
				class:outer={abs === 3}
				style:--pos={card.pos}
				style:--abs={abs}
				style:--delay="{abs * 55}ms"
			>
				{#if card.kind === 'photo'}
					<figure class="card photo-card">
						<img
							src={card.src}
							alt={card.alt}
							width={card.width}
							height={card.height}
							fetchpriority={abs <= 1 ? 'high' : 'auto'}
						/>
						<figcaption>
							<span class="idx">{card.index} //</span>
							<span>{card.label}</span>
						</figcaption>
					</figure>
				{:else}
					<div class="card spec-card" class:dark={card.tone === 'dark'} class:light={card.tone === 'light'}>
						<div class="spec-top">
							<span class="idx">{card.index} //</span>
							<span class="kicker">{card.kicker}</span>
						</div>
						<div class="spec-mid">
							<p class="metric">{card.metric}</p>
							<p class="title">{card.title}</p>
						</div>
						<p class="detail">{card.detail}</p>
					</div>
				{/if}
			</div>
		{/each}
	</div>
</div>

<style>
	.arc-stage {
		--ease-out: cubic-bezier(0.23, 1, 0.32, 1);
		position: relative;
		width: 100%;
		perspective: 1150px;
		padding-block: 0.75rem 1.25rem;
	}

	.arc-track {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: clamp(0.6rem, 1.35vw, 1.15rem);
		transform-style: preserve-3d;
	}

	.slot {
		flex: 0 0 clamp(9.5rem, 14.5vw, 13.5rem);
		aspect-ratio: 0.92;
		/* Curved panoramic 3D arc: outer cards angle inward and drop gently */
		--ry: calc(var(--pos) * -10.5deg);
		--ty: calc(var(--abs) * var(--abs) * 6px);
		--tz: calc(var(--abs) * -28px);
		--sc: calc(1 - var(--abs) * 0.032);
		transform: translate3d(0, var(--ty), var(--tz)) rotateY(var(--ry)) scale(var(--sc));
		z-index: calc(10 - var(--abs));
		transition: transform 240ms var(--ease-out);
	}

	.card {
		position: relative;
		width: 100%;
		height: 100%;
		margin: 0;
		border-radius: 0.65rem;
		overflow: hidden;
		box-shadow: 0 1.25rem 2.75rem rgba(0, 0, 0, 0.62);
		transition: border-color 180ms ease, box-shadow 220ms var(--ease-out);
	}

	.photo-card {
		background: #0b0b0b;
		border: 1px solid rgba(255, 255, 255, 0.28);
	}

	.photo-card img {
		display: block;
		width: 100%;
		height: 100%;
		object-fit: cover;
		filter: grayscale(1) contrast(1.16);
	}

	.photo-card figcaption {
		position: absolute;
		inset: auto 0 0 0;
		padding: 1.5rem 0.75rem 0.6rem;
		display: flex;
		justify-content: space-between;
		gap: 0.35rem;
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.625rem;
		font-weight: 700;
		letter-spacing: 0.08em;
		color: #fff;
		background: linear-gradient(180deg, transparent, rgba(0, 0, 0, 0.86));
	}

	.spec-card {
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		padding: 0.9rem;
		text-align: left;
	}

	.spec-card.dark {
		background: #080808;
		color: #fff;
		border: 1px solid rgba(255, 255, 255, 0.55);
	}

	.spec-card.light {
		background: #f5f5f5;
		color: #0b0b0b;
		border: 1px solid #fff;
	}

	.spec-top {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 0.35rem;
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.625rem;
		font-weight: 700;
		letter-spacing: 0.08em;
		opacity: 0.85;
	}

	.spec-mid {
		display: grid;
		gap: 0.2rem;
	}

	.metric {
		margin: 0;
		font-family: 'Barlow Condensed', 'Arial Narrow', Arial, sans-serif;
		font-size: clamp(1.35rem, 2.2vw, 1.85rem);
		font-weight: 700;
		line-height: 0.98;
		letter-spacing: -0.01em;
	}

	.title {
		margin: 0;
		font-size: 0.8125rem;
		font-weight: 700;
		line-height: 1.25;
	}

	.detail {
		margin: 0;
		font-size: 0.72rem;
		line-height: 1.4;
		opacity: 0.88;
	}

	@media (prefers-reduced-motion: no-preference) {
		.slot {
			animation: arc-in 680ms var(--ease-out) var(--delay) both;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.slot {
			animation: fade-only 260ms ease-out both;
		}
	}

	@media (hover: hover) and (pointer: fine) and (prefers-reduced-motion: no-preference) {
		.slot:hover {
			z-index: 20;
			transform: translate3d(0, calc(var(--ty) - 12px), 18px) rotateY(0deg) scale(1.06);
		}
		.slot:hover .card {
			border-color: #fff;
			box-shadow: 0 1.75rem 3.5rem rgba(0, 0, 0, 0.8);
		}
	}

	@keyframes arc-in {
		from {
			opacity: 0;
			transform: translate3d(0, calc(var(--ty) + 26px), calc(var(--tz) - 40px)) rotateY(var(--ry)) scale(0.92);
		}
		to {
			opacity: 1;
			transform: translate3d(0, var(--ty), var(--tz)) rotateY(var(--ry)) scale(var(--sc));
		}
	}

	@keyframes fade-only {
		from {
			opacity: 0;
		}
	}

	@media (max-width: 1080px) {
		.slot.outer {
			display: none;
		}
		.slot {
			flex-basis: clamp(9.5rem, 18vw, 12.5rem);
		}
	}

	@media (max-width: 720px) {
		.arc-stage {
			perspective: none;
		}
		.arc-track {
			justify-content: flex-start;
			overflow-x: auto;
			padding-inline: var(--gutter);
			scroll-snap-type: x mandatory;
			scrollbar-width: none;
		}
		.arc-track::-webkit-scrollbar {
			display: none;
		}
		.slot,
		.slot.outer {
			display: block;
			flex: 0 0 12rem;
			transform: none;
			scroll-snap-align: center;
		}
	}
</style>
