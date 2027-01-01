// Runs the real compiled web/wisp.wasm in Node (no browser, no npm packages) and
// drives every function the page calls on the `wisp` object. Run after "make build":
//   node tests/wasm-api.cjs
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");

const web = path.resolve(__dirname, "../web");
require(path.join(web, "wasm_exec.js")); // defines globalThis.Go, as in the page

function paintedPixels(buf, bg) {
  let n = 0;
  for (let i = 0; i < buf.length; i += 4) {
    if (buf[i] !== bg[0] || buf[i + 1] !== bg[1] || buf[i + 2] !== bg[2]) n++;
  }
  return n;
}

function check(w) {
  const palettes = w.palettes();
  assert.equal(palettes.length, 7);
  for (const p of palettes) {
    assert.match(p.bg, /^#[0-9a-f]{6}$/);
    assert.ok(p.inks.length >= 4 && p.inks.every((c) => /^#[0-9a-f]{6}$/.test(c)), p.name);
  }

  const cfg = w.init(200, 120, 42, "ember", { particles: 3000, mirror: 2 });
  assert.equal(cfg.particles, 3000);
  assert.equal(cfg.mirror, 2);
  const buf = new Uint8ClampedArray(200 * 120 * 4);
  w.copyPixels(buf);
  const bg = Array.from(buf.slice(0, 3));
  assert.equal(paintedPixels(buf, bg), 0, "a fresh canvas is all background");
  assert.equal(buf[3], 255, "alpha is opaque");

  for (let i = 0; i < 30; i++) w.step(buf);
  const painted = paintedPixels(buf, bg);
  assert.ok(painted > 200 * 120 * 0.05, `only ${painted} pixels painted`);

  // Same seed and settings give the same frames, as the README promises.
  const again = new Uint8ClampedArray(buf.length);
  w.init(200, 120, 42, "ember", { particles: 3000, mirror: 2 });
  for (let i = 0; i < 30; i++) w.step(again);
  assert.deepEqual(again, buf, "the same seed drew a different image");

  // Out-of-range settings come back clamped.
  const clamped = w.setConfig({ particles: -5, octaves: 99, mirror: 3, alpha: 7 });
  assert.deepEqual([clamped.particles, clamped.octaves, clamped.mirror, clamped.alpha], [1, 6, 1, 1]);

  w.clear();
  w.copyPixels(buf);
  assert.equal(paintedPixels(buf, bg), 0, "clear restores the background");

  w.setPalette("paper");
  w.resize(80, 60);
  w.reseed(7);
  w.pointer(40, 30, true);
  w.burst(40, 30, 50);
  const small = new Uint8ClampedArray(80 * 60 * 4);
  for (let i = 0; i < 10; i++) w.step(small);
  w.pointer(0, 0, false);
  const paper = palettes.find((p) => p.name === "paper").bg;
  const paperBg = [1, 3, 5].map((i) => parseInt(paper.slice(i, i + 2), 16));
  assert.ok(paintedPixels(small, paperBg) > 0, "nothing drawn after resize and burst");
}

const go = new Go();
const timer = setTimeout(() => {
  console.error("wisp.wasm never called onWispReady");
  process.exit(1);
}, 20000);
globalThis.onWispReady = () => {
  clearTimeout(timer);
  try {
    check(globalThis.wisp);
  } catch (err) {
    console.error(err);
    process.exit(1);
  }
  console.log("wasm api: ok");
  process.exit(0);
};
WebAssembly.instantiate(fs.readFileSync(path.join(web, "wisp.wasm")), go.importObject)
  .then((r) => go.run(r.instance))
  .catch((err) => {
    console.error(err);
    process.exit(1);
  });
