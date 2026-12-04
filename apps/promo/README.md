# Adytus product film

A silent 34-second product film grounded in how Adytus works: opens on *"Secure AI is hard. Adytus makes it simple."*, demonstrates passphrase-derived zero-knowledge keys and the recovery stub, follows a private board memo through real `ChatView` tool use and NEAR AI TEE inference, seals the file inside an armored 3D vault bay, and prints a verifiable Intel TDX enclave receipt.

## Preview

From this folder run `npm ci` and `npm run dev`. Open [the preview](http://localhost:4174) to play, scrub (`Space`, `ArrowLeft`/`ArrowRight`), or jump between shots.

## Export

Run `npm run render` with a WebGL 2 capable Google Chrome installation and FFmpeg on PATH. The renderer captures 2,040 frames and encodes a 1920 × 1080, 60 fps H.264 MP4 at `renders/adytus-film-receipt-1080p60.mp4`. Set `PROMO_BROWSER_PATH` or `FFMPEG_PATH` to override the executables.

The preview and exporter sample the same clock and cross-shot transition windows in `src/timeline.js`. Reduced-motion playback starts paused, uses crisp cuts without overlap motion, and holds static 3D camera angles.

## Sketchfab model credits

All GLBs include their original Sketchfab author, source, and CC BY 4.0 license metadata from the public Objaverse archive. The closing frame and MP4 metadata credit every artist.

- **Vault Door** by Ray Ferric · [Sketchfab](https://sketchfab.com/3d-models/20d25f3bae24417a9b6cc5ba690c62f5) · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- **Server Rack** by Spellkaze · [Sketchfab](https://sketchfab.com/3d-models/62f6779cb7e448b19aaf58544c3c7218) · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- **VR Modern Gallery Room** by Maxim Mavrichev (`mvrc.art`) · [Sketchfab](https://sketchfab.com/3d-models/499f13ada6234cb8a914a072c3013e82) · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- **MacBook Pro 16-inch 2021** by rtql8d · [Sketchfab](https://sketchfab.com/3d-models/macbook-pro-16-2021-8ac16bda501c4bcc8ba93ac3eb63a8e1) · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- **Wooden Table** by FlukierJupiter · [Sketchfab](https://sketchfab.com/3d-models/0dc1c7d6cbab4d74bef7c4f82abf2caf) · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- **Monstera Deliciosa Potted Mid-Century plant** by Pandurus (`ChubbyPanda`) · [Sketchfab](https://sketchfab.com/3d-models/1ab9bf841df04c07b1819be596327629) · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- **USB Stick** by Vaxeon · [Sketchfab](https://sketchfab.com/3d-models/b9de9f354d3b4f9eb217ad9e67c3020f) · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)
- **Tablet folder** by Arte Hexe · [Sketchfab](https://sketchfab.com/3d-models/tablet-folder-43976803a2b141c6b467408bda6f2ef7) · [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/)

## Audio credits

Synced via `audio.mjs` (FFmpeg `filter_complex` locked to `src/timeline.js`).

- **Mechanical Keyboard Typing (Treble Version)** by stu556 · [Freesound](https://freesound.org/s/450282/) · CC0
- **Success Chime** by Qvantor · [Freesound](https://freesound.org/s/878601/) · CC0
- **Paper Slide** by Veridiansunrise · [Freesound](https://freesound.org/s/157883/) · CC0
- **Whoosh_StutterMuted_ER_SFX_14** by Alex_hears_things · [Freesound](https://freesound.org/s/521052/) · CC0
- **Metal Door Opening & Closing** by iammokhtari · [Freesound](https://freesound.org/s/529721/) · CC0
- **epson receipt printer7** by azumarill · [Freesound](https://freesound.org/s/345057/) · CC0
- **SFX UI Button Click** by suntemple · [Freesound](https://freesound.org/s/253168/) · CC0
- **Background Music**: *Glossy Glitch* (from `2:02`, YouTube Audio Library)
