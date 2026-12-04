<script>
	import Wordmark from '#lib/components/Wordmark.svelte';
	import ModelIcon from '#lib/components/ModelIcon.svelte';
	import RouteBadge from '#lib/components/RouteBadge.svelte';
	import { chatCues, easeInOutAt, easeOutAt, lerp, springAt } from './timeline.js';
	let { t, reducedMotion = false, children } = $props();
	const model = { code: 'DS', color: '#315bdc', shape: 'circle' };

	// Seamless match-cut from live 3D MacBook-on-desk push-in to full-res Adytus ChatView.
	const handoff = $derived(
		reducedMotion ? Number(t >= chatCues.closeup) : easeInOutAt(t, 1.28, 0.36)
	);
	const showEstablish = $derived(reducedMotion ? t < chatCues.closeup : handoff < 1);
	const showCloseup = $derived(reducedMotion ? t >= chatCues.closeup : handoff > 0);

	// Staggered editorial entrance on the establishing desk shot.
	const lead1 = $derived(reducedMotion ? 1 : easeOutAt(t, 0.08, 0.44));
	const lead2 = $derived(reducedMotion ? 1 : easeOutAt(t, 0.16, 0.44));
	const leadFile = $derived(reducedMotion ? 1 : easeOutAt(t, 0.28, 0.42));
	const leadOut = $derived(reducedMotion ? 0 : easeInOutAt(t, 0.82, 0.42));

	// Realistic ChatView choreography: tool step -> grounded answer -> token/TEE receipt footer.
	const toolIn = $derived(reducedMotion ? Number(t >= chatCues.toolStart) : easeOutAt(t, chatCues.toolStart, 0.28));
	const toolDone = $derived(reducedMotion ? Number(t >= chatCues.toolDone) : easeOutAt(t, chatCues.toolDone, 0.24));
	const reply = $derived(reducedMotion ? Number(t >= chatCues.reply) : easeOutAt(t, chatCues.reply, 0.34));
	const receiptIn = $derived(reducedMotion ? Number(t >= chatCues.receipt) : easeOutAt(t, chatCues.receipt, 0.28));
	const receiptSpring = $derived(
		reducedMotion ? Number(t >= chatCues.receipt) : springAt(t, chatCues.receipt, { stiffness: 290, damping: 24 })
	);
	const glassSweep = $derived(reducedMotion ? 0 : easeInOutAt(t, chatCues.pushStart, 0.85));
</script>

{#snippet attachment()}
	<div class="attachment">
		<RouteBadge line="purple" size={1.4}>F</RouteBadge>Q3-board-memo.pdf
	</div>
{/snippet}

{#snippet conversation(inCloseup = false)}
	<div class="conversation">
		<div class="bar">
			<Wordmark size={1.4} />
			<span class="chat-title">Series B board prep</span>
			<div class="model-pill">
				<ModelIcon icon={model} size={1.25} />
				<span>DeepSeek V3.1</span>
			</div>
		</div>
		<div class="messages">
			<div class="question">
				{@render attachment()}
				<p>Summarize our Series B runway and key risks.</p>
				<div class="sealed-note">
					<svg viewBox="0 0 24 24" width="15" height="15" aria-hidden="true">
						<rect x="4" y="10.5" width="16" height="10.5" rx="2" fill="currentColor" />
						<path d="M8 10.5V7.5a4 4 0 0 1 8 0v3" fill="none" stroke="currentColor" stroke-width="2.25" stroke-linecap="round" />
					</svg>
					<span>Encrypted before storage. Only you can read it.</span>
				</div>
			</div>

			{#if inCloseup && toolIn > 0.01}
				<div
					class="tool-step"
					style:opacity={toolIn}
					style:transform={reducedMotion ? undefined : `translate3d(0, ${(1 - toolIn) * 8}px, 0)`}
				>
					<span>{toolDone > 0.5 ? 'Read Q3-board-memo.pdf · 14 pages' : 'Reading Q3-board-memo.pdf…'}</span>
				</div>
			{/if}

			<div
				class="assistant-card"
				style:opacity={reply}
				style:transform={reducedMotion ? undefined : `translate3d(0, ${(1 - reply) * 16}px, 0)`}
			>
				<p class="answer-text">
					<b class="payoff">19 months runway</b> at $420k/mo burn.<br />
					<span class="risk-line">Primary risk: EU data residency audit before Oct.</span>
				</p>

				<div
					class="receipt-footer"
					style:opacity={receiptIn}
					style:transform={reducedMotion
						? undefined
						: `translate3d(0, ${(1 - receiptSpring) * 8}px, 0)`}
				>
					<span class="who"><ModelIcon icon={model} size={1.15} />DeepSeek V3.1</span>
					<span class="meter">1,842 in · 94 out</span>
					<span class="verified-text">
						<svg class="v-tick" viewBox="0 0 20 20" aria-hidden="true">
							<path
								d="M3.5 10.6 L8 14.8 L16.5 5.4"
								fill="none"
								stroke="currentColor"
								stroke-width="2.4"
								stroke-linecap="round"
								stroke-linejoin="round"
								stroke-dasharray="22"
								stroke-dashoffset={22 * (1 - receiptIn)}
							/>
						</svg>
						Verified in TEE <code>0x7c2a…9f14</code>
					</span>
					<span class="proof-link">Proof →</span>
				</div>
			</div>
		</div>
	</div>
{/snippet}

<div class="workspace">
	<div class="establish" hidden={!showEstablish} style:opacity={1 - handoff}>
		<div
			class="lead"
			style:opacity={1 - leadOut}
			style:transform={reducedMotion ? undefined : `translate3d(${-leadOut * 36}px, 0, 0)`}
		>
			<h2>
				<span class="mask"><span class="line" style:transform={`translateY(${(1 - lead1) * 106}%)`} style:opacity={lead1}>Work on</span></span>
				<span class="mask"><span class="line" style:transform={`translateY(${(1 - lead2) * 106}%)`} style:opacity={lead2}>real files.</span></span>
			</h2>
			<div
				class="lead-file"
				style:opacity={leadFile}
				style:transform={reducedMotion ? undefined : `translateY(${(1 - leadFile) * 14}px)`}
			>
				{@render attachment()}
			</div>
		</div>
		<div class="rig">
			{@render children()}
			<div id="macbook-display" class="display">
				{@render conversation(false)}
				<div
					class="screen-glint"
					aria-hidden="true"
					style:transform={`translateX(${lerp(-60, 130, glassSweep)}%) skewX(-18deg)`}
				></div>
			</div>
		</div>
	</div>
	{#if showCloseup}
		<div
			class="closeup"
			style:opacity={handoff}
			style:transform={reducedMotion ? undefined : `scale(${lerp(0.965, 1, handoff)})`}
		>
			{@render conversation(true)}
		</div>
	{/if}
</div>

<style>
	.workspace {
		position: absolute;
		inset: 0;
		color: #1c1c1c;
		background: #ece9e2;
	}
	.establish,
	.closeup {
		position: absolute;
		inset: 0;
		transform-origin: 50% 48%;
		will-change: transform, opacity;
	}
	.lead {
		position: absolute;
		left: 88px;
		top: 222px;
		z-index: 2;
	}
	.lead h2 {
		margin: 0 0 26px;
		font-size: 78px;
		line-height: 0.98;
		letter-spacing: -0.062em;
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
	.lead .attachment {
		width: max-content;
		padding: 9px 16px 9px 12px;
		border-radius: 999px;
		background: rgba(246, 244, 238, 0.94);
		border: 1px solid #d4d0c8;
	}
	.rig {
		position: absolute;
		inset: 0;
		width: 1280px;
		height: 720px;
	}
	.display {
		width: 800px;
		height: 490px;
		position: absolute;
		top: 0;
		left: 0;
		transform-origin: 0 0;
		visibility: hidden;
		overflow: hidden;
		border-radius: 8px;
	}
	.display .conversation {
		transform: scale(0.625);
		transform-origin: top left;
	}
	.screen-glint {
		position: absolute;
		inset: 0;
		width: 45%;
		pointer-events: none;
		background: linear-gradient(90deg, transparent, rgba(255, 255, 255, 0.14), transparent);
	}
	.conversation {
		width: 1280px;
		height: 784px;
		background: #efede9;
	}
	.bar {
		display: flex;
		align-items: center;
		gap: 24px;
		padding: 24px 72px;
		background: #f7f5f0;
		border-bottom: 1px solid #dbd8d3;
		font-size: 22px;
	}
	.chat-title {
		border-left: 1px solid #c9c5be;
		padding-left: 24px;
		font-weight: 600;
		color: #343330;
	}
	.model-pill {
		margin-left: auto;
		display: inline-flex;
		align-items: center;
		gap: 10px;
		padding: 7px 15px 7px 9px;
		border-radius: 999px;
		background: #ffffff;
		border: 1.5px solid #dbd8d3;
		font-size: 18px;
		font-weight: 700;
	}
	.messages {
		margin: 34px 86px;
		display: grid;
		gap: 20px;
	}
	.question {
		width: fit-content;
		max-width: 820px;
		margin-left: auto;
		background: #1c1c1c;
		color: #f9f7f0;
		padding: 22px 28px;
		border-radius: 20px 20px 4px 20px;
	}
	.attachment {
		display: flex;
		align-items: center;
		gap: 11px;
		font-size: 24px;
		font-weight: 600;
		letter-spacing: -0.025em;
	}
	.question p {
		font-size: 38px;
		line-height: 1.15;
		letter-spacing: -0.04em;
		margin: 12px 0 14px;
	}
	.sealed-note {
		display: flex;
		align-items: center;
		gap: 8px;
		padding-top: 10px;
		border-top: 1px solid rgba(255, 255, 255, 0.18);
		font-size: 16px;
		color: #c8c5bd;
	}
	.tool-step {
		font-size: 19px;
		font-weight: 500;
		color: #62615e;
		padding-left: 4px;
		will-change: transform, opacity;
	}
	.assistant-card {
		background: #e7e4df;
		border-radius: 22px;
		padding: 28px 34px 24px;
		will-change: transform, opacity;
	}
	.answer-text {
		margin: 0 0 22px;
		font-size: 46px;
		line-height: 1.18;
		letter-spacing: -0.045em;
		color: #1c1c1c;
	}
	.payoff {
		color: #104a4f;
	}
	.risk-line {
		color: #3a3936;
		font-size: 36px;
	}
	.receipt-footer {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 20px;
		padding-top: 16px;
		border-top: 1px solid #d4d0c8;
		font-size: 18px;
		color: #5b5a57;
		will-change: transform, opacity;
	}
	.who {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		font-weight: 700;
		color: #1c1c1c;
	}
	.meter {
		font: 500 16px/1 ui-monospace, Consolas, monospace;
		color: #62615e;
	}
	.verified-text {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		color: #1f5a3e;
		font-weight: 700;
		font-size: 18px;
	}
	.verified-text code {
		font: 500 15px/1 ui-monospace, Consolas, monospace;
		color: #4f6b5c;
	}
	.v-tick {
		width: 18px;
		height: 18px;
		flex: none;
	}
	.proof-link {
		margin-left: auto;
		font-weight: 700;
		color: #104a4f;
	}
</style>
