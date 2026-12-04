<script lang="ts">
	import {
		api,
		ApiError,
		bytes,
		tokenCount,
		type Balance,
		type OrgDetail,
		type OrgFileItem,
		type OrgInvite,
		type OrgLedgerEntry,
		type OrgMember,
		type OrgOIDCStatus,
		type OrgRole,
		type TemplateItem
	} from '#lib/api.ts';
	import { app } from '#lib/state.svelte.ts';
	import Alert from '#lib/components/Alert.svelte';

	let error = $state('');
	let notice = $state('');
	let busy = $state(false);

	// Create org form
	let newOrgName = $state('');
	let newOrgSlug = $state('');

	// Active org detail state
	let detail = $state<OrgDetail | null>(null);
	let members = $state<OrgMember[]>([]);
	let invites = $state<OrgInvite[]>([]);
	let orgFiles = $state<OrgFileItem[]>([]);
	let templates = $state<TemplateItem[]>([]);
	let billing = $state<{ balance: Balance; entries: OrgLedgerEntry[] } | null>(null);
	let oidc = $state<OrgOIDCStatus | null>(null);

	// Org settings form
	let policyText = $state('');
	let dailyCapUSD = $state('');

	// Invite form
	let inviteEmail = $state('');
	let inviteRole = $state<OrgRole>('member');
	let lastInviteURL = $state('');

	// Template form
	let tplName = $state('');
	let tplDesc = $state('');
	let tplInstructions = $state('');
	let tplFileIDs = $state<string[]>([]);

	// Org funding form
	let fundUSD = $state('25');
	let fundNote = $state('');

	// OIDC form
	let oidcIssuer = $state('');
	let oidcClientID = $state('');
	let oidcSecret = $state('');
	let oidcScopes = $state('openid email profile');
	let oidcEnabled = $state(false);
	let oidcEnforced = $state(false);

	const activeOrgID = $derived(app.activeOrgID);
	const isOwner = $derived(detail?.role === 'owner');
	const isManager = $derived(detail?.role === 'owner' || detail?.role === 'admin');

	async function loadActive() {
		error = '';
		const oid = app.activeOrgID;
		if (!oid) {
			detail = null;
			members = [];
			invites = [];
			orgFiles = [];
			billing = null;
			oidc = null;
			templates = (await api.templates(null).catch(() => ({ templates: [] }))).templates;
			return;
		}
		try {
			const [res, filesRes, tplRes] = await Promise.all([
				api.org(oid),
				api.orgFiles(oid),
				api.templates(oid)
			]);
			detail = res.org;
			members = res.members;
			invites = res.invites ?? [];
			orgFiles = filesRes.files;
			templates = tplRes.templates;
			policyText = res.org.policy ?? '';
			dailyCapUSD = res.org.daily_cap_micros != null ? String(res.org.daily_cap_micros / 1_000_000) : '';

			if (res.org.role === 'owner' || res.org.role === 'admin') {
				billing = await api.orgBilling(oid).catch(() => null);
			} else {
				billing = null;
			}
			if (res.org.role === 'owner') {
				const o = await api.orgOIDC(oid).catch(() => null);
				oidc = o;
				if (o?.configured) {
					oidcIssuer = o.issuer_url ?? '';
					oidcClientID = o.client_id ?? '';
					oidcScopes = o.scopes ?? 'openid email profile';
					oidcEnabled = Boolean(o.enabled);
					oidcEnforced = Boolean(o.enforced);
					oidcSecret = '';
				}
			} else {
				oidc = null;
			}
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Could not load organization.';
		}
	}

	$effect(() => {
		void activeOrgID;
		void loadActive();
	});

	async function createOrg(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		notice = '';
		busy = true;
		try {
			const { org } = await api.createOrg(newOrgName, newOrgSlug || undefined);
			newOrgName = '';
			newOrgSlug = '';
			await app.refreshOrgs();
			await app.selectWorkspace(org.id);
			notice = `Created organization "${org.name}".`;
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Could not create organization.';
		} finally {
			busy = false;
		}
	}

	async function saveOrgSettings(e: SubmitEvent) {
		e.preventDefault();
		if (!detail) return;
		error = '';
		notice = '';
		busy = true;
		try {
			const cap = dailyCapUSD.trim() === '' ? 0 : Math.round(Number(dailyCapUSD) * 1_000_000);
			await api.updateOrg(detail.id, { policy: policyText, daily_cap_micros: cap });
			notice = 'Organization policy and quota saved.';
			await loadActive();
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Could not save organization settings.';
		} finally {
			busy = false;
		}
	}

	async function sendInvite(e: SubmitEvent) {
		e.preventDefault();
		if (!detail) return;
		error = '';
		notice = '';
		lastInviteURL = '';
		busy = true;
		try {
			const r = await api.createOrgInvite(detail.id, inviteEmail, inviteRole);
			inviteEmail = '';
			lastInviteURL = `${location.origin}${r.invite_path}`;
			notice = 'Invitation queued in outbox. Copy and share the single-use link below.';
			await loadActive();
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Could not create invite.';
		} finally {
			busy = false;
		}
	}

	async function revokeInvite(id: string) {
		if (!detail) return;
		try {
			await api.revokeOrgInvite(detail.id, id);
			await loadActive();
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Could not revoke invite.';
		}
	}

	async function changeRole(userID: string, role: OrgRole) {
		if (!detail) return;
		try {
			await api.updateOrgMember(detail.id, userID, role);
			await loadActive();
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Could not update role.';
		}
	}

	async function removeMember(userID: string) {
		if (!detail) return;
		try {
			await api.removeOrgMember(detail.id, userID);
			await app.refreshOrgs();
			await loadActive();
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Could not remove member.';
		}
	}

	async function uploadSharedFile(e: Event) {
		const input = e.currentTarget as HTMLInputElement;
		const file = input.files?.[0];
		input.value = '';
		if (!file || !detail) return;
		error = '';
		busy = true;
		try {
			await api.uploadOrgFile(detail.id, file);
			notice = `Encrypted and shared "${file.name}".`;
			await loadActive();
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Upload failed.';
		} finally {
			busy = false;
		}
	}

	async function deleteSharedFile(fileID: string) {
		if (!detail) return;
		try {
			await api.deleteOrgFile(detail.id, fileID);
			await loadActive();
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Could not delete file.';
		}
	}

	function toggleTplFile(id: string) {
		if (tplFileIDs.includes(id)) tplFileIDs = tplFileIDs.filter((x) => x !== id);
		else tplFileIDs = [...tplFileIDs, id];
	}

	async function saveTemplate(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		notice = '';
		busy = true;
		try {
			await api.createTemplate({
				org_id: detail?.id ?? null,
				name: tplName,
				description: tplDesc || undefined,
				instructions: tplInstructions,
				file_ids: tplFileIDs
			});
			tplName = '';
			tplDesc = '';
			tplInstructions = '';
			tplFileIDs = [];
			notice = 'Encrypted template saved.';
			await app.refreshTemplates();
			await loadActive();
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Could not save template.';
		} finally {
			busy = false;
		}
	}

	async function deleteTemplate(id: string) {
		try {
			await api.deleteTemplate(id);
			await app.refreshTemplates();
			await loadActive();
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Could not delete template.';
		}
	}

	async function fundOrg(e: SubmitEvent) {
		e.preventDefault();
		if (!detail) return;
		error = '';
		busy = true;
		try {
			const micros = Math.round(Number(fundUSD) * 1_000_000);
			await api.fundOrgBilling(detail.id, micros, fundNote || undefined);
			fundNote = '';
			notice = 'Organization wallet funded.';
			await loadActive();
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Could not fund wallet.';
		} finally {
			busy = false;
		}
	}

	async function saveOIDC(e: SubmitEvent) {
		e.preventDefault();
		if (!detail) return;
		error = '';
		busy = true;
		try {
			await api.saveOrgOIDC(detail.id, {
				issuer_url: oidcIssuer,
				client_id: oidcClientID,
				client_secret: oidcSecret || undefined,
				scopes: oidcScopes,
				enabled: oidcEnabled,
				enforced: oidcEnforced
			});
			oidcSecret = '';
			notice = 'Company OIDC SSO settings saved.';
			await loadActive();
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Could not save SSO settings.';
		} finally {
			busy = false;
		}
	}
</script>

<div class="page">
	<header>
		<h1>{detail ? detail.name : 'Organizations & Templates'}</h1>
		<p class="muted">
			{#if detail}
				Workspace slug: <code>{detail.slug}</code> / Role: <strong>{detail.role}</strong> / Key v{detail.key_version}
			{:else}
				Create an organization for shared encrypted files, PowerPoint templates, shared quotas, and Company SSO—or
				manage your personal templates below.
			{/if}
		</p>
	</header>

	{#if error}<Alert title="Action failed" ondismiss={() => (error = '')}><p>{error}</p></Alert>{/if}
	{#if notice}<Alert title="Updated" ondismiss={() => (notice = '')}><p>{notice}</p></Alert>{/if}

	<section>
		<h2>Create organization</h2>
		<form class="row-form" onsubmit={createOrg}>
			<input type="text" placeholder="Organization name (e.g. Acme Corp)" required bind:value={newOrgName} />
			<input type="text" placeholder="Slug (optional)" bind:value={newOrgSlug} />
			<button class="btn primary" disabled={busy}>Create</button>
		</form>
	</section>

	{#if detail}
		{#if isOwner}
			<section>
				<h2>Organization policy &amp; UTC daily cap</h2>
				<form class="stack" onsubmit={saveOrgSettings}>
					<label>
						Org-wide system policy (encrypted with org key, injected first on org chats)
						<textarea rows="3" bind:value={policyText} placeholder="e.g. Always follow Acme brand guidelines and never include internal pricing in client decks."></textarea>
					</label>
					<label>
						Daily spending cap (USD, 0 for unlimited)
						<input type="number" min="0" step="0.5" bind:value={dailyCapUSD} />
					</label>
					<button class="btn primary" disabled={busy}>Save policy &amp; cap</button>
				</form>
			</section>
		{/if}

		<section>
			<h2>Members &amp; Invitations</h2>
			<ul class="list">
				{#each members as m (m.user_id)}
					<li class="item">
						<span><strong>{m.email}</strong> <span class="tag">{m.role}</span></span>
						<div class="actions">
							{#if isManager}
								<select
									value={m.role}
									onchange={(e) => changeRole(m.user_id, e.currentTarget.value as OrgRole)}
								>
									<option value="member">Member</option>
									<option value="admin">Admin</option>
									{#if isOwner}<option value="owner">Owner</option>{/if}
								</select>
								<button type="button" class="quiet" onclick={() => removeMember(m.user_id)}>Remove</button>
							{/if}
						</div>
					</li>
				{/each}
			</ul>

			{#if isManager}
				<form class="row-form" onsubmit={sendInvite}>
					<input type="email" placeholder="teammate@company.com" required bind:value={inviteEmail} />
					<select bind:value={inviteRole}>
						<option value="member">Member</option>
						<option value="admin">Admin</option>
						{#if isOwner}<option value="owner">Owner</option>{/if}
					</select>
					<button class="btn primary" disabled={busy}>Create invite</button>
				</form>
				{#if lastInviteURL}
					<div class="invite-box">
						<p class="muted">Single-use 7-day link (also queued in database outbox):</p>
						<code>{lastInviteURL}</code>
					</div>
				{/if}
				{#if invites.length > 0}
					<ul class="list">
						{#each invites as inv (inv.id)}
							<li class="item">
								<span>{inv.email} ({inv.role}) — {inv.redeemed_at ? 'Redeemed' : inv.revoked_at ? 'Revoked' : 'Pending'}</span>
								{#if !inv.redeemed_at && !inv.revoked_at}
									<button type="button" class="quiet" onclick={() => revokeInvite(inv.id)}>Revoke</button>
								{/if}
							</li>
						{/each}
					</ul>
				{/if}
			{/if}
		</section>

		<section>
			<h2>Shared encrypted files</h2>
			<p class="muted">Encrypted with this organization's server-wrapped key. Attach any .pptx or spreadsheet to a template below.</p>
			<label class="btn upload-btn">
				Upload shared file
				<input type="file" hidden onchange={uploadSharedFile} />
			</label>
			<ul class="list">
				{#each orgFiles as f (f.id)}
					<li class="item">
						<a href={api.orgFileURL(detail.id, f.id)} download={f.name}>{f.name} ({bytes(f.size)})</a>
						<button type="button" class="quiet" onclick={() => deleteSharedFile(f.id)}>Delete</button>
					</li>
				{:else}
					<li class="muted">No shared files uploaded yet.</li>
				{/each}
			</ul>
		</section>

		{#if billing}
			<section>
				<h2>Organization prepaid wallet</h2>
				<p>
					Available: <strong>{tokenCount(billing.balance.available_tokens)} tokens</strong> /
					Spent today (UTC): <strong>{tokenCount(billing.balance.spent_today_tokens)}</strong>
				</p>
				{#if isOwner}
					<form class="row-form" onsubmit={fundOrg}>
						<input type="number" min="1" step="1" bind:value={fundUSD} placeholder="USD" />
						<input type="text" bind:value={fundNote} placeholder="Note (e.g. Q4 budget)" />
						<button class="btn primary" disabled={busy}>Add org credits</button>
					</form>
				{/if}
			</section>
		{/if}

		{#if isOwner}
			<section>
				<h2>Company OIDC SSO</h2>
				<p class="muted">
					Employees signing in with OIDC land directly in this organization workspace without needing a personal vault
					passphrase.
				</p>
				<form class="stack" onsubmit={saveOIDC}>
					<label>
						Issuer URL (https://...)
						<input type="url" required placeholder="https://accounts.google.com" bind:value={oidcIssuer} />
					</label>
					<label>
						Client ID
						<input type="text" required bind:value={oidcClientID} />
					</label>
					<label>
						Client Secret {oidc?.has_secret ? '(saved; leave blank to keep)' : '(optional for public PKCE)'}
						<input type="password" bind:value={oidcSecret} />
					</label>
					<label>
						Scopes
						<input type="text" bind:value={oidcScopes} />
					</label>
					<div class="checks">
						<label><input type="checkbox" bind:checked={oidcEnabled} /> Enable OIDC login</label>
						<label><input type="checkbox" bind:checked={oidcEnforced} /> Require OIDC for org members</label>
					</div>
					<button class="btn primary" disabled={busy}>Save SSO configuration</button>
				</form>
			</section>
		{/if}
	{/if}

	<section>
		<h2>{detail ? `${detail.name} templates` : 'Personal templates'}</h2>
		<p class="muted">
			Encrypted instructions and referenced files (such as corporate .pptx decks) mounted automatically into Pyodide at
			<code>/work/in/</code> when selected in chat.
		</p>
		{#if !detail || isManager}
			<form class="stack" onsubmit={saveTemplate}>
				<input type="text" required placeholder="Template name (e.g. Executive PowerPoint)" bind:value={tplName} />
				<input type="text" placeholder="Short description (optional)" bind:value={tplDesc} />
				<textarea
					rows="3"
					required
					placeholder="Instructions (e.g. When asked to build a presentation, open the mounted template .pptx in /work/in and preserve its slide masters.)"
					bind:value={tplInstructions}
				></textarea>
				{#if detail && orgFiles.length > 0}
					<div class="file-checks">
						<p class="muted">Mount shared org files with this template:</p>
						{#each orgFiles as f (f.id)}
							<label>
								<input
									type="checkbox"
									checked={tplFileIDs.includes(f.id)}
									onchange={() => toggleTplFile(f.id)}
								/>
								{f.name}
							</label>
						{/each}
					</div>
				{/if}
				<button class="btn primary" disabled={busy}>Save template</button>
			</form>
		{/if}
		<ul class="list">
			{#each templates as t (t.id)}
				<li class="item">
					<div>
						<strong>{t.name}</strong>
						{#if t.description}<p class="muted">{t.description}</p>{/if}
						<p class="muted">{t.instructions}</p>
					</div>
					{#if !detail || isManager}
						<button type="button" class="quiet" onclick={() => deleteTemplate(t.id)}>Delete</button>
					{/if}
				</li>
			{:else}
				<li class="muted">No templates yet.</li>
			{/each}
		</ul>
	</section>
</div>

<style>
	.page {
		max-width: 56rem;
		margin: 0 auto;
		padding: 2rem 1.5rem 4rem;
		display: grid;
		gap: 2rem;
	}
	header h1 {
		margin: 0 0 0.25rem;
	}
	section {
		border-top: 1px solid var(--rule);
		padding-top: 1.5rem;
		display: grid;
		gap: 0.875rem;
	}
	h2 {
		margin: 0;
		font-size: 1.125rem;
	}
	.muted {
		margin: 0;
		color: var(--muted);
		font-size: 0.875rem;
	}
	.row-form {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
		align-items: center;
	}
	.stack {
		display: grid;
		gap: 0.75rem;
	}
	label {
		display: grid;
		gap: 0.25rem;
		font-size: 0.875rem;
		font-weight: 600;
	}
	input[type='text'],
	input[type='email'],
	input[type='url'],
	input[type='password'],
	input[type='number'],
	textarea,
	select {
		font: inherit;
		padding: 0.5rem 0.65rem;
		border-radius: 6px;
		border: 1px solid var(--rule);
		background: var(--surface);
		color: var(--paper);
	}
	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: 0.5rem;
	}
	.item {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 1rem;
		padding: 0.65rem 0.75rem;
		border: 1px solid var(--rule);
		border-radius: 8px;
		background: var(--surface);
	}
	.item a {
		color: var(--paper);
		font-weight: 600;
	}
	.actions {
		display: flex;
		align-items: center;
		gap: 0.5rem;
	}
	.tag {
		font-size: 0.75rem;
		padding: 0.1rem 0.45rem;
		border-radius: 999px;
		border: 1px solid var(--rule);
		color: var(--muted);
		text-transform: uppercase;
	}
	.invite-box {
		padding: 0.75rem;
		border: 1px solid var(--line-green);
		border-radius: 8px;
		background: var(--surface);
		display: grid;
		gap: 0.35rem;
		word-break: break-all;
	}
	.upload-btn {
		justify-self: start;
		cursor: pointer;
	}
	.checks,
	.file-checks {
		display: flex;
		flex-wrap: wrap;
		gap: 0.75rem 1.25rem;
	}
	.checks label,
	.file-checks label {
		display: inline-flex;
		align-items: center;
		gap: 0.4rem;
		font-weight: 500;
	}
	.quiet {
		font: inherit;
		font-size: 0.8125rem;
		background: none;
		border: 1px solid var(--rule);
		border-radius: 6px;
		color: var(--muted);
		padding: 0.25rem 0.6rem;
		cursor: pointer;
	}
</style>
