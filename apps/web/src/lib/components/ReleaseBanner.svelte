<script lang="ts">
	import { CURRENT_RELEASE_ID, RELEASE_NOTES } from '../release.ts';
	import { app } from '../state.svelte.ts';

	let sessionHidden = $state(false);
	let saving = $state(false);

	const visible = $derived(!sessionHidden && app.dismissedReleaseID !== CURRENT_RELEASE_ID);

	async function dismissForever() {
		saving = true;
		try {
			await app.dismissRelease(CURRENT_RELEASE_ID);
		} catch {
			// Fall back to hiding for this session if the save failed.
			sessionHidden = true;
		} finally {
			saving = false;
		}
	}
</script>

{#if visible}
	<aside class="notice" aria-label={RELEASE_NOTES.title}>
		<div class="copy">
			<p class="eyebrow">RELEASE {RELEASE_NOTES.id}</p>
			<h2>{RELEASE_NOTES.title}</h2>
			<p class="summary">{RELEASE_NOTES.summary}</p>
			<ul>
				{#each RELEASE_NOTES.highlights as item (item)}
					<li>{item}</li>
				{/each}
			</ul>
		</div>
		<div class="actions">
			<a class="btn" href="/whitepaper">Read whitepaper</a>
			<button type="button" class="btn" disabled={saving} onclick={dismissForever}>
				Don't show me this again
			</button>
			<button type="button" class="close" onclick={() => (sessionHidden = true)} aria-label="Close notice">
				Close
			</button>
		</div>
	</aside>
{/if}

<style>
	.notice {
		margin: 0.75rem 1.25rem 0;
		padding: 1rem 1.25rem;
		border: 1px solid var(--rule);
		border-left: 4px solid var(--line-green);
		border-radius: 8px;
		background: var(--surface);
		display: grid;
		gap: 0.875rem;
	}
	.eyebrow {
		margin: 0 0 0.25rem;
		font-size: 0.6875rem;
		font-weight: 800;
		letter-spacing: 0.08em;
		color: var(--line-green);
	}
	h2 {
		margin: 0 0 0.25rem;
		font-size: 1.0625rem;
	}
	.summary {
		margin: 0 0 0.5rem;
		font-size: 0.875rem;
		color: var(--text-soft);
	}
	ul {
		margin: 0;
		padding-left: 1.125rem;
		display: grid;
		gap: 0.25rem;
		font-size: 0.8125rem;
		color: var(--text-soft);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem;
	}
	.actions a {
		text-decoration: none;
	}
	.close {
		font: inherit;
		font-size: 0.8125rem;
		background: none;
		border: 0;
		color: var(--muted);
		text-decoration: underline;
		cursor: pointer;
		padding: 0.25rem 0.5rem;
	}
	.close:hover {
		color: var(--paper);
	}
</style>
