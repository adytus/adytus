import adapterStatic from '@sveltejs/adapter-static';
import adapterVercel from '@sveltejs/adapter-vercel';
import { sveltekit } from '@sveltejs/kit/vite';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';

const isStatic =
	(globalThis as { process?: { env?: Record<string, string | undefined> } }).process?.env?.ADAPTER === 'static';

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},

			// Default to Vercel for hosted production; ADAPTER=static produces a
			// self-contained bundle (with 200.html SPA fallback) served by Go WEB_DIR.
			adapter: isStatic
				? adapterStatic({ pages: 'build', assets: 'build', fallback: '200.html' })
				: adapterVercel({ runtime: 'nodejs24.x' })
		})
	],
	server: {
		proxy: {
			'/api': 'http://localhost:8080',
			'/healthz': 'http://localhost:8080'
		}
	}
});
