<script lang="ts">
	const stages = [
		{
			kind: 'source', title: 'Your browser', handoff: 'HTTPS',
			description: 'Add a file and ask a question. HTTPS encrypts the upload and messages in transit.'
		},
		{
			kind: 'workspace', title: 'Adytus server', handoff: 'HTTPS',
			description: 'Adytus opens the needed text and files in memory to prepare the request, then sends it over HTTPS.'
		},
		{
			kind: 'model', title: 'NEAR AI private inference', handoff: 'Via Adytus',
			description: 'Supported Private TEE models process the request inside a trusted execution environment (TEE).'
		},
		{
			kind: 'reply', title: 'Back in your workspace',
			description: 'The reply streams back through Adytus. Download generated files and open the inference receipt when available.'
		}
	] as const;

	let inView = $state(false);

	function observeFlow(node: HTMLElement) {
		if (!window.matchMedia('(prefers-reduced-motion: no-preference)').matches) return;

		const observer = new IntersectionObserver(([entry]) => {
			if (!entry.isIntersecting) return;
			inView = true;
			observer.disconnect();
		}, { threshold: 0.35 });
		observer.observe(node);
		return { destroy: () => observer.disconnect() };
	}
</script>

<ol class="flow" class:in-view={inView} use:observeFlow>
	{#each stages as stage, index (stage.kind)}
		<li>
			<div class="symbol" data-kind={stage.kind} aria-hidden="true"><span></span></div>
			<div class="stage-copy">
				<h3>{stage.title}</h3>
				<p>{stage.description}</p>
				{#if stage.kind === 'workspace'}
					<div class="branch">
						<h4><span class="branch-symbol storage" aria-hidden="true"></span> Encrypted storage</h4>
						<p>Adytus encrypts uploads, messages, and generated files with XChaCha20-Poly1305 before saving them.</p>
					</div>
				{:else if stage.kind === 'model'}
					<div class="branch">
						<h4><span class="branch-symbol hardware" aria-hidden="true"></span> Inside the TEE</h4>
						<p>Intel TDX isolates the virtual machine. NVIDIA Confidential Computing protects GPU processing from the host.</p>
					</div>
				{/if}
			</div>
			{#if 'handoff' in stage}
				<span class="connector" aria-hidden="true" style:--hop={index}>
					<span class="handoff">{stage.handoff}</span>
					<span class="track"><span class="packet"></span></span>
				</span>
			{/if}
		</li>
	{/each}
</ol>

<details class="receipt-note">
	<summary>What an inference receipt can verify</summary>
	<div class="receipt-details">
		<p>
			When NEAR AI returns a signed receipt, Adytus can check the signature and compare its SHA-256 hashes with the exact request and response bytes it captured.
			It can also check that the reported Intel TDX quote binds the signer to a fresh challenge.
		</p>
		<p>
			Full hardware verification uses separate checks on Intel and NVIDIA evidence. The TEE protects supported model execution on NEAR AI’s side.
			Adytus still handles plaintext in memory while preparing the request.
		</p>
		<a href="/whitepaper">Adytus security whitepaper</a>
		<a href="https://github.com/nearai/nearai/blob/main/docs/cloud/verification.md">NEAR AI verification guide</a>
	</div>
</details>

<style>
	.flow {
		--node: 5.25rem;
		--gap: clamp(2rem, 4.5vw, 5rem);
		--trace: #7d7d7d;
		margin: 0;
		padding: clamp(1.75rem, 4vw, 3.5rem) 0 0;
		border-top: 1px solid #aaa;
		list-style: none;
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: var(--gap);
	}
	li {
		position: relative;
		min-width: 0;
	}
	.symbol {
		position: relative;
		display: grid;
		place-items: center;
		width: var(--node);
		aspect-ratio: 1;
		color: #191919;
	}
	.symbol span,
	.symbol::before,
	.symbol::after {
		position: absolute;
		display: block;
	}
	.symbol::before,
	.symbol::after {
		content: '';
	}
	[data-kind='source'] span,
	[data-kind='source']::before,
	[data-kind='source']::after {
		width: 2.6rem;
		height: 3.25rem;
		border: 1.5px solid currentColor;
		background-color: var(--paper);
	}
	[data-kind='source']::before {
		transform: translate(-0.53rem, 0.34rem) rotate(-9deg);
	}
	[data-kind='source']::after {
		transform: translate(0.51rem, 0.28rem) rotate(8deg);
	}
	[data-kind='source'] span {
		z-index: 1;
		background-image: repeating-linear-gradient(currentColor 0 1px, transparent 1px 0.45rem);
		background-size: 1.15rem 1.36rem;
		background-repeat: no-repeat;
		background-position: 47% 66%;
	}
	[data-kind='workspace']::before,
	[data-kind='workspace']::after {
		width: 3.7rem;
		height: 2.5rem;
		border: 1px solid currentColor;
		transform: translateY(0.8rem) skewY(-10deg);
	}
	[data-kind='workspace']::after {
		transform: translateY(0.4rem) skewY(-10deg);
		background: var(--paper);
	}
	[data-kind='workspace'] span {
		z-index: 1;
		width: 3.7rem;
		height: 2.5rem;
		background:
			radial-gradient(circle, var(--paper) 1px, transparent 1.5px) 0.4rem center / 0.45rem 0.45rem,
			currentColor;
		transform: skewY(-10deg);
	}
	[data-kind='model']::before {
		width: 4rem;
		height: 3.3rem;
		background:
			repeating-linear-gradient(90deg, currentColor 0 1px, transparent 1px 0.4rem) center / 2.4rem 100% no-repeat,
			repeating-linear-gradient(currentColor 0 1px, transparent 1px 0.4rem) center / 100% 2.4rem no-repeat;
	}
	[data-kind='model'] span {
		z-index: 1;
		width: 3.35rem;
		aspect-ratio: 1;
		border: 1.5px solid currentColor;
		background: var(--paper);
		display: grid;
		place-items: center;
	}
	[data-kind='model'] span::after {
		content: '';
		width: 1.45rem;
		aspect-ratio: 1;
		border: 1px solid currentColor;
		background: repeating-linear-gradient(135deg, transparent 0 4px, currentColor 4px 5px);
	}
	[data-kind='reply'] span {
		width: 3.95rem;
		height: 2.7rem;
		border: 1.5px solid currentColor;
		background: repeating-linear-gradient(currentColor 0 1px, transparent 1px 0.45rem) 0.58rem 0.63rem / 1.7rem 1.35rem no-repeat;
	}
	[data-kind='reply']::after {
		right: 0.2rem;
		bottom: 0.65rem;
		width: 1.65rem;
		aspect-ratio: 1;
		border: 1px solid currentColor;
		background: currentColor;
	}
	[data-kind='reply']::before {
		right: 0.66rem;
		bottom: 1.3rem;
		z-index: 1;
		width: 0.65rem;
		height: 0.36rem;
		border-inline-start: 1px solid var(--paper);
		border-bottom: 1px solid var(--paper);
		transform: rotate(-45deg);
	}
	.stage-copy h3 {
		margin: 0.85rem 0 0.35rem;
		font-size: 1rem;
		line-height: 1.25;
	}
	.stage-copy p {
		margin: 0;
		color: #505050;
		font-size: 0.9375rem;
		line-height: 1.5;
		max-width: 28ch;
	}
	.branch {
		margin-top: 1.15rem;
		padding: 0.7rem 0 0.15rem 0.8rem;
		border-left: 1px solid var(--trace);
	}
	.branch h4 {
		display: flex;
		align-items: center;
		gap: 0.45rem;
		margin: 0 0 0.3rem;
		font-size: 0.875rem;
	}
	.branch p {
		font-size: 0.875rem;
	}
	.branch-symbol {
		display: inline-block;
		flex: none;
		width: 0.8rem;
		height: 0.75rem;
		border: 1px solid currentColor;
	}
	.storage {
		background: repeating-linear-gradient(0deg, transparent 0 2px, currentColor 2px 3px);
	}
	.hardware {
		background: currentColor;
		box-shadow: inset 0 0 0 2px var(--paper);
	}
	.connector {
		position: absolute;
		top: calc(var(--node) / 2);
		left: calc(var(--node) + 0.5rem);
		right: calc(-1 * var(--gap) + 0.5rem);
		height: 1px;
		background: var(--trace);
	}
	.connector::after {
		content: '';
		position: absolute;
		top: -3px;
		right: 0;
		width: 7px;
		height: 7px;
		border-top: 1px solid var(--trace);
		border-right: 1px solid var(--trace);
		transform: rotate(45deg);
	}
	.handoff {
		position: absolute;
		left: 50%;
		bottom: 0.55rem;
		transform: translateX(-50%);
		color: #505050;
		font-size: 0.6875rem;
		font-weight: 650;
		white-space: nowrap;
	}
	.receipt-note {
		margin-top: clamp(1.75rem, 3vw, 2.75rem);
		border-block: 1px solid #aaa;
	}
	.receipt-note summary {
		padding-block: 0.85rem;
		cursor: pointer;
		font-weight: 700;
	}
	.receipt-details {
		padding: 0 0 1.15rem 1rem;
		max-width: 70ch;
		color: #505050;
		font-size: 0.9375rem;
		line-height: 1.5;
	}
	.receipt-details p {
		margin: 0 0 0.65rem;
	}
	.receipt-details a {
		display: inline-block;
		margin-right: 1rem;
		text-underline-offset: 0.2em;
	}
	.track {
		position: absolute;
		inset: -3px 0;
		overflow: hidden;
	}
	.packet {
		display: block;
		width: 100%;
		height: 100%;
		opacity: 0;
	}
	.packet::before {
		content: '';
		display: block;
		width: 0.48rem;
		height: 100%;
		background: #191919;
	}
	@media (prefers-reduced-motion: no-preference) {
		.in-view .packet {
			animation: transfer 720ms linear calc(var(--hop) * 820ms) both;
		}
	}
	@keyframes transfer {
		0% { opacity: 0; }
		12%, 86% { opacity: 1; }
		100% { opacity: 0; transform: translate(100%, 0); }
	}
	@media (max-width: 680px) {
		.flow {
			--gap: 1.5rem;
			grid-template-columns: minmax(0, 1fr);
		}
		li {
			display: grid;
			grid-template-columns: var(--node) minmax(0, 1fr);
			align-items: start;
			gap: 1rem;
		}
		.stage-copy {
			padding-top: 0.5rem;
		}
		.stage-copy h3 {
			margin-top: 0;
		}
		.connector {
			top: var(--node);
			bottom: calc(-1 * var(--gap));
			left: calc(var(--node) / 2);
			right: auto;
			width: 1px;
			height: auto;
		}
		.connector::after {
			top: auto;
			right: -3px;
			bottom: 0;
			transform: rotate(135deg);
		}
		.handoff {
			display: none;
		}
		.track {
			inset: 0 -3px;
		}
		.packet::before {
			width: 100%;
			height: 0.48rem;
		}
		.in-view .packet {
			animation-name: transfer-down;
		}
	}
	@keyframes transfer-down {
		0% { opacity: 0; }
		12%, 86% { opacity: 1; }
		100% { opacity: 0; transform: translate(0, 100%); }
	}
</style>
