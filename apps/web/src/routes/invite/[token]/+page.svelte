<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { api, ApiError } from '#lib/api.ts';
	import { app } from '#lib/state.svelte.ts';
	import Alert from '#lib/components/Alert.svelte';

	let status = $state<'working' | 'error'>('working');
	let error = $state('');

	onMount(async () => {
		const token = page.params.token ?? '';
		if (!token) {
			status = 'error';
			error = 'Missing invitation token.';
			return;
		}
		try {
			const res = await api.redeemOrgInvite(token);
			await app.refreshOrgs().catch(() => {});
			await app.selectWorkspace(res.org_id).catch(() => {});
			await goto('/org', { replaceState: true });
		} catch (err) {
			if (err instanceof ApiError && err.status === 401) {
				await goto(`/login?next=${encodeURIComponent(`/invite/${token}`)}`, { replaceState: true });
				return;
			}
			status = 'error';
			error = err instanceof ApiError ? err.message : 'Could not redeem invitation.';
		}
	});
</script>

<main class="wrap">
	{#if status === 'working'}
		<p>Joining organization…</p>
	{:else}
		<Alert title="Invitation could not be redeemed">
			<p>{error}</p>
			{#snippet action()}<a class="btn" href="/chat">Return to Adytus</a>{/snippet}
		</Alert>
	{/if}
</main>

<style>
	.wrap {
		min-height: 100dvh;
		display: grid;
		place-content: center;
		padding: 1.5rem;
	}
</style>
