<script lang="ts">
	import PixelSkyCanvas from './PixelSkyCanvas.svelte';
	import StrandsCanvas from './StrandsCanvas.svelte';
</script>

<!-- Strands sit BEHIND the traced cloud cutout, glowing through the dark sky above the cloud rim -->
<div class="strands" aria-hidden="true">
	<StrandsCanvas />
</div>
<PixelSkyCanvas />

<style>
	.strands {
		position: absolute;
		inset: 0;
		z-index: 0;
		pointer-events: none;
		opacity: 0.78;
		mask-image: linear-gradient(180deg, rgba(0, 0, 0, 0.25) 0%, #000 32%, #000 72%, transparent 100%);
	}
</style>
