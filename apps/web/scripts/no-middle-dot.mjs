import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join, extname } from 'node:path';

const EXTS = new Set(['.svelte', '.ts', '.js', '.css', '.html']);
const ROOTS = ['src', '../backoffice/src'];
const hits = [];

function walk(dir) {
	let entries;
	try {
		entries = readdirSync(dir);
	} catch {
		return;
	}
	for (const name of entries) {
		const full = join(dir, name);
		const st = statSync(full);
		if (st.isDirectory()) {
			walk(full);
		} else if (EXTS.has(extname(name))) {
			const text = readFileSync(full, 'utf8');
			if (text.includes('\u00B7')) {
				const lines = text.split(/\r?\n/);
				lines.forEach((line, i) => {
					if (line.includes('\u00B7')) {
						hits.push(`${full}:${i + 1}: ${line.trim()}`);
					}
				});
			}
		}
	}
}

for (const root of ROOTS) walk(root);

if (hits.length > 0) {
	console.error('Banned middle dot (· / U+00B7) found in frontend files:');
	for (const h of hits) console.error('  ' + h);
	process.exit(1);
}
