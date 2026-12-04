<script lang="ts">
	import { api, ApiError, type SecurityStatus, type Tool } from '#lib/api.ts';
	import { app } from '#lib/state.svelte.ts';
	import { appearance, themes, type Theme } from '#lib/theme.svelte.ts';
	import { RELEASE_NOTES } from '#lib/release.ts';
	import Alert from '#lib/components/Alert.svelte';
	import ModelIcon from '#lib/components/ModelIcon.svelte';

	let tools = $state<Tool[]>([]);
	let loaded = $state(false);
	let error = $state('');
	let saving = $state('');
	let autoTitle = $state(true);
	let security = $state<SecurityStatus | null>(null);
	let securityError = $state('');

	$effect(() => {
		api.settings().then(
			(r) => {
				tools = r.tools;
				autoTitle = r.auto_title;
				loaded = true;
			},
			(err) => (error = err instanceof ApiError ? err.message : 'Settings could not be loaded.')
		);
		api.securityStatus().then(
			(s) => (security = s),
			(err) => (securityError = err instanceof ApiError ? err.message : 'Encryption status unavailable.')
		);
	});

	async function toggle(t: Tool) {
		error = '';
		saving = t.id;
		const want = !t.enabled;
		t.enabled = want; // optimistic; reverted on failure
		try {
			tools = (await api.setTool(t.id, want)).tools;
		} catch (err) {
			t.enabled = !want;
			error = err instanceof ApiError ? err.message : 'The change was not saved.';
		} finally {
			saving = '';
		}
	}

	async function toggleAutoTitle() {
		error = '';
		saving = 'auto_title';
		const want = !autoTitle;
		autoTitle = want; // optimistic; reverted on failure
		try {
			autoTitle = (await api.setAutoTitle(want)).auto_title;
		} catch (err) {
			autoTitle = !want;
			error = err instanceof ApiError ? err.message : 'The change was not saved.';
		} finally {
			saving = '';
		}
	}

	const glyphs: Record<string, { mark: string; line: string }> = {
		calculator: { mark: '=', line: 'var(--line-blue)' },
		web_search: { mark: '?', line: 'var(--line-yellow)' },
		open_page: { mark: '↗', line: 'var(--line-blue)' },
		python: { mark: 'Py', line: 'var(--line-green)' }
	};
	const withTools = $derived(app.models.filter((m) => m.tools));
	const themeOptions = Object.keys(themes) as Theme[];
</script>

<div class="page">
	<header>
		<h1>Settings</h1>
	</header>

	{#if error}
		<Alert title="Settings not saved" ondismiss={() => (error = '')}><p>{error}</p></Alert>
	{/if}

	<section aria-labelledby="encryption-h">
		<div class="sec-head">
			<h2 id="encryption-h">Encryption status</h2>
			<a class="wp-link" href="/whitepaper">Technical whitepaper →</a>
		</div>
		{#if securityError}
			<p class="muted">{securityError}</p>
		{:else if !security}
			<p class="muted">Checking deployment security posture…</p>
		{:else}
			<p class="muted">
				Active cipher: <strong>{security.cipher}</strong> / KDF: <strong>{security.kdf}</strong> /
				Deployment: <code>{security.deployment}</code>
			</p>
			<ul class="sec-grid">
				{#each security.rows as row (row.id)}
					<li class="sec-card">
						<div class="sec-top">
							<span class="sec-label">{row.label}</span>
							<span class="sec-pill {row.state}">
								{row.state === 'attested'
									? 'TEE Attested'
									: row.state === 'local'
										? 'Host Local'
										: row.state === 'protected'
											? 'Encrypted'
											: 'ZDR Routed'}
							</span>
						</div>
						<p class="sec-summary">{row.summary}</p>
						<p class="desc">{row.detail}</p>
						{#if row.evidence}
							<p class="sec-evidence">{row.evidence}</p>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	</section>

	<section aria-labelledby="release-h">
		<h2 id="release-h">{RELEASE_NOTES.title}</h2>
		<p class="muted">{RELEASE_NOTES.summary}</p>
		<ul class="release-list">
			{#each RELEASE_NOTES.highlights as item (item.title)}
				<li><strong>{item.title}.</strong> {item.description}</li>
			{/each}
		</ul>
	</section>

	<section aria-labelledby="appearance-h">
		<h2 id="appearance-h">Appearance</h2>
		<fieldset class="themes" aria-describedby="appearance-desc">
			<legend class="sr-only">Theme</legend>
			{#each themeOptions as theme (theme)}
				<label class="theme-option">
					<span class="theme-preview" data-theme={theme} aria-hidden="true"></span>
					<span class="theme-label">
						<input
							type="radio"
							name="theme"
							value={theme}
							checked={appearance.theme === theme}
							onchange={() => appearance.select(theme)}
						/>
						{themes[theme]}
					</span>
				</label>
			{/each}
		</fieldset>
		<p class="desc" id="appearance-desc">System follows your device appearance. Your choice is saved in this browser.</p>
	</section>

	<section aria-labelledby="chats-h">
		<h2 id="chats-h">Chats</h2>
		{#if loaded}
			<ul class="tools">
				<li class="tool">
					<span class="glyph" style:--line="var(--line-purple)" aria-hidden="true">Aa</span>
					<div class="about">
						<p class="name" id="auto-title">Name chats automatically</p>
						<p class="desc">
							After your first message, the chat's model writes a short title for it. It's charged
							like a tiny reply. Off, a chat is named after the start of your first message.
						</p>
					</div>
					<button
						class="switch"
						role="switch"
						aria-checked={autoTitle}
						aria-labelledby="auto-title"
						disabled={saving === 'auto_title'}
						onclick={toggleAutoTitle}
					>
						<span class="knob"></span>
						<span class="state">{autoTitle ? 'On' : 'Off'}</span>
					</button>
				</li>
			</ul>
		{/if}
	</section>

	<section aria-labelledby="tools-h">
		<h2 id="tools-h">Tools</h2>
		<p class="muted">
			Models that support tools can call these while writing a reply. You'll see each call in the
			chat, and the extra model time is charged like any other reply.
		</p>

		{#if loaded}
			<ul class="tools">
				{#each tools as t (t.id)}
					{@const g = glyphs[t.id] ?? { mark: t.name[0], line: 'var(--line-purple)' }}
					<li class="tool">
						<span class="glyph" style:--line={g.line} aria-hidden="true">{g.mark}</span>
						<div class="about">
							<p class="name" id="tool-{t.id}">{t.name}</p>
							<p class="desc">{t.description}</p>
							{#if t.leaves_server}
								<p class="leaves">Sends requests to external websites.</p>
							{/if}
						</div>
						<button
							class="switch"
							role="switch"
							aria-checked={t.enabled}
							aria-labelledby="tool-{t.id}"
							disabled={saving === t.id}
							onclick={() => toggle(t)}
						>
							<span class="knob"></span>
							<span class="state">{t.enabled ? 'On' : 'Off'}</span>
						</button>
					</li>
				{:else}
					<li class="muted">This server has no tools set up.</li>
				{/each}
			</ul>
		{/if}

		<div class="models">
			<p class="muted">
				{#if withTools.length}
					Tools work with:
				{:else}
					None of the available models can use tools.
				{/if}
			</p>
			<ul>
				{#each withTools as m (m.id)}
					<li><ModelIcon icon={m.icon} size={1.25} />{m.name}</li>
				{/each}
			</ul>
		</div>
	</section>
</div>

<style>
	.page {
		max-width: 48rem;
		margin: 0 auto;
		padding: 2rem 1.5rem 4rem;
		display: grid;
		gap: 2rem;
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
		margin: 0 0 0.5rem;
		font-size: 1.375rem;
		font-weight: 800;
		font-stretch: 85%;
	}
	section {
		display: grid;
		gap: 1rem;
	}
	.themes {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(max(6.75rem, 22%), 1fr));
		gap: 0.625rem;
		min-width: 0;
		margin: 0;
		padding: 0;
		border: 0;
	}
	.theme-option {
		display: grid;
		gap: 0.625rem;
		padding: 0.5rem;
		border: 1px solid var(--rule);
		border-radius: 12px;
		background: var(--surface);
		cursor: pointer;
	}
	.theme-option:hover {
		border-color: var(--stock-dim);
	}
	.theme-option:has(input:checked) {
		border-color: var(--teal);
		background: var(--mist);
	}
	.theme-preview {
		position: relative;
		display: block;
		height: 3.5rem;
		border: 1px solid var(--rule);
		border-radius: 7px;
		background: var(--black);
	}
	.theme-preview::before {
		content: '';
		position: absolute;
		inset: 0.375rem auto 0.375rem 0.375rem;
		width: 22%;
		border-radius: 3px;
		background: var(--surface-2);
	}
	.theme-preview::after {
		content: '';
		position: absolute;
		top: 0.75rem;
		right: 0.5rem;
		width: 38%;
		height: 0.5625rem;
		border-radius: 3px;
		background: var(--teal);
		box-shadow: -0.625rem 0.875rem var(--surface-2);
	}
	.theme-label {
		display: flex;
		align-items: center;
		gap: 0.375rem;
		padding: 0 0.125rem 0.125rem;
		font-size: 0.875rem;
		font-weight: 600;
	}
	.theme-label input {
		margin: 0;
		accent-color: var(--teal);
		cursor: inherit;
	}
	.muted {
		color: var(--muted);
		margin: 0;
		line-height: 1.5;
		max-width: 60ch;
	}
	.tools {
		list-style: none;
		margin: 0;
		padding: 0;
		border-top: 1px solid var(--rule);
	}
	.tool {
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		gap: 1rem;
		align-items: center;
		padding: 1rem 0;
		border-bottom: 1px solid var(--rule);
	}
	.glyph {
		display: grid;
		place-items: center;
		width: 2.5rem;
		height: 2.5rem;
		border-radius: 8px;
		background: var(--line);
		color: var(--on-accent);
		font-weight: 900;
		font-stretch: 80%;
		font-size: 1.125rem;
	}
	.about {
		display: grid;
		gap: 0.25rem;
	}
	.name {
		margin: 0;
		font-weight: 700;
	}
	.desc {
		margin: 0;
		font-size: 0.875rem;
		color: var(--text-soft);
		line-height: 1.45;
	}
	.leaves {
		margin: 0.125rem 0 0;
		font-size: 0.8125rem;
		font-weight: 600;
		color: var(--line-yellow);
	}
	.switch {
		font: inherit;
		display: inline-flex;
		align-items: center;
		gap: 0.5rem;
		background: none;
		border: 0;
		padding: 0.25rem;
		color: var(--muted);
		cursor: pointer;
		font-size: 0.8125rem;
		font-weight: 700;
	}
	.switch:disabled {
		cursor: progress;
	}
	.knob {
		position: relative;
		width: 2.75rem;
		height: 1.5rem;
		border-radius: 999px;
		background: var(--surface-2);
		transition: background 0.15s;
	}
	.knob::after {
		content: '';
		position: absolute;
		top: 0.1875rem;
		left: 0.1875rem;
		width: 1.125rem;
		height: 1.125rem;
		border-radius: 50%;
		background: var(--muted);
		transition: transform 0.15s;
	}
	.switch[aria-checked='true'] {
		color: var(--paper);
	}
	.switch[aria-checked='true'] .knob {
		background: var(--line-green);
	}
	.switch[aria-checked='true'] .knob::after {
		background: var(--black);
		transform: translateX(1.25rem);
	}
	.state {
		width: 1.75rem;
		text-align: left;
	}
	.models ul {
		list-style: none;
		margin: 0.5rem 0 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem 1.25rem;
	}
	.models li {
		display: inline-flex;
		align-items: center;
		gap: 0.5rem;
		font-weight: 600;
		font-size: 0.875rem;
	}
	.sec-head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 1rem;
	}
	.wp-link {
		font-size: 0.8125rem;
		font-weight: 700;
		color: var(--paper);
	}
	.sec-grid {
		list-style: none;
		margin: 0.75rem 0 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(17rem, 1fr));
		gap: 0.75rem;
	}
	.sec-card {
		border: 1px solid var(--rule);
		border-radius: 8px;
		padding: 0.875rem 1rem;
		background: var(--surface);
		display: grid;
		gap: 0.375rem;
		align-content: start;
	}
	.sec-top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
	}
	.sec-label {
		font-size: 0.75rem;
		font-weight: 800;
		text-transform: uppercase;
		letter-spacing: 0.06em;
		color: var(--muted);
	}
	.sec-pill {
		font-size: 0.6875rem;
		font-weight: 700;
		padding: 0.125rem 0.5rem;
		border-radius: 999px;
		border: 1px solid var(--rule);
		color: var(--paper);
	}
	.sec-pill.protected,
	.sec-pill.attested,
	.sec-pill.local {
		border-color: var(--line-green);
		color: var(--line-green);
	}
	.sec-pill.standard {
		border-color: var(--line-yellow);
		color: var(--line-yellow);
	}
	.sec-summary {
		margin: 0;
		font-weight: 700;
		font-size: 0.9375rem;
	}
	.sec-evidence {
		margin: 0.125rem 0 0;
		font-size: 0.75rem;
		color: var(--muted);
		line-height: 1.4;
	}
	.release-list {
		margin: 0.5rem 0 0;
		padding-left: 1.125rem;
		display: grid;
		gap: 0.375rem;
		font-size: 0.875rem;
		color: var(--text-soft);
	}
	@media (max-width: 820px) {
		.page {
			padding: 1.5rem 1rem 3rem;
		}
	}
	@media (max-width: 520px) {
		.tool {
			grid-template-columns: auto minmax(0, 1fr);
		}
		.switch {
			grid-column: 2;
			justify-self: start;
		}
	}
</style>
