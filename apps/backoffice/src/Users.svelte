<script lang="ts">
	import { api, type Directory } from './api.ts';
	import { accountHref, count, href, pageNumber, period, usd, utcTime, usageQuery, withQuery } from './navigation.ts';
	import type { ConsoleProps } from './main.ts';
	import PageState from './PageState.svelte';
	import Period from './Period.svelte';
	import Pagination from './Pagination.svelte';

	let { query, navigate }: { query: URLSearchParams; navigate: ConsoleProps['navigate'] } = $props();
	let data = $state<Directory>();
	let error = $state('');
	let revision = $state(0);
	let search = $state('');
	const page = $derived(pageNumber(query));
	const days = $derived(period(query));
	const role = $derived(query.get('role') ?? '');
	const activity = $derived(query.get('activity') ?? '');
	const sort = $derived(query.get('sort') ?? 'newest');

	$effect(() => { search = query.get('q') ?? ''; });
	$effect(() => {
		void revision;
		const params = withQuery(usageQuery(query), { q: query.get('q'), role, activity, sort });
		let current = true;
		data = undefined;
		error = '';
		api.directory(params).then(
			(result) => { if (current) data = result; },
			(err: Error) => { if (current) error = err.message; }
		);
		return () => { current = false; };
	});

	function filter(changes: Record<string, string | number | null>) {
		void navigate(href('/users', withQuery(query, { q: search.trim(), page: null, ...changes })), { keepFocus: true, noScroll: true });
	}
</script>

<div class="console-row">
	<p class="console-muted">Find an account to investigate usage, credit, or backoffice access.</p>
	<Period {days} onchange={(value) => filter({ days: value, as_of: null })} />
</div>
<section class="console-panel" aria-label="User directory">
	<div class="console-toolbar">
		<form class="console-inline" onsubmit={(e) => { e.preventDefault(); filter({}); }}>
			<label class="console-select"><span>Email or user ID</span><input type="search" maxlength="320" placeholder="Search accounts" bind:value={search} /></label>
			<button class="btn primary">Search</button>
		</form>
		<label class="console-select">
			<span>Access</span>
			<select value={role} onchange={(e) => filter({ role: e.currentTarget.value })}>
				<option value="">All roles</option><option value="admin">Admin</option><option value="member">Member</option>
			</select>
		</label>
		<label class="console-select">
			<span>Activity</span>
			<select value={activity} onchange={(e) => filter({ activity: e.currentTarget.value })}>
				<option value="">All accounts</option><option value="active">Active</option><option value="inactive">No recorded activity</option>
			</select>
		</label>
		<label class="console-select">
			<span>Order</span>
			<select value={sort} onchange={(e) => filter({ sort: e.currentTarget.value })}>
				<option value="newest">Newest accounts</option><option value="active">Last activity</option><option value="requests">Most requests</option><option value="tokens">Most tokens</option><option value="charges">Highest charges</option>
			</select>
		</label>
		{#if query.size}<a class="btn" href={href('/users')}>Reset</a>{/if}
	</div>

	<PageState loading={!data} {error} retry={() => revision++}>
		{#if data}
			{@const snapshot = data.as_of}
			{@const directory = withQuery(query, { as_of: snapshot })}
			{#if data.users.length === 0}
				<p class="console-muted">No accounts match this page and filter.</p>
			{:else}
				<div class="console-table">
					<table>
						<thead><tr><th scope="col">Account</th><th scope="col">Access</th><th scope="col">Last activity (UTC)</th><th scope="col" class="num">Requests</th><th scope="col" class="num">Model tokens</th><th scope="col" class="num">Charges</th></tr></thead>
						<tbody>{#each data.users as user (user.id)}
							<tr>
								<th scope="row"><a href={accountHref(user.id, directory)}>{user.email}</a></th>
								<td><span class="console-status" class:accent={user.is_admin}>{user.is_admin ? 'Admin' : 'Member'}</span></td>
								<td>{user.last_active ? utcTime(user.last_active) : '—'}</td>
								<td class="num">{count(user.requests)}</td><td class="num">{count(user.input_tokens + user.output_tokens)}</td><td class="num">{usd(user.charge_micros)}</td>
							</tr>
						{/each}</tbody>
					</table>
				</div>
			{/if}
			<Pagination {page} total={data.total} pageHref={(next) => href('/users', withQuery(directory, { page: next }))} />
		{/if}
	</PageState>
</section>
