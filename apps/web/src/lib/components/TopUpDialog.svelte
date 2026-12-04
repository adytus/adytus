<script lang="ts">
	import qrcode from 'qrcode-generator';
	import {
		api,
		ApiError,
		tokenCount,
		usd,
		type CryptoInfo,
		type CryptoQuote,
		type CryptoVoucher,
		type NearInfo,
		type NearQuote
	} from '#lib/api.ts';
	import { app } from '#lib/state.svelte.ts';
	import Alert from '#lib/components/Alert.svelte';

	// Add tokens: pick an amount and a currency, then pay on Base or NEAR. The
	// page watches for the payment and closes the loop when it is credited.
	const PRESETS = [10, 25, 50, 100];
	const MAX_USD = 10_000;

	let dialog = $state<HTMLDialogElement>();
	// Base and NEAR are switched on separately; either may be off.
	let info = $state<CryptoInfo | null>(null);
	let near = $state<NearInfo | null>(null);
	let loadError = $state(false);

	let stage = $state<'choose' | 'pay' | 'done'>('choose');
	let preset = $state<number | 'custom'>(25);
	let custom = $state('');
	type Asset = 'usdc' | 'eth' | 'near' | 'near-usdc';
	let asset = $state<Asset>('usdc');
	let quote = $state<CryptoQuote | null>(null);
	let nearQuote = $state<NearQuote | null>(null);
	let busy = $state(false);
	let error = $state('');
	let copied = $state('');
	let added = $state(0);
	let now = $state(Date.now());
	let voucher = $state<CryptoVoucher | null>(null);
	let code = $state('');
	let voucherBusy = $state(false);
	let voucherError = $state('');

	// Deposits seen at the last poll, to spot a new credit.
	let known: Set<string> | null = null;

	const options = $derived.by(() => {
		const o: Asset[] = [];
		if (info?.enabled) o.push('usdc', 'eth');
		if (near?.enabled) {
			o.push('near');
			if (near.usdc) o.push('near-usdc');
		}
		return o;
	});
	const enabled = $derived(options.length > 0);
	const onNear = $derived(asset === 'near' || asset === 'near-usdc');
	// Pricing is locked for the volatile coins only.
	const quoted = $derived(asset === 'eth' || asset === 'near');
	const activeQuote = $derived(asset === 'eth' ? quote : asset === 'near' ? nearQuote : null);
	const chainMin = $derived((onNear ? near?.min_micros : info?.min_micros) ?? 0);
	const deposits = $derived(
		[...(info?.deposits ?? []), ...(near?.deposits ?? [])].sort((a, b) => b.created_at.localeCompare(a.created_at))
	);

	// Keep the picked currency one the server offers.
	$effect(() => {
		if (options.length > 0 && !options.includes(asset)) asset = options[0];
	});

	const dollars = $derived(preset === 'custom' ? Number(custom) : preset);
	const micros = $derived(Math.round(dollars * 1_000_000));
	// The amount picked is the list price; a voucher lowers what is actually sent.
	const payMicros = $derived(voucher ? Math.ceil((micros * (100 - voucher.percent)) / 100) : micros);
	const minMicros = $derived(voucher ? Math.ceil((chainMin * 100) / (100 - voucher.percent)) : chainMin);
	const validAmount = $derived(Number.isFinite(micros) && micros >= minMicros && micros <= MAX_USD * 1_000_000);
	const tokens = $derived(validAmount ? Math.floor(micros / 1000) : 0);

	$effect(() => {
		if (!dialog) return;
		if (app.topUp && !dialog.open) {
			reset();
			dialog.showModal();
		} else if (!app.topUp && dialog.open) {
			dialog.close();
		}
	});

	function reset() {
		stage = 'choose';
		quote = null;
		nearQuote = null;
		error = '';
		voucherError = '';
		added = 0;
		known = null;
		loadError = false;
	}

	async function load() {
		try {
			const [b, n] = await Promise.allSettled([api.cryptoInfo(), api.nearInfo()]);
			if (b.status === 'rejected' && n.status === 'rejected') throw b.reason;
			// A chain that didn't answer keeps its last good state.
			const r = b.status === 'fulfilled' ? b.value : info;
			const nr = n.status === 'fulfilled' ? n.value : near;
			const all = [...(r?.deposits ?? []), ...(nr?.deposits ?? [])];
			const fresh = known ? all.filter((d) => d.status === 'credited' && !known!.has(d.id)) : [];
			known = new Set(all.map((d) => d.id));
			info = r;
			near = nr;
			// The price on the pay screen stays put; a late payment gets a grace period.
			if (stage !== 'pay') voucher = r?.voucher ?? nr?.voucher ?? null;
			loadError = false;
			if (fresh.length > 0) {
				added = fresh.reduce((n, d) => n + d.credit_tokens, 0);
				stage = 'done';
				await app.refreshBalance();
			}
		} catch {
			// A failed poll keeps the last good state; only a first load shows the error.
			if (!info && !near) loadError = true;
		}
	}

	// Poll only while the dialog is open.
	$effect(() => {
		if (!app.topUp) return;
		load();
		const poll = setInterval(() => {
			if (!document.hidden) load();
		}, 8_000);
		const tick = setInterval(() => (now = Date.now()), 1000);
		return () => {
			clearInterval(poll);
			clearInterval(tick);
		};
	});

	async function next(e?: SubmitEvent) {
		e?.preventDefault();
		if (!validAmount || !enabled) return;
		error = '';
		if (!quoted) {
			stage = 'pay';
			return;
		}
		await getQuote();
	}

	async function getQuote() {
		busy = true;
		error = '';
		try {
			if (asset === 'near') nearQuote = (await api.nearQuote(payMicros)).quote;
			else quote = (await api.cryptoQuote(payMicros)).quote;
			stage = 'pay';
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Could not get a price. Try again.';
		} finally {
			busy = false;
		}
	}

	async function applyVoucher() {
		if (!code.trim() || voucherBusy) return;
		voucherBusy = true;
		voucherError = '';
		try {
			voucher = (await api.claimVoucher(code)).voucher;
			code = '';
		} catch (err) {
			voucherError = err instanceof ApiError ? err.message : 'Could not apply that code. Try again.';
		} finally {
			voucherBusy = false;
		}
	}

	async function removeVoucher() {
		voucherBusy = true;
		voucherError = '';
		try {
			await api.removeVoucher();
			voucher = null;
		} catch {
			voucherError = 'Could not remove the code. Try again.';
		} finally {
			voucherBusy = false;
		}
	}

	const qrSvg = (text: string) => {
		const q = qrcode(0, 'M');
		q.addData(text);
		q.make();
		return q.createSvgTag({ cellSize: 4, margin: 2, scalable: true });
	};

	const WEI = 10n ** 18n;
	// Rounded up to 6 decimals so the amount shown is never short of the quote.
	const ethText = (wei: string) => {
		const step = 10n ** 12n;
		const w = (BigInt(wei) + step - 1n) / step;
		return `${w / 1_000_000n}.${(w % 1_000_000n).toString().padStart(6, '0')}`;
	};
	const ethExact = (wei: string) => {
		const w = BigInt(wei);
		return `${w / WEI}.${(w % WEI).toString().padStart(18, '0').replace(/0+$/, '') || '0'}`;
	};

	const YOCTO = 10n ** 24n;
	// Rounded up to 5 decimals so the amount shown is never short of the quote.
	const nearText = (yocto: string) => {
		const step = 10n ** 19n;
		const y = (BigInt(yocto) + step - 1n) / step;
		return `${y / 100_000n}.${(y % 100_000n).toString().padStart(5, '0')}`;
	};
	const nearExact = (yocto: string) => {
		const y = BigInt(yocto);
		return `${y / YOCTO}.${(y % YOCTO).toString().padStart(24, '0').replace(/0+$/, '') || '0'}`;
	};

	// near-cli-rs commands; it asks how to sign. A wallet that can call a
	// contract method works just as well with the same arguments.
	const nearCommand = $derived.by(() => {
		if (!near?.enabled || !near.contract || !near.memo) return '';
		const net = near.network ?? 'mainnet';
		if (asset === 'near' && nearQuote) {
			const args = JSON.stringify({ memo: near.memo });
			return `near contract call-function as-transaction ${near.contract} deposit json-args '${args}' prepaid-gas '30.0 Tgas' attached-deposit '${nearExact(nearQuote.amount_yocto)} NEAR' network-config ${net}`;
		}
		if (asset === 'near-usdc' && near.usdc) {
			const args = JSON.stringify({ receiver_id: near.contract, amount: String(payMicros), msg: near.memo });
			return `near contract call-function as-transaction ${near.usdc} ft_transfer_call json-args '${args}' prepaid-gas '100.0 Tgas' attached-deposit '1 yoctoNEAR' network-config ${net}`;
		}
		return '';
	});

	const left = $derived(
		activeQuote ? Math.max(0, Math.floor((new Date(activeQuote.expires_at).getTime() - now) / 1000)) : 0
	);
	const mmss = (s: number) => `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;
	const expired = $derived(quoted && stage === 'pay' && left === 0);

	async function copy(label: string, text: string) {
		try {
			await navigator.clipboard.writeText(text);
			copied = label;
			setTimeout(() => (copied = ''), 1800);
		} catch {
			// Clipboard blocked; the text is selectable on screen.
		}
	}

	const explorer = (chain?: number) => (chain === 84532 ? 'https://sepolia.basescan.org' : 'https://basescan.org');
	const fmtDate = (s: string) =>
		new Date(s).toLocaleString(undefined, { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' });
	const amountText = (d: { asset: string; amount_atomic: string }) =>
		d.asset === 'usdc'
			? `${(Number(d.amount_atomic) / 1e6).toLocaleString(undefined, { maximumFractionDigits: 6 })} USDC`
			: d.asset === 'near'
				? `${nearText(d.amount_atomic)} NEAR`
				: `${ethText(d.amount_atomic)} ETH`;
	const subtitle = $derived(
		info?.enabled && near?.enabled
			? 'Pay with USDC or ETH on Base, or NEAR or USDC on NEAR. $1 buys 1,000 tokens.'
			: near?.enabled
				? `Pay with NEAR${near.usdc ? ' or USDC' : ''} on NEAR. $1 buys 1,000 tokens.`
				: 'Pay with USDC or ETH on Base. $1 buys 1,000 tokens.'
	);
	const assetLabel: Record<Asset, { name: string; note: string }> = {
		usdc: { name: 'USDC', note: 'Base — $1 each' },
		eth: { name: 'ETH', note: 'Base — price locked 15 min' },
		near: { name: 'NEAR', note: 'NEAR — price locked' },
		'near-usdc': { name: 'USDC', note: 'NEAR — $1 each' }
	};

	function onBackdrop(e: MouseEvent) {
		if (e.target === dialog) app.closeTopUp();
	}
</script>

<dialog bind:this={dialog} aria-labelledby="topup-h" onclose={() => app.closeTopUp()} onclick={onBackdrop}>
	<div class="sheet">
		<header>
			<div>
				<h2 id="topup-h">Add tokens</h2>
				<p class="sub">{subtitle}</p>
			</div>
			<button class="x" type="button" aria-label="Close" onclick={() => app.closeTopUp()}>×</button>
		</header>

		{#if loadError}
			<Alert title="Payments are unavailable">
				<p>The server didn't answer. Close this and try again in a moment.</p>
			</Alert>
		{:else if !info && !near}
			<p class="state">Loading…</p>
		{:else if !enabled}
			<Alert tone="info" title="Crypto payments aren't set up yet">
				<p>This server has no payment address configured, so tokens can't be added right now.</p>
			</Alert>
		{:else if stage === 'done'}
			<div class="done" role="status">
				<span class="check" aria-hidden="true">✓</span>
				<p class="big">{tokenCount(added)} tokens added</p>
				<p class="sub">You have {tokenCount(app.balance?.available_tokens ?? 0)} tokens left.</p>
				<div class="actions">
					<button class="btn primary" type="button" onclick={() => app.closeTopUp()}>Done</button>
					<button class="btn" type="button" onclick={reset}>Add more</button>
				</div>
			</div>
		{:else if stage === 'choose'}
			<form class="choose" onsubmit={next}>
				<fieldset>
					<legend>Amount</legend>
					<div class="chips">
						{#each PRESETS as p (p)}
							<button type="button" class="chip" class:on={preset === p} aria-pressed={preset === p} onclick={() => (preset = p)}>
								${p}
							</button>
						{/each}
						<button type="button" class="chip" class:on={preset === 'custom'} aria-pressed={preset === 'custom'} onclick={() => (preset = 'custom')}>
							Other
						</button>
					</div>
					{#if preset === 'custom'}
						<label class="field">
							<span class="sr-only">Amount in US dollars</span>
							<span class="money">
								<span aria-hidden="true">$</span>
								<input type="number" inputmode="decimal" min={minMicros / 1_000_000} max={MAX_USD} step="any" placeholder="Amount in USD" bind:value={custom} />
							</span>
						</label>
					{/if}
					<div class="totals">
						<p class="total">
							{#if validAmount}
								<strong>{tokenCount(tokens)}</strong> tokens
							{:else}
								Minimum {usd(minMicros, minMicros % 1_000_000 ? 2 : 0)}
							{/if}
						</p>
						{#if voucher}
							<span class="applied">
								<strong>{voucher.code}</strong>
								<button type="button" aria-label="Remove voucher {voucher.code}" disabled={voucherBusy} onclick={removeVoucher}>×</button>
							</span>
						{:else}
							<span class="voucher">
								<input
									aria-label="Voucher code"
									placeholder="Voucher code"
									autocapitalize="characters"
									autocomplete="off"
									spellcheck="false"
									maxlength="32"
									bind:value={code}
									onkeydown={(e) => {
										if (e.key === 'Enter') {
											e.preventDefault();
											applyVoucher();
										}
									}}
								/>
								<button class="btn" type="button" disabled={!code.trim() || voucherBusy} onclick={applyVoucher}>Apply</button>
							</span>
						{/if}
					</div>
					{#if voucher && validAmount}
						<p class="price">
							<s>{usd(micros)}</s>
							<strong>{usd(payMicros)}</strong>
							<span>{voucher.percent}% off</span>
						</p>
					{/if}
					{#if voucherError}<p class="bad" role="alert">{voucherError}</p>{/if}
				</fieldset>

				<fieldset>
					<legend>Pay with</legend>
					<div class="seg" role="radiogroup" aria-label="Currency">
						{#each options as o (o)}
							<button type="button" role="radio" aria-checked={asset === o} class:on={asset === o} onclick={() => (asset = o)}>
								<strong>{assetLabel[o].name}</strong><span>{assetLabel[o].note}</span>
							</button>
						{/each}
					</div>
				</fieldset>

				{#if error}<Alert title="No price yet" ondismiss={() => (error = '')}><p>{error}</p></Alert>{/if}
				<button class="btn primary wide" disabled={!validAmount || busy}>
					{busy ? 'Getting price…' : 'Continue'}
				</button>
			</form>
		{:else}
			<div class="pay">
				<div class="summary">
					<span>{tokenCount(tokens)} tokens</span>
					<button type="button" class="link" onclick={() => (stage = 'choose')}>Change</button>
				</div>

				{#if asset === 'usdc' && info}
					<p class="step">Send <strong>{(payMicros / 1_000_000).toLocaleString(undefined, { maximumFractionDigits: 6 })} USDC</strong> on the <strong>Base</strong> network to:</p>
					<div class="card">
						<div class="qr" aria-hidden="true">{@html qrSvg(info.address!)}</div>
						<div class="where">
							<p class="addr">{info.address}</p>
							<button class="btn" type="button" onclick={() => copy('addr', info!.address!)}>
								{copied === 'addr' ? 'Copied' : 'Copy address'}
							</button>
						</div>
					</div>
					<p class="note">Any amount over {usd(info.min_micros ?? 0, 0)} works, so it needn't match exactly. Other tokens or networks sent here can't be recovered automatically.</p>
				{:else if onNear && near?.contract && near.memo}
					{#if asset === 'near' && nearQuote}
						<p class="step">
							Pay <strong>{nearText(nearQuote.amount_yocto)} NEAR</strong> on <strong>NEAR</strong>{near.network === 'testnet' ? ' testnet' : ''} by calling
							<code>deposit</code> on the contract below with your memo.
						</p>
					{:else if asset === 'near-usdc'}
						<p class="step">
							Send <strong>{(payMicros / 1_000_000).toLocaleString(undefined, { maximumFractionDigits: 6 })} USDC</strong> on <strong>NEAR</strong>{near.network === 'testnet' ? ' testnet' : ''}
							with <code>ft_transfer_call</code> to the contract below, with your memo as the message.
						</p>
					{/if}
					<div class="near-card" class:stale={expired}>
						<div class="kv">
							<span>Contract</span>
							<p class="addr">{near.contract}</p>
							<button class="btn" type="button" onclick={() => copy('contract', near!.contract!)}>{copied === 'contract' ? 'Copied' : 'Copy'}</button>
						</div>
						<div class="kv">
							<span>Your memo</span>
							<p class="addr memo">{near.memo}</p>
							<button class="btn" type="button" onclick={() => copy('memo', near!.memo!)}>{copied === 'memo' ? 'Copied' : 'Copy'}</button>
						</div>
						{#if asset === 'near' && nearQuote}
							<div class="kv">
								<span>Amount</span>
								<p class="addr">{nearExact(nearQuote.amount_yocto)} NEAR</p>
								<button class="btn" type="button" onclick={() => copy('amt', nearExact(nearQuote!.amount_yocto))}>{copied === 'amt' ? 'Copied' : 'Copy'}</button>
							</div>
						{/if}
					</div>
					{#if nearCommand}
						<details class="cli">
							<summary>Pay from the command line</summary>
							<p class="note">With <a href="https://github.com/near/near-cli-rs" target="_blank" rel="noopener noreferrer">near-cli-rs</a>; it asks which account signs.</p>
							<pre>{nearCommand}</pre>
							<button class="btn" type="button" onclick={() => copy('cli', nearCommand)}>{copied === 'cli' ? 'Copied' : 'Copy command'}</button>
						</details>
					{/if}
					{#if asset === 'near' && nearQuote}
						{#if expired}
							<Alert tone="info" title="This price has expired">
								<p>A payment sent now is credited at the current NEAR price instead.</p>
								{#snippet action()}<button class="btn" type="button" disabled={busy} onclick={getQuote}>New price</button>{/snippet}
							</Alert>
						{:else}
							<p class="note">{usd(nearQuote.rate_micros, 4)} per NEAR, held for <strong>{mmss(left)}</strong>. The memo is what credits you, so don't leave it out.</p>
						{/if}
					{:else}
						<p class="note">Any amount over {usd(near.min_micros ?? 0, 0)} works. The memo is what credits you; a payment without it can't be matched automatically.</p>
					{/if}
				{:else if asset === 'eth' && quote && info}
					<p class="step">Send <strong>{ethText(quote.amount_wei)} ETH</strong> on the <strong>Base</strong> network to:</p>
					<div class="card" class:stale={expired}>
						<div class="qr" aria-hidden="true">
							{@html qrSvg(`ethereum:${quote.address}@${info.chain_id}?value=${quote.amount_wei}`)}
						</div>
						<div class="where">
							<p class="addr">{quote.address}</p>
							<div class="row">
								<button class="btn" type="button" onclick={() => copy('addr', quote!.address)}>
									{copied === 'addr' ? 'Copied' : 'Copy address'}
								</button>
								<button class="btn" type="button" onclick={() => copy('amt', ethExact(quote!.amount_wei))}>
									{copied === 'amt' ? 'Copied' : 'Copy amount'}
								</button>
							</div>
						</div>
					</div>
					{#if expired}
						<Alert tone="info" title="This price has expired">
							<p>A payment sent now is credited at the current ETH price instead.</p>
							{#snippet action()}<button class="btn" type="button" disabled={busy} onclick={getQuote}>New price</button>{/snippet}
						</Alert>
					{:else}
						<p class="note">
							{usd(quote.rate_micros, 2)} per ETH, held for <strong>{mmss(left)}</strong>.
						</p>
					{/if}
				{/if}
				{#if error}<Alert title="No price yet" ondismiss={() => (error = '')}><p>{error}</p></Alert>{/if}

				<p class="wait" role="status">
					<span class="pulse" aria-hidden="true"></span>
					{#if onNear}
						Waiting for your payment. Tokens appear a few seconds after it's final on NEAR.
					{:else}
						Waiting for your payment. Tokens appear after {info?.confirmations} confirmations, about {Math.round((info?.confirmations ?? 12) * 2)} seconds.
					{/if}
				</p>
			</div>
		{/if}

		{#if enabled && deposits.length > 0 && stage !== 'done'}
			<details class="history">
				<summary>Recent payments</summary>
				<ul>
					{#each deposits as d (d.id)}
						<li>
							<span>{fmtDate(d.created_at)}</span>
							<span>{amountText(d)}</span>
							<span class:plus={d.status === 'credited'}>
								{d.status === 'credited' ? `+${tokenCount(d.credit_tokens)}` : 'too small'}
							</span>
							{#if d.tx_hash}
								<a href="{explorer(info?.chain_id)}/tx/{d.tx_hash}" target="_blank" rel="noopener noreferrer">View</a>
							{:else}
								<span></span>
							{/if}
						</li>
					{/each}
				</ul>
			</details>
		{/if}
	</div>
</dialog>

<style>
	dialog {
		margin: auto;
		padding: 0;
		border: 1px solid var(--rule);
		border-radius: 20px;
		background: var(--stock);
		color: var(--ink);
		width: min(30rem, calc(100vw - 1.5rem));
		max-height: calc(100dvh - 2rem);
		overflow: auto;
		box-shadow: 0 24px 64px rgb(28 28 28 / 0.25);
	}
	dialog::backdrop {
		background: rgb(28 28 28 / 0.45);
	}
	.sheet {
		display: grid;
		gap: 1.25rem;
		padding: 1.5rem;
	}
	header {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
		gap: 1rem;
	}
	h2 {
		margin: 0;
		font-size: 1.5rem;
		font-weight: 700;
	}
	.sub {
		margin: 0.25rem 0 0;
		color: var(--muted);
		font-size: 0.9375rem;
	}
	.x {
		flex: none;
		width: 2rem;
		height: 2rem;
		border: 0;
		border-radius: 50%;
		background: transparent;
		color: var(--muted);
		font-size: 1.5rem;
		line-height: 1;
		cursor: pointer;
	}
	.x:hover {
		background: var(--surface-2);
		color: var(--ink);
	}
	.state {
		color: var(--muted);
		margin: 0;
	}
	fieldset {
		border: 0;
		margin: 0;
		padding: 0;
		min-width: 0;
		display: grid;
		gap: 0.625rem;
	}
	legend {
		padding: 0;
		margin-bottom: 0.5rem;
		font-size: 0.8125rem;
		font-weight: 600;
		color: var(--muted);
		letter-spacing: 0.04em;
		text-transform: uppercase;
	}
	.choose {
		display: grid;
		gap: 1.25rem;
	}
	.chips {
		display: grid;
		grid-template-columns: repeat(5, 1fr);
		gap: 0.5rem;
	}
	.chip {
		padding: 0.625rem 0;
		border: 1px solid var(--rule);
		border-radius: 12px;
		background: var(--surface);
		color: var(--paper);
		font: inherit;
		font-weight: 600;
		cursor: pointer;
	}
	.chip:hover {
		background: var(--surface-2);
	}
	.chip.on {
		border-color: var(--teal);
		background: var(--mist);
		box-shadow: inset 0 0 0 1px var(--teal);
	}
	.money {
		display: flex;
		align-items: center;
		gap: 0.5rem;
		font-weight: 600;
	}
	.money input {
		flex: 1;
		min-width: 0;
		padding: 0.625rem 0.75rem;
		font: inherit;
	}
	.total {
		margin: 0;
		color: var(--text-soft);
		font-size: 0.9375rem;
	}
	.total strong {
		font-size: 1.375rem;
		color: var(--ink);
		font-variant-numeric: tabular-nums;
	}
	.totals {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: center;
		gap: 0.5rem 0.75rem;
	}
	.voucher {
		display: flex;
		gap: 0.375rem;
		min-width: 0;
	}
	.voucher input {
		width: 8rem;
		min-width: 0;
		padding: 0.5rem 0.625rem;
		font: inherit;
		font-size: 0.875rem;
	}
	.voucher input:not(:placeholder-shown) {
		text-transform: uppercase;
	}
	.applied {
		display: inline-flex;
		align-items: center;
		gap: 0.25rem;
		padding: 0.25rem 0.25rem 0.25rem 0.75rem;
		border: 1px solid var(--teal);
		border-radius: 999px;
		background: var(--mist);
		font-size: 0.875rem;
	}
	.applied button {
		width: 1.5rem;
		height: 1.5rem;
		border: 0;
		border-radius: 50%;
		background: transparent;
		color: var(--text-soft);
		font-size: 1.125rem;
		line-height: 1;
		cursor: pointer;
	}
	.price {
		display: flex;
		align-items: baseline;
		gap: 0.5rem;
		margin: 0;
		font-variant-numeric: tabular-nums;
	}
	.price s {
		color: var(--muted);
	}
	.price strong {
		font-size: 1.125rem;
	}
	.price span {
		font-size: 0.8125rem;
		font-weight: 600;
		color: var(--teal);
	}
	.bad {
		margin: 0;
		font-size: 0.875rem;
		color: var(--line-red);
	}
	.seg {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 0.5rem;
	}
	.seg button {
		display: grid;
		gap: 0.125rem;
		text-align: left;
		padding: 0.75rem 0.875rem;
		border: 1px solid var(--rule);
		border-radius: 12px;
		background: var(--surface);
		color: var(--paper);
		font: inherit;
		cursor: pointer;
	}
	.seg button span {
		font-size: 0.8125rem;
		color: var(--muted);
	}
	.seg button:hover {
		background: var(--surface-2);
	}
	.seg button.on {
		border-color: var(--teal);
		background: var(--mist);
		box-shadow: inset 0 0 0 1px var(--teal);
	}
	.wide {
		width: 100%;
		padding-block: 0.75rem;
	}
	.pay {
		display: grid;
		gap: 1rem;
	}
	.summary {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 0.625rem 0.875rem;
		border-radius: 12px;
		background: var(--surface-2);
		font-weight: 600;
	}
	.link {
		font: inherit;
		font-size: 0.875rem;
		font-weight: 500;
		background: none;
		border: 0;
		padding: 0;
		color: var(--text-soft);
		text-decoration: underline;
		cursor: pointer;
	}
	.step {
		margin: 0;
		line-height: 1.45;
	}
	.card {
		display: grid;
		grid-template-columns: 8.5rem minmax(0, 1fr);
		gap: 1rem;
		align-items: center;
		padding: 0.875rem;
		border: 1px solid var(--rule);
		border-radius: 14px;
	}
	.card.stale {
		opacity: 0.55;
	}
	.qr {
		background: #fff;
		line-height: 0;
	}
	.qr :global(svg) {
		display: block;
		width: 100%;
		height: auto;
	}
	.where {
		display: grid;
		gap: 0.75rem;
		justify-items: start;
		min-width: 0;
	}
	.addr {
		margin: 0;
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.8125rem;
		line-height: 1.4;
		overflow-wrap: anywhere;
		user-select: all;
	}
	.row {
		display: flex;
		flex-wrap: wrap;
		gap: 0.5rem;
	}
	.near-card {
		display: grid;
		gap: 0.625rem;
		padding: 0.875rem;
		border: 1px solid var(--rule);
		border-radius: 14px;
	}
	.near-card.stale {
		opacity: 0.55;
	}
	.kv {
		display: grid;
		grid-template-columns: 5.5rem minmax(0, 1fr) auto;
		gap: 0.75rem;
		align-items: center;
	}
	.kv > span {
		font-size: 0.8125rem;
		color: var(--muted);
	}
	.memo {
		font-size: 1rem;
		font-weight: 700;
		letter-spacing: 0.04em;
	}
	.step code,
	.cli pre {
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.8125rem;
	}
	.cli {
		display: grid;
		gap: 0.5rem;
		font-size: 0.875rem;
	}
	.cli summary {
		cursor: pointer;
		font-weight: 600;
		color: var(--text-soft);
	}
	.cli[open] {
		gap: 0.5rem;
	}
	.cli pre {
		margin: 0.5rem 0;
		padding: 0.625rem 0.75rem;
		border-radius: 10px;
		background: var(--surface-2);
		white-space: pre-wrap;
		overflow-wrap: anywhere;
		user-select: all;
	}
	.note {
		margin: 0;
		font-size: 0.8125rem;
		line-height: 1.45;
		color: var(--muted);
	}
	.wait {
		display: flex;
		gap: 0.625rem;
		align-items: flex-start;
		margin: 0;
		padding-top: 0.875rem;
		border-top: 1px solid var(--rule);
		font-size: 0.875rem;
		line-height: 1.4;
		color: var(--text-soft);
	}
	.pulse {
		flex: none;
		width: 0.625rem;
		height: 0.625rem;
		margin-top: 0.3rem;
		border-radius: 50%;
		background: var(--teal);
		animation: pulse 1.6s ease-in-out infinite;
	}
	@keyframes pulse {
		50% {
			opacity: 0.25;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.pulse {
			animation: none;
		}
	}
	.done {
		display: grid;
		justify-items: center;
		gap: 0.375rem;
		padding: 1rem 0 0.5rem;
		text-align: center;
	}
	.done .sub {
		margin: 0;
	}
	.check {
		display: grid;
		place-items: center;
		width: 3rem;
		height: 3rem;
		border-radius: 50%;
		background: var(--mist);
		color: var(--teal);
		font-size: 1.5rem;
		font-weight: 700;
	}
	.big {
		margin: 0.5rem 0 0;
		font-size: 1.75rem;
		font-weight: 700;
		letter-spacing: -0.02em;
	}
	.actions {
		display: flex;
		gap: 0.5rem;
		margin-top: 1rem;
	}
	.history {
		border-top: 1px solid var(--rule);
		padding-top: 0.875rem;
		font-size: 0.875rem;
	}
	.history summary {
		cursor: pointer;
		font-weight: 600;
		color: var(--text-soft);
	}
	.history ul {
		list-style: none;
		margin: 0.5rem 0 0;
		padding: 0;
		font-variant-numeric: tabular-nums;
	}
	.history li {
		display: grid;
		grid-template-columns: 6.5rem 1fr auto 2.5rem;
		gap: 0.5rem;
		padding: 0.4375rem 0;
		border-bottom: 1px solid var(--rule);
	}
	.plus {
		color: var(--line-green);
		font-weight: 600;
	}
	@media (max-width: 460px) {
		.sheet {
			padding: 1.25rem 1rem;
		}
		.card {
			grid-template-columns: 1fr;
			justify-items: center;
		}
		.qr {
			width: 9rem;
		}
		.where {
			justify-items: stretch;
			width: 100%;
		}
		.history li {
			grid-template-columns: 1fr auto;
		}
		.kv {
			grid-template-columns: minmax(0, 1fr) auto;
		}
		.kv > span {
			grid-column: 1 / -1;
		}
	}
</style>
