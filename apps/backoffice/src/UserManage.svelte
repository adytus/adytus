<script lang="ts">
	import { api, type UserUsage } from './api.ts';

	// Credit, daily cap and backoffice access for one user. Each action replies
	// with the refreshed list.
	let { user, users, onchange }: { user: UserUsage; users: UserUsage[]; onchange: (users: UserUsage[]) => void } = $props();

	let tokens = $state<number | null>(null);
	let note = $state('');
	let capMode = $state<'default' | 'custom' | 'none'>('default');
	let capTokens = $state<number | null>(null);
	let busy = $state('');
	let error = $state('');
	let done = $state('');

	const selfID = $derived(users.find((u) => u.is_self)?.id ?? '');
	const grantedOn = (s: string) => new Date(s).toLocaleDateString(undefined, { month: 'short', day: 'numeric', year: 'numeric' });

	$effect.pre(() => {
		const own = user.own_cap_tokens;
		capMode = own === null ? 'default' : own === 0 ? 'none' : 'custom';
		capTokens = own && own > 0 ? own : null;
	});

	async function run<T extends { users: UserUsage[] }>(key: string, fn: () => Promise<T>, ok: string | ((res: T) => string)) {
		busy = key;
		error = '';
		done = '';
		try {
			const res = await fn();
			onchange(res.users);
			done = typeof ok === 'function' ? ok(res) : ok;
		} catch (err) {
			error = (err as Error).message;
		} finally {
			busy = '';
		}
	}

	function adjust(e: SubmitEvent) {
		e.preventDefault();
		if (!tokens) return;
		const n = Math.trunc(tokens);
		if (n < 0 && !confirm(`Take ${(-n).toLocaleString()} tokens from ${user.email}?`)) return;
		void run('credit', () => api.adjustCredit(user.id, n, note.trim()), n > 0 ? `Gave ${n.toLocaleString()} tokens.` : `Took ${(-n).toLocaleString()} tokens.`).then(() => {
			if (!error) {
				tokens = null;
				note = '';
			}
		});
	}

	function saveCap(e: SubmitEvent) {
		e.preventDefault();
		const value = capMode === 'default' ? null : capMode === 'none' ? 0 : Math.trunc(capTokens ?? 0);
		if (capMode === 'custom' && !(value && value > 0)) {
			error = 'Enter a cap of at least 1 token, or pick no cap.';
			return;
		}
		void run('cap', () => api.setDailyCap(user.id, value), 'Daily cap saved.');
	}

	function downstreamEmails(rootID: string): string[] {
		const seen = new Set<string>([rootID]);
		const queue: string[] = [rootID];
		const out: string[] = [];
		while (queue.length > 0) {
			const cur = queue.shift()!;
			for (const u of users) {
				if (u.is_admin && u.admin_granted_by === cur && !seen.has(u.id)) {
					seen.add(u.id);
					out.push(u.email);
					queue.push(u.id);
				}
			}
		}
		return out;
	}

	function grantAdmin() {
		if (!confirm(`Grant backoffice access to ${user.email}? They will be able to change server settings and grant access to others under them.`)) return;
		void run('admin', () => api.grantAdmin(user.id), 'Granted admin access.');
	}

	function revokeAdmin() {
		const downstream = downstreamEmails(user.id);
		const prompt =
			downstream.length > 0
				? `Remove backoffice access from ${user.email}? This will also remove access from ${downstream.length} downstream ${downstream.length === 1 ? 'admin' : 'admins'}: ${downstream.join(', ')}.`
				: `Remove backoffice access from ${user.email}?`;
		if (!confirm(prompt)) return;
		void run(
			'admin',
			() => api.revokeAdmin(user.id),
			(res) =>
				res.revoked.length > 1
					? `Removed admin access from ${res.revoked.length} accounts.`
					: 'Removed admin access.'
		);
	}
</script>

<div class="manage">
	<form onsubmit={adjust}>
		<h4>Give or take tokens</h4>
		<p class="hint">1,000 tokens = $1. Use a minus sign to take. Shows as an adjustment in their history.</p>
		<div class="line">
			<label class="field">
				Tokens
				<input type="number" step="1" required bind:value={tokens} placeholder="e.g. 20000" />
			</label>
			<label class="field grow">
				Note (for the audit trail)
				<input required maxlength="200" bind:value={note} placeholder="e.g. Hackathon demo account" />
			</label>
			<button class="btn primary" disabled={busy !== '' || !tokens || !note.trim()}>
				{busy === 'credit' ? 'Saving…' : (tokens ?? 0) < 0 ? 'Take' : 'Give'}
			</button>
		</div>
	</form>

	<form onsubmit={saveCap}>
		<h4>Daily cap</h4>
		<p class="hint">How many tokens they can use per UTC day. Now {user.daily_cap_tokens ? user.daily_cap_tokens.toLocaleString() : 'no cap'}.</p>
		<div class="line">
			<label class="field">
				Cap
				<select bind:value={capMode}>
					<option value="default">Server default</option>
					<option value="custom">Custom</option>
					<option value="none">No cap</option>
				</select>
			</label>
			{#if capMode === 'custom'}
				<label class="field">
					Tokens per day
					<input type="number" min="1" step="1" required bind:value={capTokens} />
				</label>
			{/if}
			<button class="btn" disabled={busy !== ''}>{busy === 'cap' ? 'Saving…' : 'Save cap'}</button>
		</div>
	</form>

	<div class="block">
		<h4>Backoffice access</h4>
		{#if user.is_admin}
			{#if !user.admin_granted_by}
				<p class="hint">Root admin (granted directly in the database).</p>
			{:else}
				<p class="hint">
					Granted by {user.admin_granted_by === selfID ? 'you' : (user.admin_granted_by_email || 'admin')}{#if user.admin_granted_at} on {grantedOn(user.admin_granted_at)}{/if}.
				</p>
				{#if user.admin_chain.length > 0}
					<p class="hint chain">Chain: {[...user.admin_chain, user.email].join(' → ')}</p>
				{/if}
			{/if}

			{#if user.can_revoke_admin}
				{#if user.downstream_admins > 0}
					<p class="hint">
						Revoking their access also removes {user.downstream_admins} downstream {user.downstream_admins === 1 ? 'admin' : 'admins'} granted through them.
					</p>
				{/if}
				<div class="line">
					<button type="button" class="btn danger" disabled={busy !== ''} onclick={revokeAdmin}>
						{busy === 'admin' ? 'Revoking…' : 'Revoke admin access'}
					</button>
				</div>
			{:else if user.is_self}
				<p class="hint">You cannot remove your own admin access.</p>
			{:else if user.is_chain_ancestor}
				<p class="hint">Higher in your admin chain — you cannot revoke their access.</p>
			{:else if !user.admin_granted_by}
				<p class="hint">Root admin access can only be removed in the database.</p>
			{:else}
				<p class="hint">Granted outside your chain — only an admin above them in their chain can revoke their access.</p>
			{/if}
		{:else}
			<p class="hint">
				Give this account backoffice access under your chain. They can manage models, providers,
				payments and users, and grant access to others. You can revoke them (and anyone they grant)
				at any time; they cannot revoke you or anyone above you.
			</p>
			<div class="line">
				<button type="button" class="btn" disabled={busy !== ''} onclick={grantAdmin}>
					{busy === 'admin' ? 'Granting…' : 'Grant admin access'}
				</button>
			</div>
		{/if}
	</div>

	{#if error}<p class="msg bad" role="alert">{error}</p>{:else if done}<p class="msg ok" role="status">{done}</p>{/if}
</div>

<style>
	.manage {
		display: grid;
		gap: 1rem;
		padding: 0.75rem 0 1rem;
		white-space: normal;
	}
	form,
	.block {
		display: grid;
		gap: 0.375rem;
	}
	h4 {
		margin: 0;
		font-size: 0.9375rem;
		font-weight: 700;
	}
	.hint {
		margin: 0;
		font-size: 0.8125rem;
		color: var(--muted);
	}
	.chain {
		overflow-wrap: anywhere;
	}
	.line {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 0.75rem;
	}
	.field input,
	.field select {
		width: 100%;
	}
	.field {
		min-width: 9rem;
	}
	.grow {
		flex: 1;
		min-width: 14rem;
	}
	.msg {
		margin: 0;
		font-size: 0.875rem;
		font-weight: 600;
	}
	.bad {
		color: var(--line-red);
	}
	.ok {
		color: var(--line-green);
	}
</style>
