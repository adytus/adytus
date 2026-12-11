<script lang="ts">
	import { onMount } from 'svelte';
	import type { ConsoleProps } from './main.ts';
	import { href, root } from './navigation.ts';
	import Overview from './Overview.svelte';
	import Users from './Users.svelte';
	import UserDetail from './UserDetail.svelte';
	import Models from './Models.svelte';
	import Payments from './Payments.svelte';
	import NearPayments from './NearPayments.svelte';
	import Vouchers from './Vouchers.svelte';
	import Campaigns from './Campaigns.svelte';

	let { location, email, billingDisabled, navigate, checkAccess }: ConsoleProps = $props();
	let offered = $state<Record<string, string[]>>({});
	let navOpen = $state(false);
	let menuButton: HTMLButtonElement;

	const groups = [
		{ name: 'Workspace', items: [{ path: '', label: 'Overview', mark: '▦' }, { path: 'users', label: 'Users', mark: '◎' }, { path: 'campaigns', label: 'Campaigns', mark: '⚑' }] },
		{ name: 'Platform', items: [{ path: 'models', label: 'Models', mark: '◇' }, { path: 'providers', label: 'Providers', mark: '▤' }] },
		{ name: 'Billing', items: [{ path: 'payments', label: 'Payments', mark: '▱' }, { path: 'vouchers', label: 'Vouchers', mark: '◇' }] }
	];

	const parts = $derived($location.pathname.slice(root.length).split('/').filter(Boolean).map((part) => {
		try { return decodeURIComponent(part); } catch { return part; }
	}));
	const section = $derived(parts[0] ?? '');
	const sub = $derived(parts.slice(1));
	const query = $derived($location.searchParams);
	const payment = $derived(sub.join('/'));
	const valid = $derived(
		(section === '' && sub.length === 0) ||
		(section === 'users' && sub.length <= 1) ||
		(section === 'campaigns' && sub.length === 0) ||
		section === 'models' ||
		(section === 'providers' && sub.length === 0) ||
		(section === 'payments' && ['', 'base', 'near', 'near/settings'].includes(payment)) ||
		(section === 'vouchers' && (sub.length === 0 || sub.join('/') === 'new'))
	);
	const title = $derived.by(() => {
		if (!valid) return 'Page not found';
		if (section === 'users' && sub.length) return 'Account details';
		if (section === 'models') {
			if (sub[0] === 'catalog') return 'Model catalog';
			if (sub[0] === 'new') return 'Add model';
			if (sub[0] === 'edit') return 'Edit model';
		}
		return groups.flatMap((group) => group.items).find((item) => item.path === section)?.label ?? 'Overview';
	});
	$effect(() => { void $location.pathname; navOpen = false; });

	onMount(() => {
		window.addEventListener('backoffice:check-access', checkAccess);
		return () => window.removeEventListener('backoffice:check-access', checkAccess);
	});

	function closeNav() {
		navOpen = false;
		menuButton?.focus();
	}
</script>

<svelte:window onkeydown={(e) => { if (e.key === 'Escape' && navOpen) closeNav(); }} />

<div class="backoffice-console">
	<a class="skip" href="#console-main">Skip to content</a>
	<aside class="rail" id="console-nav" class:open={navOpen}>
		<a class="brand" href={href()}><span aria-hidden="true">A</span><div><strong>Adytus</strong><small>Backoffice</small></div></a>
		<nav aria-label="Backoffice navigation">
			{#each groups as group}
				<div class="nav-group">
					<p>{group.name}</p>
					{#each group.items as item}
						<a href={href(item.path ? '/' + item.path : '')} aria-current={section === item.path ? 'page' : undefined} onclick={() => { navOpen = false; }}>
							<span aria-hidden="true">{item.mark}</span>{item.label}
						</a>
					{/each}
				</div>
			{/each}
		</nav>
		<a class="rail-return" href="/chat">← Back to chat</a>
	</aside>

	<div class="workspace">
		<header class="console-top">
			<div class="console-inline">
				<button type="button" class="btn menu-toggle" bind:this={menuButton} aria-expanded={navOpen} aria-controls="console-nav" onclick={() => { navOpen = !navOpen; }}>{navOpen ? 'Close menu' : 'Menu'}</button>
				<h1>{title}</h1>
			</div>
			<span class="console-identity" title={email}>{email}</span>
		</header>

		<main class="console-content" id="console-main" tabindex="-1">
			{#if valid && billingDisabled && (section === '' || section === 'users')}
				<p class="console-panel coverage">Billing is disabled. Usage reports include existing ledger activity only. Unbilled inference is not recorded.</p>
			{/if}
			{#if !valid}
				<p class="console-panel">This backoffice page does not exist. <a href={href()}>Go to Overview</a></p>
			{:else if section === ''}
				<Overview {query} {navigate} />
			{:else if section === 'users'}
				{#if sub[0]}
					{#key sub[0]}<UserDetail id={sub[0]} {query} {navigate} />{/key}
				{:else}
					<Users {query} {navigate} />
				{/if}
			{:else if section === 'campaigns'}
				<Campaigns {query} {navigate} />
			{:else if section === 'models'}
				<Models {sub} {navigate} {offered} />
			{:else if section === 'providers'}
				<Models {sub} providers {navigate} {offered} />
			{:else if section === 'payments'}
				<nav class="console-tabs" aria-label="Payment sections">
					<a href={href('/payments')} aria-current={payment === '' || payment === 'base' ? 'page' : undefined}>Base</a>
					<a href={href('/payments/near')} aria-current={payment === 'near' ? 'page' : undefined}>NEAR</a>
					<a href={href('/payments/near/settings')} aria-current={payment === 'near/settings' ? 'page' : undefined}>NEAR settings</a>
				</nav>
				<section class="console-panel">
					{#if payment === '' || payment === 'base'}<Payments />{:else}<NearPayments settings={payment === 'near/settings'} />{/if}
				</section>
			{:else if section === 'vouchers'}
				<Vouchers creating={sub[0] === 'new'} {navigate} />
			{/if}
		</main>
	</div>
</div>

<style>
	.backoffice-console {
		--bo-accent: light-dark(#3d57b9, #a8b8ff);
		--bo-on-accent: light-dark(#fff, #172044);
		--bo-accent-soft: light-dark(#e9edfc, #252e51);
		--black: light-dark(#f4f6fa, #131622);
		--surface: light-dark(#fff, #1c2030);
		--surface-2: light-dark(#edf0f7, #262c40);
		--paper: light-dark(#182238, #edf1fb);
		--muted: light-dark(#536079, #aab6cf);
		--text-soft: var(--muted);
		--rule: light-dark(#dce3ef, #364059);
		--headline: var(--paper);
		--on-action: var(--bo-on-accent);
		--action: var(--bo-accent);
		--teal: var(--bo-accent);
		background: var(--black);
		color: var(--paper);
		display: grid;
		grid-template-columns: 14rem minmax(0, 1fr);
		min-height: 100dvh;
		font: 400 .875rem/1.5 var(--font);
	}
	.skip { position: fixed; top: .75rem; left: .75rem; z-index: 4; padding: .5rem; background: var(--surface); transform: translateY(-200%); }
	.skip:focus { transform: none; }
	.rail { position: sticky; top: 0; height: 100dvh; display: flex; flex-direction: column; gap: 1.8rem; padding: 1.35rem .9rem; border-right: 1px solid var(--rule); background: var(--surface); overflow: auto; }
	.brand { display: flex; align-items: center; gap: .75rem; text-decoration: none; padding: 0 .4rem; }
	.brand > span { border-radius: .65rem; width: 2.35rem; height: 2.35rem; display: grid; place-items: center; background: var(--bo-accent); color: var(--bo-on-accent); font-size: 1.2rem; font-weight: 800; }
	.brand strong { display: block; font-size: 1.05rem; line-height: 1.2; }
	.brand small { color: var(--muted); }
	.nav-group { margin-bottom: 1.25rem; display: grid; gap: .15rem; }
	.nav-group p { margin: 0 0 .15rem .55rem; font-size: .7rem; font-weight: 700; text-transform: uppercase; letter-spacing: .075em; color: var(--muted); }
	.nav-group a, .rail-return { color: var(--paper); padding: .45rem .55rem; text-decoration: none; border-radius: .4rem; font-weight: 650; }
	.nav-group a { display: flex; gap: .7rem; align-items: center; }
	.nav-group a span { width: 1.1rem; text-align: center; color: var(--muted); }
	.nav-group a:hover, .rail-return:hover { background: var(--surface-2); }
	.nav-group a[aria-current='page'] { background: var(--bo-accent-soft); color: var(--bo-accent); }
	.nav-group a[aria-current='page'] span { color: inherit; }
	.rail-return { margin-top: auto; }
	.workspace { min-width: 0; }
	.console-top { display: flex; justify-content: space-between; gap: 1rem; align-items: center; padding: .95rem clamp(1rem, 3.5vw, 3rem); min-height: 4.4rem; border-bottom: 1px solid var(--rule); background: var(--surface); }
	h1 { font-size: clamp(1.2rem, 2.6vw, 1.65rem); letter-spacing: -.025em; margin: 0; line-height: 1.2; }
	.console-identity { color: var(--muted); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; max-width: 42%; }
	.console-content { max-width: 105rem; margin-inline: auto; padding: clamp(1rem, 3.5vw, 3rem); display: grid; gap: 1rem; }
	.backoffice-console :global(.menu-toggle) { display: none; }
	.coverage { margin: 0; border-left: 3px solid var(--line-yellow) !important; }

	.backoffice-console :global(.console-panel) { min-width: 0; background: var(--surface); border: 1px solid var(--rule); border-radius: .7rem; padding: 1.15rem; }
	.backoffice-console :global(.console-panel > :first-child) { margin-top: 0; }
	.backoffice-console :global(.console-panel > :last-child) { margin-bottom: 0; }
	.backoffice-console :global(h2) { color: var(--paper); font-size: 1.08rem; margin: 0; font-weight: 750; letter-spacing: -.015em; }
	.backoffice-console :global(.console-muted) { color: var(--muted); margin: 0; }
	.backoffice-console :global(.console-row) { display: flex; align-items: center; justify-content: space-between; gap: .7rem 1rem; flex-wrap: wrap; }
	.backoffice-console :global(.console-inline), .backoffice-console :global(.console-toolbar) { display: flex; flex-wrap: wrap; gap: .55rem; align-items: center; }
	.backoffice-console :global(.console-toolbar) { align-items: end; gap: .75rem; margin-bottom: .85rem; }
	.backoffice-console :global(.console-toolbar form) { align-items: end; }
	.backoffice-console :global(.console-select) { display: grid; gap: .22rem; color: var(--muted); font-size: .77rem; font-weight: 650; max-width: 100%; }
	.backoffice-console :global(input:not([type='checkbox'], [type='radio'], [type='color'])),
	.backoffice-console :global(select), .backoffice-console :global(textarea) {
		color: var(--paper); background: var(--surface); border: 1px solid var(--rule); border-radius: .38rem;
		min-height: 2.15rem; max-width: 100%; padding: .32rem .6rem; font: 400 .85rem var(--font);
	}
	.backoffice-console :global(.btn) {
		display: inline-flex; align-items: center; justify-content: center; color: var(--paper); text-decoration: none;
		border: 1px solid var(--rule); border-radius: .4rem; background: var(--surface); min-height: 2.15rem;
		padding: .32rem .62rem; font: 650 .8rem var(--font); cursor: pointer;
	}
	.backoffice-console :global(.btn:not(:disabled):hover) { background: var(--surface-2); }
	.backoffice-console :global(.btn.primary) { background: var(--bo-accent); color: var(--bo-on-accent); border-color: var(--bo-accent); }
	.backoffice-console :global(.btn.primary:not(:disabled):hover) { background: color-mix(in srgb, var(--bo-accent) 88%, var(--paper)); }
	.backoffice-console :global(.btn.danger) { color: var(--line-red); }
	.backoffice-console :global(.btn:disabled) { cursor: not-allowed; }
	.backoffice-console :global(.console-metrics), .backoffice-console :global(.console-columns) { display: grid; grid-template-columns: repeat(12, minmax(0, 1fr)); gap: 1rem; align-items: stretch; }
	.backoffice-console :global(.console-metric) { grid-column: span 3; display: flex; flex-direction: column; gap: .35rem; }
	.backoffice-console :global(.console-metric > span), .backoffice-console :global(.console-metric > small) { color: var(--muted); font-weight: 600; }
	.backoffice-console :global(.console-metric > strong) { font-size: clamp(1.2rem, 2.4vw, 2rem); letter-spacing: -.035em; line-height: 1.2; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
	.backoffice-console :global(.metric-link) { text-decoration: none; border-color: var(--bo-accent); background: var(--bo-accent-soft); }
	.backoffice-console :global(.metric-link:hover > span) { text-decoration: underline; }
	.backoffice-console :global(.console-columns > :first-child) { grid-column: span 7; }
	.backoffice-console :global(.console-columns > :nth-child(2)) { grid-column: span 5; }
	.backoffice-console :global(.console-method) { color: var(--muted); }
	.backoffice-console :global(.console-method summary) { cursor: pointer; width: fit-content; }
	.backoffice-console :global(.console-table) { overflow: auto; margin-top: .65rem; }
	.backoffice-console :global(.console-table table) { width: 100%; border-collapse: collapse; font-size: .84rem; text-align: left; }
	.backoffice-console :global(.console-table th), .backoffice-console :global(.console-table td) { padding: .62rem .6rem; border-bottom: 1px solid var(--rule); }
	.backoffice-console :global(.console-table thead) { background: var(--surface-2); color: var(--muted); }
	.backoffice-console :global(.console-table th[scope='col']) { font-size: .75rem; white-space: nowrap; }
	.backoffice-console :global(.console-table th[scope='row']) { font-weight: 650; overflow-wrap: anywhere; min-width: 8rem; }
	.backoffice-console :global(.console-table tbody tr:hover) { background: var(--black); }
	.backoffice-console :global(.console-table .num) { text-align: right; font-variant-numeric: tabular-nums; white-space: nowrap; }
	.backoffice-console :global(.console-status) { color: var(--muted); background: var(--surface-2); border-radius: 999px; display: inline-block; padding: .15rem .55rem; font-size: .74rem; font-weight: 650; white-space: nowrap; }
	.backoffice-console :global(.console-status.accent) { background: var(--bo-accent-soft); color: var(--bo-accent); }
	.backoffice-console :global(.console-table a), .backoffice-console :global(.console-back) { color: var(--bo-accent); text-underline-offset: .2em; }
	.backoffice-console :global(.console-back) { width: fit-content; font-weight: 650; }
	.backoffice-console :global(.console-tabs) { display: flex; flex-wrap: wrap; gap: .25rem .6rem; border-bottom: 1px solid var(--rule); }
	.backoffice-console :global(.console-tabs a) { color: var(--muted); text-decoration: none; font-weight: 680; padding: .5rem .75rem; border-bottom: 2px solid transparent; }
	.backoffice-console :global(.console-tabs a[aria-current='page']) { color: var(--bo-accent); border-color: var(--bo-accent); }
	.backoffice-console :global(.console-pagination) { display: flex; justify-content: space-between; align-items: center; gap: .65rem; flex-wrap: wrap; margin-top: .8rem; color: var(--muted); }
	.backoffice-console :global(.console-notice) { color: var(--muted); }
	.backoffice-console :global(.console-notice p) { margin: 0 0 .6rem; }

	@media (max-width: 1070px) {
		.backoffice-console :global(.console-columns > :first-child), .backoffice-console :global(.console-columns > :nth-child(2)) { grid-column: 1 / -1; }
	}
	@media (max-width: 760px) {
		.backoffice-console { grid-template-columns: minmax(0, 1fr); }
		.console-top { position: sticky; top: 0; z-index: 2; min-height: 3.8rem; }
		.backoffice-console :global(.menu-toggle) { display: inline-flex; }
		.rail { display: none; position: fixed; top: 3.8rem; z-index: 3; height: calc(100dvh - 3.8rem); width: min(16rem, 85vw); box-shadow: 0 12px 40px #141b3340; }
		.rail.open { display: flex; }
		.backoffice-console :global(.console-metric) { grid-column: span 6; }
	}
	@media (max-width: 350px) {
		.backoffice-console :global(.console-metric) { grid-column: 1 / -1; }
	}
</style>
