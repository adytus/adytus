<script lang="ts">
	import { api, type EbookCampaign } from './api.ts';
	import type { ConsoleProps } from './main.ts';
	import { count, href, pageNumber, utcTime, withQuery } from './navigation.ts';
	import PageState from './PageState.svelte';
	import Pagination from './Pagination.svelte';

	let { query, navigate }: { query: URLSearchParams; navigate: ConsoleProps['navigate'] } = $props();
	let data = $state<EbookCampaign>();
	let error = $state('');
	let revision = $state(0);
	const page = $derived(pageNumber(query));
	const download = $derived(query.get('download') ?? '');

	const industries: Record<string, string> = {
		law: 'Law', accounting: 'Accounting', finance: 'Finance', hr: 'HR', agency: 'Agency', other: 'Other'
	};
	const concerns: Record<string, string> = {
		'staff-ai': 'Staff using AI', ransomware: 'Hackers and ransomware',
		quantum: 'Quantum', 'client-compliance': 'Client compliance'
	};
	const languages: Record<string, string> = { en: 'English', ja: 'Japanese' };

	$effect(() => {
		void revision;
		const params = withQuery(new URLSearchParams(), { page, download });
		let current = true;
		data = undefined;
		error = '';
		api.ebookCampaign(params).then(
			(result) => { if (current) data = result; },
			(err: Error) => { if (current) error = err.message; }
		);
		return () => { current = false; };
	});

	function filter(value: string) {
		void navigate(href('/campaigns', withQuery(query, { download: value, page: null })), { keepFocus: true, noScroll: true });
	}
</script>

<div class="console-row">
	<h2>The 2027 Security Playbook</h2>
	<div class="console-inline">
		<label class="console-inline">
			<span>Download status</span>
			<select value={download} onchange={(e) => filter(e.currentTarget.value)}>
				<option value="">All signups</option>
				<option value="downloaded">Downloaded</option>
				<option value="unrecorded">No recorded download</option>
			</select>
		</label>
		<button class="btn" type="button" onclick={() => revision++}>Refresh</button>
	</div>
</div>

<PageState loading={!data} {error} retry={() => revision++}>
	{#if data}
		<div class="console-metrics">
			<div class="console-panel console-metric"><span>Signups</span><strong>{count(data.signups)}</strong></div>
			<div class="console-panel console-metric"><span>People who downloaded</span><strong>{count(data.downloaders)}</strong></div>
			<div class="console-panel console-metric"><span>Total downloads</span><strong>{count(data.downloads)}</strong></div>
		</div>
		<p class="console-muted">Download counts reflect PDFs served by the API since tracking began.</p>
		<section class="console-panel" aria-label="Ebook signups">
			{#if data.leads.length}
				<div class="console-table">
					<table>
						<thead>
							<tr><th scope="col">Contact</th><th scope="col">Team</th><th scope="col">Attribution</th><th scope="col">Signed up (UTC)</th><th scope="col">Last download (UTC)</th><th class="num" scope="col">Downloads</th></tr>
						</thead>
						<tbody>
							{#each data.leads as lead (lead.id)}
								<tr>
									<th scope="row">{lead.first_name}<small>{lead.email}</small></th>
									<td>{industries[lead.industry] ?? lead.industry} / {lead.team_size.replace('-', '–')}
										{#if lead.concern}<small>{concerns[lead.concern] ?? lead.concern}</small>{/if}
									</td>
									<td>{[lead.utm_source, lead.utm_campaign].filter(Boolean).join(' / ') || '—'}
										<small>{[languages[lead.language] ?? lead.language, lead.country].filter(Boolean).join(' / ')}</small>
									</td>
									<td>{utcTime(lead.signed_up_at)}<small>{lead.opted_in ? 'Subscribed to updates' : 'No active opt-in'}</small></td>
									<td>{lead.last_downloaded_at ? utcTime(lead.last_downloaded_at) : '—'}</td>
									<td class="num">{count(lead.download_count)}</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
			{:else}
				<p class="console-muted">No signups match this page and filter.</p>
			{/if}
			<Pagination {page} total={data.total} pageHref={(next) => href('/campaigns', withQuery(query, { page: next }))} />
		</section>
	{/if}
</PageState>

<style>
	small { display: block; color: var(--muted); font-weight: 400; }
</style>
