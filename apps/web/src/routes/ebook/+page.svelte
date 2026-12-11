<script lang="ts">
	import { onMount, tick } from 'svelte';
	import Wordmark from '#lib/components/Wordmark.svelte';
	import cover from '#lib/assets/ebook-cover.webp';

	const copy = {
		en: {
			kicker: 'Free Adytus ebook', title: 'The 2027 Security Playbook',
			subtitle: 'Protecting client secrets from shadow AI, AI hackers and quantum computers.',
			intro: 'A practical guide for teams that handle sensitive client data. Spot everyday risks and build a 30-day plan to reduce them.',
			form: 'Get the free ebook', delivery: 'We’ll email you the link to download the PDF.',
			name: 'First name', email: 'Work email', industry: 'Industry', team: 'Team size',
			concern: 'Biggest concern', optional: 'Optional', choose: 'Select an option',
			consent: 'Send me security tips and adytus updates.', privacy: 'Privacy policy',
			submit: 'Email me the ebook', sending: 'Submitting…', success: 'Check your inbox',
			sent: 'Look for an email from Adytus with your download link. Check your spam folder if it takes a few minutes.',
			error: 'We couldn’t submit your request. Please try again.',
			unavailable: 'Ebook signup is temporarily unavailable. Please try again later.',
			invalid: 'Please check your work email and the required fields.',
			limited: 'Too many requests. Please wait a minute and try again.',
			industries: ['Law', 'Accounting', 'Finance', 'HR', 'Agency', 'Other'],
			concerns: ['Staff using AI', 'Hackers and ransomware', 'Quantum', 'Client compliance']
		},
		ja: {
			kicker: 'Adytusの無料電子書籍', title: '2027年版セキュリティ・プレイブック',
			subtitle: 'シャドーAI、AIを使う攻撃者、量子コンピューターから顧客の機密情報を守る。',
			intro: '顧客の機密情報を扱うチームのための実践ガイドです。日常業務のリスクを見つけ、対策のための30日間の計画を立てましょう。',
			form: '無料で入手する', delivery: 'PDF（英語版）のダウンロードリンクをメールでお送りします。',
			name: '名', email: '勤務先のメールアドレス', industry: '業種', team: 'チームの人数',
			concern: '最も気になること', optional: '任意', choose: '選択してください',
			consent: 'セキュリティのヒントとadytusからのお知らせを受け取る。', privacy: 'プライバシーポリシー',
			submit: '電子書籍をメールで受け取る', sending: '送信中…', success: '受信トレイをご確認ください',
			sent: 'Adytusからダウンロードリンクをお送りします。数分経っても届かない場合は、迷惑メールフォルダをご確認ください。',
			error: '送信できませんでした。もう一度お試しください。',
			unavailable: '現在お申し込みを一時停止しています。時間をおいてお試しください。',
			invalid: '勤務先メールアドレスと必須項目をご確認ください。',
			limited: 'リクエストが多すぎます。1分ほど待ってから再度お試しください。',
			industries: ['法律', '会計', '金融', '人事', '代理店', 'その他'],
			concerns: ['従業員のAI利用', 'ハッカーとランサムウェア', '量子コンピューター', '顧客のコンプライアンス']
		}
	};

	type Language = keyof typeof copy;
	const industries = ['law', 'accounting', 'finance', 'hr', 'agency', 'other'];
	const teams = [['1-5', '1–5'], ['6-20', '6–20'], ['21-50', '21–50'], ['51-200', '51–200'], ['200+', '200+']];
	const concerns = ['staff-ai', 'ransomware', 'quantum', 'client-compliance'];

	let language = $state<Language>('en');
	let t = $derived(copy[language]);
	let submitting = $state(false);
	let submitted = $state(false);
	let error = $state<'error' | 'unavailable' | 'invalid' | 'limited'>();
	let confirmation: HTMLElement | undefined = $state();

	onMount(() => {
		const preferred = new URLSearchParams(location.search).get('lang');
		if (preferred === 'ja' || (preferred !== 'en' && /^ja(?:-|$)/i.test(navigator.language))) {
			language = 'ja';
		}
	});

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		if (submitting) return;
		const form = new FormData(event.currentTarget as HTMLFormElement);
		const query = new URLSearchParams(location.search);
		submitting = true;
		error = undefined;
		try {
			const response = await fetch('/api/ebook/signup', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					firstName: form.get('firstName'), email: form.get('email'), industry: form.get('industry'),
					teamSize: form.get('teamSize'), concern: form.get('concern'), consent: form.has('consent'),
					language, utmSource: (query.get('utm_source') ?? '').slice(0, 160),
					utmCampaign: (query.get('utm_campaign') ?? '').slice(0, 160)
				})
			});
			switch (response.status) {
				case 202:
					submitted = true;
					await tick();
					confirmation?.focus();
					break;
				case 400: error = 'invalid'; break;
				case 429: error = 'limited'; break;
				case 404:
				case 503: error = 'unavailable'; break;
				default: error = 'error';
			}
		} catch {
			error = 'error';
		} finally {
			submitting = false;
		}
	}
</script>

<svelte:head>
	<title>{t.title} | Adytus</title>
	<meta name="description" content={t.subtitle} />
	<meta property="og:title" content="The 2027 Security Playbook | Adytus" />
	<meta property="og:description" content={copy.en.subtitle} />
	<meta property="og:image" content="https://adytus.ai{cover}" />
	<link rel="canonical" href="https://adytus.ai/ebook" />
</svelte:head>

<div class="campaign" lang={language}>
	<header class="masthead">
		<a class="brand" href="/" aria-label="Adytus"><Wordmark size={1.55} /></a>
		<div class="languages" aria-label={language === 'en' ? 'Language' : '言語'}>
			<button type="button" lang="en" aria-pressed={language === 'en'} onclick={() => language = 'en'}>English</button>
			<button type="button" lang="ja" aria-pressed={language === 'ja'} onclick={() => language = 'ja'}>日本語</button>
		</div>
	</header>

	<main class="layout">
		<div class="intro">
			<p class="kicker">{t.kicker}</p>
			<h1>{t.title}</h1>
			<p class="subtitle">{t.subtitle}</p>
			<p class="summary">{t.intro}</p>
		</div>

		<figure class="preview">
			<img src={cover} width="630" height="422" alt={language === 'en' ? 'The ebook cover and table of contents' : '電子書籍の表紙と目次'} />
		</figure>

		<section class="panel" aria-labelledby="form-title">
			{#if submitted}
				<h2 id="form-title" tabindex="-1" bind:this={confirmation}>{t.success}</h2>
				<p class="helper" role="status">{t.sent}</p>
			{:else}
				<h2 id="form-title">{t.form}</h2>
				<p class="helper">{t.delivery}</p>
				<form method="post" onsubmit={submit}>
					<div class="fields">
						<label class="control">{t.name}
							<input name="firstName" autocomplete="given-name" required maxlength="80" />
						</label>
						<label class="control">{t.email}
							<input name="email" type="email" autocomplete="email" required maxlength="254" />
						</label>
						<label class="control">{t.industry}
							<select name="industry" required>
								<option value="" disabled selected>{t.choose}</option>
								{#each industries as value, index (value)}
									<option {value}>{t.industries[index]}</option>
								{/each}
							</select>
						</label>
						<label class="control">{t.team}
							<select name="teamSize" required>
								<option value="" disabled selected>{t.choose}</option>
								{#each teams as [value, label] (value)}
									<option {value}>{label}</option>
								{/each}
							</select>
						</label>
						<label class="control wide"><span>{t.concern} <small>{t.optional}</small></span>
							<select name="concern">
								<option value="" selected>{t.choose}</option>
								{#each concerns as value, index (value)}
									<option {value}>{t.concerns[index]}</option>
								{/each}
							</select>
						</label>
					</div>
					<div class="preferences">
						<label class="consent"><input name="consent" type="checkbox" /> <span>{t.consent}</span></label>
						<a href="/api/ebook/privacy" target="_blank" rel="external noopener noreferrer">{t.privacy}</a>
					</div>
					{#if error}<p class="feedback" role="alert">{t[error]}</p>{/if}
					<button class="submit" type="submit" disabled={submitting}>
						{submitting ? t.sending : t.submit}<span aria-hidden="true">→</span>
					</button>
				</form>
			{/if}
		</section>
	</main>
</div>

<style>
	@font-face {
		font-family: 'Barlow Condensed';
		src: url('../../lib/assets/barlow-condensed-bold-latin.woff2') format('woff2');
		font-weight: 700;
		font-display: swap;
	}
	.campaign {
		--ink: #143532;
		--muted: #4c5c55;
		--border: #c9d1c6;
		min-height: 100svh;
		color: var(--ink);
		color-scheme: light;
		background: radial-gradient(ellipse at 5% 88%, #dae5d8, transparent 55%), #f1f1e9;
	}
	.masthead, .layout { width: min(1120px, calc(100% - 64px)); margin-inline: auto; }
	.masthead {
		min-height: 80px;
		display: flex;
		align-items: center;
		justify-content: space-between;
		border-bottom: 1px solid var(--border);
	}
	.brand { display: inline-flex; }
	.languages {
		padding: 3px;
		display: flex;
		gap: 3px;
		border: 1px solid var(--border);
		border-radius: 100px;
	}
	.languages button {
		padding: .4rem .7rem;
		border: 0;
		border-radius: 100px;
		background: transparent;
		color: inherit;
		font: inherit;
		font-size: .81rem;
		cursor: pointer;
	}
	.languages button[aria-pressed='true'] { background: #143b36; color: white; }
	.layout {
		display: grid;
		grid-template-columns: minmax(0, 1fr) minmax(340px, .86fr);
		grid-template-areas: 'intro form' 'preview form';
		align-items: start;
		column-gap: clamp(2rem, 6vw, 5rem);
		row-gap: 1.85rem;
		padding-block: clamp(2.25rem, 6vw, 4.75rem) 4rem;
	}
	.intro { grid-area: intro; }
	.kicker {
		margin: 0 0 .9rem;
		font-size: .77rem;
		font-weight: 800;
		letter-spacing: .13em;
		text-transform: uppercase;
	}
	h1 {
		max-width: 9ch;
		margin: 0;
		font: 700 clamp(3.3rem, 7.5vw, 6.75rem)/.88 'Barlow Condensed', var(--font);
		letter-spacing: -.025em;
	}
	.campaign[lang='ja'] h1 { max-width: none; font: 800 clamp(2.45rem, 4.9vw, 4.6rem)/1.11 var(--font); }
	.subtitle { max-width: 36ch; margin: 1.2rem 0 .65rem; font-size: clamp(1.12rem, 2vw, 1.4rem); font-weight: 650; line-height: 1.34; }
	.summary, .helper { color: var(--muted); line-height: 1.52; }
	.summary { max-width: 46ch; margin: 0; }
	.preview {
		grid-area: preview;
		margin: 0;
		width: min(100%, 455px);
		padding: clamp(.8rem, 2vw, 1.5rem);
		background: #1b453e;
		border-radius: 8px;
	}
	.preview img { display: block; width: 100%; height: auto; border-radius: 2px; box-shadow: 0 8px 20px #092d25a0; }
	.panel {
		grid-area: form;
		background: #fcfcf7;
		border: 1px solid var(--border);
		border-radius: 14px;
		padding: clamp(1.25rem, 3vw, 2.35rem);
		box-shadow: 0 20px 48px #173d2d12;
	}
	h2 { margin: 0; font-size: clamp(1.65rem, 3vw, 2.3rem); line-height: 1.13; letter-spacing: -.04em; }
	.helper { margin: .6rem 0 1.6rem; }
	.fields { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: .95rem; }
	.control { display: grid; align-content: end; gap: .36rem; font-weight: 650; font-size: .89rem; }
	.wide { grid-column: 1 / -1; }
	small { margin-inline-start: .26rem; color: var(--muted); font-size: .76rem; font-weight: 500; }
	.control input, select {
		width: 100%;
		min-height: 46px;
		padding: .6rem .7rem;
		border: 1px solid #aab8ab;
		border-radius: 5px;
		background: #fff;
		color: inherit;
		font: 400 1rem var(--font);
	}
	.preferences { margin-block: 1.25rem; font-size: .875rem; }
	.consent { display: flex; gap: .55rem; align-items: start; line-height: 1.4; }
	.consent input { flex: none; width: 1rem; height: 1rem; margin: .12rem 0 0; accent-color: #164840; }
	.preferences a { display: inline-block; margin: .45rem 0 0 1.55rem; color: #31584e; text-underline-offset: .18em; }
	.feedback { font-size: .875rem; color: #982c22; }
	.submit {
		width: 100%;
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
		padding: .85rem 1.15rem;
		border: 0;
		border-radius: 5px;
		background: #164840;
		color: white;
		font: 700 1rem var(--font);
		cursor: pointer;
	}
	.submit:hover { background: #0d352e; }
	.submit:disabled { opacity: .7; cursor: progress; }
	.submit span { font-size: 1.3rem; }
	@media (max-width: 740px) {
		.masthead, .layout { width: min(490px, calc(100% - 36px)); }
		.masthead { min-height: 65px; }
		.layout { grid-template: 'intro' auto 'form' auto 'preview' auto / minmax(0, 1fr); }
	}
	@media (max-width: 365px) {
		.fields { grid-template-columns: minmax(0, 1fr); }
	}
</style>
