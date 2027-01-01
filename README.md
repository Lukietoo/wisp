<p align="center">
  <img src="assets/hero.png" alt="wisp flow field" width="100%">
</p>

<h1 align="center">wisp</h1>

<p align="center">
  <b>Paint with thousands of particles drifting through an evolving noise field.</b><br>
  Pure Go, compiled to WebAssembly, rendered straight into a canvas. No JS frameworks, no WebGL, no dependencies.
</p>

<p align="center">
  <a href="https://lukietoo.github.io/wisp/"><img alt="live demo" src="https://img.shields.io/badge/demo-live-3cf2c3?style=for-the-badge&logo=githubpages&logoColor=white"></a>
  <a href="https://github.com/Lukietoo/wisp/actions/workflows/ci.yml"><img alt="ci" src="https://img.shields.io/github/actions/workflow/status/Lukietoo/wisp/ci.yml?branch=main&style=for-the-badge&label=ci"></a>
  <img alt="go" src="https://img.shields.io/badge/go-1.24+-00ADD8?style=for-the-badge&logo=go&logoColor=white">
  <img alt="wasm" src="https://img.shields.io/badge/webassembly-654FF0?style=for-the-badge&logo=webassembly&logoColor=white">
  <a href="LICENSE"><img alt="license" src="https://img.shields.io/badge/license-MIT-9b5de5?style=for-the-badge"></a>
</p>

<p align="center">
  <a href="https://lukietoo.github.io/wisp/"><b>▶ Try it in your browser</b></a>
</p>

---

## ✦ What is this?

wisp is a toy for making generative art with **flow fields**. Every particle reads an angle from layered
3D Perlin noise, eases toward it, and leaves an alpha-blended trail. The third noise dimension slowly
advances over time, so the whole field keeps breathing and the image never settles.

The whole simulation, including noise, particles, line rasterization, and trail fading, is written in plain Go
and runs as WebAssembly. JavaScript only handles input and pushes the finished pixel buffer to the canvas once per frame.

## 🎨 Gallery

<table>
  <tr>
    <td><img src="assets/ember.png" alt="ember, mirrored"></td>
    <td><img src="assets/tide.png" alt="tide"></td>
  </tr>
  <tr>
    <td align="center"><sub><code>ember</code> · mirror · curl 3</sub></td>
    <td align="center"><sub><code>tide</code> · scale 0.0035</sub></td>
  </tr>
  <tr>
    <td><img src="assets/vapor.png" alt="vapor, quad symmetry"></td>
    <td><img src="assets/paper.png" alt="paper"></td>
  </tr>
  <tr>
    <td align="center"><sub><code>vapor</code> · quad symmetry</sub></td>
    <td align="center"><sub><code>paper</code> · low opacity</sub></td>
  </tr>
  <tr>
    <td><img src="assets/moss.png" alt="moss"></td>
    <td><img src="assets/mono.png" alt="mono"></td>
  </tr>
  <tr>
    <td align="center"><sub><code>moss</code> · 5 octaves</sub></td>
    <td align="center"><sub><code>mono</code> · curl 4.5</sub></td>
  </tr>
</table>

Every image above was rendered headlessly with the bundled CLI (see [below](#-headless-rendering)).

## ⚡ Features

- **Live, interactive field**: drag to stir particles into a vortex, click to fire a burst
- **7 palettes**: `aurora`, `ember`, `tide`, `moss`, `vapor`, `paper`, `mono`
- **Symmetry modes**: none, bilateral mirror, or four-way kaleidoscope
- **Tweak everything live**: particle count, noise scale, curl, speed, octaves, drift, opacity, trail fade
- **Shareable links**: the full state (seed, palette, settings) lives in the URL hash
- **Export PNG** in one keystroke
- **Headless renderer**: the same engine runs as a CLI that writes PNGs
- **Deterministic**: the same seed and settings always give the same picture

## ⌨️ Controls

| Input | Action |
|---|---|
| drag | swirl particles around the cursor |
| click | burst particles outward |
| <kbd>R</kbd> | new random seed |
| <kbd>P</kbd> | cycle palette |
| <kbd>Space</kbd> | pause / play |
| <kbd>C</kbd> | clear canvas |
| <kbd>S</kbd> | save PNG |
| <kbd>L</kbd> | copy share link |
| <kbd>H</kbd> | hide UI (zen mode) |

## 🚀 Run locally

```bash
git clone https://github.com/Lukietoo/wisp
cd wisp
make serve        # builds wisp.wasm and serves ./web on :8080
```

Then open <http://localhost:8080>. You'll need Go 1.24+ and Python 3 (only used for the static file server).

## 🖼 Headless rendering

```bash
go run ./cmd/wisp-render -palette vapor -mirror 4 -seed 77 -w 2560 -h 1440 -o wallpaper.png
```

<details>
<summary>All flags</summary>

```
-w, -h        image size                    (1600×900)
-seed         noise seed                    (random)
-palette      aurora|ember|tide|moss|vapor|paper|mono
-frames       simulation steps              (420)
-particles    particle count                (7000)
-scale        noise frequency               (0.0022)
-curl         turns per noise unit          (2.0)
-speed        pixels per step               (1.6)
-octaves      fBm octaves 1–6               (3)
-alpha        ink opacity 0–1               (0.28)
-fade         trail fade 0–1                (0.012)
-drift        field evolution speed         (0.0016)
-mirror       symmetry 1, 2 or 4            (1)
-o            output path                   (wisp.png)
```
</details>

Handy for wallpapers. Try `-w 3840 -h 2160 -particles 20000`.

## 🧠 How it works

```
                ┌──────────────── Go (wasm) ────────────────┐
 pointer / UI → │ field.Sim                                 │
                │   ├─ noise.Perlin  3D gradient noise + fBm │
                │   ├─ particles     angle = fbm(x,y,t)·2π·curl
                │   ├─ line()        DDA, alpha blend → RGBA │
                │   └─ fade()        pull pixels toward bg   │
                └───────────────┬───────────────────────────┘
                                │ js.CopyBytesToJS (1 copy / frame)
                                ▼
                        canvas.putImageData
```

```
cmd/
  wisp/          wasm entry point: exposes a tiny `wisp` API to JS
  wisp-render/   headless PNG renderer
internal/
  noise/         seeded Perlin noise + fractal Brownian motion
  field/         particle simulation and software rasterizer
  palette/       color schemes
web/             index.html, app.js, style.css
```

A few details worth knowing:

- **Trails that actually disappear.** Fading 8-bit color by a percentage stalls once the change rounds to zero,
  which leaves permanent "ghost" smudges. `fade()` always moves each channel at least one step toward the background, so the canvas fully recovers.
- **Life envelope.** Each particle's opacity follows `sin(π · age/life)`, so strokes fade in and out smoothly and you don't get hard dots at spawn points.
- **Velocity easing.** Particles steer toward the field direction (`v += (target − v) · 0.25`) rather than snapping to it, which gives longer, rounder arcs.
- **One copy per frame.** The engine owns the pixel buffer, and JS gets it through a single `CopyBytesToJS` into an `ImageData`. At 1024×768 with 4.5k particles a frame takes about 6 ms in Chrome.

## 🧪 Development

```bash
make test     # go vet + race-enabled tests
make bench    # noise + simulation benchmarks
make build    # compile web/wisp.wasm
make wasm-test  # run the compiled wasm in Node and drive its JS API (needs Node 18+)
```

Pause freezes simulation steps, but clear, reseed, palette or symmetry changes and resizing still redraw the canvas immediately. PNG export captures that displayed image.

An optional browser smoke test checks those paused actions, PNG export and rapid pause/resume with the real compiled WASM on desktop and mobile. After `make build`, install Playwright and Chromium in a separate temporary tools directory, and run:

```bash
PLAYWRIGHT_MODULE=/path/to/node_modules/playwright node tests/browser-pause.cjs
```

Set `CHROMIUM_EXECUTABLE` if using an existing Chromium binary instead of Playwright's browser. No application dependencies are added.

The demo is deployed to GitHub Pages by [`.github/workflows/pages.yml`](.github/workflows/pages.yml) on every push to `main`.

## 🙏 Inspiration

Flow fields have a long history in generative art. These were especially inspiring:

- Tyler Hobbs's essay *Flow Fields*
- Ken Perlin's *Improved Noise* reference implementation
- The many particle and flow-field sketches in the Processing and p5.js communities

## License

[MIT](LICENSE)
