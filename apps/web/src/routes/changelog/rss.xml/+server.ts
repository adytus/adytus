import { SITE_NAME, absoluteUrl, releases } from '#lib/changelog/index.ts';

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
	const items = releases
		.map((r) => {
			const link = absoluteUrl(r.path);
			const pubDate = new Date(`${r.date}T00:00:00Z`).toUTCString();
			return `    <item>
      <title>${escapeXml(`Adytus ${r.version} — ${r.title}`)}</title>
      <link>${escapeXml(link)}</link>
      <guid isPermaLink="true">${escapeXml(link)}</guid>
      <pubDate>${escapeXml(pubDate)}</pubDate>
      <description>${escapeXml(r.description)}</description>
    </item>`;
		})
		.join('\n');

	const xml = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">
  <channel>
    <title>${escapeXml(`${SITE_NAME} Changelog`)}</title>
    <link>${escapeXml(absoluteUrl('/changelog'))}</link>
    <atom:link href="${escapeXml(absoluteUrl('/changelog/rss.xml'))}" rel="self" type="application/rss+xml" />
    <description>Product updates to the Adytus private AI workspace, encryption transparency, and team features.</description>
    <language>en-us</language>
${items}
  </channel>
</rss>
`;

	return new Response(xml, {
		headers: {
			'Content-Type': 'application/rss+xml; charset=utf-8',
			'Cache-Control': 'public, max-age=3600'
		}
	});
}
