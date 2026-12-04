<script>
	import { onMount, tick } from 'svelte';
	import Wordmark from '#lib/components/Wordmark.svelte';
	import ChromaticField from './ChromaticField.svelte';
	import IntroShot from './IntroShot.svelte';
	import UnlockShot from './UnlockShot.svelte';
	import WorkspaceShot from './WorkspaceShot.svelte';
	import FileShot from './FileShot.svelte';
	import ProofShot from './ProofShot.svelte';
	import mixUrl from './audio/mix.m4a?url';
	import { loadFilmModels } from './scene.js';
	import {
		width,
		height,
		fps,
		duration,
		chapters,
		chapterAt,
		shotState,
		chatCues,
		easeOutAt,
		lerp
	} from './timeline.js';

	const capture = new URLSearchParams(location.search).has('render');
	const clock = (seconds) => `0:${String(Math.floor(seconds)).padStart(2, '0')}`;
	let viewport;
	let audioEl = $state();
	let keyCanvas = $state();
	let macbookCanvas = $state();
	let vaultCanvas = $state();
	let time = $state(0),
		scale = $state(1),
		modelError = $state(''),
		muted = $state(false);
	const motionPreference = matchMedia('(prefers-reduced-motion: reduce)');
	let reducedMotion = $state(!capture && motionPreference.matches);
	let playing = $state(!capture && !motionPreference.matches);

	const active = $derived(chapterAt(time));

	// Compositor-only transition style for each shot boundary.
	function transitionStyle(index, state) {
		if (reducedMotion) return '';
		const { enter, exit } = state;
		let opacity = 1;
		let transform = '';
		let clipPath = '';

		if (index === 1 && enter < 1) {
			// Curtain wipe from Intro -> Unlock.
			clipPath = `inset(0 0 ${((1 - enter) * 100).toFixed(2)}% 0)`;
			transform = `scale(${lerp(1.03, 1, enter).toFixed(4)})`;
		} else if (index === 2 && enter < 1) {
			// Depth slide-up from Unlock -> Workspace.
			opacity = enter;
			transform = `translate3d(0, ${(1 - enter) * 32}px, 0) scale(${lerp(0.98, 1, enter).toFixed(4)})`;
		} else if (index > 2 && enter < 1) {
			// Crisp editorial cross-dissolve + subtle optical settle.
			opacity = enter;
			transform = `scale(${lerp(1.02, 1, enter).toFixed(4)})`;
		}

		if (exit > 0) {
			if (index === 0) {
				transform = `scale(${lerp(1, 0.96, exit).toFixed(4)})`;
				opacity = 1 - exit * 0.6;
			} else if (index === 1) {
				transform = `translate3d(0, ${-exit * 28}px, 0) scale(${lerp(1, 0.97, exit).toFixed(4)})`;
				opacity = 1 - exit;
			} else {
				opacity = 1 - exit;
				transform = `scale(${lerp(1, 0.985, exit).toFixed(4)})`;
			}
		}

		const parts = [`z-index:${index * 2 + (enter < 1 ? 3 : 0)}`];
		if (opacity < 1) parts.push(`opacity:${opacity.toFixed(4)}`);
		if (transform) parts.push(`transform:${transform}`);
		if (clipPath) parts.push(`clip-path:${clipPath}`);
		return parts.join(';');
	}

	onMount(() => {
		let models,
			disposed = false;
		const fit = () => {
			scale = viewport.clientWidth / width;
		};
		const resize = new ResizeObserver(fit);
		fit();
		resize.observe(viewport);
		let request,
			previous = performance.now(),
			lastDraw = -1;
		function updateMotion(event) {
			reducedMotion = event.matches;
			lastDraw = -1;
		}
		function onKeydown(event) {
			if (capture || event.target.tagName === 'INPUT') return;
			if (event.code === 'Space') {
				event.preventDefault();
				toggle();
			} else if (event.code === 'ArrowRight') {
				event.preventDefault();
				seek(Math.min(duration, time + (event.shiftKey ? 1 : 1 / fps)));
			} else if (event.code === 'ArrowLeft') {
				event.preventDefault();
				seek(Math.max(0, time - (event.shiftKey ? 1 : 1 / fps)));
			}
		}
		if (!capture) {
			motionPreference.addEventListener('change', updateMotion);
			window.addEventListener('keydown', onKeydown);
		}
		function draw() {
			if (time === lastDraw || !models) return;
			const sKey = shotState(time, 1, reducedMotion);
			const sWork = shotState(time, 2, reducedMotion);
			const sVault = shotState(time, 3, reducedMotion);
			if (sKey.visible) models.drawKey(sKey.local, reducedMotion);
			if (sWork.visible && sWork.local < chatCues.pushEnd + 0.12) models.drawMacbook(sWork.local, reducedMotion);
			if (sVault.visible) models.drawVault(sVault.local, reducedMotion);
			lastDraw = time;
		}
		async function animate(now) {
			if (playing && models) {
				time = Math.min(duration, time + (now - previous) / 1000);
				if (time >= duration) playing = false;
			}
			previous = now;
			await tick();
			if (disposed) return;
			draw();
			request = requestAnimationFrame(animate);
		}
		const display = viewport.querySelector('#macbook-display');
		const ready = loadFilmModels({ keyCanvas, macbookCanvas, vaultCanvas, display })
			.then((loaded) => {
				if (disposed) return loaded.dispose();
				models = loaded;
				previous = performance.now();
				draw();
			})
			.catch((error) => {
				modelError = `Could not load the film’s 3D models. ${error.message}`;
				playing = false;
				if (capture) throw error;
			});
		if (capture)
			window.adytusPromo = {
				fps,
				duration,
				width,
				height,
				ready,
				async seekFrame(frame) {
					time = Math.max(0, Math.min(duration, frame / fps));
					await tick();
					draw();
				}
			};
		else request = requestAnimationFrame(animate);
		return () => {
			cancelAnimationFrame(request);
			delete window.adytusPromo;
			resize.disconnect();
			motionPreference.removeEventListener('change', updateMotion);
			window.removeEventListener('keydown', onKeydown);
			disposed = true;
			models?.dispose();
		};
	});
	function toggle() {
		if (time === duration) time = 0;
		playing = !playing;
		if (!capture && audioEl) {
			audioEl.currentTime = time;
			if (playing) audioEl.play().catch(() => {});
			else audioEl.pause();
		}
	}
	function seek(seconds) {
		playing = false;
		time = seconds;
		if (!capture && audioEl) {
			audioEl.pause();
			audioEl.currentTime = seconds;
		}
	}
	function toggleMute() {
		muted = !muted;
		if (audioEl) audioEl.muted = muted;
	}
</script>

<main class:capture>
	{#if modelError}<p role="alert">{modelError}</p>{/if}
	{#if !capture}
		<header class="preview-header"><Wordmark size={1.15} /><span>Product film</span></header>
	{/if}
	<div class="viewport" bind:this={viewport}>
		<div class="film" style:transform="scale({scale})">
			{#each chapters as chapter, index (chapter.start)}
				{@const state = shotState(time, index, reducedMotion)}
				<section
					class="shot"
					aria-label={chapter.label}
					hidden={!state.visible}
					style={transitionStyle(index, state)}
				>
					{#if index === 0}
						<IntroShot t={state.local} {reducedMotion} />
					{:else if index === 1}
						<UnlockShot t={state.local} {reducedMotion}>
							<canvas class="key-model" bind:this={keyCanvas} aria-hidden="true"></canvas>
						</UnlockShot>
					{:else if index === 2}
						<WorkspaceShot t={state.local} {reducedMotion}>
							<canvas class="macbook-model" bind:this={macbookCanvas} aria-hidden="true"></canvas>
						</WorkspaceShot>
					{:else if index === 3}
						<FileShot t={state.local} {reducedMotion}>
							<canvas class="vault-model" bind:this={vaultCanvas} aria-hidden="true"></canvas>
						</FileShot>
					{:else if index === 4}
						<ProofShot t={state.local} {reducedMotion} />
					{:else}
						{@const local = state.local}
						{@const markIn = reducedMotion ? 1 : easeOutAt(local, 0.02, 0.62)}
						{@const tagIn = reducedMotion ? 1 : easeOutAt(local, 0.34, 0.44)}
						{@const urlIn = reducedMotion ? 1 : easeOutAt(local, 0.68, 0.44)}
						{@const foilIn = reducedMotion ? 1 : easeOutAt(local, 0.08, 0.72)}
						{@const creditIn = reducedMotion ? 1 : easeOutAt(local, 1.15, 0.4)}
						<div class="end-accent" style:clip-path={`inset(0 0 0 ${lerp(100, 92, foilIn)}%)`}>
							<ChromaticField time={10 + local} {reducedMotion} />
						</div>
						<div class="close">
							<div
								class="end-mark"
								style:opacity={0.35 + markIn * 0.65}
								style:transform={reducedMotion ? undefined : `scale(${lerp(0.42, 1, markIn)})`}
							>
								<Wordmark size={6.0} />
							</div>
							<div class="close-mask">
								<p
									style:opacity={tagIn}
									style:transform={reducedMotion ? undefined : `translateY(${(1 - tagIn) * 105}%)`}
								>
									Your confidential data stays private and secure,<br />
									even while being processed by AI.
								</p>
							</div>
							<div class="close-mask">
								<strong
									style:opacity={urlIn}
									style:transform={reducedMotion ? undefined : `translateY(${(1 - urlIn) * 105}%)`}
								>
									adytus.ai
								</strong>
							</div>
						</div>
						<div class="model-credits" style:opacity={creditIn}>
							3D models on Sketchfab // CC BY 4.0<br />
							Vault Door — Ray Ferric &nbsp;/&nbsp; Server Rack — Spellkaze &nbsp;/&nbsp; VR Modern Gallery — mvrc.art &nbsp;/&nbsp; MacBook Pro — rtql8d<br />
							Wooden Table — FlukierJupiter &nbsp;/&nbsp; Monstera — ChubbyPanda &nbsp;/&nbsp; USB Stick — Vaxeon &nbsp;/&nbsp; Tablet folder — Arte Hexe
						</div>
					{/if}
				</section>
			{/each}
		</div>
	</div>
	{#if !capture}
		<audio bind:this={audioEl} src={mixUrl} preload="auto" {muted}></audio>
		<div class="controls">
			<button type="button" onclick={toggle}>{playing ? 'Pause' : time === duration ? 'Replay' : 'Play'}</button>
			<button type="button" onclick={toggleMute}>{muted ? 'Unmute' : 'Mute'}</button>
			<label for="playhead">{clock(time)} / {clock(duration)}</label>
			<input
				id="playhead"
				aria-label="Seek film"
				type="range"
				min="0"
				max={duration}
				step={1 / fps}
				value={time}
				oninput={(event) => seek(event.currentTarget.valueAsNumber)}
			/>
		</div>
		<nav aria-label="Film chapters">
			{#each chapters as chapter, index (chapter.start)}
				<button
					type="button"
					aria-current={active === index ? 'step' : undefined}
					onclick={() => seek(chapter.start)}
				>
					{chapter.label}
				</button>
			{/each}
		</nav>
	{/if}
</main>
