<script>
	import Wordmark from '#lib/components/Wordmark.svelte';
	import { easeOutAt, lerp, progress, springAt, unlockCues } from './timeline.js';
	let { t, reducedMotion = false, children } = $props();

	const head1 = $derived(reducedMotion ? 1 : easeOutAt(t, 0.08, 0.44));
	const head2 = $derived(reducedMotion ? 1 : easeOutAt(t, 0.16, 0.44));
	const subIn = $derived(reducedMotion ? 1 : easeOutAt(t, 0.3, 0.42));
	const cardIn = $derived(reducedMotion ? 1 : easeOutAt(t, 0.14, 0.48));

	// Passphrase dots typing in deterministically (14 bullets).
	const dotCount = $derived(
		reducedMotion ? 14 : Math.round(progress(t, unlockCues.typeStart, unlockCues.typeEnd - unlockCues.typeStart) * 14)
	);
	const unlocked = $derived(reducedMotion ? 1 : easeOutAt(t, unlockCues.unlocked, 0.28));
	const unlockSpring = $derived(
		reducedMotion ? 1 : springAt(t, unlockCues.unlocked, { stiffness: 280, damping: 24 })
	);
	const stubIn = $derived(reducedMotion ? 1 : easeOutAt(t, unlockCues.stubIn, 0.48));
</script>

<div class="unlock-shot">
	<div class="left-panel">
		<div class="brand-row"><Wordmark size={1.2} /></div>
		<h2>
			<span class="mask">
				<span class="line" style:opacity={head1} style:transform={`translateY(${(1 - head1) * 106}%)`}>
					One passphrase.
				</span>
			</span>
			<span class="mask">
				<span class="line" style:opacity={head2} style:transform={`translateY(${(1 - head2) * 106}%)`}>
					Only you hold the key.
				</span>
			</span>
		</h2>
		<p class="sub" style:opacity={subIn} style:transform={reducedMotion ? undefined : `translateY(${(1 - subIn) * 12}px)`}>
			We can’t read your chats or reset your password.
		</p>

		<div class="cards">
			<div
				class="ticket-card"
				style:opacity={cardIn}
				style:transform={reducedMotion ? undefined : `translate3d(0, ${(1 - cardIn) * 18}px, 0)`}
			>
				<div class="card-head">
					<span class="field-label">Passphrase</span>
					<span class="status" class:ready={unlocked > 0.5}>
						{unlocked > 0.5 ? '✓ Unlocked' : ''}
					</span>
				</div>
				<div class="input-field">
					<span class="dots" aria-label="Passphrase">
						{'•'.repeat(dotCount)}<i class="caret" style:opacity={t < unlockCues.deriveStart && !reducedMotion ? 1 : 0}></i>
					</span>
				</div>
			</div>

			<div
				class="recovery-stub"
				style:opacity={stubIn}
				style:transform={reducedMotion
					? undefined
					: `translate3d(0, ${(1 - stubIn) * 20}px, 0) scale(${lerp(0.96, 1, unlockSpring)})`}
			>
				<div class="stub-top">
					<span class="field-label">Save your recovery code</span>
					<span class="field-meta">Post-Quantum XChaCha20</span>
				</div>
				<code class="stub-code">ADYT — 7K4M — 9P2Q — X8N1</code>
			</div>
			<p class="sso-note" style:opacity={stubIn}>Personal vaults or Company OIDC SSO for organizations.</p>
		</div>
	</div>

	<div class="right-stage">
		{@render children()}
	</div>
</div>

<style>
	.unlock-shot {
		position: absolute;
		inset: 0;
		display: grid;
		grid-template-columns: 58% 42%;
		background: #efede9;
		color: #1c1c1c;
	}
	.left-panel {
		padding: 58px 46px 52px 84px;
		display: flex;
		flex-direction: column;
		justify-content: center;
	}
	.brand-row {
		margin-bottom: 24px;
		color: #1c1c1c;
	}
	h2 {
		margin: 0;
		font-size: 56px;
		line-height: 1.04;
		letter-spacing: -0.055em;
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
	.sub {
		margin: 16px 0 32px;
		font-size: 25px;
		line-height: 1.32;
		color: #5b5a57;
		max-width: 560px;
	}
	.cards {
		display: grid;
		gap: 16px;
		max-width: 560px;
	}
	.ticket-card {
		background: #ffffff;
		border: 1px solid #dbd8d3;
		border-radius: 16px;
		padding: 18px 22px 20px;
		will-change: transform, opacity;
	}
	.card-head,
	.stub-top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin-bottom: 10px;
	}
	.field-label {
		font-size: 16px;
		font-weight: 600;
		color: #5b5a57;
	}
	.field-meta {
		font: 600 13px/1 ui-monospace, Consolas, monospace;
		color: #62615e;
		letter-spacing: 0.03em;
	}
	.sso-note {
		margin: 2px 0 0;
		font-size: 15px;
		font-weight: 600;
		color: #5b5a57;
	}
	.status {
		font-size: 15px;
		font-weight: 600;
		color: #256949;
	}
	.input-field {
		display: flex;
		align-items: center;
		padding: 13px 16px;
		border: 1px solid #d4d0c8;
		border-radius: 10px;
		background: #faf9f6;
		font-size: 26px;
		letter-spacing: 0.14em;
	}
	.dots {
		display: inline-flex;
		align-items: center;
		min-height: 30px;
		color: #1c1c1c;
	}
	.caret {
		display: inline-block;
		width: 2px;
		height: 24px;
		margin-left: 3px;
		background: #104a4f;
	}
	.recovery-stub {
		background: #ffffff;
		border: 1px solid #dbd8d3;
		border-top: 2px dashed #c9c5be;
		border-radius: 14px;
		padding: 16px 22px 18px;
		will-change: transform, opacity;
	}
	.stub-code {
		display: block;
		background: #1c1c1c;
		color: #f4f2ec;
		padding: 12px 16px;
		border-radius: 8px;
		font: 700 22px/1.1 ui-monospace, Consolas, monospace;
		letter-spacing: 0.08em;
		text-align: center;
	}
	.right-stage {
		position: relative;
		overflow: hidden;
		background: #e3dfd7;
		border-left: 1px solid #d6d1c8;
	}
</style>
