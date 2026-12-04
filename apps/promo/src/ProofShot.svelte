<script>
	import Wordmark from '#lib/components/Wordmark.svelte';
	import Alert from '#lib/components/Alert.svelte';
	import { easeOutAt, lerp, paperAt, receiptHeight } from './timeline.js';
	let { t, reducedMotion = false } = $props();
	const checks = ['EIP-191 enclave signature valid', 'TDX report_data nonce matches', 'Exact-byte SHA-256 hashes match'];
	const paper = $derived(paperAt(t, reducedMotion));

	const printerScale = $derived(reducedMotion ? 1 : lerp(0.985, 1, easeOutAt(t, 0, 1.1)));
	const capLine1 = $derived(reducedMotion ? 1 : easeOutAt(t, 0.14, 0.52));
	const capLine2 = $derived(reducedMotion ? 1 : easeOutAt(t, 0.22, 0.52));
	const capSub = $derived(reducedMotion ? 1 : easeOutAt(t, 0.42, 0.48));
	const verdictScale = $derived(reducedMotion ? 1 : lerp(0.95, 1, paper.verdictSpring));
	const verdictY = $derived(reducedMotion ? 0 : (1 - paper.verdictSpring) * 10);
	const shadowDepth = $derived(Math.min(1, paper.travel / receiptHeight));
</script>

<div class="proof">
	<div class="printer" style:transform={`scale(${printerScale})`}>
		<div class="slot"></div>
		<div class="aperture">
			<div
				class="sheet"
				style:height={receiptHeight + 'px'}
				style:transform={`translate3d(0, -${paper.travel}px, 0)`}
				style:box-shadow={`9px ${3 + shadowDepth * 10}px ${18 + shadowDepth * 14}px rgba(7, 7, 9, ${0.32 + shadowDepth * 0.18})`}
			>
				<div class="tip" style:transform={`rotateX(${paper.curl * 4.5}deg)`}></div>
				<div class="paper-grain" aria-hidden="true"></div>
				<header><Wordmark size={2} /><span>POWERED BY NEAR AI</span></header>
				<h2>Inference receipt</h2>
				<p class="model">DeepSeek V3.1</p>
				<div class="checks">
					{#each checks as check, i}
						{@const done = reducedMotion ? 1 : paper.checks[i]}
						<div class="check-row">
							<span>{check}</span>
							<svg class="tick" viewBox="0 0 24 24" aria-hidden="true" style:opacity={0.25 + done * 0.75}>
								<path
									d="M4.5 12.8 L9.5 17.6 L19.5 6.8"
									fill="none"
									stroke="currentColor"
									stroke-width="2.6"
									stroke-linecap="round"
									stroke-linejoin="round"
									stroke-dasharray="24"
									stroke-dashoffset={24 * (1 - done)}
								/>
							</svg>
						</div>
					{/each}
				</div>
				<div
					class="verdict"
					style:opacity={paper.verdict}
					style:transform={`translate3d(0, ${verdictY}px, 0) scale(${verdictScale})`}
				>
					<Alert tone="ok" title="Verified in TEE" />
				</div>
				<footer><span>Signed inference</span><span class="barcode"></span></footer>
			</div>
		</div>
		<div class="lip"></div>
	</div>
	<div class="caption">
		<h2>
			<span class="mask"><span class="line" style:transform={`translateY(${(1 - capLine1) * 105}%)`} style:opacity={capLine1}>Don’t trust us.</span></span>
			<span class="mask"><span class="line" style:transform={`translateY(${(1 - capLine2) * 105}%)`} style:opacity={capLine2}>Verify it.</span></span>
		</h2>
		<p style:opacity={capSub} style:transform={`translateY(${(1 - capSub) * 14}px)`}>
			Every enclave reply signs the exact bytes sent and received.
		</p>
	</div>
</div>

<style>
	.proof {
		position: absolute;
		inset: 0;
		overflow: hidden;
		color: #efece1;
		background: radial-gradient(ellipse at 24% 19%, #3c3c42, #232327 45%, #161619 88%);
	}
	.printer {
		position: absolute;
		left: 88px;
		top: 620px;
		width: 706px;
		transform-origin: 50% 0;
		will-change: transform;
	}
	.slot,
	.lip {
		position: absolute;
		left: 0;
		right: 0;
	}
	.slot {
		top: -10px;
		height: 22px;
		border-radius: 8px;
		background: linear-gradient(#161619, #737279 17%, #262629 35%, #080809 50%, #070708 80%, #48474d);
		box-shadow: 0 4px 10px #08080999;
	}
	.aperture {
		position: absolute;
		inset: auto -20px 0;
		height: 640px;
		overflow: hidden;
		perspective: 900px;
	}
	.sheet {
		position: absolute;
		top: 100%;
		left: 44px;
		right: 44px;
		padding: 28px 38px;
		background: linear-gradient(99deg, #d5d1c4, #f2efdf 18%, #f5f2e6 68%, #dfdccf);
		color: #242423;
		will-change: transform;
	}
	.paper-grain {
		position: absolute;
		inset: 0;
		pointer-events: none;
		opacity: 0.04;
		background-image: repeating-linear-gradient(0deg, #000 0 1px, transparent 1px 3px);
	}
	.tip {
		position: absolute;
		top: -5px;
		left: 0;
		right: 0;
		height: 14px;
		transform-origin: 50% 100%;
		background: linear-gradient(#fcf9ed, #e4e1d4);
		clip-path: polygon(0 24%, 8% 12%, 34% 29%, 64% 18%, 82% 34%, 100% 0, 100% 100%, 0 100%);
	}
	.lip {
		height: 22px;
		top: -1px;
		border-radius: 0 0 8px 8px;
		background: linear-gradient(#060607, #46454a 18%, #626169 25%, #302f34 42%, #252429);
		box-shadow: 0 6px 18px #0a0a0d99;
	}
	.aperture::after {
		content: '';
		position: absolute;
		bottom: 0;
		left: 44px;
		right: 44px;
		height: 14px;
		background: linear-gradient(transparent, #0e0e1268);
		pointer-events: none;
	}
	header,
	footer,
	.check-row {
		display: flex;
		justify-content: space-between;
		align-items: center;
	}
	header {
		border-bottom: 2px solid #343430;
		padding-bottom: 10px;
	}
	header > span:last-child,
	.model,
	footer {
		font: 600 18px/1.15 ui-monospace, Consolas, monospace;
	}
	h2,
	p {
		margin: 0;
	}
	.sheet h2 {
		font: 650 65px/1.06 Arial, sans-serif;
		letter-spacing: -0.063em;
		margin-top: 9px;
	}
	.model {
		color: #4c4c43;
		margin: 12px 0;
	}
	.checks {
		border-top: 1px dashed #828073;
	}
	.check-row {
		min-height: 49px;
		border-bottom: 1px solid #bcb9aa;
		font-size: 25px;
		letter-spacing: -0.03em;
	}
	.tick {
		width: 26px;
		height: 26px;
		color: #2d6243;
		flex: none;
	}
	.verdict {
		border-radius: 14px;
		margin: 14px 0;
		font-size: 31px;
		--line-green: #2f6948;
		--black: #ecebdc;
		--paper: #20422e;
		--on-accent: white;
		transform-origin: 50% 50%;
	}
	.verdict :global(.alert) {
		align-items: center;
	}
	footer {
		padding-top: 9px;
		border-top: 1px dashed #828073;
		font-size: 17px;
	}
	.barcode {
		width: 130px;
		height: 21px;
		background: repeating-linear-gradient(
			90deg,
			#31312d 0 2px,
			transparent 2px 5px,
			#31312d 5px 9px,
			transparent 9px 12px
		);
	}
	.caption {
		position: absolute;
		left: 824px;
		top: 224px;
		width: 405px;
	}
	.caption h2 {
		font-size: 64px;
		line-height: 0.98;
		letter-spacing: -0.058em;
	}
	.mask {
		display: block;
		overflow: hidden;
		padding-bottom: 4px;
	}
	.line {
		display: block;
		will-change: transform, opacity;
	}
	.caption p {
		font-size: 28px;
		line-height: 1.24;
		margin-top: 22px;
		color: #d6d3c9;
	}
</style>
