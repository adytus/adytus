export const width = 1280;
export const height = 720;
export const fps = 60;
export const exportScale = 1.5;
export const duration = 34;

export const chapters = [
	{ start: 0, label: 'Intro', overlap: 0.36 },
	{ start: 3.6, label: 'Unlock', overlap: 0.4 },
	{ start: 8.8, label: 'Workspace', overlap: 0.38 },
	{ start: 17.2, label: 'Vault', overlap: 0.36 },
	{ start: 22.8, label: 'Enclave proof', overlap: 0.42 },
	{ start: 29.8, label: 'Adytus', overlap: 0 }
];

export const clamp = (value) => Math.min(1, Math.max(0, value));
export const lerp = (a, b, t) => a + (b - a) * t;
export const progress = (time, start, length) => clamp((time - start) / length);

// Exact cubic-bezier solver for deterministic frame-by-frame sampling.
function cubicBezier(x1, y1, x2, y2) {
	const cx = 3 * x1;
	const bx = 3 * (x2 - x1) - cx;
	const ax = 1 - cx - bx;
	const cy = 3 * y1;
	const by = 3 * (y2 - y1) - cy;
	const ay = 1 - cy - by;
	const sampleX = (t) => ((ax * t + bx) * t + cx) * t;
	const sampleY = (t) => ((ay * t + by) * t + cy) * t;
	const sampleDerivX = (t) => (3 * ax * t + 2 * bx) * t + cx;
	return (x) => {
		const target = clamp(x);
		if (target === 0 || target === 1) return target;
		let t = target;
		for (let i = 0; i < 6; i++) {
			const dx = sampleX(t) - target;
			if (Math.abs(dx) < 1e-5) break;
			const deriv = sampleDerivX(t);
			if (Math.abs(deriv) < 1e-6) break;
			t -= dx / deriv;
		}
		return sampleY(clamp(t));
	};
}

export const easeOutCurve = cubicBezier(0.23, 1, 0.32, 1);
export const easeInOutCurve = cubicBezier(0.77, 0, 0.175, 1);
export const easeDrawerCurve = cubicBezier(0.32, 0.72, 0, 1);

export const easeOut = (value) => easeOutCurve(value);
export const easeOutAt = (time, start, length) => easeOutCurve(progress(time, start, length));
export const easeInOutAt = (time, start, length) => easeInOutCurve(progress(time, start, length));
export const easeDrawerAt = (time, start, length) => easeDrawerCurve(progress(time, start, length));

export function smooth(time, start, length) {
	const t = progress(time, start, length);
	return t * t * (3 - 2 * t);
}

// Deterministic damped harmonic spring (0 -> 1).
export function springAt(time, start, { stiffness = 220, damping = 22, mass = 1 } = {}) {
	const dt = time - start;
	if (dt <= 0) return 0;
	const w0 = Math.sqrt(stiffness / mass);
	const zeta = damping / (2 * Math.sqrt(stiffness * mass));
	if (zeta < 1) {
		const wd = w0 * Math.sqrt(1 - zeta * zeta);
		const decay = Math.exp(-zeta * w0 * dt);
		return 1 - decay * (Math.cos(wd * dt) + ((zeta * w0) / wd) * Math.sin(wd * dt));
	}
	const decay = Math.exp(-w0 * dt);
	return 1 - decay * (1 + w0 * dt);
}

// Damped mechanical impulse (starts at 0, kicks briefly, settles to 0).
export function impulseAt(time, start, { frequency = 22, decay = 9 } = {}) {
	const dt = time - start;
	if (dt <= 0) return 0;
	return Math.sin(dt * frequency) * Math.exp(-dt * decay);
}

export const chapterAt = (time) => chapters.findLastIndex((chapter) => time >= chapter.start);

// Cross-shot transition window state for compositor-only overlaps.
export function shotState(time, index, reducedMotion = false) {
	const chapter = chapters[index];
	const next = chapters[index + 1];
	const prev = chapters[index - 1];
	const end = next ? next.start : duration;
	const inOverlap = prev ? prev.overlap : 0;
	const outOverlap = chapter.overlap;

	if (reducedMotion) {
		const active = chapterAt(time) === index;
		return { visible: active, local: Math.max(0, time - chapter.start), enter: 1, exit: 0 };
	}

	const startVis = chapter.start;
	const endVis = next ? end + outOverlap : duration + 1;
	const visible = time >= startVis && time < endVis;
	const local = Math.max(0, time - chapter.start);
	const enter = inOverlap > 0 ? easeInOutAt(time, chapter.start, inOverlap) : 1;
	const exit = next && outOverlap > 0 ? easeInOutAt(time, end, outOverlap) : 0;
	return { visible, local, enter, exit };
}

// Shot 2 (Unlock & Key) local cues.
export const unlockCues = {
	typeStart: 0.42,
	typeEnd: 1.48,
	deriveStart: 1.55,
	unlocked: 2.08,
	stubIn: 2.38
};

// Shot 3 (Workspace) local cues.
export const chatCues = {
	pushStart: 0.72,
	pushEnd: 1.68,
	closeup: 1.38,
	toolStart: 2.05,
	toolDone: 3.15,
	reply: 3.55,
	highlight: 4.18,
	artifacts: 4.35,
	receipt: 6.15,
	baton: 7.55
};

// Shot 4 (Reworked Vault) local cues.
const doorStart = 1.65;
const doorDuration = 1.85;
const lockDuration = 0.55;
export const sealTime = doorStart + doorDuration + lockDuration;

export function vaultAt(time) {
	const doorRaw = progress(time, doorStart, doorDuration);
	const lockRaw = progress(time, doorStart + doorDuration, lockDuration);
	return {
		folderIn: easeOutAt(time, 0.12, 1.35),
		door: easeInOutCurve(doorRaw),
		latch: easeOutCurve(lockRaw),
		progress: clamp(doorRaw * 0.72 + lockRaw * 0.28),
		doorHit: impulseAt(time, doorStart + doorDuration, { frequency: 24, decay: 10 }),
		latchHit: impulseAt(time, sealTime, { frequency: 32, decay: 12 }),
		confirmation: easeOutAt(time, sealTime, 0.26)
	};
}

// Shot 5 (Enclave Proof) thermal receipt cues.
export const receiptHeight = 504;

function stepperProgress(t, start, length, pulses) {
	const raw = progress(t, start, length);
	if (raw <= 0 || raw >= 1) return raw;
	const base = easeDrawerCurve(raw);
	const envelope = Math.sin(Math.PI * raw);
	const ripple = Math.sin(raw * pulses * Math.PI * 2) / (pulses * Math.PI * 2);
	return clamp(base + ripple * 0.4 * envelope);
}

export function paperAt(t, reducedMotion) {
	const start = 0.24;
	const length = 3.65;
	const pulses = 16;
	const feed = reducedMotion ? Number(t >= start) : stepperProgress(t, start, length, pulses);
	const travel = 16 + (receiptHeight - 16) * feed;
	const feeding = !reducedMotion && t >= start && t < start + length;
	const settleSpring = reducedMotion ? 0 : impulseAt(t, start + length, { frequency: 18, decay: 6.5 });
	const curl = reducedMotion
		? 0
		: Math.sin(Math.PI * progress(t, start, length)) * 3.4 + settleSpring * 2.2;
	const checks = [
		easeOutAt(t, 2.15, 0.26),
		easeOutAt(t, 2.85, 0.26),
		easeOutAt(t, 3.55, 0.26)
	];
	return {
		travel,
		feed,
		feeding,
		curl,
		checks,
		verdict: easeOutAt(t, 4.18, 0.28),
		verdictSpring: reducedMotion ? Number(t >= 4.18) : springAt(t, 4.18, { stiffness: 280, damping: 24 })
	};
}
