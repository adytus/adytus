<script lang="ts">
	import { onDestroy } from 'svelte';
	import { api, type Voucher, type VoucherList } from './api.ts';
	import { count, href, usd, utcTime } from './navigation.ts';
	import type { ConsoleProps } from './main.ts';
	import PageState from './PageState.svelte';

	let { creating, navigate }: { creating: boolean; navigate: ConsoleProps['navigate'] } = $props();
	let data = $state<VoucherList>();
	let busy = $state(false);
	let error = $state('');
	let code = $state('');
	let percent = $state(50);
	let expires = $state('');
	let search = $state('');
	let status = $state('');
	let now = $state(Date.now());
	let disposed = false;
	onDestroy(() => { disposed = true; });
	function voucherStatus(voucher: Voucher) {
		if (voucher.ended_at) return 'Ended';
		return new Date(voucher.expires_at).getTime() > now ? 'Active' : 'Expired';
	}
	const rows = $derived((data?.vouchers ?? []).filter((voucher) =>
		(!status || voucherStatus(voucher) === status) && voucher.code.toLowerCase().includes(search.trim().toLowerCase())
	));

	async function run(fn: () => Promise<VoucherList>) {
		busy = true;
		error = '';
		try {
			data = await fn();
			now = Date.now();
			return true;
		} catch (err) {
			error = (err as Error).message;
			return false;
		} finally {
			busy = false;
		}
	}
	$effect(() => {
		void run(api.vouchers);
		const timer = setInterval(() => { now = Date.now(); }, 15_000);
		return () => clearInterval(timer);
	});

	async function create(e: SubmitEvent) {
		e.preventDefault();
		const done = await run(() => api.createVoucher(code, percent, new Date(expires).toISOString()));
		if (done) {
			code = '';
			percent = 50;
			expires = '';
			if (!disposed && creating) await navigate(href('/vouchers'));
		}
	}

	function end(voucher: Voucher) {
		if (confirm(`End ${voucher.code} now? Payments already on their way keep the discount for 30 minutes.`)) {
			void run(() => api.endVoucher(voucher.id));
		}
	}
</script>

{#if error && data}<div class="console-panel console-notice" role="alert">{error}</div>{/if}
<PageState loading={!data} error={data ? '' : error} retry={() => void run(api.vouchers)}>
	{#if data}
		{#if !data.enabled}
			<p class="console-panel console-notice">Vouchers apply to crypto top-ups. Enable a voucher-compatible payment method to manage them.</p>
		{:else if creating}
			<a class="console-back" href={href('/vouchers')}>← Vouchers</a>
			<section class="console-panel">
				<h2>New voucher</h2>
				<form class="console-toolbar" onsubmit={create}>
					<label class="console-select">Code<input required minlength="3" maxlength="32" pattern="[A-Za-z0-9_\-]+" spellcheck="false" placeholder="LAUNCH50" bind:value={code} /></label>
					<label class="console-select">Percent off<input required type="number" min="1" max="90" step="1" bind:value={percent} /></label>
					<label class="console-select">Expires (local time)<input required type="datetime-local" bind:value={expires} /></label>
					<button class="btn primary" disabled={busy}>{busy ? 'Creating…' : 'Create voucher'}</button>
				</form>
			</section>
		{:else}
			<div class="console-row"><p class="console-muted">Manage public discounts on crypto top-ups.</p><a class="btn primary" href={href('/vouchers/new')}>Create voucher</a></div>
			<section class="console-panel" aria-label="Voucher codes">
				<div class="console-toolbar">
					<label class="console-select">Code<input type="search" placeholder="Search vouchers" bind:value={search} /></label>
					<label class="console-select">Status<select bind:value={status}><option value="">All statuses</option><option>Active</option><option>Ended</option><option>Expired</option></select></label>
				</div>
				{#if rows.length === 0}<p class="console-muted">No matching vouchers.</p>{:else}
					<div class="console-table">
						<table>
							<thead><tr><th scope="col">Code</th><th scope="col">Status</th><th scope="col" class="num">Discount</th><th scope="col">Expires (UTC)</th><th scope="col" class="num">Top-ups</th><th scope="col" class="num">Paid</th><th scope="col" class="num">Bonus given</th><th scope="col">Actions</th></tr></thead>
							<tbody>{#each rows as voucher (voucher.id)}
								{@const statusText = voucherStatus(voucher)}
								<tr>
									<th scope="row"><code>{voucher.code}</code></th><td><span class="console-status" class:accent={statusText === 'Active'}>{statusText}</span></td>
									<td class="num">{voucher.percent}%</td><td>{utcTime(voucher.expires_at)}</td><td class="num">{count(voucher.uses)}</td><td class="num">{usd(voucher.paid_micros)}</td><td class="num">{usd(voucher.bonus_micros)}</td>
									<td>{#if statusText === 'Active'}<button class="btn danger" disabled={busy} onclick={() => end(voucher)}>End now</button>{/if}</td>
								</tr>
							{/each}</tbody>
						</table>
					</div>
				{/if}
			</section>
		{/if}
	{/if}
</PageState>
