import {
	ACESFilmicToneMapping,
	AmbientLight,
	AnimationMixer,
	Box3,
	CanvasTexture,
	Color,
	DirectionalLight,
	EquirectangularReflectionMapping,
	FogExp2,
	Group,
	HemisphereLight,
	Matrix4,
	PerspectiveCamera,
	PointLight,
	Scene,
	SRGBColorSpace,
	Vector3,
	Vector4,
	WebGLRenderer
} from 'three';
import { GLTFLoader } from 'three/addons/loaders/GLTFLoader.js';
import vaultDoorUrl from './models/vault-door.glb?url';
import serverRackUrl from './models/server-rack.glb?url';
import galleryRoomUrl from './models/gallery-room.glb?url';
import macbookUrl from './models/macbook-pro.glb?url';
import woodenTableUrl from './models/wooden-table.glb?url';
import monsteraUrl from './models/monstera-plant.glb?url';
import usbKeyUrl from './models/usb-key.glb?url';
import documentUrl from './models/document-folder.glb?url';
import { chatCues, easeInOutAt, easeOutAt, lerp, sealTime, unlockCues, vaultAt } from './timeline.js';

// Reflected strips act as the long softboxes of a studio product photography setup.
function softboxes(warm = false) {
	const canvas = document.createElement('canvas');
	canvas.width = 1024;
	canvas.height = 512;
	const ctx = canvas.getContext('2d');
	ctx.fillStyle = warm ? '#383430' : '#1e1f2d';
	ctx.fillRect(0, 0, 1024, 512);
	const strips = warm
		? [
				[24, 36, 260, 128, '#fffaf0'],
				[330, 18, 86, 360, '#f3efe6'],
				[480, 56, 270, 110, '#ffffff'],
				[785, 110, 96, 240, '#e6dfd3'],
				[680, 360, 320, 88, '#ffd7be'],
				[30, 320, 420, 90, '#c8d4e8']
			]
		: [
				[18, 48, 220, 115, '#ffffff'],
				[307, 0, 48, 398, '#e8edff'],
				[463, 65, 252, 97, '#ffffff'],
				[777, 118, 84, 255, '#beb4ff'],
				[700, 370, 324, 82, '#ff977e'],
				[20, 310, 430, 95, '#7286ff']
			];
	for (const [x, y, w, h, color] of strips) {
		ctx.fillStyle = color;
		ctx.fillRect(x, y, w, h);
	}
	const texture = new CanvasTexture(canvas);
	texture.colorSpace = SRGBColorSpace;
	texture.mapping = EquirectangularReflectionMapping;
	return texture;
}

function normalizeModel(object, targetMaxSize) {
	const bounds = new Box3().setFromObject(object, true);
	const size = bounds.getSize(new Vector3());
	const center = bounds.getCenter(new Vector3());
	const maxDim = Math.max(size.x, size.y, size.z) || 1;
	const scale = targetMaxSize / maxDim;
	const wrapper = new Group();
	const centered = new Group();
	centered.position.copy(center).negate();
	centered.add(object);
	wrapper.add(centered);
	wrapper.scale.setScalar(scale);
	return { wrapper, centered, size: size.multiplyScalar(scale) };
}

function disposeObject(root) {
	const resources = new Set();
	root.traverse((object) => {
		if (!object.isMesh) return;
		resources.add(object.geometry);
		for (const material of [object.material].flat()) {
			if (!material) continue;
			resources.add(material);
			for (const value of Object.values(material)) {
				if (value?.isTexture) resources.add(value);
			}
		}
	});
	for (const item of resources) item.dispose();
}

function createBaseStage(canvas, width, height, { fov = 33, warm = false, clearColor = null, fog = null } = {}) {
	const renderer = new WebGLRenderer({ canvas, alpha: clearColor === null, antialias: true, preserveDrawingBuffer: true });
	renderer.setPixelRatio(Math.min(window.devicePixelRatio, 1.5));
	renderer.setSize(width, height, false);
	if (clearColor !== null) renderer.setClearColor(clearColor, 1);
	else renderer.setClearColor(0, 0);
	renderer.toneMapping = ACESFilmicToneMapping;
	renderer.toneMappingExposure = 1.22;

	const scene = new Scene();
	if (fog) scene.fog = new FogExp2(fog.color, fog.density);
	const environment = softboxes(warm);
	scene.environment = environment;
	scene.environmentIntensity = warm ? 1.45 : 1.55;

	const camera = new PerspectiveCamera(fov, width / height, 0.1, 80);
	camera.position.z = 8;

	const hemi = new HemisphereLight(warm ? 0xfff8ee : 0xdce0ff, warm ? 0x9b8f80 : 0x22202c, warm ? 0.95 : 0.7);
	const key = new DirectionalLight(0xfff5ea, 2.35);
	key.position.set(-3.2, 5.2, 5.2);
	const rim = new DirectionalLight(warm ? 0xd9e4ff : 0xbcb6ff, 2.0);
	rim.position.set(4.2, 3.4, -2.5);
	scene.add(hemi, key, rim, new AmbientLight(0xffffff, 0.28));

	return {
		renderer,
		scene,
		camera,
		key,
		rim,
		render: () => {
			camera.updateMatrixWorld();
			scene.updateMatrixWorld(true);
			renderer.render(scene, camera);
		},
		dispose() {
			disposeObject(scene);
			environment.dispose();
			renderer.dispose();
		}
	};
}

export async function loadFilmModels({ keyCanvas, macbookCanvas, vaultCanvas, display }) {
	const loader = new GLTFLoader();
	const [vaultDoor, serverRack, galleryRoom, macbook, woodenTable, monstera, usbKey, documentFolder] =
		await Promise.all(
			[
				vaultDoorUrl,
				serverRackUrl,
				galleryRoomUrl,
				macbookUrl,
				woodenTableUrl,
				monsteraUrl,
				usbKeyUrl,
				documentUrl
			].map((url) => loader.loadAsync(url))
		);

	// --- STAGE 1: HARDWARE SECURITY KEY (Shot 2: UnlockShot) ---
	const keyStage = createBaseStage(keyCanvas, 520, 620, { fov: 32, warm: true });
	const { wrapper: keyMesh } = normalizeModel(usbKey.scene, 3.15);
	const keyPivot = new Group();
	keyPivot.add(keyMesh);
	keyStage.scene.add(keyPivot);
	const keyAccent = new PointLight(0x52c788, 0, 8, 1.5);
	keyAccent.position.set(1.6, 0.6, 2.4);
	keyStage.scene.add(keyAccent);

	// --- STAGE 2: MACBOOK ON 3D SKETCHFAB STUDIO DESK (Shot 3: WorkspaceShot) ---
	const macbookGlass = macbook.scene.getObjectByName('Object_5')?.material;
	if (macbookGlass) {
		macbookGlass.transmission = 0;
		macbookGlass.transparent = false;
		macbookGlass.opacity = 1;
		macbookGlass.roughness = 0.55;
		macbookGlass.color.set('#121323');
	}
	const macbookBezel = macbook.scene.getObjectByName('Object_7')?.material;
	if (macbookBezel) macbookBezel.color.set('#000000');

	const macbookStage = createBaseStage(macbookCanvas, 1280, 720, { fov: 33, warm: true });
	const { wrapper: macbookNorm, size: macbookSize } = normalizeModel(macbook.scene, 4.35);
	const macbookPivot = new Group();
	macbookPivot.add(macbookNorm);

	// Ground the MacBook physically on FlukierJupiter's Wooden Table + ChubbyPanda's Monstera plant.
	const deskGroup = new Group();
	const { wrapper: tableNorm, size: tableSize } = normalizeModel(woodenTable.scene, 14.5);
	tableNorm.position.set(0.3, -macbookSize.y / 2 - tableSize.y / 2 + 0.04, -0.35);
	deskGroup.add(tableNorm);

	const { wrapper: plantNorm, size: plantSize } = normalizeModel(monstera.scene, 4.0);
	plantNorm.position.set(3.25, -macbookSize.y / 2 + plantSize.y / 2 - 0.12, -2.55);
	plantNorm.rotation.y = -0.55;
	deskGroup.add(plantNorm);

	macbookPivot.add(deskGroup);
	macbookStage.scene.add(macbookPivot);

	function projectDisplay(targetDisplay) {
		if (!targetDisplay) return;
		const matrix = new Matrix4()
			.multiplyMatrices(macbookStage.camera.projectionMatrix, macbookStage.camera.matrixWorldInverse)
			.multiply(macbook.scene.matrixWorld);
		const origin = new Vector4(-1.72, 2.34, -1.258, 1).applyMatrix4(matrix);
		const right = new Vector4(3.44 / targetDisplay.offsetWidth, 0, 0, 0).applyMatrix4(matrix);
		const down = new Vector4(0, -2.15 / targetDisplay.offsetHeight, 0, 0).applyMatrix4(matrix);
		const pixels = (point) =>
			[((point.x + point.w) * 1280) / 2, ((point.w - point.y) * 720) / 2, 0, point.w].map((v) => v / origin.w);
		targetDisplay.style.transform = `matrix3d(${[...pixels(right), ...pixels(down), 0, 0, 1, 0, ...pixels(origin)]})`;
		targetDisplay.style.visibility = 'visible';
	}

	// --- STAGE 3: REWORKED ARMORED VAULT + SERVER RACKS + GALLERY BAY (Shot 4: FileShot) ---
	const vaultStage = createBaseStage(vaultCanvas, 704, 720, {
		fov: 35,
		warm: false,
		clearColor: 0x16161d,
		fog: { color: 0x16161d, density: 0.048 }
	});

	// Architectural gallery room finished as matte charcoal-concrete enclosing the enclave bay.
	const { wrapper: roomNorm } = normalizeModel(galleryRoom.scene, 20);
	roomNorm.position.set(0, 1.4, -2.4);
	roomNorm.traverse((obj) => {
		if (!obj.isMesh || !obj.material) return;
		for (const mat of [obj.material].flat()) {
			mat.map = null;
			if (mat.color) mat.color.set('#272933');
			if (typeof mat.metalness === 'number') mat.metalness = 0.15;
			if (typeof mat.roughness === 'number') mat.roughness = 0.86;
		}
	});
	vaultStage.scene.add(roomNorm);

	// Hero reworked vault: Ray Ferric's rigged Armored Vault Door.
	const vaultPivot = new Group();
	const { wrapper: vaultNorm } = normalizeModel(vaultDoor.scene, 3.65);
	vaultPivot.add(vaultNorm);

	// Flanking Server Racks (Spellkaze) in the enclave bay.
	const { wrapper: rackLeft } = normalizeModel(serverRack.scene, 3.85);
	rackLeft.position.set(-2.9, -0.1, -1.75);
	rackLeft.rotation.y = 0.42;
	vaultPivot.add(rackLeft);

	const rackRight = rackLeft.clone(true);
	rackRight.position.set(2.95, -0.1, -1.95);
	rackRight.rotation.y = -0.46;
	vaultPivot.add(rackRight);

	// Document folder (Arte Hexe) gliding into the armored vault aperture before the door seals.
	const { wrapper: folderNorm } = normalizeModel(documentFolder.scene, 1.35);
	folderNorm.position.set(0, -0.22, 0.35);
	vaultPivot.add(folderNorm);

	vaultStage.scene.add(vaultPivot);

	const vaultInteriorLight = new PointLight(0xd8d0ff, 3.2, 8.5, 1.4);
	vaultInteriorLight.position.set(0, 0.3, -0.8);
	const vaultLockLight = new PointLight(0x52c788, 0, 7, 1.5);
	vaultLockLight.position.set(0.4, 0.2, 2.8);
	vaultStage.scene.add(vaultInteriorLight, vaultLockLight);

	const vaultMixer = new AnimationMixer(vaultDoor.scene);
	const vaultClip = vaultDoor.animations[0];
	if (vaultClip) {
		vaultMixer.clipAction(vaultClip).play();
	}
	const vaultDuration = vaultClip ? vaultClip.duration : 12.96;

	return {
		drawKey(t = 0, reducedMotion = false) {
			const unlocked = easeOutAt(t, unlockCues.unlocked, 0.52);
			if (reducedMotion) {
				keyStage.camera.position.set(0, 0, 7.2);
				keyPivot.position.set(0, 0, 0);
				keyPivot.rotation.set(0.28, -0.58, 0.16);
				keyAccent.intensity = t >= unlockCues.unlocked ? 2.4 : 0;
			} else {
				const enter = easeOutAt(t, 0, 0.72);
				keyStage.camera.position.set(0, 0, lerp(7.8, 6.9, enter));
				keyPivot.position.set(0, Math.sin(t * 1.6) * 0.08 + (1 - enter) * -0.45, 0);
				keyPivot.rotation.set(
					0.24 + Math.sin(t * 0.9) * 0.06,
					lerp(-1.15, -0.48, enter) + unlocked * 0.85 + t * 0.14,
					0.18 - unlocked * 0.14
				);
				keyAccent.intensity = unlocked * 2.8;
				keyStage.key.position.set(lerp(-3.5, -1.8, unlocked), 5.0, 5.2);
			}
			keyStage.render();
		},

		drawMacbook(t = 0, reducedMotion = false) {
			if (reducedMotion) {
				macbookStage.camera.position.set(-1.15, 0.2, 8.6);
				macbookPivot.position.set(0, 0, 0);
				macbookPivot.rotation.set(0.3, -0.18, -0.03);
				macbookStage.key.position.set(-3, 5, 5);
				macbookStage.render();
				projectDisplay(display);
				return;
			}
			const enter = easeOutAt(t, 0, 0.65);
			const push = easeInOutAt(t, chatCues.pushStart, chatCues.pushEnd - chatCues.pushStart);
			// Offset camera slightly left at establish so the laptop sits right of "Work on real files.", then center on push-in.
			macbookStage.camera.position.set(
				lerp(-1.12, 0.02, push),
				lerp(0.24, 0.44, push),
				lerp(9.1, 4.45, push) - enter * 0.25
			);
			macbookPivot.position.set(
				lerp(0.16, 0, enter),
				lerp(-0.18, 0, enter) - push * 0.12,
				0
			);
			macbookPivot.rotation.set(
				lerp(0.3, 0.07, push) - (1 - enter) * 0.04,
				lerp(-0.22, -0.01, push) + (1 - enter) * 0.07,
				lerp(-0.035, 0, push)
			);
			macbookStage.key.position.set(lerp(-4.0, -1.2, push), 5.2, 5.4);
			macbookStage.rim.position.set(lerp(4.4, 2.8, push), 3.1, -2.0);
			macbookStage.render();
			projectDisplay(display);
		},

		drawVault(t = 0, reducedMotion = false) {
			const v = vaultAt(t);
			// Ray Ferric's loop clip: ~0.96*dur is wide open, ~0.50*dur is sealed shut & bolted.
			const openClipTime = vaultDuration * 0.96;
			const closedClipTime = vaultDuration * 0.5;
			if (vaultClip) {
				const sealedMix = v.door * 0.8 + v.latch * 0.2;
				vaultMixer.setTime(
					reducedMotion ? (t < sealTime ? openClipTime : closedClipTime) : lerp(openClipTime, closedClipTime, sealedMix)
				);
			}

			if (reducedMotion) {
				folderNorm.visible = t < sealTime;
				folderNorm.position.set(0, -0.22, -0.4);
				vaultStage.camera.position.set(0, 0.1, 7.6);
				vaultPivot.rotation.set(0.08, 0.26, 0);
				vaultInteriorLight.intensity = t < sealTime ? 3.0 : 0.3;
				vaultLockLight.intensity = t >= sealTime ? 2.4 : 0;
			} else {
				// Document folder glides into the vault bay and disappears inside as the door closes.
				const slide = v.folderIn;
				folderNorm.visible = v.door < 0.72;
				folderNorm.position.set(lerp(0.55, 0, slide), lerp(-0.32, -0.18, slide), lerp(2.25, -0.85, slide));
				folderNorm.rotation.set(lerp(0.32, 0.06, slide), lerp(-0.42, 0.04, slide), lerp(-0.12, 0, slide));

				const dolly = easeInOutAt(t, 0.2, 4.3);
				const recoilX = v.doorHit * 0.02 + v.latchHit * 0.014;
				const recoilY = v.doorHit * -0.024 + v.latchHit * 0.018;
				vaultStage.camera.position.set(
					lerp(0.45, -0.15, dolly),
					lerp(0.24, 0.02, dolly),
					lerp(8.4, 6.75, dolly)
				);
				vaultPivot.rotation.set(
					lerp(0.12, 0.05, dolly) + recoilX,
					lerp(0.36, -0.08, dolly) + recoilY,
					0
				);
				vaultInteriorLight.intensity = Math.max(0.2, 3.4 * (1 - v.door * 1.1));
				vaultLockLight.intensity = v.confirmation * 2.8;
				vaultStage.key.position.set(lerp(-3.6, -1.6, dolly), 4.8, 5.4);
				vaultStage.rim.color = new Color(v.confirmation > 0.3 ? 0x92e3b8 : 0xbcb6ff);
			}
			vaultStage.render();
		},

		dispose() {
			vaultMixer.stopAllAction();
			vaultMixer.uncacheRoot(vaultDoor.scene);
			keyStage.dispose();
			macbookStage.dispose();
			vaultStage.dispose();
		}
	};
}
