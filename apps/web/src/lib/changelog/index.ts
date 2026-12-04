export interface ChangelogPost {
	slug: string;
	version: string;
	title: string;
	date: string;
	displayDate: string;
	tag: string;
	description: string;
	banner: string;
	bannerAlt: string;
	markdown: string;
	readingMinutes: number;
	path: string;
}

export const SITE_URL = 'https://adytus.ai';
export const SITE_NAME = 'Adytus';

const rawModules = import.meta.glob('./*.md', {
	query: '?raw',
	import: 'default',
	eager: true
}) as Record<string, string>;

const bannerModules = import.meta.glob('../assets/changelog-*.{jpg,jpeg,png,webp}', {
	import: 'default',
	eager: true
}) as Record<string, string>;

const bannersByKey = new Map<string, string>();
for (const [filePath, assetUrl] of Object.entries(bannerModules)) {
	const match = filePath.match(/changelog-([^.]+)\.[a-z]+$/i);
	if (match) {
		bannersByKey.set(match[1], assetUrl);
	}
}

function parseFrontmatter(raw: string): { meta: Record<string, string>; body: string } {
	const normalized = raw.replace(/\r\n/g, '\n');
	if (!normalized.startsWith('---\n')) {
		return { meta: {}, body: normalized.trim() };
	}
	const endIdx = normalized.indexOf('\n---\n', 4);
	if (endIdx === -1) {
		return { meta: {}, body: normalized.trim() };
	}
	const frontmatterBlock = normalized.slice(4, endIdx);
	const body = normalized.slice(endIdx + 5).trim();
	const meta: Record<string, string> = {};

	for (const line of frontmatterBlock.split('\n')) {
		const trimmed = line.trim();
		if (!trimmed || trimmed.startsWith('#')) continue;
		const colonIdx = trimmed.indexOf(':');
		if (colonIdx === -1) continue;
		const key = trimmed.slice(0, colonIdx).trim();
		let value = trimmed.slice(colonIdx + 1).trim();
		if (
			(value.startsWith('"') && value.endsWith('"')) ||
			(value.startsWith("'") && value.endsWith("'"))
		) {
			value = value.slice(1, -1);
		}
		meta[key] = value;
	}
	return { meta, body };
}

function estimateReadingMinutes(markdown: string): number {
	const words = markdown
		.replace(/[#*_`[\]()]/g, ' ')
		.trim()
		.split(/\s+/)
		.filter(Boolean).length;
	return Math.max(1, Math.round(words / 200));
}

export const releases: ChangelogPost[] = Object.entries(rawModules)
	.map(([filePath, raw]) => {
		const { meta, body } = parseFrontmatter(raw);
		const fallbackSlug = filePath
			.replace(/^\.\//, '')
			.replace(/\.md$/, '')
			.replace(/\./g, '-');
		const slug = meta.slug || fallbackSlug;
		const bannerKey = meta.banner || '';
		const banner = bannersByKey.get(bannerKey) || bannerKey;

		return {
			slug,
			version: meta.version || slug,
			title: meta.title || slug,
			date: meta.date || '2026-01-01',
			displayDate: meta.displayDate || meta.date || '',
			tag: meta.tag || 'RELEASE',
			description: meta.description || '',
			banner,
			bannerAlt: meta.bannerAlt || meta.title || slug,
			markdown: body,
			readingMinutes: estimateReadingMinutes(body),
			path: `/changelog/${slug}`
		};
	})
	.sort((a, b) => b.date.localeCompare(a.date));

export function getRelease(slug: string): ChangelogPost | undefined {
	return releases.find((r) => r.slug === slug);
}

export function getAdjacentReleases(slug: string): {
	newer: ChangelogPost | null;
	older: ChangelogPost | null;
} {
	const index = releases.findIndex((r) => r.slug === slug);
	if (index === -1) return { newer: null, older: null };
	return {
		newer: index > 0 ? releases[index - 1] : null,
		older: index < releases.length - 1 ? releases[index + 1] : null
	};
}

export function absoluteUrl(pathOrUrl: string): string {
	if (!pathOrUrl) return SITE_URL;
	if (/^https?:\/\//i.test(pathOrUrl)) return pathOrUrl;
	return `${SITE_URL}${pathOrUrl.startsWith('/') ? '' : '/'}${pathOrUrl}`;
}
