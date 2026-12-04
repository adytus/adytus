<script>
	import { onMount } from 'svelte';
	let { time = 10, reducedMotion = false } = $props();
	let surface;
	onMount(() => {
		const ctx = surface.getContext('2d');
		const w = surface.width, h = surface.height;
		const bitmap = ctx.createImageData(w, h);
		const palette = [[6, 12, 50], [12, 22, 94], [42, 69, 163], [120, 124, 215], [168, 133, 210], [237, 143, 162], [251, 153, 115]];
		let seed = 31247;
		for (let y = 0; y < h; y++) {
			for (let x = 0; x < w; x++) {
				const u = x / w, v = y / h;
				const fold = v * 3.8 + 2.65 * Math.sin(u * 4.1 - v * 2.5) + 0.46 * Math.sin(9 * u + 3.7 * v);
				const wave = 0.5 + 0.29 * Math.sin(fold) + 0.125 * Math.sin(1.95 * fold + 0.66)
					+ 0.09 * Math.cos(8.2 * u - 5.1 * v);
				const band = Math.min(5.999, Math.max(0, wave * 6.35));
				const i = Math.floor(band), amount = band - i;
				seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
				const grain = (seed / 4294967296 - 0.5) * 14;
				const p = (y * w + x) * 4;
				for (let c = 0; c < 3; c++) bitmap.data[p + c] = palette[i][c] * (1 - amount) + palette[i + 1][c] * amount + grain;
				bitmap.data[p + 3] = 255;
			}
		}
		ctx.putImageData(bitmap, 0, 0);
	});
	const t = $derived(reducedMotion ? 10 : time);
</script>
<canvas
	class="colour-field"
	aria-hidden="true"
	bind:this={surface}
	width="1600"
	height="960"
	style:transform="translate3d({Math.sin(t * 0.55) * 4.2}%, {Math.cos(t * 0.42) * 4.2}%, 0) rotate({Math.sin(t * 0.34) * 5}deg) scale(1.22)"
></canvas>
<style>
	.colour-field {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		pointer-events: none;
		will-change: transform;
	}
</style>
