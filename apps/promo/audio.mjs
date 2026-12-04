import { spawn } from 'node:child_process';
import { resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { chapters, chatCues, duration, sealTime, unlockCues } from './src/timeline.js';

const here = fileURLToPath(new URL('.', import.meta.url));
const audioDir = resolve(here, 'src', 'audio');
export const mixPath = resolve(audioDir, 'mix.m4a');

function runFfmpeg(args) {
	return new Promise((resolvePromise, reject) => {
		const proc = spawn(process.env.FFMPEG_PATH || 'ffmpeg', args, { stdio: ['ignore', 'ignore', 'inherit'] });
		proc.once('error', reject);
		proc.once('close', (code) => {
			if (code === 0) resolvePromise();
			else reject(new Error(`FFmpeg audio mix exited with code ${code}`));
		});
	});
}

export async function buildAudioMix(outFile = mixPath) {
	const tUnlock = chapters[1].start;
	const tWork = chapters[2].start;
	const tVault = chapters[3].start;
	const tProof = chapters[4].start;

	// Deterministic cue list locked directly to src/timeline.js.
	const cues = [
		{ file: 'whoosh.mp3', at: tUnlock - 0.08, start: 0.1, len: 0.55, vol: 0.22, fadeIn: 0.05, fadeOut: 0.22 },
		{ file: 'typing.mp3', at: tUnlock + unlockCues.typeStart, start: 4.0, len: unlockCues.typeEnd - unlockCues.typeStart + 0.05, vol: 0.45, fadeIn: 0.05, fadeOut: 0.08 },
		{ file: 'unlock.mp3', at: tUnlock + unlockCues.unlocked, start: 0, len: 0.95, vol: 0.32, fadeIn: 0.02, fadeOut: 0.25 },
		{ file: 'paper-slide.mp3', at: tUnlock + unlockCues.stubIn, start: 1.2, len: 0.45, vol: 0.28, fadeIn: 0.04, fadeOut: 0.14 },

		{ file: 'whoosh.mp3', at: tWork - 0.08, start: 0.1, len: 0.5, vol: 0.2, fadeIn: 0.05, fadeOut: 0.2 },
		{ file: 'check-tick.mp3', at: tWork + chatCues.toolStart, start: 0, len: 0.15, vol: 0.35, fadeIn: 0.01, fadeOut: 0.04 },
		{ file: 'check-tick.mp3', at: tWork + chatCues.toolDone, start: 0, len: 0.15, vol: 0.4, fadeIn: 0.01, fadeOut: 0.04 },
		{ file: 'unlock.mp3', at: tWork + chatCues.receipt, start: 0, len: 0.85, vol: 0.24, fadeIn: 0.02, fadeOut: 0.25 },

		{ file: 'paper-slide.mp3', at: tVault + 0.12, start: 1.2, len: 0.65, vol: 0.26, fadeIn: 0.05, fadeOut: 0.18 },
		{ file: 'vault-door.mp3', at: tVault + 1.65, start: 2.0, len: 2.5, vol: 0.52, fadeIn: 0.1, fadeOut: 0.32 },
		{ file: 'check-tick.mp3', at: tVault + sealTime, start: 0, len: 0.15, vol: 0.46, fadeIn: 0.01, fadeOut: 0.04 },

		{ file: 'receipt-printer.mp3', at: tProof + 0.24, start: 0, len: 3.65, vol: 0.46, fadeIn: 0.08, fadeOut: 0.18 },
		{ file: 'check-tick.mp3', at: tProof + 2.15, start: 0, len: 0.15, vol: 0.38, fadeIn: 0.01, fadeOut: 0.04 },
		{ file: 'check-tick.mp3', at: tProof + 2.85, start: 0, len: 0.15, vol: 0.38, fadeIn: 0.01, fadeOut: 0.04 },
		{ file: 'check-tick.mp3', at: tProof + 3.55, start: 0, len: 0.15, vol: 0.38, fadeIn: 0.01, fadeOut: 0.04 },
		{ file: 'unlock.mp3', at: tProof + 4.18, start: 0, len: 1.05, vol: 0.34, fadeIn: 0.02, fadeOut: 0.3 }
	];

	const inputs = ['-i', resolve(audioDir, 'bgm.mp3')];
	for (const cue of cues) inputs.push('-i', resolve(audioDir, cue.file));

	const filters = [
		`[0:a]atrim=start=122:duration=${duration},asetpts=PTS-STARTPTS,volume=0.22,afade=t=in:st=0:d=1.2,afade=t=out:st=${(duration - 2.0).toFixed(2)}:d=2.0[bgm]`
	];

	const mixLabels = ['[bgm]'];
	cues.forEach((cue, idx) => {
		const inputIdx = idx + 1;
		const delayMs = Math.max(0, Math.round(cue.at * 1000));
		const fadeOutStart = Math.max(0, cue.len - cue.fadeOut).toFixed(3);
		const label = `[s${idx}]`;
		filters.push(
			`[${inputIdx}:a]atrim=start=${cue.start}:duration=${cue.len.toFixed(3)},asetpts=PTS-STARTPTS,volume=${cue.vol},afade=t=in:st=0:d=${cue.fadeIn},afade=t=out:st=${fadeOutStart}:d=${cue.fadeOut},adelay=${delayMs}|${delayMs}${label}`
		);
		mixLabels.push(label);
	});

	filters.push(
		`${mixLabels.join('')}amix=inputs=${mixLabels.length}:duration=first:dropout_transition=0:normalize=0,alimiter=limit=0.92[out]`
	);

	await runFfmpeg([
		'-y',
		'-loglevel',
		'error',
		...inputs,
		'-filter_complex',
		filters.join(';'),
		'-map',
		'[out]',
		'-ar',
		'48000',
		'-ac',
		'2',
		'-c:a',
		'aac',
		'-b:a',
		'192k',
		outFile
	]);
	return outFile;
}

if (process.argv[1] && resolve(process.argv[1]) === resolve(fileURLToPath(import.meta.url))) {
	await buildAudioMix();
	console.log(`Built audio mix: ${mixPath}`);
}
