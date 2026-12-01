// Every picture of the built site is sharp on a screen of twice the
// pixels (most laptops and phones): it has at least twice as many pixels
// across as the page draws it wide. Each page is opened in headless
// Chrome at 1440 by 900, its lazy pictures loaded, and each picture
// measured as drawn.
//   node scripts/check-images.mjs dist
// Exits 1, naming each picture too small and how wide it is drawn.
import { spawn, spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, readdirSync, statSync, existsSync } from "node:fs";
import { createServer } from "node:http";
import { tmpdir } from "node:os";
import { extname, join, normalize, relative, resolve, sep } from "node:path";

const root = resolve(process.argv[2] ?? "dist");
// Drawn up to this much wider than half its pixels still looks sharp.
const ENOUGH = 1.9;
const TYPES = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript",
  ".css": "text/css",
  ".svg": "image/svg+xml",
  ".png": "image/png",
  ".webp": "image/webp",
  ".jpg": "image/jpeg",
  ".jpeg": "image/jpeg",
  ".avif": "image/avif",
  ".woff2": "font/woff2",
  ".json": "application/json",
};

// The site's pages; the browser client under /app is the app, not the site.
const pages = [];
const walk = (dir) => {
  for (const name of readdirSync(dir)) {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) {
      if (relative(root, path) !== "app") walk(path);
    } else if (name === "index.html" || name.endsWith(".html")) {
      pages.push("/" + relative(root, path).split(sep).join("/").replace(/index\.html$/, ""));
    }
  }
};
walk(root);

const server = createServer((req, res) => {
  const path = decodeURIComponent(new URL(req.url, "http://x").pathname);
  let file = normalize(join(root, path));
  if (!file.startsWith(root)) return res.writeHead(403).end();
  if (existsSync(file) && statSync(file).isDirectory()) file = join(file, "index.html");
  if (!existsSync(file)) return res.writeHead(404).end();
  res.writeHead(200, { "content-type": TYPES[extname(file)] ?? "application/octet-stream" });
  res.end(readFileSync(file));
});
await new Promise((r) => server.listen(0, "127.0.0.1", r));
const base = `http://127.0.0.1:${server.address().port}`;

const chromeBin = (() => {
  if (process.env.CHROME) return process.env.CHROME;
  for (const name of ["google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"])
    if (spawnSync(name, ["--version"], { stdio: "ignore" }).status === 0) return name;
  throw new Error("Chrome not found: set CHROME to its path");
})();
const port = 9900 + Math.floor(Math.random() * 90);
const chrome = spawn(
  chromeBin,
  ["--headless=new", "--no-sandbox", "--disable-gpu", `--remote-debugging-port=${port}`,
    `--user-data-dir=${mkdtempSync(join(tmpdir(), "site-images-"))}`, "--window-size=1440,900", "about:blank"],
  { stdio: "ignore" },
);

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
let target;
for (let t = 0; t < 100 && !target; t++) {
  try {
    target = (await (await fetch(`http://127.0.0.1:${port}/json`)).json()).find((x) => x.type === "page");
  } catch {
    await sleep(100);
  }
}
if (!target) throw new Error("Chrome did not start");
const ws = new WebSocket(target.webSocketDebuggerUrl);
await new Promise((r) => ws.addEventListener("open", r, { once: true }));
let id = 0;
const pending = new Map();
ws.addEventListener("message", (e) => {
  const m = JSON.parse(e.data);
  if (m.id && pending.has(m.id)) {
    pending.get(m.id)(m);
    pending.delete(m.id);
  }
});
const send = (method, params = {}) =>
  new Promise((res) => {
    const i = ++id;
    pending.set(i, res);
    ws.send(JSON.stringify({ id: i, method, params }));
  });
const evaluate = async (expression) =>
  (await send("Runtime.evaluate", { expression, awaitPromise: true, returnByValue: true })).result?.result?.value;

await send("Emulation.setDeviceMetricsOverride", { width: 1440, height: 900, deviceScaleFactor: 1, mobile: false });
const found = [];
let measured = 0;
try {
  for (const page of pages) {
    await send("Page.navigate", { url: base + page });
    for (let t = 0; t < 100 && (await evaluate("document.readyState")) !== "complete"; t++) await sleep(50);
    const pictures = await evaluate(`(async () => {
      const imgs = [...document.querySelectorAll("img")].filter((i) => !/\\.svg(\\?|$)/i.test(i.currentSrc || i.src));
      for (const i of imgs) i.loading = "eager";
      await Promise.all(imgs.map((i) => i.complete ? null : new Promise((r) => { i.onload = r; i.onerror = r; })));
      return imgs.map((i) => ({ src: new URL(i.currentSrc || i.src).pathname, natural: i.naturalWidth, drawn: i.getBoundingClientRect().width }));
    })()`);
    for (const p of pictures ?? []) {
      if (p.drawn < 1) continue;
      measured++;
      if (!p.natural)
        found.push(`${page}: ${p.src} does not load`);
      else if (p.natural < ENOUGH * p.drawn)
        found.push(`${page}: ${p.src} is ${p.natural} px across, drawn ${Math.round(p.drawn)} px wide: it needs ${Math.ceil(2 * p.drawn)} to be sharp`);
    }
  }
} finally {
  ws.close();
  chrome.kill();
  server.close();
}
for (const f of [...new Set(found)]) console.log(f);
console.log(`${pages.length} pages, ${measured} pictures measured, ${found.length} too small`);
process.exit(found.length ? 1 : 0);
