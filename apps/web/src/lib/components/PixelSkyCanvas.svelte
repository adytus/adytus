<script lang="ts">
	import { onMount } from 'svelte';
	import heroSky from '#lib/assets/hero-sky.jpg';

	// Traces the exact boundary where the black upper sky meets the clouds:
	// sky pixels above the cloud rim become transparent so StrandsCanvas flows
	// *behind* the clouds, while the clouds (including their dark undersides)
	// stay opaque in front, topped with random monochrome cloud pixelation.
	let canvas: HTMLCanvasElement;
	let cutoutReady = $state(false);

	const CELL = 24;
	const GAP = 2;

	interface PixelCell {
		col: number;
		row: number;
		born: number;
		lifeMs: number;
		peak: number;
		glint: boolean;
	}

	onMount(() => {
		const ctx = canvas.getContext('2d');
		if (!ctx) return;

		const reducedQuery = matchMedia('(prefers-reduced-motion: reduce)');
		const finePointer = matchMedia('(hover: hover) and (pointer: fine)');

		const img = new Image();
		img.src = heroSky;

		let width = 0;
		let height = 0;
		let cols = 0;
		let rows = 0;
		let dpr = 1;
		let raf = 0;
		let visible = true;
		let imgReady = false;
		let lastSpawn = 0;
		let lastX = -1;
		let lastY = -1;

		// Offscreen canvas holding the cloud foreground with transparent sky above the rim.
		let cloudCutout: HTMLCanvasElement | null = null;
		let gridLum = new Uint8Array(0);
		let cloudCells: number[] = [];
		const active = new Map<number, PixelCell>();

		function coverRect(imgW: number, imgH: number, boxW: number, boxH: number) {
			const imgRatio = imgW / Math.max(1, imgH);
			const boxRatio = boxW / Math.max(1, boxH);
			let sx = 0;
			let sy = 0;
			let sw = imgW;
			let sh = imgH;
			if (imgRatio > boxRatio) {
				sw = imgH * boxRatio;
				sx = (imgW - sw) * 0.5;
			} else {
				sh = imgW / boxRatio;
				sy = (imgH - sh) * 0.55;
			}
			return { sx, sy, sw, sh };
		}

		function buildCloudCutoutAndGrid() {
			if (!imgReady || width <= 0 || height <= 0) return;
			const { sx, sy, sw, sh } = coverRect(img.naturalWidth, img.naturalHeight, width, height);

			// 1. Build cloud cutout at CSS pixel resolution (fast, crisp, cached).
			const off = document.createElement('canvas');
			off.width = width;
			off.height = height;
			const octx = off.getContext('2d', { willReadFrequently: true });
			if (!octx) return;
			octx.drawImage(img, sx, sy, sw, sh, 0, 0, width, height);

			const imageData = octx.getImageData(0, 0, width, height);
			const data = imageData.data;

			// Trace top-down per column to find where the black sky ends and the cloud rim begins.
			const rimY = new Int32Array(width);
			for (let x = 0; x < width; x++) {
				let found = height;
				for (let y = 0; y < height; y++) {
					const lum = data[(y * width + x) * 4];
					if (lum >= 36) {
						found = y;
						break;
					}
				}
				rimY[x] = found;
			}

			// Smooth the traced rim horizontally (5px moving average) to avoid jagged 1px spikes.
			const smoothRim = new Float32Array(width);
			for (let x = 0; x < width; x++) {
				let sum = 0;
				let count = 0;
				for (let k = -2; k <= 2; k++) {
					const nx = x + k;
					if (nx >= 0 && nx < width) {
						sum += rimY[nx];
						count++;
					}
				}
				smoothRim[x] = sum / count;
			}

			// Apply alpha mask: transparent in black sky above rim, soft feather across rim,
			// 100% opaque everywhere below rim (preserving dark cloud shadows).
			const feather = 10;
			for (let x = 0; x < width; x++) {
				const rim = smoothRim[x];
				const clearUntil = Math.max(0, Math.floor(rim - feather));
				const solidFrom = Math.min(height, Math.ceil(rim + feather));

				for (let y = 0; y < clearUntil; y++) {
					data[(y * width + x) * 4 + 3] = 0;
				}
				for (let y = clearUntil; y < solidFrom; y++) {
					const idx = (y * width + x) * 4;
					const lum = data[idx];
					const posT = (y - clearUntil) / Math.max(1, solidFrom - clearUntil);
					const lumT = Math.max(0, Math.min(1, (lum - 18) / 38));
					const a = Math.max(posT * posT, lumT);
					data[idx + 3] = Math.round(Math.max(0, Math.min(1, a)) * 255);
				}
			}

			octx.putImageData(imageData, 0, 0);
			cloudCutout = off;
			cutoutReady = true;

			// 2. Sample coarse pixelation grid from the cloud area.
			cols = Math.ceil(width / CELL);
			rows = Math.ceil(height / CELL);
			const gOff = document.createElement('canvas');
			gOff.width = cols;
			gOff.height = rows;
			const gctx = gOff.getContext('2d');
			if (!gctx) return;
			gctx.drawImage(off, 0, 0, cols, rows);
			const gData = gctx.getImageData(0, 0, cols, rows).data;

			gridLum = new Uint8Array(cols * rows);
			cloudCells = [];
			for (let i = 0; i < cols * rows; i++) {
				const l = gData[i * 4];
				const a = gData[i * 4 + 3];
				gridLum[i] = l;
				if (a > 120 && l > 34) {
					cloudCells.push(i);
				}
			}
		}

		function resize() {
			const rect = canvas.getBoundingClientRect();
			dpr = Math.min(window.devicePixelRatio || 1, 1.5);
			width = Math.max(1, Math.round(rect.width));
			height = Math.max(1, Math.round(rect.height));
			canvas.width = Math.round(width * dpr);
			canvas.height = Math.round(height * dpr);
			ctx!.setTransform(dpr, 0, 0, dpr, 0, 0);
			active.clear();
			buildCloudCutoutAndGrid();
			if (reducedQuery.matches) drawStaticFrame();
		}

		function spawnCluster(now: number) {
			if (cloudCells.length === 0) return;
			const seedIdx = cloudCells[(Math.random() * cloudCells.length) | 0];
			const sc = seedIdx % cols;
			const sr = (seedIdx / cols) | 0;
			const count = 2 + ((Math.random() * 4) | 0);
			for (let n = 0; n < count; n++) {
				const col = sc + ((Math.random() * 3) | 0) - 1;
				const row = sr + ((Math.random() * 3) | 0) - 1;
				if (col < 0 || col >= cols || row < 0 || row >= rows) continue;
				const idx = row * cols + col;
				if (gridLum[idx] < 24) continue;
				active.set(idx, {
					col,
					row,
					born: now,
					lifeMs: 950 + Math.random() * 1450,
					peak: 0.72 + Math.random() * 0.28,
					glint: Math.random() < 0.14
				});
			}
		}

		function paintPointer(x: number, y: number, now: number) {
			if (cols === 0 || rows === 0) return;
			const col = Math.floor(x / CELL);
			const row = Math.floor(y / CELL);
			const offsets: [number, number, number][] = [
				[0, 0, 1],
				[1, 0, 0.72],
				[-1, 0, 0.72],
				[0, 1, 0.72],
				[0, -1, 0.72]
			];
			for (const [dc, dr, peak] of offsets) {
				const c = col + dc;
				const r = row + dr;
				if (c < 0 || c >= cols || r < 0 || r >= rows) continue;
				const idx = r * cols + c;
				active.set(idx, {
					col: c,
					row: r,
					born: now,
					lifeMs: 520,
					peak,
					glint: dc === 0 && dr === 0
				});
			}
		}

		function drawStaticFrame() {
			if (!ctx) return;
			ctx.clearRect(0, 0, width, height);
			if (cloudCutout) ctx.drawImage(cloudCutout, 0, 0, width, height);
			const inner = CELL - GAP;
			for (let i = 0; i < cloudCells.length; i += 7) {
				const idx = cloudCells[i];
				const col = idx % cols;
				const row = (idx / cols) | 0;
				const lum = Math.min(255, Math.round(gridLum[idx] * 1.08));
				ctx.fillStyle = `rgba(${lum}, ${lum}, ${lum}, 0.85)`;
				ctx.fillRect(col * CELL + GAP * 0.5, row * CELL + GAP * 0.5, inner, inner);
			}
		}

		function tick(now: number) {
			raf = 0;
			if (!ctx || !visible || document.hidden || reducedQuery.matches) return;

			if (imgReady && now - lastSpawn > 95) {
				lastSpawn = now;
				if (active.size < 130) {
					spawnCluster(now);
					if (active.size < 45) spawnCluster(now);
				}
			}

			ctx.clearRect(0, 0, width, height);
			if (cloudCutout) {
				ctx.drawImage(cloudCutout, 0, 0, width, height);
			}

			const inner = CELL - GAP;
			for (const [idx, cell] of active) {
				const age = now - cell.born;
				if (age >= cell.lifeMs) {
					active.delete(idx);
					continue;
				}
				const p = age / cell.lifeMs;
				const env = p < 0.16 ? p / 0.16 : p > 0.65 ? (1 - p) / 0.35 : 1;
				const alpha = Math.max(0, Math.min(1, env * cell.peak));
				const baseLum = gridLum[idx] ?? 180;
				const lum = cell.glint
					? Math.min(255, Math.round(baseLum * 1.25 + 42))
					: Math.min(255, Math.round(baseLum * 1.05));

				const x = cell.col * CELL + GAP * 0.5;
				const y = cell.row * CELL + GAP * 0.5;

				ctx.fillStyle = `rgba(${lum}, ${lum}, ${lum}, ${(alpha * 0.92).toFixed(3)})`;
				ctx.fillRect(x, y, inner, inner);

				ctx.strokeStyle = `rgba(0, 0, 0, ${(alpha * 0.45).toFixed(3)})`;
				ctx.lineWidth = 1;
				ctx.strokeRect(x + 0.5, y + 0.5, inner - 1, inner - 1);
			}

			raf = requestAnimationFrame(tick);
		}

		function start() {
			if (reducedQuery.matches) {
				drawStaticFrame();
				return;
			}
			if (!raf && visible && !document.hidden) {
				raf = requestAnimationFrame(tick);
			}
		}

		function stop() {
			if (raf) {
				cancelAnimationFrame(raf);
				raf = 0;
			}
		}

		function onPointerMove(e: PointerEvent) {
			if (e.pointerType === 'touch' || !finePointer.matches || reducedQuery.matches || !visible) return;
			const rect = canvas.getBoundingClientRect();
			const x = e.clientX - rect.left;
			const y = e.clientY - rect.top;
			if (x < 0 || y < 0 || x > rect.width || y > rect.height) {
				lastX = -1;
				lastY = -1;
				return;
			}
			const now = performance.now();
			if (lastX >= 0 && lastY >= 0) {
				const dist = Math.hypot(x - lastX, y - lastY);
				const steps = Math.min(10, Math.max(1, Math.ceil(dist / (CELL * 0.7))));
				for (let i = 1; i <= steps; i++) {
					const f = i / steps;
					paintPointer(lastX + (x - lastX) * f, lastY + (y - lastY) * f, now);
				}
			} else {
				paintPointer(x, y, now);
			}
			lastX = x;
			lastY = y;
		}

		img.onload = () => {
			imgReady = true;
			buildCloudCutoutAndGrid();
			const now = performance.now();
			for (let i = 0; i < 16; i++) spawnCluster(now - Math.random() * 600);
			start();
		};
		if (img.complete && img.naturalWidth > 0) {
			img.onload(new Event('load'));
		}

		const ro = new ResizeObserver(resize);
		ro.observe(canvas);

		const io = new IntersectionObserver(
			(entries) => {
				visible = entries[0]?.isIntersecting ?? true;
				if (visible) start();
				else stop();
			},
			{ threshold: 0.01 }
		);
		io.observe(canvas);

		const onVisibility = () => (document.hidden ? stop() : start());
		const onReduced = () => (reducedQuery.matches ? (stop(), drawStaticFrame()) : start());

		document.addEventListener('visibilitychange', onVisibility);
		reducedQuery.addEventListener('change', onReduced);
		window.addEventListener('pointermove', onPointerMove, { passive: true });

		resize();

		return () => {
			stop();
			ro.disconnect();
			io.disconnect();
			document.removeEventListener('visibilitychange', onVisibility);
			reducedQuery.removeEventListener('change', onReduced);
			window.removeEventListener('pointermove', onPointerMove);
		};
	});
</script>

<div class="sky-layer" aria-hidden="true">
	<!-- Instant SSR/LCP fallback until the top-down cloud cutout canvas renders -->
	<img class="sky-photo" class:hidden={cutoutReady} src={heroSky} alt="" fetchpriority="high" />
	<canvas class="pixel-sky" bind:this={canvas}></canvas>
	<div class="sky-vignette"></div>
</div>

<style>
	.sky-layer {
		position: absolute;
		inset: 0;
		z-index: 1;
		overflow: hidden;
		pointer-events: none;
	}

	.sky-photo {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		object-fit: cover;
		object-position: center 55%;
		filter: grayscale(1) contrast(1.08) brightness(0.86);
		transition: opacity 180ms ease;
	}

	.sky-photo.hidden {
		opacity: 0;
	}

	.pixel-sky {
		position: absolute;
		inset: 0;
		display: block;
		width: 100%;
		height: 100%;
		filter: contrast(1.08) brightness(0.88);
	}

	/* Keep upper headline legible while letting strands glow behind the cloud rim */
	.sky-vignette {
		position: absolute;
		inset: 0;
		background: linear-gradient(
			180deg,
			rgba(6, 6, 6, 0.72) 0%,
			rgba(6, 6, 6, 0.28) 38%,
			rgba(6, 6, 6, 0.08) 68%,
			rgba(10, 10, 10, 0.68) 100%
		);
	}
</style>
