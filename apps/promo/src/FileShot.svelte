<script>
	import RouteBadge from '#lib/components/RouteBadge.svelte';
	import { easeOutAt, lerp, sealTime, springAt, vaultAt } from './timeline.js';
	let { t, reducedMotion = false, children } = $props();
	const vault = $derived(vaultAt(t));

	const head1 = $derived(reducedMotion ? 1 : easeOutAt(t, 0.12, 0.46));
	const head2 = $derived(reducedMotion ? 1 : easeOutAt(t, 0.2, 0.46));
	const head3 = $derived(reducedMotion ? 1 : easeOutAt(t, 0.28, 0.46));
	const bodyIn = $derived(reducedMotion ? 1 : easeOutAt(t, 0.44, 0.44));
	const cardIn = $derived(reducedMotion ? 1 : easeOutAt(t, 0.26, 0.44));
	const sealedSpring = $derived(
		reducedMotion ? Number(t >= sealTime) : springAt(t, sealTime, { stiffness: 300, damping: 24 })
	);
</script>

<div class="file-shot">
	<div class="well">
		{@render children()}
		<div
			class="file-status"
			style:opacity={cardIn}
			style:transform={reducedMotion ? undefined : `translate3d(0, ${(1 - cardIn) * 16}px, 0)`}
		>
			<RouteBadge line="purple" size={1.85}>F</RouteBadge>
			<div class="file-info">
				<b>Q3-board-memo.pdf</b>
				<span class="file-meta">1.4 MB</span>
			</div>
			<span class="state">
				<span aria-hidden={t >= sealTime} style:opacity={1 - vault.confirmation}>Sealing…</span>
				<span
					class="sealed-label"
					aria-hidden={t < sealTime}
					style:opacity={vault.confirmation}
					style:transform={reducedMotion ? undefined : `scale(${lerp(0.95, 1, sealedSpring)})`}
				>
					<svg class="s-tick" viewBox="0 0 20 20" aria-hidden="true">
						<path
							d="M3.5 10.6 L8 14.8 L16.5 5.4"
							fill="none"
							stroke="currentColor"
							stroke-width="2.5"
							stroke-linecap="round"
							stroke-linejoin="round"
							stroke-dasharray="22"
							stroke-dashoffset={22 * (1 - vault.confirmation)}
						/>
					</svg>
					Sealed
				</span>
			</span>
		</div>
	</div>

	<div class="copy">
		<h2>
			<span class="mask"><span class="line" style:transform={`translateY(${(1 - head1) * 106}%)`} style:opacity={head1}>Encrypted</span></span>
			<span class="mask"><span class="line" style:transform={`translateY(${(1 - head2) * 106}%)`} style:opacity={head2}>per file.</span></span>
			<span class="mask"><span class="line muted" style:transform={`translateY(${(1 - head3) * 106}%)`} style:opacity={head3}>Unreadable by us.</span></span>
		</h2>
		<p
			class="body"
			style:opacity={bodyIn}
			style:transform={reducedMotion ? undefined : `translateY(${(1 - bodyIn) * 12}px)`}
		>
			Each file is sealed with its own XChaCha20 key before storage — private or shared with your org.
		</p>
	</div>
</div>

<style>
	.file-shot {
		position: absolute;
		inset: 0;
		display: grid;
		grid-template-columns: 55% 45%;
		background: #efede9;
		color: #1c1c1c;
	}
	.well {
		position: relative;
		overflow: hidden;
		background: #16161d;
	}
	.file-status {
		position: absolute;
		bottom: 28px;
		left: 34px;
		right: 34px;
		padding: 15px 18px;
		border-radius: 10px;
		background: rgba(250, 248, 244, 0.95);
		color: #1c1c1c;
		display: flex;
		align-items: center;
		gap: 13px;
		box-shadow: 0 10px 26px rgba(0, 0, 0, 0.28);
		will-change: transform, opacity;
	}
	.file-info {
		display: grid;
		gap: 2px;
	}
	.file-info b {
		font-size: 25px;
		letter-spacing: -0.025em;
	}
	.file-meta {
		font-size: 14px;
		color: #62615e;
	}
	.state {
		display: grid;
		margin-left: auto;
		font-size: 24px;
		color: #5b5a57;
		text-align: right;
	}
	.state > span {
		grid-area: 1 / 1;
	}
	.sealed-label {
		display: inline-flex;
		align-items: center;
		justify-content: flex-end;
		gap: 6px;
		color: #1f5a3e;
		font-weight: 700;
		transform-origin: right center;
	}
	.s-tick {
		width: 22px;
		height: 22px;
		flex: none;
	}
	.copy {
		align-self: center;
		padding: 0 54px 0 56px;
	}
	.copy h2 {
		margin: 0;
		font-size: 66px;
		line-height: 1.02;
		letter-spacing: -0.058em;
	}
	.copy h2 .muted {
		color: #5b5a57;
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
	.body {
		margin: 26px 0 0;
		font-size: 28px;
		line-height: 1.28;
		color: #4f4e4a;
	}
</style>
