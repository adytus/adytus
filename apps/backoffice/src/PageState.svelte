<script lang="ts">
	import type { Snippet } from 'svelte';
	let { loading, error, retry, children }: {
		loading: boolean; error: string; retry: () => void; children: Snippet;
	} = $props();
</script>

{#if error}
	<div class="console-panel console-notice" role="alert">
		<p>{error}</p>
		<button class="btn" onclick={retry}>Try again</button>
	</div>
{:else if loading}
	<p class="console-panel console-notice" role="status">Loading…</p>
{:else}
	{@render children()}
{/if}
