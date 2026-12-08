<script lang="ts">
	import type { ModelUsage } from './api.ts';
	import { count, usd } from './navigation.ts';
	let { models }: { models: ModelUsage[] } = $props();
</script>

<section class="console-panel">
	<h2>Usage by model</h2>
	{#if models.length === 0}
		<p class="console-muted">No recorded model usage.</p>
	{:else}
		<div class="console-table">
			<table>
				<thead><tr><th scope="col">Model</th><th scope="col" class="num">Requests</th><th scope="col" class="num">Model tokens</th><th scope="col" class="num">Charges</th></tr></thead>
				<tbody>
					{#each models as model (model.model)}
						<tr><th scope="row">{model.model ?? 'Unknown model'}</th><td class="num">{count(model.requests)}</td><td class="num">{count(model.input_tokens + model.output_tokens)}</td><td class="num">{usd(model.charge_micros)}</td></tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</section>
