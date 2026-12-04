<script lang="ts">
	import { onMount } from 'svelte';

	// Native 2D Canvas monochrome flowing strands. Zero WebGL contexts, zero
	// shader compile hitch, pauses automatically when offscreen or hidden.
	let canvas: HTMLCanvasElement;

	interface StrandDef {
		yOffset: number;
		amp1: number;
		amp2: number;
		freq1: number;
		freq2: number;
		speed: number;
		phase: number;
		width: number;
		alpha: number;
	}

	const STRANDS: StrandDef[] = [
		{ yOffset: -0.22, amp1: 0.14, amp2: 0.06, freq1: 1.35, freq2: 2.7, speed: 0.38, phase: 0.2, width: 2.4, alpha: 0.82 },
		{ yOffset: -0.1, amp1: 0.18, amp2: 0.05, freq1: 1.15, freq2: 2.3, speed: 0.31, phase: 1.4, width: 1.8, alpha: 0.65 },
		{ yOffset: 0.0, amp1: 0.16, amp2: 0.07, freq1: 1.5, freq2: 3.1, speed: 0.44, phase: 2.6, width: 2.8, alpha: 0.92 },
		{ yOffset: 0.11, amp1: 0.15, amp2: 0.05, freq1: 1.25, freq2: 2.5, speed: 0.35, phase: 3.9, width: 1.6, alpha: 0.58 },
		{ yOffset: 0.21, amp1: 0.13, amp2: 0.06, freq1: 1.4, freq2: 2.9, speed: 0.28, phase: 5.1, width: 2.0, alpha: 0.7 },
		{ yOffset: 0.3, amp1: 0.11, amp2: 0.04, freq1: 1.1, freq2: 2.2, speed: 0.24, phase: 0.9, width: 1.2, alpha: 0.44 }
	];

	onMount(() => {
		const ctx = canvas.getContext('2d');
		if (!ctx) return;

		const reducedQuery = matchMedia('(prefers-reduced-motion: reduce)');
		const finePointer = matchMedia('(hover: hover) and (pointer: fine)');

		let width = 0;
		let height = 0;
		let dpr = 1;
		let raf = 0;
		let visible = true;
		let lastTime = 0;
		let elapsed = 0;

		// Subtle pointer lean (spring-damped toward cursor).
		let targetLeanX = 0;
		let targetLeanY = 0;
		let leanX = 0;
		let leanY = 0;

		function resize() {
			const rect = canvas.getBoundingClientRect();
			dpr = Math.min(window.devicePixelRatio || 1, 1.5);
			width = Math.max(1, Math.round(rect.width));
			height = Math.max(1, Math.round(rect.height));
			canvas.width = Math.round(width * dpr);
			canvas.height = Math.round(height * dpr);
			ctx!.setTransform(dpr, 0, 0, dpr, 0, 0);
			if (reducedQuery.matches) draw(0);
		}

		function draw(t: number) {
			if (!ctx || width <= 0 || height <= 0) return;
			ctx.clearRect(0, 0, width, height);
			ctx.save();
			ctx.globalCompositeOperation = 'lighter';
			ctx.lineCap = 'round';
			ctx.lineJoin = 'round';

			const steps = 64;
			const diagTilt = height * 0.16;

			for (let s = 0; s < STRANDS.length; s++) {
				const st = STRANDS[s];
				const baseY = height * (0.5 + st.yOffset);
				const pointsX = new Float32Array(steps + 1);
				const pointsY = new Float32Array(steps + 1);

				for (let i = 0; i <= steps; i++) {
					const u = i / steps; // 0..1 across width
					const x = u * width;
					// Gentle diagonal flow rising from lower-left to upper-right.
					const diagonal = (0.5 - u) * diagTilt;
					const env = Math.sin(u * Math.PI); // taper amplitude near edges
					const w1 = Math.sin(u * Math.PI * 2 * st.freq1 - t * st.speed + st.phase) * height * st.amp1;
					const w2 = Math.cos(u * Math.PI * 2 * st.freq2 + t * st.speed * 0.72 + st.phase * 1.3) * height * st.amp2;
					const pointerInfluence = (leanY * 36 + leanX * (u - 0.5) * 28) * env;
					pointsX[i] = x;
					pointsY[i] = baseY + diagonal + (w1 + w2) * (0.45 + 0.55 * env) + pointerInfluence;
				}

				// Soft monochrome outer halo.
				ctx.beginPath();
				ctx.moveTo(pointsX[0], pointsY[0]);
				for (let i = 1; i < steps; i++) {
					const xc = (pointsX[i] + pointsX[i + 1]) * 0.5;
					const yc = (pointsY[i] + pointsY[i + 1]) * 0.5;
					ctx.quadraticCurveTo(pointsX[i], pointsY[i], xc, yc);
				}
				ctx.lineTo(pointsX[steps], pointsY[steps]);

				ctx.strokeStyle = `rgba(255, 255, 255, ${(st.alpha * 0.14).toFixed(3)})`;
				ctx.lineWidth = st.width * 7.5;
				ctx.stroke();

				// Mid silver ribbon.
				ctx.strokeStyle = `rgba(235, 235, 235, ${(st.alpha * 0.34).toFixed(3)})`;
				ctx.lineWidth = st.width * 2.4;
				ctx.stroke();

				// Crisp white core.
				ctx.strokeStyle = `rgba(255, 255, 255, ${(st.alpha * 0.85).toFixed(3)})`;
				ctx.lineWidth = st.width * 0.85;
				ctx.stroke();
			}

			ctx.restore();
		}

		function tick(now: number) {
			raf = 0;
			if (!visible || document.hidden || reducedQuery.matches) return;
			const dt = lastTime ? Math.min(0.05, (now - lastTime) / 1000) : 0.016;
			lastTime = now;
			elapsed += dt;
			// Smoothly damp pointer lean.
			const k = 1 - Math.exp(-dt * 5.5);
			leanX += (targetLeanX - leanX) * k;
			leanY += (targetLeanY - leanY) * k;

			draw(elapsed);
			raf = requestAnimationFrame(tick);
		}

		function start() {
			if (reducedQuery.matches) {
				draw(0);
				return;
			}
			if (!raf && visible && !document.hidden) {
				lastTime = 0;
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
			if (!finePointer.matches || reducedQuery.matches) return;
			const rect = canvas.getBoundingClientRect();
			if (e.clientY < rect.top || e.clientY > rect.bottom) return;
			targetLeanX = ((e.clientX - rect.left) / Math.max(1, rect.width) - 0.5) * 2;
			targetLeanY = ((e.clientY - rect.top) / Math.max(1, rect.height) - 0.5) * 2;
		}

		function onPointerLeave() {
			targetLeanX = 0;
			targetLeanY = 0;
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
		const onReducedChange = () => (reducedQuery.matches ? (stop(), draw(0)) : start());

		document.addEventListener('visibilitychange', onVisibility);
		reducedQuery.addEventListener('change', onReducedChange);
		window.addEventListener('pointermove', onPointerMove, { passive: true });
		document.addEventListener('pointerleave', onPointerLeave, { passive: true });

		resize();
		start();

		return () => {
			stop();
			ro.disconnect();
			io.disconnect();
			document.removeEventListener('visibilitychange', onVisibility);
			reducedQuery.removeEventListener('change', onReducedChange);
			window.removeEventListener('pointermove', onPointerMove);
			document.removeEventListener('pointerleave', onPointerLeave);
		};
	});
</script>

<canvas class="strands-canvas" bind:this={canvas} aria-hidden="true"></canvas>

<style>
	.strands-canvas {
		display: block;
		width: 100%;
		height: 100%;
	}
</style>
