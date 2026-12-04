<script lang="ts">
	import { onMount } from 'svelte';

	// Native Svelte 5 monochrome SVG wave text loop. Zero React, zero GSAP,
	// pauses when offscreen or hidden, and falls back to static text under
	// prefers-reduced-motion.
	const PHRASE = 'ADYTUS  //  PRIVATE AI WORKSPACE  //  VERIFIABLE TEE  //  ';
	const REPEATED = PHRASE.repeat(6);
	const PATH_ID = 'adytus-footer-wave';
	const WAVE_PATH = 'M -280 140 Q 40 76 360 140 T 1000 140 T 1640 140';

	let root: HTMLDivElement;
	let textPathEl = $state<SVGTextPathElement | undefined>();
	let measureEl = $state<SVGTextElement | undefined>();
	let reduced = $state(false);

	onMount(() => {
		const reducedQuery = matchMedia('(prefers-reduced-motion: reduce)');
		reduced = reducedQuery.matches;

		let raf = 0;
		let visible = false;
		let lastTime = 0;
		let offset = 0;
		let boost = 0;
		let lastScrollY = window.scrollY;
		let phraseLen = 780;

		function measure() {
			if (measureEl) {
				const len = measureEl.getComputedTextLength();
				if (len > 40) phraseLen = len;
			}
		}

		function tick(now: number) {
			raf = 0;
			if (!visible || document.hidden || reducedQuery.matches) return;
			const dt = lastTime ? Math.min(0.05, (now - lastTime) / 1000) : 0.016;
			lastTime = now;

			// Base constant speed + smooth scroll-velocity boost.
			const speed = 78 + boost;
			boost *= Math.exp(-dt * 4.5);
			offset = (offset + speed * dt) % phraseLen;

			if (textPathEl) {
				textPathEl.setAttribute('startOffset', `${(-offset).toFixed(2)}px`);
			}
			raf = requestAnimationFrame(tick);
		}

		function start() {
			if (reducedQuery.matches) return;
			measure();
			if (!raf && visible && !document.hidden) {
				lastTime = 0;
				raf = requestAnimationFrame(tick);
			}
		}

		function stop() {
			if (raf) {
				cancelAnimationFrame(raf);
				raf = 0;
			}
		}

		function onScroll() {
			if (!visible || reducedQuery.matches) return;
			const dy = Math.abs(window.scrollY - lastScrollY);
			lastScrollY = window.scrollY;
			boost = Math.min(340, boost + dy * 1.6);
		}

		const io = new IntersectionObserver(
			(entries) => {
				visible = entries[0]?.isIntersecting ?? false;
				if (visible) start();
				else stop();
			},
			{ threshold: 0.01 }
		);
		io.observe(root);

		const onVisibility = () => (document.hidden ? stop() : start());
		const onReduced = () => {
			reduced = reducedQuery.matches;
			if (reduced) stop();
			else start();
		};

		document.addEventListener('visibilitychange', onVisibility);
		reducedQuery.addEventListener('change', onReduced);
		window.addEventListener('scroll', onScroll, { passive: true });
		if (document.fonts?.ready) {
			void document.fonts.ready.then(measure);
		}

		return () => {
			stop();
			io.disconnect();
			document.removeEventListener('visibilitychange', onVisibility);
			reducedQuery.removeEventListener('change', onReduced);
			window.removeEventListener('scroll', onScroll);
		};
	});
</script>

<div class="text-banner" bind:this={root} aria-hidden="true">
	{#if reduced}
		<p class="static-loop">ADYTUS // PRIVATE AI WORKSPACE // VERIFIABLE TEE</p>
	{:else}
		<svg class="wave-svg" viewBox="0 0 1200 280" preserveAspectRatio="xMidYMid slice">
			<defs>
				<path id={PATH_ID} d={WAVE_PATH} fill="none" />
				<linearGradient id="adytus-wave-fade" x1="0" y1="0" x2="1" y2="0">
					<stop offset="0%" stop-color="#000" />
					<stop offset="12%" stop-color="#fff" />
					<stop offset="88%" stop-color="#fff" />
					<stop offset="100%" stop-color="#000" />
				</linearGradient>
				<mask id="adytus-wave-mask">
					<rect x="0" y="0" width="1200" height="280" fill="url(#adytus-wave-fade)" />
				</mask>
			</defs>

			<!-- Hidden single-phrase measurement node for exact wrap modulo -->
			<text bind:this={measureEl} class="loop-text measure" x="-9999" y="-9999">{PHRASE}</text>

			<g mask="url(#adytus-wave-mask)">
				<text class="loop-text" dy="22">
					<textPath bind:this={textPathEl} href={`#${PATH_ID}`} startOffset="0px">
						{REPEATED}
					</textPath>
				</text>
			</g>
		</svg>
	{/if}
</div>

<style>
	.text-banner {
		position: relative;
		overflow: clip;
		display: grid;
		place-items: center;
		min-height: clamp(6.5rem, 15vw, 14.5rem);
		background: var(--night);
		color: #fff;
		user-select: none;
	}

	.wave-svg {
		display: block;
		width: 100%;
		height: clamp(6.5rem, 15vw, 14.5rem);
	}

	.loop-text {
		fill: #fff;
		font-family: 'Barlow Condensed', 'Arial Narrow', Arial, sans-serif;
		font-size: 68px;
		font-weight: 700;
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}

	.measure {
		opacity: 0;
		pointer-events: none;
	}

	.static-loop {
		margin: 0;
		padding: 1.5rem var(--gutter);
		text-align: center;
		font-family: 'Barlow Condensed', 'Arial Narrow', Arial, sans-serif;
		font-size: clamp(1.5rem, 4.5vw, 3.5rem);
		font-weight: 700;
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}
</style>
