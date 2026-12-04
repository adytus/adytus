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

	// Realistic ChatView choreography: tool step -> grounded answer -> Excel + PowerPoint downloads -> TEE receipt footer.
	const toolIn = $derived(reducedMotion ? Number(t >= chatCues.toolStart) : easeOutAt(t, chatCues.toolStart, 0.28));
	const toolDone = $derived(reducedMotion ? Number(t >= chatCues.toolDone) : easeOutAt(t, chatCues.toolDone, 0.24));
	const reply = $derived(reducedMotion ? Number(t >= chatCues.reply) : easeOutAt(t, chatCues.reply, 0.34));
	const excelIn = $derived(
		reducedMotion ? Number(t >= chatCues.artifacts) : easeOutAt(t, chatCues.artifacts, 0.32)
	);
	const excelSpring = $derived(
		reducedMotion
			? Number(t >= chatCues.artifacts)
			: springAt(t, chatCues.artifacts, { stiffness: 260, damping: 23 })
	);
	const pptxIn = $derived(
		reducedMotion ? Number(t >= chatCues.artifacts + 0.22) : easeOutAt(t, chatCues.artifacts + 0.22, 0.32)
	);
	const pptxSpring = $derived(
		reducedMotion
			? Number(t >= chatCues.artifacts + 0.22)
			: springAt(t, chatCues.artifacts + 0.22, { stiffness: 260, damping: 23 })
	);
	const receiptIn = $derived(reducedMotion ? Number(t >= chatCues.receipt) : easeOutAt(t, chatCues.receipt, 0.28));
	const receiptSpring = $derived(
		reducedMotion ? Number(t >= chatCues.receipt) : springAt(t, chatCues.receipt, { stiffness: 290, damping: 24 })
	);
	const glassSweep = $derived(reducedMotion ? 0 : easeInOutAt(t, chatCues.pushStart, 0.85));
</script>

{#snippet attachment()}
	<div class="attachment">
		<RouteBadge line="purple" size={1.35}>F</RouteBadge>Q3-board-memo.pdf
	</div>
{/snippet}

{#snippet conversation(inCloseup = false)}
	<div class="conversation">
		<div class="bar">
			<Wordmark size={1.35} />
			<span class="org-chip">Acme Finance // Org</span>
			<span class="chat-title">Series B board prep</span>
			<div class="bar-right">
				<span class="near-badge">Powered by NEAR AI</span>
				<div class="model-pill">
					<ModelIcon icon={model} size={1.2} />
					<span>DeepSeek V3.1</span>
				</div>
			</div>
		</div>
		<div class="messages">
			<div class="question">
				<div class="attach-row">
					{@render attachment()}
					<span class="template-chip">Template: Board-Deck.pptx</span>
				</div>
				<p>Chart our Series B runway and build the board deck.</p>
				<div class="sealed-note">
					<svg viewBox="0 0 24 24" width="15" height="15" aria-hidden="true">
						<rect x="4" y="10.5" width="16" height="10.5" rx="2" fill="currentColor" />
						<path d="M8 10.5V7.5a4 4 0 0 1 8 0v3" fill="none" stroke="currentColor" stroke-width="2.25" stroke-linecap="round" />
					</svg>
					<span>Encrypted org vault. Private to your team.</span>
				</div>
			</div>

			{#if inCloseup && toolIn > 0.01}
				<div
					class="tool-step"
					style:opacity={toolIn}
					style:transform={reducedMotion ? undefined : `translate3d(0, ${(1 - toolIn) * 8}px, 0)`}
				>
					<span>
						{toolDone > 0.5
							? 'Read Q3-board-memo.pdf (14 pages) -> Built Excel chart & PowerPoint deck'
							: 'Reading Q3-board-memo.pdf and running Python sandbox…'}
					</span>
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

				<div class="artifacts">
					<div
						class="artifact-card"
						style:opacity={excelIn}
						style:transform={reducedMotion
							? undefined
							: `translate3d(0, ${(1 - excelSpring) * 14}px, 0) scale(${lerp(0.96, 1, excelSpring)})`}
					>
						<div class="preview preview-xlsx" aria-hidden="true">
							<div class="preview-head">
								<span class="ext ext-xlsx">XLSX</span>
								<span class="preview-caption">Runway &amp; Burn</span>
							</div>
							<svg class="chart-svg" viewBox="0 0 160 66">
								<line x1="10" y1="56" x2="150" y2="56" stroke="#c8d6cd" stroke-width="1.5" />
								<line x1="10" y1="36" x2="150" y2="36" stroke="#e2ebe5" stroke-width="1" stroke-dasharray="3 3" />
								<rect x="18" y="16" width="16" height="40" rx="2" fill="#1f6a46" />
								<rect x="44" y="23" width="16" height="33" rx="2" fill="#2c8459" />
								<rect x="70" y="30" width="16" height="26" rx="2" fill="#469b71" />
								<rect x="96" y="37" width="16" height="19" rx="2" fill="#6ab38e" />
								<rect x="122" y="44" width="16" height="12" rx="2" fill="#94c8ad" />
								<path
									d="M26 14 L52 21 L78 28 L104 35 L130 42"
									fill="none"
									stroke="#104a4f"
									stroke-width="2.2"
									stroke-linecap="round"
									stroke-linejoin="round"
								/>
							</svg>
						</div>
						<div class="artifact-meta">
							<strong>runway-model.xlsx</strong>
							<span>Excel chart // 48 KB</span>
							<span class="dl-btn">Download ↓</span>
						</div>
					</div>

					<div
						class="artifact-card"
						style:opacity={pptxIn}
						style:transform={reducedMotion
							? undefined
							: `translate3d(0, ${(1 - pptxSpring) * 14}px, 0) scale(${lerp(0.96, 1, pptxSpring)})`}
					>
						<div class="preview preview-pptx" aria-hidden="true">
							<div class="preview-head">
								<span class="ext ext-pptx">PPTX</span>
								<span class="preview-caption">8 slides</span>
							</div>
							<div class="slide-thumb">
								<div class="slide-top">
									<span class="slide-kicker">SERIES B BOARD DECK</span>
									<span class="slide-num">01</span>
								</div>
								<div class="slide-metric">19 mo</div>
								<div class="slide-bars">
									<i style="width: 78%"></i>
									<i style="width: 54%"></i>
								</div>
							</div>
						</div>
						<div class="artifact-meta">
							<strong>Series-B-Board-Deck.pptx</strong>
							<span>PowerPoint // Org template</span>
							<span class="dl-btn">Download ↓</span>
						</div>
					</div>
				</div>

				<div
					class="receipt-footer"
					style:opacity={receiptIn}
					style:transform={reducedMotion
						? undefined
						: `translate3d(0, ${(1 - receiptSpring) * 8}px, 0)`}
				>
					<span class="who"><ModelIcon icon={model} size={1.1} />DeepSeek V3.1</span>
					<span class="meter">1,842 in / 216 out</span>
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
		gap: 18px;
		padding: 18px 64px;
		background: #f7f5f0;
		border-bottom: 1px solid #dbd8d3;
		font-size: 20px;
	}
	.org-chip {
		padding: 4px 12px;
		border-radius: 999px;
		background: #1c1c1c;
		color: #f4f2ec;
		font: 700 13px/1.2 ui-monospace, Consolas, monospace;
		letter-spacing: 0.03em;
	}
	.chat-title {
		border-left: 1px solid #c9c5be;
		padding-left: 18px;
		font-weight: 600;
		color: #343330;
	}
	.bar-right {
		margin-left: auto;
		display: inline-flex;
		align-items: center;
		gap: 10px;
	}
	.near-badge {
		padding: 6px 12px;
		border-radius: 999px;
		background: #e6f2ec;
		border: 1px solid #b5d8c6;
		color: #165239;
		font-size: 13px;
		font-weight: 700;
		letter-spacing: 0.02em;
	}
	.model-pill {
		display: inline-flex;
		align-items: center;
		gap: 9px;
		padding: 6px 14px 6px 9px;
		border-radius: 999px;
		background: #ffffff;
		border: 1.5px solid #dbd8d3;
		font-size: 16px;
		font-weight: 700;
	}
	.messages {
		margin: 22px 76px;
		display: grid;
		gap: 14px;
	}
	.question {
		width: fit-content;
		max-width: 840px;
		margin-left: auto;
		background: #1c1c1c;
		color: #f9f7f0;
		padding: 18px 24px;
		border-radius: 18px 18px 4px 18px;
	}
	.attach-row {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 12px;
	}
	.attachment {
		display: flex;
		align-items: center;
		gap: 9px;
		font-size: 20px;
		font-weight: 600;
		letter-spacing: -0.025em;
	}
	.template-chip {
		padding: 4px 10px;
		border-radius: 999px;
		border: 1px solid rgba(255, 255, 255, 0.24);
		background: rgba(255, 255, 255, 0.08);
		font: 600 13px/1.2 ui-monospace, Consolas, monospace;
		color: #e4e1d8;
	}
	.question p {
		font-size: 32px;
		line-height: 1.15;
		letter-spacing: -0.04em;
		margin: 10px 0 11px;
	}
	.sealed-note {
		display: flex;
		align-items: center;
		gap: 8px;
		padding-top: 9px;
		border-top: 1px solid rgba(255, 255, 255, 0.16);
		font-size: 14px;
		color: #c8c5bd;
	}
	.tool-step {
		font-size: 17px;
		font-weight: 500;
		color: #62615e;
		padding-left: 4px;
		will-change: transform, opacity;
	}
	.assistant-card {
		background: #e7e4df;
		border-radius: 20px;
		padding: 22px 28px 18px;
		will-change: transform, opacity;
	}
	.answer-text {
		margin: 0 0 16px;
		font-size: 36px;
		line-height: 1.18;
		letter-spacing: -0.045em;
		color: #1c1c1c;
	}
	.payoff {
		color: #104a4f;
	}
	.risk-line {
		color: #3a3936;
		font-size: 26px;
	}
	.artifacts {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 16px;
		margin-bottom: 16px;
	}
	.artifact-card {
		display: grid;
		grid-template-columns: 176px minmax(0, 1fr);
		gap: 14px;
		align-items: center;
		padding: 12px 14px;
		border-radius: 14px;
		background: #f8f7f3;
		border: 1px solid #d4d0c8;
		box-shadow: 0 4px 14px rgba(28, 28, 28, 0.06);
		will-change: transform, opacity;
	}
	.preview {
		border-radius: 9px;
		padding: 8px 10px;
		border: 1px solid #dbd8d3;
		background: #ffffff;
	}
	.preview-xlsx {
		background: #f5fbf8;
		border-color: #c7dfd2;
	}
	.preview-pptx {
		background: #fcf7f2;
		border-color: #e6d1c2;
	}
	.preview-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin-bottom: 6px;
	}
	.ext {
		font: 800 10px/1 ui-monospace, Consolas, monospace;
		padding: 3px 6px;
		border-radius: 4px;
		letter-spacing: 0.05em;
	}
	.ext-xlsx {
		background: #1f6a46;
		color: #ffffff;
	}
	.ext-pptx {
		background: #b84a27;
		color: #ffffff;
	}
	.preview-caption {
		font: 600 10px/1 ui-monospace, Consolas, monospace;
		color: #62615e;
	}
	.chart-svg {
		display: block;
		width: 100%;
		height: 62px;
	}
	.slide-thumb {
		height: 62px;
		border-radius: 5px;
		background: #1b1b1e;
		color: #f4f2ec;
		padding: 7px 9px;
		display: grid;
		align-content: space-between;
	}
	.slide-top {
		display: flex;
		justify-content: space-between;
		font: 700 8px/1 ui-monospace, Consolas, monospace;
		color: #a8a69e;
		letter-spacing: 0.06em;
	}
	.slide-metric {
		font-size: 19px;
		font-weight: 800;
		letter-spacing: -0.04em;
		line-height: 1;
	}
	.slide-bars {
		display: grid;
		gap: 3px;
	}
	.slide-bars i {
		display: block;
		height: 4px;
		border-radius: 2px;
		background: #e28359;
	}
	.slide-bars i:last-child {
		background: #6c6a64;
	}
	.artifact-meta {
		display: grid;
		gap: 4px;
		min-width: 0;
	}
	.artifact-meta strong {
		font-size: 19px;
		font-weight: 700;
		letter-spacing: -0.025em;
		color: #1c1c1c;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.artifact-meta span {
		font-size: 14px;
		color: #62615e;
	}
	.dl-btn {
		margin-top: 4px;
		width: max-content;
		padding: 5px 12px;
		border-radius: 999px;
		background: #1c1c1c;
		color: #f9f7f0 !important;
		font-size: 13px !important;
		font-weight: 700;
	}
	.receipt-footer {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 18px;
		padding-top: 14px;
		border-top: 1px solid #d4d0c8;
		font-size: 17px;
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
		font: 500 15px/1 ui-monospace, Consolas, monospace;
		color: #62615e;
	}
	.verified-text {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		color: #1f5a3e;
		font-weight: 700;
		font-size: 17px;
	}
	.verified-text code {
		font: 500 14px/1 ui-monospace, Consolas, monospace;
		color: #4f6b5c;
	}
	.v-tick {
		width: 17px;
		height: 17px;
		flex: none;
	}
	.proof-link {
		margin-left: auto;
		font-weight: 700;
		color: #104a4f;
	}
</style>
