<script lang="ts">
	import '../app.css';
	import '../themes.css';
	import { onMount } from 'svelte';
	import { initTheme } from '#lib/theme.svelte.ts';
	import favicon from '#lib/assets/favicon.svg';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();

	onMount(initTheme);
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

{@render children()}

<style>
	:global {
		*,
		*::before,
		*::after {
			box-sizing: border-box;
		}
		html,
		body {
			margin: 0;
			background: var(--black);
			color: var(--paper);
			font-family: var(--font);
			font-size: 16px;
			-webkit-font-smoothing: antialiased;
		}
		a {
			color: inherit;
		}
		:focus-visible {
			outline: 2px solid var(--teal);
			outline-offset: 2px;
		}
		.ticket {
			color: var(--ink);
			position: relative;
		}
		/* Tiny technical copy printed on ticket stock. */
		.micro {
			font-size: 0.6875rem;
			letter-spacing: 0.08em;
			text-transform: uppercase;
			font-weight: 600;
		}
		.btn {
			font: inherit;
			font-size: 0.875rem;
			background: transparent;
			color: inherit;
			padding: 0.5rem 0.875rem;
			border-radius: 999px;
			cursor: pointer;
			white-space: nowrap;
		}
		.btn:disabled {
			opacity: 0.4;
			cursor: not-allowed;
		}
		.btn.danger {
			color: var(--line-red);
		}
		.field {
			display: grid;
			gap: 0.375rem;
			font-size: 0.875rem;
			font-weight: 600;
		}
		.field input,
		.field select,
		textarea {
			font: inherit;
			font-weight: 400;
			font-size: 1rem;
			padding: 0.625rem 0.75rem;
			color: var(--paper);
		}
		.error {
			color: var(--line-red);
			font-weight: 600;
			font-size: 0.875rem;
		}
		.sr-only {
			position: absolute;
			width: 1px;
			height: 1px;
			overflow: hidden;
			clip-path: inset(50%);
		}
		@media (prefers-reduced-motion: reduce) {
			* {
				animation: none !important;
				transition: none !important;
			}
		}
	}
</style>
