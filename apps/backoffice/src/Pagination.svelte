<script lang="ts">
	import { count, pageSize } from './navigation.ts';
	let { page, total, pageHref }: { page: number; total: number; pageHref: (page: number) => string } = $props();
	const last = $derived(Math.max(1, Math.ceil(total / pageSize)));
</script>

{#if total > 0 || page > 1}
	<nav class="console-pagination" aria-label="Pagination">
		<span>{#if page <= last && total > 0}{count((page - 1) * pageSize + 1)}–{count(Math.min(page * pageSize, total))} of {count(total)}{:else}Page {count(page)}{/if}</span>
		<div class="console-inline">
			{#if page > last}<a class="btn" href={pageHref(1)}>First page</a>{/if}
			{#if page > 1}<a class="btn" href={pageHref(page - 1)}>Previous</a>{/if}
			{#if page < last}<a class="btn" href={pageHref(page + 1)}>Next</a>{/if}
		</div>
	</nav>
{/if}
