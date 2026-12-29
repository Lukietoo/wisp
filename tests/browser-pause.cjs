// Optional real-browser regression after "make build" (see README).
const { chromium } = require(process.env.PLAYWRIGHT_MODULE || "playwright");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const http = require("node:http");
const path = require("node:path");

const root = path.resolve(__dirname, "../web");
const types = {
  ".html": "text/html",
  ".css": "text/css",
  ".js": "text/javascript",
  ".wasm": "application/wasm",
};
const server = http.createServer((req, res) => {
  const file = path.join(root, req.url === "/" ? "index.html" : req.url.split("?")[0]);
  if (!file.startsWith(root + path.sep) || !fs.existsSync(file)) {
    res.writeHead(404).end();
    return;
  }
  res.setHeader("content-type", types[path.extname(file)] || "application/octet-stream");
  fs.createReadStream(file).pipe(res);
});

async function run(browser, base, mobile) {
  const page = await browser.newPage({
    viewport: mobile ? { width: 390, height: 760 } : { width: 720, height: 540 },
    deviceScaleFactor: 1,
    isMobile: mobile,
    hasTouch: mobile,
    acceptDownloads: true,
  });
  try {
    const errors = [];
    page.on("pageerror", (err) => errors.push(err.message));
    // The actual app is dependency-free apart from optional external fonts.
    // Abort those requests so this smoke test must work offline.
    await page.route("**/*", (r) =>
      r.request().url().startsWith(base + "/") ? r.continue() : r.abort()
    );
    await page.addInitScript(() => {
      const raf = window.requestAnimationFrame.bind(window);
      const caf = window.cancelAnimationFrame.bind(window);
      const pending = new Set();
      window.requestAnimationFrame = (cb) => {
        const id = raf((now) => { pending.delete(id); cb(now); });
        pending.add(id);
        return id;
      };
      window.cancelAnimationFrame = (id) => { pending.delete(id); caf(id); };
      window.__pendingRAF = () => pending.size;
    });

    await page.goto(base + "/#seed=11&p=aurora&particles=2500");
    await page.locator("#loading.done").waitFor({ state: "attached", timeout: 45000 });
    const toggle = page.locator("#toggle");
    assert.equal(await toggle.getAttribute("aria-expanded"), String(!mobile));
    if (mobile) await toggle.click();
    assert.equal(await toggle.getAttribute("aria-expanded"), "true");
    await page.evaluate(() => {
      const step = wisp.step;
      window.__steps = 0;
      wisp.step = (img) => { window.__steps++; return step(img); };
    });
    await page.waitForFunction(() => window.__steps > 15, null, { timeout: 30000 });

    const pixels = () => page.evaluate(() => {
      const canvas = document.querySelector("#stage");
      const d = canvas.getContext("2d").getImageData(0, 0, canvas.width, canvas.height).data;
      const name = document.querySelector(".swatch.active").dataset.name;
      const p = wisp.palettes().find((p) => p.name === name);
      const bg = [1, 3, 5].map((i) => parseInt(p.bg.slice(i, i + 2), 16));
      let nonBg = 0;
      for (let i = 0; i < d.length; i += 4) {
        if (d[i] !== bg[0] || d[i + 1] !== bg[1] || d[i + 2] !== bg[2]) nonBg++;
      }
      return { nonBg, steps: window.__steps, pending: window.__pendingRAF() };
    });

    await page.locator("#pause").click();
    const paused = await pixels();
    assert(paused.nonBg > 100, "need an actual painted field");
    assert.equal(paused.pending, 0);
    const assertStillPausedAndCleared = async () => {
      const result = await pixels();
      assert.equal(result.nonBg, 0);
      assert.equal(result.steps, paused.steps, "redraw must not advance simulation");
      assert.equal(result.pending, 0);
    };

    // Space activates the focused button. The global shortcut must not resume.
    await page.locator("#clear").focus();
    await page.keyboard.press("Space");
    await assertStillPausedAndCleared();
    await page.locator('[data-name="paper"]').press("Space");
    assert.equal(await page.locator('.swatch[aria-pressed="true"]').getAttribute("data-name"), "paper");
    await assertStillPausedAndCleared();
    await page.locator("#reseed").click();
    await assertStillPausedAndCleared();
    await page.locator('#mirror button[data-v="4"]').click();
    await assertStillPausedAndCleared();

    assert.equal(await page.locator('#mirror [aria-pressed="true"]').getAttribute("data-v"), "4");

    const resizedWidth = mobile ? 375 : 640;
    await page.setViewportSize({ width: resizedWidth, height: mobile ? 680 : 500 });
    await page.waitForFunction(
      (width) => document.querySelector("#stage").width === width, resizedWidth
    );
    await assertStillPausedAndCleared();

    const [download] = await Promise.all([
      page.waitForEvent("download"),
      page.locator("#save").click(),
    ]);
    const data = fs.readFileSync(await download.path()).toString("base64");
    const exported = await page.evaluate(async (data) => {
      const img = new Image();
      img.src = "data:image/png;base64," + data;
      await img.decode();
      const copy = document.createElement("canvas");
      copy.width = img.width;
      copy.height = img.height;
      const ctx = copy.getContext("2d");
      ctx.drawImage(img, 0, 0);
      const rgba = ctx.getImageData(0, 0, copy.width, copy.height).data;
      const source = document.querySelector("#stage").getContext("2d")
        .getImageData(0, 0, copy.width, copy.height).data;
      return rgba.every((value, index) => value === source[index]);
    }, data);
    assert(exported, "exported PNG must match freshly redrawn canvas");

    await page.evaluate(() => document.activeElement.blur());
    await page.keyboard.down("Space");
    await page.keyboard.down("Space"); // auto-repeat
    await page.keyboard.up("Space");
    assert.equal(await page.evaluate(() => window.__pendingRAF()), 1);
    // Two transitions before the next RAF must not leave a second loop queued.
    const pending = await page.evaluate(() => {
      const button = document.querySelector("#pause");
      button.click();
      button.click();
      return window.__pendingRAF();
    });
    assert.equal(pending, 1);
    await page.locator("#pause").click();
    assert.equal(await page.evaluate(() => window.__pendingRAF()), 0);
    assert.deepEqual(errors, []);
    console.log(mobile ? "390px mobile browser regression passed" : "desktop browser regression passed");
  } finally {
    await page.close();
  }
}

async function runHash(browser, base, mobile) {
  const page = await browser.newPage({
    viewport: mobile ? { width: 390, height: 760 } : { width: 720, height: 540 },
    deviceScaleFactor: 1, isMobile: mobile, hasTouch: mobile,
  });
  const errors = [];
  page.on("pageerror", (err) => errors.push(err.message));
  try {
    await page.route("**/*", (r) => r.request().url().startsWith(base + "/") ? r.continue() : r.abort());
    await page.goto(base + "/#seed=17&p=tide&particles=500&scale=NaN&curl=Infinity&speed=oops&drift=bad&alpha=9&fade=-5&octaves=999&mirror=9");
    await page.locator("#loading.done").waitFor({ state: "attached", timeout: 45000 });
    const h = new URLSearchParams(new URL(page.url()).hash.slice(1));
    assert.equal(h.get("seed"), "17");
    assert.equal(h.get("p"), "tide");
    assert.equal(h.get("particles"), "500");
    for (const [key, expected] of Object.entries({ scale:"0.0022",curl:"2",speed:"1.6",drift:"0.0016",alpha:"0.8",fade:"0",octaves:"6",mirror:"1" })) {
      assert.equal(h.get(key), expected, key);
    }
    assert.equal(await page.locator('output[data-for="scale"]').textContent(), "0.0022");
    // Require active, non-background pixels in the actual WASM-driven canvas.
    await page.waitForFunction(() => {
      const c = document.querySelector("#stage");
      const p = c.getContext("2d").getImageData(0,0,c.width,c.height).data;
      const bg = wisp.palettes().find(x => x.name === "tide").bg;
      const rgb = [1,3,5].map(i => parseInt(bg.slice(i,i+2),16));
      let n = 0;
      for (let i=0;i<p.length;i+=4) if (p[i]!==rgb[0]||p[i+1]!==rgb[1]||p[i+2]!==rgb[2]) n++;
      return n > 1000;
    }, null, {timeout: 30000});
    const normalized = page.url();
    await page.reload();
    await page.locator("#loading.done").waitFor({state:"attached",timeout:45000});
    assert.equal(page.url(), normalized, "normalized hash should reopen unchanged");
    assert.deepEqual(errors, []);
    console.log(mobile ? "390px malformed share-link recovery passed" : "desktop malformed share-link recovery passed");
  } finally {
    await page.close();
  }
}

(async () => {
  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  const base = "http://127.0.0.1:" + server.address().port;
  const browser = await chromium.launch({
    headless: true,
    ...(process.env.CHROMIUM_EXECUTABLE ? { executablePath: process.env.CHROMIUM_EXECUTABLE } : {}),
    args: ["--disable-dev-shm-usage", "--no-sandbox"],
  });
  try {
    await run(browser, base, false);
    await run(browser, base, true);
    await runHash(browser, base, false);
    await runHash(browser, base, true);
  } finally {
    await browser.close();
    server.close();
  }
})().catch((err) => {
  console.error(err);
  server.close();
  process.exit(1);
});
