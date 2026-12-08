<script lang="ts">
	import { api, type Overview } from './api.ts';
	import { count, href, period, usd, utcTime, withQuery } from './navigation.ts';
	import type { ConsoleProps } from './main.ts';
	import PageState from './PageState.svelte';
	import Period from './Period.svelte';
	import Trend from './Trend.svelte';
	import UsageBreakdown from './UsageBreakdown.svelte';

	let { query, navigate }: { query: URLSearchParams; navigate: ConsoleProps['navigate'] } = $props();
	let data = $state<Overview>();
	let error = $state('');
	let revision = $state(0);
	const days = $derived(period(query));
	$effect(() => {
		void revision;
		const params = new URLSearchParams({ days: String(days) });
		let current = true;
		data = undefined;
		error = '';
		api.overview(params).then(
			(result) => { if (current) data = result; },
			(err: Error) => { if (current) error = err.message; }
		);
		return () => { current = false; };
	});
</script>

<div class="console-row">
	<p class="console-muted">Adoption and recorded inference across personal and organization wallets.</p>
	<button class="btn" onclick={() => revision++} disabled={!data && !error}>Refresh</button>
</div>

<PageState loading={!data} {error} retry={() => revision++}>
	{#if data}
		{@const snapshot = data}
		{@const delta = data.headline.mau - data.previous_mau}
		<div class="console-row">
			<h2>Last 30 days</h2>
			<span class="console-muted">As of {utcTime(data.as_of)} UTC</span>
		</div>
		<div class="console-metrics">
			<a class="console-panel console-metric metric-link" href={href('/users', new URLSearchParams({ activity: 'active', as_of: data.as_of }))}>
				<span>Monthly active users</span><strong>{count(data.headline.mau)}</strong>
				<small>{delta > 0 ? '+' : ''}{count(delta)} vs. preceding 30 days</small>
			</a>
			<div class="console-panel console-metric"><span>Recorded requests</span><strong>{count(data.headline.requests)}</strong></div>
			<div class="console-panel console-metric"><span>Model tokens</span><strong>{count(data.headline.input_tokens + data.headline.output_tokens)}</strong></div>
			<div class="console-panel console-metric"><span>Usage charges</span><strong>{usd(data.headline.charge_micros)}</strong></div>
		</div>
		<details class="console-method">
			<summary>How activity is counted</summary>
			<p>MAU counts each account once if it has at least one settled inference request in the trailing 30 days, including zero-charge settlements. Each recorded request may include multiple provider calls.</p>
		</details>
		<div class="console-row">
			<h2>Usage breakdown</h2>
			<Period {days} onchange={(value) => void navigate(href('', withQuery(query, { days: value })))} />
		</div>
		<div class="console-columns">
			<Trend days={data.daily} start={data.start} end={data.as_of} />
			<UsageBreakdown models={data.models} />
		</div>
		<section class="console-panel">
			<div class="console-row"><h2>Most active accounts</h2><a href={href('/users', new URLSearchParams({ days: String(days), sort: 'requests', activity: 'active', as_of: data.as_of }))}>View active users</a></div>
			{#if data.top_users.length === 0}
				<p class="console-muted">No identified accounts recorded usage in this period.</p>
			{:else}
				<div class="console-table">
					<table>
						<thead><tr><th scope="col">Account</th><th scope="col" class="num">Requests</th><th scope="col" class="num">Model tokens</th><th scope="col" class="num">Charges</th></tr></thead>
						<tbody>{#each data.top_users as user (user.id)}
							<tr>
								<th scope="row"><a href={href('/users/' + user.id, new URLSearchParams({ days: String(days), as_of: snapshot.as_of }))}>{user.email}</a></th>
								<td class="num">{count(user.requests)}</td><td class="num">{count(user.input_tokens + user.output_tokens)}</td><td class="num">{usd(user.charge_micros)}</td>
							</tr>
						{/each}</tbody>
					</table>
				</div>
			{/if}
		</section>
	{/if}
</PageState>
