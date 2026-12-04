import { absoluteUrl, releases } from '#lib/changelog/index.ts';

export const prerender = true;

function escapeXml(value: string): string {
	return value
		.replace(/&/g, '&amp;')
		.replace(/</g, '&lt;')
		.replace(/>/g, '&gt;')
		.replace(/"/g, '&quot;')
		.replace(/'/g, '&apos;');
}

export function GET() {
	const latestDate = releases[0]?.date ?? '2026-12-04';
	const staticPages = [
		{ path: '/', lastmod: latestDate, priority: '1.0' },
		{ path: '/changelog', lastmod: latestDate, priority: '0.9' },
		{ path: '/whitepaper', lastmod: latestDate, priority: '0.8' }
	];

	const urls = [
		...staticPages.map(
			(p) => `  <url>
    <loc>${escapeXml(absoluteUrl(p.path))}</loc>
    <lastmod>${escapeXml(p.lastmod)}</lastmod>
    <priority>${p.priority}</priority>
  </url>`
		),
		...releases.map(
			(r) => `  <url>
    <loc>${escapeXml(absoluteUrl(r.path))}</loc>
    <lastmod>${escapeXml(r.date)}</lastmod>
    <priority>0.8</priority>
  </url>`
		)
	].join('\n');

	const xml = `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${urls}
</urlset>
`;

	return new Response(xml, {
		headers: {
			'Content-Type': 'application/xml; charset=utf-8',
			'Cache-Control': 'public, max-age=3600'
		}
	});
}
