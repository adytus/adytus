<script lang="ts">
	import Alert from '../../web/src/lib/components/Alert.svelte';
	import ModelIcon from '../../web/src/lib/components/ModelIcon.svelte';
	import { api, providerName, type AdminModel, type State, type UserUsage } from './api.ts';
	import ProviderCard from './ProviderCard.svelte';
	import ModelForm from './ModelForm.svelte';
	import Catalog from './Catalog.svelte';
	import Payments from './Payments.svelte';
	import NearPayments from './NearPayments.svelte';
	import Vouchers from './Vouchers.svelte';
	import UserManage from './UserManage.svelte';

	let st = $state<State | null>(null);
	let error = $state('');
	let busy = $state('');
	// Upstream model names each provider offered when last tested.
	let offered = $state<Record<string, string[]>>({});
	// The model being edited; a model without an id in the list is new.
	let editing = $state<AdminModel | null>(null);
	let browsing = $state(false);
	let filter = $state('');
	let tab = $state<'models' | 'users' | 'payments' | 'vouchers'>('models');
	let users = $state<UserUsage[] | null>(null);
	let usersBusy = $state(false);
	let usersError = $state('');
	// The user whose credit and cap panel is open.
	let managing = $state('');

	$effect(() => {
		api.state().then(
			(s) => (st = s),
			(err) => (error = err.message)
		);
	});

	async function loadUsers() {
		usersBusy = true;
		usersError = '';
		try {
			users = (await api.users()).users;
		} catch (err) {
			usersError = (err as Error).message;
		} finally {
			usersBusy = false;
		}
	}

	$effect(() => {
		if (tab === 'users' && users === null && !usersBusy && !usersError) void loadUsers();
	});

	async function run(key: string, fn: () => Promise<State>) {
		error = '';
		busy = key;
		try {
			st = await fn();
			return true;
		} catch (err) {
			error = (err as Error).message;
			return false;
		} finally {
			busy = '';
		}
	}

	const blank = (): AdminModel => ({
		id: '',
		provider: 'openrouter',
		upstream: '',
		name: '',
		description: '',
		identity: '',
		prompt_usd_per_mtok: 0,
		completion_usd_per_mtok: 0,
		context_tokens: 128000,
		max_output_tokens: 4096,
		vision: false,
		tools: true,
		icon: { code: '', color: '#1e5bff', shape: 'circle' },
		enabled: true,
		default: false
	});

	const isNew = $derived(editing !== null && !st?.models.some((m) => m.id === editing!.id));

	async function save(m: AdminModel) {
		if (await run('save', () => api.putModel(m))) editing = null;
	}

	const add = (m: AdminModel) => run(`add:${m.id}`, () => api.putModel(m));

	const toggle = (m: AdminModel) => run(`en:${m.id}`, () => api.putModel({ ...m, enabled: !m.enabled }));

	const listed = $derived.by(() => {
		const words = filter.toLowerCase().split(/\s+/).filter(Boolean);
		return (st?.models ?? []).filter((m) =>
			words.every((w) => `${m.name} ${m.id} ${m.upstream}`.toLowerCase().includes(w))
		);
	});
	const enabledCount = $derived(st?.models.filter((m) => m.enabled).length ?? 0);
	const enabledModels = $derived((st?.models ?? []).filter((m) => m.enabled));
	const selfID = $derived(users?.find((u) => u.is_self)?.id ?? '');

	// Single model mode: offer one model to everyone, or all of them again.
	async function toggleSingle() {
		if (!st) return;
		if (st.single) {
			await run('single', () => api.setSingle(''));
			return;
		}
		const pick = st.models.find((m) => m.default && m.enabled) ?? enabledModels[0];
		if (pick) await run('single', () => api.setSingle(pick.id));
	}
	const setSingle = (id: string) => run('single', () => api.setSingle(id));

	function remove(m: AdminModel) {
		if (!confirm(`Delete ${m.name || m.id}? Chats on it can't continue until they switch model. Disabling it is undoable.`)) return;
		run(`del:${m.id}`, () => api.deleteModel(m.id));
	}

	const price = (n: number) => `$${n.toLocaleString(undefined, { maximumFractionDigits: 4 })}`;
	const tokens = (n: number) => (n >= 1000 ? `${Math.round(n / 1000)}K` : `${n}`);
	const count = (n: number) => n.toLocaleString();
	const usd = (micros: number) => `$${(micros / 1_000_000).toFixed(2)}`;
	const joined = (s: string) => new Date(s).toLocaleDateString(undefined, { month: 'short', day: 'numeric', year: 'numeric' });
</script>

<div class="page">
	<header>
		<h1>Backoffice</h1>
		<p class="muted">
			Server-wide settings: which models everyone can pick, and the keys the server uses to reach
			them. Changes apply to the next message sent. Nothing here opens anyone's chats or files.
		</p>
	</header>

	{#if error}
		<Alert title="Not saved" ondismiss={() => (error = '')}><p>{error}</p></Alert>
	{/if}

	{#if !st}
		{#if !error}<p class="muted">Loading…</p>{/if}
	{:else}
		<nav class="menu" aria-label="Backoffice sections">
			<button type="button" aria-current={tab === 'models' ? 'page' : undefined} onclick={() => (tab = 'models')}>
				Models
			</button>
			<button type="button" aria-current={tab === 'users' ? 'page' : undefined} onclick={() => (tab = 'users')}>
				Users
			</button>
			<button type="button" aria-current={tab === 'payments' ? 'page' : undefined} onclick={() => (tab = 'payments')}>
				Payments
			</button>
			<button type="button" aria-current={tab === 'vouchers' ? 'page' : undefined} onclick={() => (tab = 'vouchers')}>
				Vouchers
			</button>
		</nav>

		{#if tab === 'models'}
		<section aria-labelledby="single-h">
			<div class="row">
				<h2 id="single-h">Single model mode</h2>
				<div class="single-actions">
					{#if st.single}
						<select
							value={st.single}
							disabled={busy !== ''}
							aria-label="The model users are offered"
							onchange={(e) => setSingle(e.currentTarget.value)}
						>
							{#each enabledModels as m (m.id)}<option value={m.id}>{m.name || m.id}</option>{/each}
						</select>
					{/if}
					<button
						class="switch"
						role="switch"
						aria-checked={st.single !== ''}
						aria-label="Offer a single model to users"
						title={st.single ? 'Offered alone; click to offer every enabled model' : 'Click to offer one model only'}
						disabled={busy !== '' || enabledModels.length === 0}
						onclick={toggleSingle}
					>
						<span class="knob"></span>
					</button>
				</div>
			</div>
			<p class="muted">
				Everyone gets this one model: the picker disappears, new chats open on it and older chats
				move to it on their next message. It's also the default. Off offers every enabled model.
			</p>
		</section>

		<section aria-labelledby="prov-h">
			<h2 id="prov-h">Providers</h2>
			<p class="muted">
				Pick each provider's endpoint from the list or enter a custom URL. Keys are sealed with the
				server key and never sent back; only their last four characters are shown. Every OpenRouter
				request is restricted to zero-data-retention providers; NEAR AI's private models run inside
				TEEs, so not even the host can read prompts.
			</p>
			<div class="providers">
				{#each st.providers as p (p.id)}
					<ProviderCard
						provider={p}
						models={st.models.filter((m) => m.provider === p.id && m.enabled).length}
						busy={busy === `prov:${p.id}`}
						onsave={(url, key) => run(`prov:${p.id}`, () => api.putProvider(p.id, url, key))}
						ontested={(ids) => (offered[p.id] = ids)}
					/>
				{/each}
			</div>
		</section>

		<section aria-labelledby="models-h">
			<div class="row">
				<h2 id="models-h">Models</h2>
				<div class="actions">
					<button class="btn" disabled={editing !== null} onclick={() => (editing = blank())}>Add manually</button>
					<button class="btn primary" disabled={browsing} onclick={() => (browsing = true)}>Browse models</button>
				</div>
			</div>
			<p class="muted">
				The whitelist users pick from. Prices are what users are charged, in USD per million tokens;
				OpenRouter's reported cost is billed instead when it sends one.
			</p>

			{#if browsing}
				<Catalog models={st.models} {busy} onadd={add} onclose={() => (browsing = false)} />
			{/if}

			{#if st.models.length > 0}
				<div class="row">
					<input class="filter" type="search" placeholder="Filter your models" bind:value={filter} spellcheck="false" />
					<span class="count">{enabledCount} of {st.models.length} offered</span>
				</div>
			{/if}

			{#if editing && isNew}
				<ModelForm
					model={editing}
					isNew
					offered={offered}
					saving={busy === 'save'}
					onsave={save}
					oncancel={() => (editing = null)}
				/>
			{/if}

			<ul class="models">
				{#each listed as m (m.id)}
					{#if editing && !isNew && editing.id === m.id}
						<li>
							<ModelForm
								model={editing}
								offered={offered}
								saving={busy === 'save'}
								onsave={save}
								oncancel={() => (editing = null)}
							/>
						</li>
					{:else}
						<li class="model" class:off={!m.enabled}>
							<button
								class="switch"
								role="switch"
								aria-checked={m.enabled}
								aria-label="Offer {m.name || m.id} to users"
								title={m.enabled ? 'Offered to users; click to disable' : 'Disabled; click to offer it'}
								disabled={busy !== ''}
								onclick={() => toggle(m)}
							>
								<span class="knob"></span>
							</button>
							<ModelIcon icon={m.icon} size={2} />
							<div class="about">
								<p class="name">
									{m.name || m.id}
									{#if m.default}<span class="tag default">Default</span>{/if}
									{#if st.single === m.id}<span class="tag single">Only model</span>{/if}
									{#if !m.enabled}<span class="tag">Disabled</span>{/if}
								</p>
								{#if m.description}<p class="meta">{m.description}</p>{/if}
								<p class="meta">
									<code>{m.id}</code> → {providerName[m.provider]} <code>{m.upstream}</code>
									{#if m.identity}· rebranded{/if}
								</p>
								<p class="meta">
									{price(m.prompt_usd_per_mtok)} in · {price(m.completion_usd_per_mtok)} out ·
									{tokens(m.context_tokens)} context · {tokens(m.max_output_tokens)} max reply
									{#if m.vision}· vision{/if}
									{#if m.tools}· tools{/if}
								</p>
							</div>
							<div class="actions">
								{#if !st.single && m.enabled && !m.default}
									<button class="btn" disabled={busy !== ''} onclick={() => run('default', () => api.setDefault(m.id))}>
										Make default
									</button>
								{/if}
								<button class="btn" disabled={editing !== null} onclick={() => (editing = $state.snapshot(m))}>
									Edit
								</button>
								<button class="btn danger" disabled={busy !== ''} onclick={() => remove(m)}>Delete</button>
							</div>
						</li>
					{/if}
				{/each}
			</ul>
			{#if filter && listed.length === 0}
				<p class="muted">No model matches “{filter}”.</p>
			{/if}
		</section>
		{:else if tab === 'payments'}
		<Payments />
		<NearPayments />
		{:else if tab === 'vouchers'}
		<Vouchers />
		{:else}
		<section aria-labelledby="users-h">
			<div class="row">
				<h2 id="users-h">Users</h2>
				<button class="btn" disabled={usersBusy} onclick={loadUsers}>
					{usersBusy ? 'Refreshing…' : 'Refresh'}
				</button>
			</div>
			<p class="muted">
				Accounts, backoffice access and token budgets. Only billing and token counts are shown;
				chats and files stay encrypted and unreadable here.
			</p>
			{#if usersError}
				<Alert title="Could not load users" ondismiss={() => (usersError = '')}><p>{usersError}</p></Alert>
			{/if}
			{#if usersBusy && !users}
				<p class="muted">Loading…</p>
			{:else if users}
				{#if users.length === 0}
					<p class="muted">No accounts yet.</p>
				{:else}
					<div class="table-wrap">
						<table>
							<thead>
								<tr>
									<th scope="col">User</th>
									<th scope="col">Access</th>
									<th scope="col" class="num">Available</th>
									<th scope="col" class="num">Used</th>
									<th scope="col" class="num">Today</th>
									<th scope="col" class="num">Tokens in</th>
									<th scope="col" class="num">Tokens out</th>
									<th scope="col" class="num">Calls</th>
									<th scope="col"><span class="sr-only">Manage</span></th>
								</tr>
							</thead>
							<tbody>
								{#each users as u (u.id)}
									<tr>
										<td>
											<span class="email">
												{u.email}{#if u.is_self} <span class="tag">You</span>{/if}
											</span>
											<span class="sub">Joined {joined(u.created_at)}</span>
										</td>
										<td>
											{#if u.is_admin}
												Admin
												<span class="sub">
													{#if !u.admin_granted_by}
														Root
													{:else}
														by {u.admin_granted_by === selfID ? 'you' : (u.admin_granted_by_email || 'admin')}
													{/if}
												</span>
											{:else}
												Member
											{/if}
										</td>
										<td class="num">{count(u.available_tokens)}</td>
										<td class="num">
											{count(u.used_tokens)}
											<span class="sub">{usd(u.used_micros)}</span>
										</td>
										<td class="num">
											{count(u.spent_today_tokens)} / {u.daily_cap_tokens ? count(u.daily_cap_tokens) : 'no cap'}
											{#if u.own_cap_tokens !== null}<span class="sub">own cap</span>{/if}
										</td>
										<td class="num">{count(u.prompt_tokens)}</td>
										<td class="num">{count(u.completion_tokens)}</td>
										<td class="num">{count(u.requests)}</td>
										<td>
											<button
												class="btn"
												type="button"
												aria-expanded={managing === u.id}
												onclick={() => (managing = managing === u.id ? '' : u.id)}
											>
												{managing === u.id ? 'Close' : 'Manage'}
											</button>
										</td>
									</tr>
									{#if managing === u.id}
										<tr>
											<td colspan="9">
												<UserManage user={u} {users} onchange={(list) => (users = list)} />
											</td>
										</tr>
									{/if}
								{/each}
							</tbody>
						</table>
					</div>
				{/if}
			{/if}
		</section>
		{/if}
	{/if}
</div>

<style>
	.page {
		max-width: 60rem;
		margin: 0 auto;
		padding: 2rem 1.5rem 4rem;
		display: grid;
		gap: 2rem;
	}
	header {
		display: grid;
		gap: 0.75rem;
	}
	h1 {
		margin: 0;
		font-size: clamp(2.5rem, 6vw, 4rem);
		font-weight: 900;
		font-stretch: 70%;
		letter-spacing: -0.03em;
		line-height: 1;
		color: var(--headline);
	}
	h2 {
		margin: 0;
		font-size: 1.375rem;
		font-weight: 800;
		font-stretch: 85%;
	}
	section {
		display: grid;
		gap: 1rem;
	}
	.row {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 1rem;
	}
	.muted {
		color: var(--muted);
		margin: 0;
		line-height: 1.5;
		max-width: 65ch;
	}
	.providers {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(min(100%, 22rem), 1fr));
		gap: 1rem;
	}
	.models {
		list-style: none;
		margin: 0;
		padding: 0;
		border-top: 1px solid var(--rule);
	}
	.models > li {
		border-bottom: 1px solid var(--rule);
	}
	.model {
		display: grid;
		grid-template-columns: auto auto minmax(0, 1fr) auto;
		gap: 1rem;
		align-items: center;
		padding: 1rem 0;
	}
	.model.off > :global(svg),
	.model.off .about {
		opacity: 0.5;
	}
	.about {
		display: grid;
		gap: 0.25rem;
		min-width: 0;
	}
	.name {
		margin: 0;
		font-weight: 700;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.5rem;
	}
	.meta {
		margin: 0;
		font-size: 0.8125rem;
		color: var(--text-soft);
		overflow-wrap: anywhere;
	}
	code {
		font-family: ui-monospace, 'SF Mono', Menlo, Consolas, monospace;
		font-size: 0.8125rem;
		color: inherit;
	}
	.tag {
		font-size: 0.6875rem;
		font-weight: 700;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		padding: 0.125rem 0.5rem;
		border-radius: 999px;
		border: 1px solid var(--muted);
		color: var(--muted);
	}
	.tag.default {
		border-color: var(--line-green);
		background: var(--line-green);
		color: var(--black);
	}
	.tag.single {
		border-color: var(--line-blue);
		background: var(--line-blue);
		color: var(--paper);
	}
	.single-actions {
		display: flex;
		align-items: center;
		gap: 0.75rem;
	}
	.single-actions select {
		font: inherit;
		font-size: 0.875rem;
		max-width: 16rem;
		padding: 0.4rem 0.75rem;
		border: 1px solid var(--rule);
		border-radius: 999px;
		background: var(--surface);
		color: var(--paper);
	}
	.filter {
		font: inherit;
		flex: 1;
		max-width: 24rem;
		padding: 0.5rem 0.875rem;
		border: 1px solid var(--rule);
		border-radius: 999px;
		background: var(--surface);
		color: var(--paper);
	}
	.count {
		font-size: 0.875rem;
		color: var(--muted);
	}
	.menu {
		display: flex;
		gap: 0.5rem;
		border-bottom: 1px solid var(--rule);
		padding-bottom: 0.75rem;
	}
	.menu button {
		font: inherit;
		font-weight: 700;
		padding: 0.4rem 0.9rem;
		border: 1px solid var(--rule);
		border-radius: 999px;
		background: var(--surface);
		color: var(--paper);
		cursor: pointer;
	}
	.menu button[aria-current='page'] {
		background: var(--line-purple);
		border-color: var(--line-purple);
		color: var(--black);
	}
	.table-wrap {
		overflow-x: auto;
	}
	table {
		width: 100%;
		border-collapse: collapse;
		font-size: 0.875rem;
		font-variant-numeric: tabular-nums;
	}
	th {
		text-align: left;
		font-weight: 600;
		color: var(--muted);
		padding: 0.5rem 0.75rem 0.5rem 0;
		border-bottom: 2px solid var(--rule);
		white-space: nowrap;
	}
	td {
		padding: 0.6rem 0.75rem 0.6rem 0;
		border-bottom: 1px solid var(--rule);
		vertical-align: top;
		white-space: nowrap;
	}
	.num {
		text-align: right;
	}
	.email {
		display: block;
		font-weight: 700;
	}
	.sub {
		display: block;
		font-size: 0.75rem;
		color: var(--muted);
	}
	.switch {
		position: relative;
		width: 2.75rem;
		height: 1.5rem;
		padding: 0;
		border: 0;
		border-radius: 999px;
		background: var(--stock-dim);
		cursor: pointer;
		transition: background 0.15s;
	}
	.switch[aria-checked='true'] {
		background: var(--line-green);
	}
	.switch:disabled {
		cursor: not-allowed;
		opacity: 0.6;
	}
	.knob {
		position: absolute;
		top: 0.1875rem;
		left: 0.1875rem;
		width: 1.125rem;
		height: 1.125rem;
		border-radius: 50%;
		background: #fff;
		box-shadow: 0 1px 2px rgb(0 0 0 / 0.25);
		transition: transform 0.15s;
	}
	.switch[aria-checked='true'] .knob {
		transform: translateX(1.25rem);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: 0.5rem;
	}
	@media (max-width: 820px) {
		.page {
			padding: 1.5rem 1rem 3rem;
		}
		.model {
			grid-template-columns: auto auto minmax(0, 1fr);
		}
		.actions {
			grid-column: 1 / -1;
			justify-content: flex-start;
		}
	}
</style>
