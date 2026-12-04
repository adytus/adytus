<script lang="ts">
	import { onDestroy } from 'svelte';
	import hero from '#lib/assets/server-aisle.webp';

	let surface: HTMLDivElement;
	let lens: HTMLSpanElement;
	let tracking = $state(false);
	let frame: number | undefined;
	let pointerX = 0;
	let pointerY = 0;

	function positionLens() {
		const bounds = surface.getBoundingClientRect();
		lens.style.transform = `translate3d(${pointerX - bounds.left}px, ${pointerY - bounds.top}px, 0) translate(-50%, -50%)`;
	}

	function enter(event: PointerEvent) {
		if (event.pointerType === 'touch' || !matchMedia('(any-hover: hover) and (any-pointer: fine) and (prefers-reduced-motion: no-preference)').matches) return;
		pointerX = event.clientX;
		pointerY = event.clientY;
		positionLens();
		tracking = true;
	}

	function move(event: PointerEvent) {
		if (!tracking || event.pointerType === 'touch') return;
		pointerX = event.clientX;
		pointerY = event.clientY;
		if (frame !== undefined) return;
		frame = requestAnimationFrame(() => {
			frame = undefined;
			positionLens();
		});
	}

	function leave() {
		tracking = false;
		if (frame !== undefined) {
			cancelAnimationFrame(frame);
			frame = undefined;
		}
	}

	onDestroy(leave);
</script>


<!-- svelte-ignore a11y_no_static_element_interactions (The pointer effect is decorative and contains no controls.) -->
<div
	class="photo"
	class:tracking
	bind:this={surface}
	onpointerenter={enter}
	onpointermove={move}
	onpointerleave={leave}
	onpointercancel={leave}
>
	<img src={hero} alt="" width="1080" height="1350" fetchpriority="high" />
	<span class="lens" bind:this={lens} aria-hidden="true"></span>
</div>

<style>
	.photo {
		position: relative;
		overflow: hidden;
		isolation: isolate;
		background: #191918;
	}
	img {
		display: block;
		width: 100%;
		height: auto;
		aspect-ratio: 1.04;
		object-fit: cover;
		object-position: 56% 50%;
		filter: grayscale(1);
	}
	.lens {
		display: none;
	}
	@media (prefers-reduced-motion: no-preference) {
		img {
			animation: develop 640ms cubic-bezier(0.23, 1, 0.32, 1) both;
		}
	}
	@keyframes develop {
		from { opacity: 0.6; transform: scale(1.05); }
		to { opacity: 1; transform: scale(1); }
	}
	@supports (backdrop-filter: invert(1)) {
		@media (any-hover: hover) and (any-pointer: fine) and (prefers-reduced-motion: no-preference) {
			.lens {
				display: block;
				position: absolute;
				inset: 0 auto auto 0;
				width: min(51%, 17rem);
				aspect-ratio: 1;
				pointer-events: none;
				background: radial-gradient(circle, rgb(17 17 16 / 0.42) 0.75px, transparent 1.5px) center / 5px 5px;
				backdrop-filter: invert(1) contrast(1.18);
				clip-path: polygon(
					24% 0, 76% 0, 76% 8%, 90% 8%, 90% 22%, 100% 22%, 100% 78%, 90% 78%,
					90% 92%, 76% 92%, 76% 100%, 24% 100%, 24% 92%, 10% 92%, 10% 78%, 0 78%,
					0 22%, 10% 22%, 10% 8%, 24% 8%
				);
				opacity: 0;
				transition: opacity 160ms cubic-bezier(0.23, 1, 0.32, 1);
			}
			.tracking .lens {
				opacity: 1;
			}
			.lens::after {
				content: '';
				position: absolute;
				inset: calc(50% - 0.45rem) auto auto calc(50% - 0.45rem);
				width: 0.9rem;
				aspect-ratio: 1;
				background:
					linear-gradient(currentColor, currentColor) center / 1px 100% no-repeat,
					linear-gradient(currentColor, currentColor) center / 100% 1px no-repeat;
				color: white;
				mix-blend-mode: difference;
			}
		}
	}
	@media (max-width: 820px) {
		img {
			aspect-ratio: 1.35;
		}
	}
</style>
