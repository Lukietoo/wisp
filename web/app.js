"use strict";

(() => {
  const canvas = document.getElementById("stage");
  const ctx = canvas.getContext("2d", { alpha: false });
  const $ = (id) => document.getElementById(id);

  const KEYS = ["particles", "scale", "curl", "speed", "octaves", "drift", "alpha", "fade"];
  const DECIMALS = { scale: 4, drift: 4, alpha: 2, fade: 3, curl: 1, speed: 1 };

  const state = {
    seed: randomSeed(),
    palette: "aurora",
    config: null,
    paused: false,
  };

  let image = null;
  let renderScale = 1;

  function randomSeed() {
    return Math.floor(Math.random() * 999999) + 1;
  }

  // ---------- URL hash <-> state ----------
  function readHash() {
    const h = new URLSearchParams(location.hash.slice(1));
    const out = {};
    const number = (k) => {
      const raw = h.get(k);
      if (raw === null || !raw.trim()) return undefined;
      const value = Number(raw);
      return Number.isFinite(value) ? value : undefined;
    };
    const seed = number("seed");
    // Go's WASM bridge reads a signed 32-bit integer. Don't let a malformed
    // link silently overflow it or send nonfinite numbers into the engine.
    if (Number.isInteger(seed) && seed >= -2147483648 && seed <= 2147483647) state.seed = seed;
    if (h.has("p")) state.palette = h.get("p");
    for (const k of KEYS) {
      const value = number(k);
      if (value === undefined) continue;
      const input = $(k);
      out[k] = Math.max(Number(input.min), Math.min(Number(input.max), value));
    }
    const mirror = number("mirror");
    if ([1, 2, 4].includes(mirror)) out.mirror = mirror;
    return out;
  }

  function writeHash() {
    const h = new URLSearchParams();
    h.set("seed", state.seed);
    h.set("p", state.palette);
    for (const k of [...KEYS, "mirror"]) h.set(k, +state.config[k].toFixed(5));
    history.replaceState(null, "", "#" + h.toString());
  }

  // ---------- sizing ----------
  function sizeCanvas() {
    // Simulate at CSS-pixel resolution (capped) — crisp enough, and fast.
    const w = window.innerWidth;
    const h = window.innerHeight;
    renderScale = Math.min(1, 1600 / Math.max(w, h));
    canvas.width = Math.max(1, Math.round(w * renderScale));
    canvas.height = Math.max(1, Math.round(h * renderScale));
    image = ctx.createImageData(canvas.width, canvas.height);
  }

  // ---------- UI ----------
  function toast(msg) {
    const t = $("toast");
    t.textContent = msg;
    t.classList.add("show");
    clearTimeout(toast._t);
    toast._t = setTimeout(() => t.classList.remove("show"), 1600);
  }

  function buildPalettes() {
    const root = $("palettes");
    root.innerHTML = "";
    for (const p of wisp.palettes()) {
      const b = document.createElement("button");
      b.className = "swatch";
      b.title = p.name;
      b.dataset.name = p.name;
      b.style.background = p.bg;
      const strip = document.createElement("span");
      for (const c of p.inks) {
        const i = document.createElement("i");
        i.style.background = c;
        strip.appendChild(i);
      }
      b.appendChild(strip);
      b.addEventListener("click", () => setPalette(p.name));
      root.appendChild(b);
    }
    markPalette();
  }

  function markSelected(button, selected) {
    button.classList.toggle("active", selected);
    button.setAttribute("aria-pressed", String(selected));
  }

  function markPalette() {
    document.querySelectorAll(".swatch").forEach((s) =>
      markSelected(s, s.dataset.name === state.palette)
    );
    const p = wisp.palettes().find((x) => x.name === state.palette);
    if (p) document.documentElement.style.setProperty("--accent", p.inks[0]);
  }

  function setPalette(name) {
    state.palette = name;
    wisp.setPalette(name);
    redrawIfPaused();
    markPalette();
    writeHash();
  }

  function syncControls() {
    for (const k of KEYS) {
      const input = $(k);
      input.value = state.config[k];
      document.querySelector(`output[data-for="${k}"]`).textContent =
        k in DECIMALS ? (+state.config[k]).toFixed(DECIMALS[k]) : state.config[k];
    }
    document.querySelectorAll("#mirror button").forEach((b) =>
      markSelected(b, +b.dataset.v === state.config.mirror)
    );
    $("seed").textContent = state.seed;
  }

  function applyConfig(patch) {
    state.config = wisp.setConfig({ ...state.config, ...patch });
    syncControls();
    writeHash();
  }

  function setCollapsed(collapsed) {
    $("panel").classList.toggle("collapsed", collapsed);
    $("toggle").setAttribute("aria-expanded", String(!collapsed));
  }

  function bindControls() {
    for (const k of KEYS) {
      $(k).addEventListener("input", (e) => applyConfig({ [k]: parseFloat(e.target.value) }));
    }
    document.querySelectorAll("#mirror button").forEach((b) =>
      b.addEventListener("click", () => {
        applyConfig({ mirror: +b.dataset.v });
        clearCanvas();
      })
    );

    $("reseed").onclick = reseed;
    $("pause").onclick = togglePause;
    $("clear").onclick = clearCanvas;
    $("save").onclick = savePNG;
    $("share").onclick = copyLink;
    $("toggle").onclick = () => setCollapsed(!$("panel").classList.contains("collapsed"));

    window.addEventListener("keydown", (e) => {
      if (e.defaultPrevented || e.isComposing || e.metaKey || e.ctrlKey || e.altKey) return;
      const target = e.target;
      if (target.isContentEditable || target.closest?.("input, textarea, select")) return;
      // Leave Space to the focused control, including the native keyup click.
      if (e.key === " " && target.closest?.("button, a[href]")) return;
      if (e.repeat) {
        if (e.key === " ") e.preventDefault();
        return;
      }
      switch (e.key.toLowerCase()) {
        case "r": reseed(); break;
        case " ": e.preventDefault(); togglePause(); break;
        case "c": clearCanvas(); break;
        case "s": savePNG(); break;
        case "l": copyLink(); break;
        case "h": document.body.classList.toggle("hide-ui"); break;
        case "p": cyclePalette(); break;
      }
    });
  }

  function reseed() {
    state.seed = randomSeed();
    wisp.reseed(state.seed);
    redrawIfPaused();
    syncControls();
    writeHash();
  }

  function cyclePalette() {
    const all = wisp.palettes().map((p) => p.name);
    setPalette(all[(all.indexOf(state.palette) + 1) % all.length]);
  }

  function togglePause() {
    state.paused = !state.paused;
    $("pause").textContent = state.paused ? "▶ play" : "❚❚ pause";
    if (state.paused) {
      if (pendingFrame !== null) cancelAnimationFrame(pendingFrame);
      pendingFrame = null;
      $("fps").textContent = "–";
    } else {
      frames = 0;
      last = performance.now();
      scheduleFrame();
    }
  }

  // Mutations which clear or resize the engine must still paint the current
  // pixels while paused, without calling step() and advancing the simulation.
  function redrawIfPaused() {
    if (!state.paused) return;
    wisp.copyPixels(image.data);
    ctx.putImageData(image, 0, 0);
  }

  function clearCanvas() {
    wisp.clear();
    redrawIfPaused();
  }

  function savePNG() {
    canvas.toBlob((blob) => {
      const a = document.createElement("a");
      a.href = URL.createObjectURL(blob);
      a.download = `wisp-${state.palette}-${state.seed}.png`;
      a.click();
      setTimeout(() => URL.revokeObjectURL(a.href), 1000);
      toast("saved png");
    });
  }

  async function copyLink() {
    writeHash();
    try {
      await navigator.clipboard.writeText(location.href);
      toast("link copied — this exact field");
    } catch {
      toast("copy failed — grab it from the address bar");
    }
  }

  // ---------- pointer ----------
  function bindPointer() {
    let down = false;
    const pos = (e) => [e.clientX * renderScale, e.clientY * renderScale];
    canvas.addEventListener("pointerdown", (e) => {
      down = true;
      canvas.setPointerCapture(e.pointerId);
      const [x, y] = pos(e);
      wisp.burst(x, y, Math.min(800, state.config.particles / 6) | 0);
      wisp.pointer(x, y, true);
    });
    canvas.addEventListener("pointermove", (e) => {
      if (!down) return;
      const [x, y] = pos(e);
      wisp.pointer(x, y, true);
    });
    const up = () => {
      down = false;
      wisp.pointer(0, 0, false);
    };
    canvas.addEventListener("pointerup", up);
    canvas.addEventListener("pointercancel", up);
  }

  // ---------- loop ----------
  let last = performance.now();
  let frames = 0;
  let pendingFrame = null;

  function scheduleFrame() {
    if (!state.paused && pendingFrame === null) {
      pendingFrame = requestAnimationFrame(frame);
    }
  }

  function frame(now) {
    pendingFrame = null;
    if (state.paused) return;
    wisp.step(image.data);
    ctx.putImageData(image, 0, 0);

    frames++;
    if (now - last > 500) {
      $("fps").textContent = Math.round((frames * 1000) / (now - last));
      frames = 0;
      last = now;
    }
    scheduleFrame();
  }

  // ---------- boot ----------
  window.onWispReady = () => {
    const overrides = readHash();
    sizeCanvas();
    const area = canvas.width * canvas.height;
    const defaults = { particles: Math.round(Math.min(9000, area / 180) / 500) * 500 || 1000 };
    state.config = wisp.init(canvas.width, canvas.height, state.seed, state.palette, {
      ...defaults,
      ...overrides,
    });
    state.palette = wisp.palettes().some((p) => p.name === state.palette) ? state.palette : "aurora";

    buildPalettes();
    bindControls();
    bindPointer();
    syncControls();
    writeHash();

    let rt;
    window.addEventListener("resize", () => {
      clearTimeout(rt);
      rt = setTimeout(() => {
        sizeCanvas();
        wisp.resize(canvas.width, canvas.height);
        redrawIfPaused();
      }, 150);
    });

    setCollapsed(window.innerWidth < 600);
    $("loading").classList.add("done");
    setTimeout(() => document.querySelector(".hint").style.opacity = "0", 7000);
    scheduleFrame();
  };

  const go = new Go();
  const load = WebAssembly.instantiateStreaming
    ? WebAssembly.instantiateStreaming(fetch("wisp.wasm"), go.importObject)
    : fetch("wisp.wasm").then((r) => r.arrayBuffer()).then((b) => WebAssembly.instantiate(b, go.importObject));

  load
    .then((r) => go.run(r.instance))
    .catch((err) => {
      console.error(err);
      document.querySelector("#loading span").textContent = "failed to load wasm: " + err.message;
    });
})();
