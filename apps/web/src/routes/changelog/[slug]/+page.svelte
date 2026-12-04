<script lang="ts">
	import Wordmark from '#lib/components/Wordmark.svelte';
	import Markdown from '#lib/components/Markdown.svelte';
	import SeoHead from '#lib/components/SeoHead.svelte';
	import { SITE_NAME, absoluteUrl, type ChangelogPost } from '#lib/changelog/index.ts';

	interface Props {
		data: {
			post: ChangelogPost;
			newer: ChangelogPost | null;
			older: ChangelogPost | null;
		};
	}

	let { data }: Props = $props();
	let post = $derived(data.post);

	let articleJsonLd = $derived({
		'@context': 'https://schema.org',
		'@type': 'BlogPosting',
		headline: `Adytus ${post.version} — ${post.title}`,
		description: post.description,
		datePublished: post.date,
		dateModified: post.date,
		mainEntityOfPage: {
			'@type': 'WebPage',
			'@id': absoluteUrl(post.path)
		},
		image: post.banner ? [absoluteUrl(post.banner)] : undefined,
		author: {
			'@type': 'Organization',
			name: SITE_NAME,
			url: absoluteUrl('/')
		},
		publisher: {
			'@type': 'Organization',
			name: SITE_NAME,
			url: absoluteUrl('/')
		}
	});
</script>

<SeoHead
	title={`Adytus ${post.version} — ${post.title}`}
	description={post.description}
	path={post.path}
	type="article"
	image={post.banner}
	imageAlt={post.bannerAlt}
	publishedTime={post.date}
	section="Changelog"
	tag={`v${post.version}`}
	jsonLd={articleJsonLd}
/>

<div class="post-page">
	<header class="top">
		<a class="brand" href="/" aria-label="Adytus home"><Wordmark size={1.4} /></a>
		<nav aria-label="Primary">
			<a href="/">Home</a>
			<a href="/changelog">Changelog</a>
			<a href="/whitepaper">Whitepaper</a>
			<a href="/login">Sign in</a>
		</nav>
	</header>

	<main class="article-shell">
		<a class="back" href="/changelog">&lt;- All releases</a>

		<article class="article">
			<header class="article-head">
				<div class="meta-row">
					<span class="ver">v{post.version}</span>
					<span class="sep">//</span>
					<time datetime={post.date}>{post.displayDate}</time>
					<span class="sep">//</span>
					<span>{post.readingMinutes} min read</span>
					<span class="tag">{post.tag}</span>
				</div>
				<h1>{post.title}</h1>
			</header>

			{#if post.banner}
				<figure class="banner">
					<img src={post.banner} alt={post.bannerAlt} />
					<figcaption>FIG // v{post.version}</figcaption>
				</figure>
			{/if}

			<div class="prose">
				<Markdown text={post.markdown} />
			</div>
		</article>

		{#if data.newer || data.older}
			<nav class="pager" aria-label="Adjacent releases">
				{#if data.newer}
					<a class="pager-card" href={data.newer.path}>
						<span class="pager-label">&lt;- Newer release</span>
						<span class="pager-title">v{data.newer.version} — {data.newer.title}</span>
					</a>
				{:else}
					<div></div>
				{/if}

				{#if data.older}
					<a class="pager-card align-right" href={data.older.path}>
						<span class="pager-label">Older release -&gt;</span>
						<span class="pager-title">v{data.older.version} — {data.older.title}</span>
					</a>
				{/if}
			</nav>
		{/if}
	</main>
</div>

<style>
	.post-page {
		--black: #0a0a0a;
		--paper: #b3b3b3;
		--muted: #858585;
		--surface: #141414;
		--surface-2: #1a1a1a;
		--rule: #262626;
		--color-foreground: #b3b3b3;
		--color-muted-foreground: #858585;
		min-height: 100dvh;
		background: #0a0a0a;
		color: #b3b3b3;
		padding: 0 clamp(1.25rem, 4.4vw, 4.5rem) 5rem;
	}
	.top {
		max-width: 52rem;
		margin: 0 auto;
		padding: 1.25rem 0;
		border-bottom: 1px solid #222;
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 1rem;
	}
	.brand {
		color: #dcdcdc;
		text-decoration: none;
	}
	.top nav {
		display: flex;
		gap: 1.25rem;
		font-size: 0.875rem;
		font-weight: 600;
	}
	.top nav a {
		color: #8f8f8f;
		text-decoration: none;
	}
	.top nav a:hover {
		color: #dcdcdc;
	}
	.article-shell {
		max-width: 52rem;
		margin: 2.5rem auto 0;
		display: grid;
		gap: 2rem;
	}
	.back {
		justify-self: start;
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.78rem;
		color: #848484;
		text-decoration: none;
	}
	.back:hover {
		color: #d8d8d8;
	}
	.article {
		display: grid;
		gap: 1.75rem;
	}
	.article-head {
		display: grid;
		gap: 0.85rem;
	}
	.meta-row {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 0.55rem;
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.78rem;
		color: #7c7c7c;
	}
	.ver {
		color: #cfcfcf;
		font-weight: 700;
	}
	.sep {
		color: #444;
	}
	.tag {
		font-size: 0.65rem;
		font-weight: 700;
		letter-spacing: 0.08em;
		padding: 0.16rem 0.48rem;
		border: 1px solid #444;
		color: #b4b4b4;
	}
	h1 {
		margin: 0;
		font-size: clamp(2rem, 4.6vw, 3.1rem);
		line-height: 1.08;
		font-weight: 800;
		letter-spacing: -0.025em;
		color: #dedede;
	}
	.banner {
		position: relative;
		margin: 0;
		border: 1px solid #242424;
		border-radius: 0.65rem;
		overflow: hidden;
		background: #050505;
		aspect-ratio: 16 / 9;
	}
	.banner img {
		display: block;
		width: 100%;
		height: 100%;
		object-fit: cover;
		filter: grayscale(1) contrast(1.04) brightness(0.95);
	}
	.banner figcaption {
		position: absolute;
		right: 0.75rem;
		bottom: 0.65rem;
		padding: 0.22rem 0.55rem;
		border-radius: 4px;
		background: rgba(8, 8, 8, 0.8);
		border: 1px solid rgba(255, 255, 255, 0.12);
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.65rem;
		font-weight: 700;
		letter-spacing: 0.1em;
		color: #a8a8a8;
	}
	.prose :global(.md) {
		font-size: 1rem;
		line-height: 1.72;
		color: #b3b3b3;
	}
	.prose :global(p),
	.prose :global(li) {
		color: #b3b3b3;
	}
	.prose :global(li::marker) {
		color: #6b6b6b;
	}
	.prose :global(strong) {
		color: #dcdcdc;
		font-weight: 600;
	}
	.prose :global(h3) {
		margin: 1.6rem 0 0.6rem;
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.78rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: #858585;
	}
	.prose :global(ul) {
		margin: 0;
		padding-left: 1.2rem;
		display: grid;
		gap: 0.55rem;
	}
	.prose :global(a) {
		color: #c8c8c8;
		text-decoration: underline;
		text-decoration-color: rgba(200, 200, 200, 0.35);
		text-underline-offset: 0.2em;
	}
	.prose :global(a:hover) {
		color: #e8e8e8;
		text-decoration-color: rgba(232, 232, 232, 0.75);
	}
	.prose :global(code) {
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.85em;
		padding: 0.1rem 0.35rem;
		border-radius: 4px;
		background: #141414;
		border: 1px solid #262626;
		color: #c4c4c4;
	}
	.pager {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 1rem;
		padding-top: 2rem;
		border-top: 1px solid #222;
	}
	.pager-card {
		display: grid;
		gap: 0.35rem;
		padding: 1rem 1.1rem;
		border: 1px solid #222;
		border-radius: 0.5rem;
		text-decoration: none;
		background: #0f0f0f;
	}
	.pager-card:hover {
		border-color: #444;
	}
	.pager-card.align-right {
		text-align: right;
	}
	.pager-label {
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.72rem;
		color: #777;
	}
	.pager-title {
		font-size: 0.92rem;
		font-weight: 600;
		color: #c9c9c9;
	}
	@media (max-width: 640px) {
		.pager {
			grid-template-columns: 1fr;
		}
		.pager-card.align-right {
			text-align: left;
		}
	}
</style>
