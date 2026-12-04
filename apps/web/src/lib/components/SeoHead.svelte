<script lang="ts">
	import { SITE_NAME, absoluteUrl } from '#lib/changelog/index.ts';

	interface Props {
		title: string;
		description: string;
		path: string;
		type?: 'website' | 'article';
		image?: string;
		imageAlt?: string;
		publishedTime?: string;
		section?: string;
		tag?: string;
		jsonLd?: Record<string, unknown>;
	}

	let {
		title,
		description,
		path,
		type = 'website',
		image,
		imageAlt,
		publishedTime,
		section,
		tag,
		jsonLd
	}: Props = $props();

	let canonical = $derived(absoluteUrl(path));
	let ogImage = $derived(image ? absoluteUrl(image) : undefined);
	let jsonLdTag = $derived.by(() => {
		if (!jsonLd) return '';
		const safeJson = JSON.stringify(jsonLd).replace(/</g, '\\u003c');
		return `<script type="application/ld+json">${safeJson}</` + `script>`;
	});
</script>

<svelte:head>
	<title>{title}</title>
	<meta name="description" content={description} />
	<link rel="canonical" href={canonical} />
	<link
		rel="alternate"
		type="application/rss+xml"
		title={`${SITE_NAME} Changelog RSS`}
		href={absoluteUrl('/changelog/rss.xml')}
	/>

	<meta property="og:site_name" content={SITE_NAME} />
	<meta property="og:type" content={type} />
	<meta property="og:title" content={title} />
	<meta property="og:description" content={description} />
	<meta property="og:url" content={canonical} />
	{#if ogImage}
		<meta property="og:image" content={ogImage} />
		{#if imageAlt}
			<meta property="og:image:alt" content={imageAlt} />
		{/if}
	{/if}
	{#if type === 'article' && publishedTime}
		<meta property="article:published_time" content={publishedTime} />
	{/if}
	{#if type === 'article' && section}
		<meta property="article:section" content={section} />
	{/if}
	{#if type === 'article' && tag}
		<meta property="article:tag" content={tag} />
	{/if}

	<meta name="twitter:card" content={ogImage ? 'summary_large_image' : 'summary'} />
	<meta name="twitter:title" content={title} />
	<meta name="twitter:description" content={description} />
	{#if ogImage}
		<meta name="twitter:image" content={ogImage} />
	{/if}

	{#if jsonLdTag}
		<!-- eslint-disable-next-line svelte/no-at-html-tags -->
		{@html jsonLdTag}
	{/if}
</svelte:head>
