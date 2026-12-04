import { error } from '@sveltejs/kit';
import { getAdjacentReleases, getRelease, releases } from '#lib/changelog/index.ts';

export const ssr = true;
export const prerender = true;

export function entries() {
	return releases.map((r) => ({ slug: r.slug }));
}

export function load({ params }: { params: { slug: string } }) {
	const post = getRelease(params.slug);
	if (!post) {
		error(404, 'Release not found');
	}
	const { newer, older } = getAdjacentReleases(params.slug);
	return { post, newer, older };
}
