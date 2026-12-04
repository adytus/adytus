<script lang="ts">
	import Wordmark from '#lib/components/Wordmark.svelte';
	import Markdown from '#lib/components/Markdown.svelte';
	import SeoHead from '#lib/components/SeoHead.svelte';
	import { SITE_NAME, absoluteUrl, releases } from '#lib/changelog/index.ts';

	const latest = releases[0];

	const blogJsonLd = {
		'@context': 'https://schema.org',
		'@type': 'Blog',
		name: `${SITE_NAME} Changelog`,
		description:
			'Product updates to the Adytus private AI workspace, encryption transparency, and team features.',
		url: absoluteUrl('/changelog'),
		publisher: {
			'@type': 'Organization',
			name: SITE_NAME,
			url: absoluteUrl('/')
		},
		blogPost: releases.map((r) => ({
			'@type': 'BlogPosting',
			headline: `Adytus ${r.version} — ${r.title}`,
			description: r.description,
			datePublished: r.date,
			url: absoluteUrl(r.path),
			image: r.banner ? absoluteUrl(r.banner) : undefined
		}))
	};
</script>

<SeoHead
	title="Changelog — Adytus"
	description="Product updates to the Adytus private AI workspace, encryption transparency, and team features."
	path="/changelog"
	type="website"
	image={latest?.banner}
	imageAlt={latest?.bannerAlt}
	jsonLd={blogJsonLd}
/>

<div class="cl">
	<header class="top">
		<a class="brand" href="/" aria-label="Adytus home"><Wordmark size={1.4} /></a>
		<nav aria-label="Primary">
			<a href="/">Home</a>
			<a href="/whitepaper">Whitepaper</a>
			<a href="/changelog/rss.xml">RSS</a>
			<a href="/login">Sign in</a>
		</nav>
	</header>

	<main class="content">
		<div class="hero-head">
			<p class="eyebrow">RELEASE LOG // {latest?.displayDate.toUpperCase() ?? 'UPDATES'}</p>
			<h1>Changelog</h1>
			<p class="lede">
				Product updates to the Adytus private AI workspace, encryption transparency, and team features.
			</p>
			<nav class="jump-links" aria-label="Release versions">
				{#each releases as r (r.slug)}
					<a href={`#${r.slug}`}>v{r.version}</a>
				{/each}
			</nav>
		</div>

		<div class="entries">
			{#each releases as r (r.slug)}
				<article id={r.slug} class="entry">
					<div class="meta">
						<a class="ver" href={r.path}>v{r.version}</a>
						<time class="date" datetime={r.date}>{r.displayDate}</time>
						<span class="tag">{r.tag}</span>
						<a class="permalink" href={r.path}>Permalink -&gt;</a>
					</div>
					<div class="body">
						<a class="banner-link" href={r.path} aria-label={`Read Adytus ${r.version} release post`}>
							<figure class="banner">
								<img
									src={r.banner}
									alt={r.bannerAlt}
									loading={r.slug === latest?.slug ? 'eager' : 'lazy'}
								/>
								<figcaption>FIG // v{r.version}</figcaption>
							</figure>
						</a>
						<h2><a class="heading-link" href={r.path}>{r.title}</a></h2>
						<div class="prose">
							<Markdown text={r.markdown} />
						</div>
					</div>
				</article>
			{/each}
		</div>
	</main>
</div>

<style>
	.cl {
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
		max-width: 64rem;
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
	nav {
		display: flex;
		gap: 1.25rem;
		font-size: 0.875rem;
		font-weight: 600;
	}
	nav a {
		color: #8f8f8f;
		text-decoration: none;
	}
	nav a:hover {
		color: #dcdcdc;
	}
	.content {
		max-width: 64rem;
		margin: 3rem auto 0;
		display: grid;
		gap: 3rem;
	}
	.eyebrow {
		margin: 0 0 0.5rem;
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.75rem;
		letter-spacing: 0.12em;
		color: #757575;
	}
	h1 {
		margin: 0;
		font-size: clamp(2.5rem, 6vw, 4.25rem);
		line-height: 0.96;
		font-weight: 800;
		letter-spacing: -0.03em;
		color: #dedede;
	}
	.lede {
		margin: 0.85rem 0 0;
		max-width: 52ch;
		font-size: 1.02rem;
		line-height: 1.6;
		color: #969696;
	}
	.jump-links {
		margin-top: 1.15rem;
		gap: 0.5rem;
		flex-wrap: wrap;
	}
	.jump-links a {
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.75rem;
		padding: 0.25rem 0.65rem;
		border: 1px solid #2b2b2b;
		border-radius: 999px;
		color: #a8a8a8;
	}
	.jump-links a:hover {
		border-color: #666;
		color: #dcdcdc;
	}
	.entries {
		display: grid;
		gap: 3.25rem;
	}
	.entry {
		display: grid;
		grid-template-columns: 11rem minmax(0, 1fr);
		gap: 1.5rem 2.5rem;
		border-top: 1px solid #222;
		padding-top: 2.25rem;
		scroll-margin-top: 2rem;
	}
	.meta {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 0.4rem;
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
	}
	.ver {
		font-size: 1.45rem;
		font-weight: 800;
		color: #d8d8d8;
		text-decoration: none;
	}
	.ver:hover {
		color: #efefef;
		text-decoration: underline;
	}
	.date {
		font-size: 0.78rem;
		color: #787878;
	}
	.tag {
		font-size: 0.65rem;
		font-weight: 700;
		letter-spacing: 0.08em;
		padding: 0.2rem 0.5rem;
		border: 1px solid #444;
		color: #b4b4b4;
		margin-top: 0.25rem;
	}
	.permalink {
		margin-top: 0.55rem;
		font-size: 0.72rem;
		color: #7c7c7c;
		text-decoration: none;
	}
	.permalink:hover {
		color: #cfcfcf;
	}
	.body {
		display: grid;
		gap: 1.25rem;
	}
	.banner-link {
		display: block;
		text-decoration: none;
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
		transition: transform 280ms ease;
	}
	.banner-link:hover .banner img {
		transform: scale(1.012);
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
	h2 {
		margin: 0;
		font-size: 1.55rem;
		line-height: 1.22;
		font-weight: 750;
	}
	.heading-link {
		color: #dcdcdc;
		text-decoration: none;
	}
	.heading-link:hover {
		color: #efefef;
		text-decoration: underline;
		text-underline-offset: 0.2em;
	}
	.prose :global(.md) {
		font-size: 0.96rem;
		line-height: 1.68;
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
		margin: 1.4rem 0 0.55rem;
		font-family: ui-monospace, 'SF Mono', Menlo, monospace;
		font-size: 0.76rem;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: #858585;
	}
	.prose :global(ul) {
		margin: 0;
		padding-left: 1.2rem;
		display: grid;
		gap: 0.5rem;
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
	@media (max-width: 720px) {
		.entry {
			grid-template-columns: 1fr;
			gap: 1rem;
		}
		.meta {
			flex-direction: row;
			align-items: center;
			flex-wrap: wrap;
			gap: 0.5rem 0.75rem;
		}
		.tag,
		.permalink {
			margin-top: 0;
		}
	}
</style>
