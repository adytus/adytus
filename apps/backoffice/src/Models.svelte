<script lang="ts">
	import { onDestroy } from 'svelte';
	import { api, providerName, type AdminModel, type State } from './api.ts';
	import type { ConsoleProps } from './main.ts';
	import { count, href, usd } from './navigation.ts';
	import PageState from './PageState.svelte';
	import Catalog from './Catalog.svelte';
	import ModelForm from './ModelForm.svelte';
	import ProviderCard from './ProviderCard.svelte';
	import ModelIcon from '../../web/src/lib/components/ModelIcon.svelte';

	let { sub, providers = false, navigate, offered }: {
		sub: string[]; providers?: boolean; navigate: ConsoleProps['navigate']; offered: Record<string, string[]>;
	} = $props();
	let data = $state<State>();
	let error = $state('');
	let actionError = $state('');
	let busy = $state('');
	let query = $state('');
	let provider = $state('');
	let status = $state('');
	let revision = $state(0);
	let disposed = false;
	onDestroy(() => { disposed = true; });
	const rows = $derived((data?.models ?? []).filter((m) =>
		(!provider || m.provider === provider) && (!status || (status === 'enabled') === m.enabled) &&
		query.trim().toLowerCase().split(/\s+/).every((word) => `${m.id} ${m.name} ${m.upstream}`.toLowerCase().includes(word))
	));
	const enabled = $derived((data?.models ?? []).filter((m) => m.enabled));
	const isNew = $derived(sub[0] === 'new' && sub.length === 1);
	const editID = $derived(sub[0] === 'edit' ? sub.slice(1).join('/') : '');
	const catalog = $derived(sub[0] === 'catalog' && sub.length === 1);
	const model = $derived(isNew ? blank() : data?.models.find((m) => m.id === editID));
	const onList = $derived(sub.length === 0);
	const modelsHref = href('/models');

	function blank(): AdminModel {
		return {
			id: '', provider: 'openrouter', upstream: '', name: '', description: '', identity: '',
			prompt_usd_per_mtok: 0, completion_usd_per_mtok: 0, context_tokens: 128_000, max_output_tokens: 4096,
			vision: false, tools: true, icon: { code: '', color: '#1e5bff', shape: 'circle' },
			enabled: true, default: false
		};
	}

	$effect(() => {
		void revision;
		let current = true;
		data = undefined;
		error = '';
		api.state().then(
			(result) => { if (current) data = result; },
			(err: Error) => { if (current) error = err.message; }
		);
		return () => { current = false; };
	});

	async function run(key: string, fn: () => Promise<State>) {
		actionError = '';
		busy = key;
		try {
			data = await fn();
			return true;
		} catch (err) {
			actionError = (err as Error).message;
			return false;
		} finally {
			busy = '';
		}
	}

	async function save(item: AdminModel) {
		const origin = sub.join('/');
		if (await run('save', () => api.putModel(item)) && !disposed && sub.join('/') === origin) {
			await navigate(modelsHref);
		}
	}

	function remove(item: AdminModel) {
		if (confirm(`Delete ${item.name || item.id}? Existing chats using this model must switch to another model.`)) {
			void run('delete', () => api.deleteModel(item.id));
		}
	}
	const price = (dollars: number) => usd(dollars * 1_000_000);
</script>

{#if actionError}<div class="console-panel console-notice" role="alert">{actionError}</div>{/if}
<PageState loading={!data} {error} retry={() => revision++}>
	{#if data}
		{#if providers}
			<p class="console-muted">Manage inference endpoints and test credentials. Saved keys are masked.</p>
			<div class="provider-grid">
				{#each data.providers as item (item.id)}
					<ProviderCard provider={item} models={enabled.filter((m) => m.provider === item.id).length}
						busy={busy !== ''}
						onsave={(url, key) => run(item.id, () => api.putProvider(item.id, url, key))}
						ontested={(ids) => (offered[item.id] = ids)} />
				{/each}
			</div>
		{:else if onList}
			<div class="console-row">
				<p class="console-muted">Control which models users can select and what they are charged.</p>
				<div class="console-inline"><a class="btn" href={href('/models/new')}>Add manually</a><a class="btn primary" href={href('/models/catalog')}>Browse catalog</a></div>
			</div>
			<section class="console-panel console-row" aria-labelledby="single-model">
				<div><h2 id="single-model">Single model mode</h2><p class="console-muted">Offer one model to all users and switch existing chats on their next message.</p></div>
				<label class="console-select"><span class="sr-only">Offered model</span>
					<select value={data.single} disabled={busy !== '' || !enabled.length} onchange={(e) => {
						const select = e.currentTarget;
						const prior = data?.single ?? '';
						void run('single', () => api.setSingle(select.value)).then((ok) => { if (!ok) select.value = prior; });
					}}>
						<option value="">Off — offer all enabled models</option>
						{#each enabled as item (item.id)}<option value={item.id}>{item.name || item.id}</option>{/each}
					</select>
				</label>
			</section>
			<section class="console-panel" aria-label="Model catalog">
				<div class="console-toolbar">
					<label class="console-select"><span>Search</span><input type="search" placeholder="Name, ID or upstream model" bind:value={query} /></label>
					<label class="console-select"><span>Provider</span><select bind:value={provider}>
						<option value="">All providers</option>
						{#each data.providers as item (item.id)}<option value={item.id}>{providerName[item.id]}</option>{/each}
					</select></label>
					<label class="console-select"><span>Availability</span><select bind:value={status}><option value="">All models</option><option value="enabled">Enabled</option><option value="disabled">Disabled</option></select></label>
				</div>
				{#if rows.length === 0}<p class="console-muted">No models match.</p>{:else}
					<div class="console-table">
						<table>
							<thead><tr><th scope="col">Model</th><th scope="col">Provider</th><th scope="col">Availability</th><th scope="col" class="num">Context</th><th scope="col" class="num">In / out per 1M</th><th scope="col">Actions</th></tr></thead>
							<tbody>{#each rows as item (item.id)}
								<tr>
									<th scope="row"><div class="model-name"><ModelIcon icon={item.icon} size={1.5} /><div><a href={href('/models/edit/' + encodeURIComponent(item.id))}>{item.name || item.id}</a><small>{item.upstream}</small></div></div></th>
									<td>{providerName[item.provider]}</td>
									<td><span class="console-status" class:accent={item.enabled}>{data.single === item.id ? 'Only model' : item.default && item.enabled ? 'Default' : item.enabled ? 'Enabled' : 'Disabled'}</span></td>
									<td class="num">{count(item.context_tokens)}</td>
									<td class="num">{price(item.prompt_usd_per_mtok)} / {price(item.completion_usd_per_mtok)}</td>
									<td><div class="console-inline">
										{#if item.enabled && !item.default && !data.single}<button class="btn" disabled={!!busy} onclick={() => run('default', () => api.setDefault(item.id))}>Set default</button>{/if}
										<button class="btn" disabled={!!busy} onclick={() => run('mode', () => api.putModel({ ...item, enabled: !item.enabled }))}>{item.enabled ? 'Disable' : 'Enable'}</button>
										<button class="btn danger" disabled={!!busy} onclick={() => remove(item)}>Delete</button>
									</div></td>
								</tr>
							{/each}</tbody>
						</table>
					</div>
				{/if}
			</section>
		{:else}
			<a class="console-back" href={modelsHref}>← Models</a>
			<section class="console-panel">
				{#if catalog}
					<Catalog models={data.models} {busy} onadd={(item) => run(`add:${item.id}`, () => api.putModel(item))} onclose={() => void navigate(modelsHref)} />
				{:else if model}
					{#key editID}
						<ModelForm model={$state.snapshot(model)} {isNew} {offered} saving={busy === 'save'} onsave={save} oncancel={() => void navigate(modelsHref)} />
					{/key}
				{:else}
					<p role="alert">This model could not be found.</p>
				{/if}
			</section>
		{/if}
	{/if}
</PageState>

<style>
	.provider-grid { display: grid; gap: 1rem; grid-template-columns: repeat(auto-fit, minmax(min(100%, 21rem), 1fr)); }
	.model-name { display: flex; align-items: center; gap: .6rem; }
	small { display: block; color: var(--muted); overflow-wrap: anywhere; }
</style>
