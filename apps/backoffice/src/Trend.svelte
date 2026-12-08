<script lang="ts">
	import type { UsageDay } from './api.ts';
	import { count, usd, utcDate } from './navigation.ts';

	let { days, start, end }: { days: UsageDay[]; start: string; end: string } = $props();
	let metric = $state<'requests' | 'tokens' | 'charges'>('requests');
	function value(day: UsageDay) {
		if (metric === 'tokens') return day.input_tokens + day.output_tokens;
		if (metric === 'charges') return day.charge_micros;
		return day.requests;
	}
	const max = $derived(Math.max(1, ...days.map(value)));
	const total = $derived(days.reduce((sum, day) => sum + value(day), 0));
</script>

<section class="console-panel trend" aria-labelledby="trend-heading">
	<div class="console-row">
		<div>
			<h2 id="trend-heading">Daily usage</h2>
			<p class="console-muted">{utcDate(start)} – {utcDate(end)} UTC</p>
		</div>
		<label class="console-select">
			<span class="sr-only">Chart metric</span>
			<select bind:value={metric}>
				<option value="requests">Requests</option>
				<option value="tokens">Model tokens</option>
				<option value="charges">Charges (USD)</option>
			</select>
		</label>
	</div>

	{#if total === 0}<p class="trend-empty">No recorded {metric === 'tokens' ? 'model tokens' : metric} in this period.</p>{/if}
	<div class="plot" aria-hidden="true">
		{#each days as day (day.day)}
			<div class="slot" title={`${utcDate(day.day)}${day.partial ? ' (partial day)' : ''}: ${metric === 'charges' ? usd(value(day)) : count(value(day))}`}>
				<div class="bar" class:partial={day.partial} style:height={`${value(day) / max * 100}%`}></div>
			</div>
		{/each}
	</div>
	{#if days.some((day) => day.partial)}<p class="console-muted note">Edge days may cover only part of a UTC day.</p>{/if}
	<details>
		<summary>View daily data</summary>
		<div class="console-table">
			<table>
				<thead><tr><th scope="col">Date (UTC)</th><th scope="col" class="num">Requests</th><th scope="col" class="num">Input</th><th scope="col" class="num">Output</th><th scope="col" class="num">Charges</th></tr></thead>
				<tbody>{#each days as day (day.day)}
					<tr><th scope="row">{utcDate(day.day)}{day.partial ? ' (partial)' : ''}</th><td class="num">{count(day.requests)}</td><td class="num">{count(day.input_tokens)}</td><td class="num">{count(day.output_tokens)}</td><td class="num">{usd(day.charge_micros)}</td></tr>
				{/each}</tbody>
			</table>
		</div>
	</details>
</section>

<style>
	.trend { position: relative; min-width: 0; }
	.plot { height: 11rem; display: flex; align-items: stretch; gap: clamp(1px, 0.34vw, 4px); margin-top: 1rem; border-bottom: 1px solid var(--rule); background: repeating-linear-gradient(to top, transparent 0 calc(25% - 1px), var(--rule) calc(25% - 1px) 25%); }
	.slot { flex: 1; display: flex; align-items: end; min-width: 0; }
	.bar { width: 100%; border-radius: 3px 3px 0 0; background: var(--bo-accent); }
	.bar.partial { opacity: .5; }
	.note { margin-top: .6rem; }
	details { margin-top: .85rem; }
	summary { cursor: pointer; color: var(--bo-accent); font-weight: 600; }
	.trend-empty { position: absolute; top: 6rem; left: 1.25rem; right: 1.25rem; margin: 0 auto; text-align: center; width: fit-content; max-width: calc(100% - 2.5rem); background: var(--surface); padding: .5rem; }
</style>
