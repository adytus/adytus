<script lang="ts">
	import { untrack } from 'svelte';
	import { api, type AccountDetail } from './api.ts';
	import { count, href, utcDate, withQuery } from './navigation.ts';
	import type { ConsoleProps } from './main.ts';
	import PageState from './PageState.svelte';
	import AccountUsage from './AccountUsage.svelte';
	import UserManage from './UserManage.svelte';

	let { id, query, navigate }: { id: string; query: URLSearchParams; navigate: ConsoleProps['navigate'] } = $props();
	let detail = $state<AccountDetail>();
	let error = $state('');
	let refreshError = $state('');
	let refreshing = $state(false);
	let generation = 0;
	const path = $derived('/users/' + id);
	const tabs = [{ id: '', label: 'Usage' }, { id: 'wallet', label: 'Wallet & limits' }, { id: 'access', label: 'Access' }] as const;
	const view = $derived(tabs.find((tab) => tab.id === query.get('view'))?.id ?? '');

	async function refresh(target: string) {
		const request = ++generation;
		refreshing = true;
		error = '';
		refreshError = '';
		try {
			const result = await api.user(target);
			if (request === generation) detail = result;
		} catch (err) {
			if (request === generation) {
				if (detail) refreshError = (err as Error).message;
				else error = (err as Error).message;
			}
		} finally {
			if (request === generation) refreshing = false;
		}
	}

	$effect(() => {
		const target = id;
		untrack(() => void refresh(target));
		return () => { generation++; };
	});
</script>

<a class="console-back" href={href('/users', new URLSearchParams(query.get('from') ?? ''))}>← Users</a>
<PageState loading={!detail} {error} retry={() => void refresh(id)}>
	{#if detail}
		{@const user = detail.user}
		<section class="console-panel">
			<div class="console-row">
				<h2 class="account-name">{user.email}</h2>
				<span class="console-status" class:accent={user.is_admin}>{user.is_admin ? 'Admin' : 'Member'}{user.is_self ? ' (you)' : ''}</span>
			</div>
			<p class="console-muted">Joined {utcDate(user.created_at)} UTC</p>
			<p class="console-muted account-id">Account ID <code>{user.id}</code></p>
		</section>
		<nav class="console-tabs" aria-label="Account sections">
			{#each tabs as tab}
				<a href={href(path, withQuery(query, { view: tab.id }))} aria-current={view === tab.id ? 'page' : undefined}>{tab.label}</a>
			{/each}
		</nav>
		{#if view === ''}
			<AccountUsage {id} {query} {navigate} />
		{:else}
			{#if view === 'wallet'}
				<div class="console-metrics">
					<div class="console-panel console-metric"><span>Personal credit available</span><strong>{count(user.available_tokens)}</strong><small>Credit tokens</small></div>
					<div class="console-panel console-metric"><span>Personal credit held</span><strong>{count(user.held_tokens)}</strong><small>Credit tokens</small></div>
					<div class="console-panel console-metric"><span>Spent today (UTC)</span><strong>{count(user.spent_today_tokens)}</strong><small>Credit tokens</small></div>
					<div class="console-panel console-metric"><span>Personal daily cap</span><strong>{user.daily_cap_tokens ? count(user.daily_cap_tokens) : 'No cap'}</strong><small>{user.own_cap_tokens === null ? 'Server default' : 'Account override'}</small></div>
				</div>
			{/if}
			{#if refreshError}
				<div class="console-panel console-row" role="alert">
					<span>Account details could not be refreshed. {refreshError}</span>
					<button class="btn" onclick={() => void refresh(id)}>Refresh account</button>
				</div>
			{/if}
			<UserManage {user} viewerID={detail.viewer_id} mode={view} onchange={() => refresh(id)} disabled={refreshing || !!refreshError} />
		{/if}
	{/if}
</PageState>

<style>
	.account-name { overflow-wrap: anywhere; }
	.account-id { margin-top: .35rem; overflow-wrap: anywhere; }
</style>
