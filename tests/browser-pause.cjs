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
    if (mobile) await page.locator("#toggle").click();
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

    await page.locator("#clear").click();
    await assertStillPausedAndCleared();
    await page.locator('[data-name="paper"]').click();
    await assertStillPausedAndCleared();
    await page.locator("#reseed").click();
    await assertStillPausedAndCleared();
    await page.locator('#mirror button[data-v="4"]').click();
    await assertStillPausedAndCleared();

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

    await page.locator("#pause").click();
    await page.waitForFunction(() => window.__pendingRAF() === 1);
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

(async () => {
  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  const base = "http://127.0.0.1:" + server.address().port;
  const browser = await chromium.launch({
    headless: true,
    ...(process.env.CHROMIUM_EXECUTABLE ? { executablePath: process.env.CHROMIUM_EXECUTABLE } : {}),
    args: ["--disable-dev-shm-usage"],
  });
  try {
    await run(browser, base, false);
    await run(browser, base, true);
  } finally {
    await browser.close();
    server.close();
  }
})().catch((err) => {
  console.error(err);
  server.close();
  process.exit(1);
});
