<script>
	import Wordmark from '#lib/components/Wordmark.svelte';
	import { easeInOutAt, easeOutAt } from './timeline.js';
	let { t, reducedMotion = false } = $props();

	// Beat 1: "Secure AI is hard." (0.0s - 1.55s)
	const b1Line1 = $derived(reducedMotion ? 1 : easeOutAt(t, 0.1, 0.44));
	const b1Line2 = $derived(reducedMotion ? 1 : easeOutAt(t, 0.18, 0.44));
	const b1Exit = $derived(reducedMotion ? 0 : easeInOutAt(t, 1.32, 0.34));

	// Beat 2: "[adytus] makes it simple." (1.52s - 3.6s)
	const markIn = $derived(reducedMotion ? 1 : easeOutAt(t, 1.54, 0.46));
	const b2Line = $derived(reducedMotion ? 1 : easeOutAt(t, 1.64, 0.46));
</script>

<div class="intro">
	{#if reducedMotion}
		<div class="stage static">
			<h1 class="problem">Secure AI is hard.</h1>
			<div class="solution">
				<div class="mark-wrap"><Wordmark size={2.9} /></div>
				<p class="answer">makes it simple.</p>
			</div>
		</div>
	{:else}
		<div
			class="stage beat1"
			style:opacity={1 - b1Exit}
			style:transform={`translate3d(0, ${-b1Exit * 30}px, 0)`}
		>
			<h1 class="problem">
				<span class="mask">
					<span class="line" style:opacity={b1Line1} style:transform={`translateY(${(1 - b1Line1) * 108}%)`}>
						Secure AI
					</span>
				</span>
				<span class="mask">
					<span class="line muted" style:opacity={b1Line2} style:transform={`translateY(${(1 - b1Line2) * 108}%)`}>
						is hard.
					</span>
				</span>
			</h1>
		</div>

		<div class="stage beat2">
			<div class="mask">
				<div
					class="mark-wrap"
					style:opacity={markIn}
					style:transform={`translateY(${(1 - markIn) * 108}%)`}
				>
					<Wordmark size={3.2} />
				</div>
			</div>
			<div class="mask">
				<p
					class="answer"
					style:opacity={b2Line}
					style:transform={`translateY(${(1 - b2Line) * 108}%)`}
				>
					makes it simple.
				</p>
			</div>
		</div>
	{/if}
</div>

<style>
	.intro {
		position: absolute;
		inset: 0;
		overflow: hidden;
		background: #1a1a1d;
		color: #f2efe5;
	}
	.stage {
		position: absolute;
		left: 150px;
		right: 120px;
		top: 50%;
		transform: translateY(-50%);
	}
	.beat1 {
		margin-top: -102px;
		transform: none;
		will-change: transform, opacity;
	}
	.beat2 {
		margin-top: -104px;
		transform: none;
	}
	.static {
		display: grid;
		gap: 32px;
	}
	.problem {
		margin: 0;
		font-size: 98px;
		font-weight: 700;
		line-height: 0.98;
		letter-spacing: -0.06em;
	}
	.problem .muted {
		color: #9e9b93;
	}
	.mark-wrap {
		color: #f2efe5;
		line-height: 0;
		margin-bottom: 18px;
		will-change: transform, opacity;
	}
	.answer {
		margin: 0;
		font-size: 94px;
		font-weight: 700;
		line-height: 1.02;
		letter-spacing: -0.06em;
		color: #f2efe5;
		will-change: transform, opacity;
	}
	.mask {
		display: block;
		overflow: hidden;
		padding-bottom: 8px;
	}
	.line {
		display: block;
		will-change: transform, opacity;
	}
</style>
