<script lang="ts">
	import { api, type AccountUsage } from './api.ts';
	import { count, href, pageNumber, period, usd, utcTime, usageQuery, withQuery } from './navigation.ts';
	import type { ConsoleProps } from './main.ts';
	import PageState from './PageState.svelte';
	import Period from './Period.svelte';
	import Pagination from './Pagination.svelte';
	import Trend from './Trend.svelte';
	import UsageBreakdown from './UsageBreakdown.svelte';

	let { id, query, navigate }: { id: string; query: URLSearchParams; navigate: ConsoleProps['navigate'] } = $props();
	let data = $state<AccountUsage>();
	let error = $state('');
	let revision = $state(0);
	const page = $derived(pageNumber(query));
	const days = $derived(period(query));
	const path = $derived('/users/' + id);

	$effect(() => {
		void revision;
		const params = usageQuery(query);
		let current = true;
		data = undefined;
		error = '';
		api.usage(id, params).then(
			(result) => { if (current) data = result; },
			(err: Error) => { if (current) error = err.message; }
		);
		return () => { current = false; };
	});
</script>

<div class="console-row">
	<h2>Recorded usage</h2>
	<Period {days} onchange={(value) => void navigate(href(path, withQuery(query, { days: value, page: null, as_of: null })))} />
</div>
<PageState loading={!data} {error} retry={() => revision++}>
	{#if data}
		{@const snapshot = data.as_of}
		<div class="console-metrics">
			<div class="console-panel console-metric"><span>Requests</span><strong>{count(data.totals.requests)}</strong></div>
			<div class="console-panel console-metric"><span>Input tokens</span><strong>{count(data.totals.input_tokens)}</strong></div>
			<div class="console-panel console-metric"><span>Output tokens</span><strong>{count(data.totals.output_tokens)}</strong></div>
			<div class="console-panel console-metric"><span>Usage charges</span><strong>{usd(data.totals.charge_micros)}</strong></div>
		</div>
		<div class="console-columns">
			<Trend days={data.daily} start={data.start} end={data.as_of} />
			<UsageBreakdown models={data.models} />
		</div>
		<section class="console-panel">
			<h2>Recent usage</h2>
			{#if data.recent.length === 0}
				<p class="console-muted">No recorded usage on this page.</p>
			{:else}
				<div class="console-table">
					<table>
						<thead><tr><th scope="col">Time (UTC)</th><th scope="col">Model</th><th scope="col">Wallet</th><th scope="col" class="num">Input</th><th scope="col" class="num">Output</th><th scope="col" class="num">Charges</th></tr></thead>
						<tbody>{#each data.recent as row}
							<tr><td>{utcTime(row.created_at)}</td><td>{row.model ?? 'Unknown model'}</td><td class="wallet">{row.wallet}</td><td class="num">{count(row.input_tokens)}</td><td class="num">{count(row.output_tokens)}</td><td class="num">{usd(row.charge_micros)}</td></tr>
						{/each}</tbody>
					</table>
				</div>
			{/if}
			<Pagination {page} total={data.totals.requests} pageHref={(next) => href(path, withQuery(query, { as_of: snapshot, page: next }))} />
		</section>
	{/if}
</PageState>

<style>.wallet { text-transform: capitalize; }</style>
