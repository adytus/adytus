import { spawn } from 'node:child_process';
import { mkdir, mkdtemp, rename, rm } from 'node:fs/promises';
import { resolve } from 'node:path';
import { pipeline } from 'node:stream/promises';
import { chromium } from 'playwright-core';
import { build, preview } from 'vite';
import { buildAudioMix } from './audio.mjs';
import { duration, exportScale, fps, height, width } from './src/timeline.js';

const audioMix = await buildAudioMix();
await build();
const server = await preview({ preview: { host: '127.0.0.1', port: 0 } });

let browser;
let encoder;
let scratch;
try {
	const output = resolve('renders', 'adytus-film-receipt-1080p60.mp4');
	await mkdir(resolve('renders'), { recursive: true });
	scratch = await mkdtemp(resolve('renders', '.capture-'));
	const partial = resolve(scratch, 'film.mp4');
	browser = await chromium.launch({
		channel: process.env.PROMO_BROWSER_PATH ? undefined : 'chrome',
		executablePath: process.env.PROMO_BROWSER_PATH,
		headless: true
	});
	const page = await browser.newPage({ viewport: { width, height }, deviceScaleFactor: exportScale });
	page.on('pageerror', (error) => console.error(error));
	const { port } = server.httpServer.address();
	await page.goto(`http://127.0.0.1:${port}/?render`);
	await page.waitForFunction(() => Boolean(window.adytusPromo));
	await page.evaluate(() => window.adytusPromo.ready);
	await page.evaluate(() => document.fonts.ready);

	encoder = spawn(process.env.FFMPEG_PATH || 'ffmpeg', [
		'-y', '-loglevel', 'error', '-f', 'image2pipe', '-framerate', String(fps),
		'-c:v', 'mjpeg', '-i', 'pipe:0', '-i', audioMix,
		'-map', '0:v:0', '-map', '1:a:0',
		'-c:v', 'libx264', '-crf', '17', '-c:a', 'copy', '-shortest',
		'-vf', 'scale=out_color_matrix=bt709', '-pix_fmt', 'yuv420p',
		'-colorspace', 'bt709', '-color_primaries', 'bt709', '-color_trc', 'bt709',
		'-metadata', 'comment=Sketchfab models under CC BY 4.0 (https://creativecommons.org/licenses/by/4.0/). Vault Door by Ray Ferric (https://sketchfab.com/3d-models/20d25f3bae24417a9b6cc5ba690c62f5). Server Rack by Spellkaze (https://sketchfab.com/3d-models/62f6779cb7e448b19aaf58544c3c7218). VR Modern Gallery Room by mvrc.art (https://sketchfab.com/3d-models/499f13ada6234cb8a914a072c3013e82). MacBook Pro 16-inch 2021 by rtql8d (https://sketchfab.com/3d-models/macbook-pro-16-2021-8ac16bda501c4bcc8ba93ac3eb63a8e1). Wooden Table by FlukierJupiter (https://sketchfab.com/3d-models/0dc1c7d6cbab4d74bef7c4f82abf2caf). Monstera Deliciosa by ChubbyPanda (https://sketchfab.com/3d-models/1ab9bf841df04c07b1819be596327629). USB Stick by Vaxeon (https://sketchfab.com/3d-models/b9de9f354d3b4f9eb217ad9e67c3020f). Tablet folder by Arte Hexe (https://sketchfab.com/3d-models/tablet-folder-43976803a2b141c6b467408bda6f2ef7). SFX from Freesound.org under CC0.',
		'-movflags', '+faststart', partial
	], { stdio: ['pipe', 'ignore', 'inherit'] });
	const encoded = new Promise((resolve, reject) => {
		encoder.once('error', reject);
		encoder.once('close', (code) => {
			if (code === 0) resolve();
			else reject(new Error(`FFmpeg exited with code ${code}`));
		});
	});

	async function* frames() {
		for (let frame = 0; frame < duration * fps; frame++) {
			await page.evaluate((index) => window.adytusPromo.seekFrame(index), frame);
			yield await page.screenshot({ type: 'jpeg', quality: 96 });
			if ((frame + 1) % (fps * 4) === 0) console.log(`Captured ${(frame + 1) / fps}s / ${duration}s`);
		}
	}

	await Promise.all([pipeline(frames(), encoder.stdin), encoded]);
	await rename(partial, output);
	console.log(output);
} finally {
	encoder?.kill();
	try {
		await browser?.close();
	} finally {
		await new Promise((resolve) => server.httpServer.close(resolve));
		if (scratch) await rm(scratch, { recursive: true, force: true });
	}
}
