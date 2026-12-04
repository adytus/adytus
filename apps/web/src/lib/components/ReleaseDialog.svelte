<script lang="ts">
	import { onMount } from 'svelte';
	import { api } from '../api.ts';
	import { RELEASE_NOTES } from '../release.ts';

	let { onclose }: { onclose: (permanent: boolean) => void } = $props();
	let dialog: HTMLDialogElement;
	let heading: HTMLHeadingElement;
	let saving = $state(false);
	let saveFailed = $state(false);

	onMount(() => {
		dialog.showModal();
		heading.focus();
	});

	function close(permanent = false) {
		if (!dialog?.open) return;
		dialog.close();
		onclose(permanent);
	}

	async function dismissForever() {
		saving = true;
		saveFailed = false;
		try {
			await api.dismissRelease(RELEASE_NOTES.id);
			close(true);
		} catch {
			saveFailed = true;
		} finally {
			saving = false;
		}
	}
</script>

<dialog
	bind:this={dialog}
	aria-labelledby="release-dialog-title"
	oncancel={(event) => {
		event.preventDefault();
		close();
	}}
>
	<div class="sheet">
		<h2 id="release-dialog-title" bind:this={heading} tabindex="-1">{RELEASE_NOTES.title}</h2>
		<ul>
			{#each RELEASE_NOTES.highlights as item (item.title)}
				<li>
					<strong>{item.title}</strong>
					<p>{item.description}</p>
				</li>
			{/each}
		</ul>
		<a class="paper-link" href="/whitepaper" onclick={() => close()}>Read the security whitepaper</a>
		{#if saveFailed}
			<p class="error" role="alert">Couldn't save your preference. Try again or close for now.</p>
		{/if}
		<footer>
			<button class="btn" type="button" disabled={saving} onclick={dismissForever}>
				{saving ? 'Saving…' : 'Don’t show me this again'}
			</button>
			<button class="btn primary" type="button" onclick={() => close()}>Got it</button>
		</footer>
	</div>
</dialog>

<style>
	dialog {
		margin: auto;
		width: min(32rem, calc(100vw - 2rem));
		max-height: calc(100dvh - 2rem);
		padding: 0;
		border: 1px solid var(--rule);
		border-radius: 16px;
		background: var(--stock);
		color: var(--ink);
		box-shadow: 0 20px 56px rgb(0 0 0 / 0.2);
		overscroll-behavior: contain;
	}
	dialog::backdrop {
		background: rgb(20 20 20 / 0.5);
	}
	.sheet {
		padding: clamp(1.125rem, 4vw, 1.75rem);
	}
	h2 {
		margin: 0 0 1rem;
		font-size: 1.5rem;
		font-weight: 700;
		line-height: 1.2;
		letter-spacing: -0.025em;
	}
	h2:focus {
		outline: none;
	}
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
	}
	li {
		padding: 0.75rem 0;
		border-top: 1px solid var(--rule);
		font-size: 0.9375rem;
		line-height: 1.45;
	}
	li p {
		margin: 0.125rem 0 0;
		color: var(--text-soft);
	}
	.paper-link {
		display: inline-block;
		margin-top: 0.25rem;
		font-size: 0.875rem;
		color: var(--teal);
		text-underline-offset: 0.18em;
	}
	.error {
		margin: 0.75rem 0 0;
	}
	footer {
		display: flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: 0.5rem;
		margin-top: 1.25rem;
	}
	footer .btn {
		min-height: 2.75rem;
		white-space: normal;
	}
</style>
