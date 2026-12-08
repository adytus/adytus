<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { untrack } from 'svelte';
	import { writable, type Readable } from 'svelte/store';
	import { api, ApiError } from '#lib/api.ts';

	type Mount = (target: HTMLElement, props: {
		location: Readable<URL>;
		email: string;
		billingDisabled: boolean;
		navigate: typeof goto;
		checkAccess: () => void;
	}) => () => void;

	const asset = '/api/backoffice/ui/backoffice.js';
	const location = writable(untrack(() => new URL(page.url.href)));
	let target = $state<HTMLElement>();
	let error = $state('');
	let revision = $state(0);

	$effect(() => location.set(new URL(page.url.href)));

	function login() {
		const next = page.url.pathname + page.url.search;
		void goto('/login?' + new URLSearchParams({ next }), { replaceState: true });
	}

	$effect(() => {
		const attempt = revision;
		if (!target) return;
		const element = target;
		let disposed = false;
		let unmount: (() => void) | undefined;
		let checking = false;

		async function session() {
			const result = await api.me();
			if (!result.privileges.includes('backoffice')) throw new Error('Page not found.');
			return result;
		}

		function fail(err: unknown) {
			if (disposed) return;
			unmount?.();
			unmount = undefined;
			if (err instanceof ApiError && err.status === 401) login();
			else error = err instanceof Error ? err.message : 'The backoffice could not be loaded.';
		}

		async function checkAccess() {
			if (disposed || checking) return;
			checking = true;
			try {
				const result = await api.me();
				if (!result.privileges.includes('backoffice')) fail(new Error('Page not found.'));
			} catch (err) {
				if (err instanceof ApiError && err.status === 401) fail(err);
			} finally {
				checking = false;
			}
		}

		void (async () => {
			try {
				const { user, billing } = await session();
				if (disposed) return;
				const mod: { mount: Mount } = await import(/* @vite-ignore */ (attempt ? `${asset}?retry=${attempt}` : asset)).catch(() => {
					throw new Error('The backoffice bundle could not be loaded.');
				});
				if (!disposed) {
					unmount = mod.mount(element, { location, email: user.email,
						billingDisabled: billing?.mode === 'disabled', navigate: goto, checkAccess });
				}
			} catch (err) {
				fail(err);
			}
		})();
		return () => {
			disposed = true;
			unmount?.();
		};
	});
</script>

<svelte:head><title>Backoffice — Adytus</title></svelte:head>

<div bind:this={target}></div>
{#if error}
	<main class="entry">
		<h1>Backoffice</h1>
		<p role="alert">{error}</p>
		{#if error !== 'Page not found.'}
			<button class="btn" onclick={() => { error = ''; revision += 1; }}>Try again</button>
		{/if}
		<a href="/chat">Back to chat</a>
	</main>
{/if}

<style>
	.entry { max-width: 36rem; margin: 3rem auto; padding: 1.5rem; }
	.entry a { margin-left: 0.75rem; }
</style>
