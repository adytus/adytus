import { fileURLToPath } from 'node:url';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import { defineConfig } from 'vite';

const webLib = fileURLToPath(new URL('../web/src/lib', import.meta.url));

export default defineConfig({
	plugins: [svelte()],
	resolve: {
		alias: { '#lib': webLib },
		dedupe: ['svelte']
	},
	server: {
		fs: { allow: [fileURLToPath(new URL('..', import.meta.url))] }
	}
});
