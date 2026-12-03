// Browser tests for the web client, driven through the Chrome DevTools
// Protocol with no extra packages. start() serves the production build
// (dist/) on a free port, launches headless Chrome and returns helpers.
//
// Chrome is found through $CHROME, else the usual names on the PATH.

import { spawn, spawnSync } from "node:child_process";
import { createServer } from "node:http";
import { mkdtempSync, readFileSync, existsSync, statSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, extname, dirname, normalize } from "node:path";
import { fileURLToPath } from "node:url";
import { startIdp } from "./idp.mjs";

const here = dirname(fileURLToPath(import.meta.url));
export const fixtures = join(here, "fixtures");
export const samples = join(here, "..", "samples");
const dist = join(here, "..", "dist");

export const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

const TYPES = {
  ".html": "text/html; charset=utf-8",
  ".js": "text/javascript",
  ".css": "text/css",
  ".wasm": "application/wasm",
  ".json": "application/json",
  ".svg": "image/svg+xml",
  ".png": "image/png",
  ".woff2": "font/woff2",
};

// The pages get the team server's Content-Security-Policy, read from its
// source, so every test runs the app under the policy it is served with.
const POLICY = (() => {
  const go = readFileSync(join(here, "..", "..", "server", "server.go"), "utf8");
  const decl = go.match(/const WebPolicy = ([\s\S]*?)\n\n/);
  if (!decl) throw new Error("server/server.go has no WebPolicy");
  return [...decl[1].matchAll(/"([^"]*)"/g)].map((m) => m[1]).join("");
})();

function serve() {
  if (!existsSync(join(dist, "index.html")))
    throw new Error(
      "dist/ is missing: run `make wasm` and `npm run build` first",
    );
  const server = createServer((req, res) => {
    const path = decodeURIComponent(new URL(req.url, "http://x").pathname);
    let file = normalize(join(dist, path));
    if (!file.startsWith(dist)) {
      res.writeHead(403).end();
      return;
    }
    if (!existsSync(file) || statSync(file).isDirectory())
      file = join(dist, "index.html");
    res.writeHead(200, {
      "Content-Type": TYPES[extname(file)] ?? "application/octet-stream",
      "Content-Security-Policy": POLICY,
    });
    res.end(readFileSync(file));
  });
  return new Promise((resolve) =>
    server.listen(0, "127.0.0.1", () => resolve(server)),
  );
}

function findChrome() {
  if (process.env.CHROME) return process.env.CHROME;
  for (const name of [
    "google-chrome",
    "google-chrome-stable",
    "chromium",
    "chromium-browser",
    "chrome",
  ]) {
    if (spawnSync(name, ["--version"], { stdio: "ignore" }).status === 0)
      return name;
  }
  throw new Error("Chrome not found: set CHROME to its path");
}

/**
 * Starts the team server ($INTERLINEA_SERVER, a built interlinea-server)
 * on a free port with the production build as its web app, a fresh data
 * folder and an administrator, and waits until it answers.
 */
async function startTeamServer() {
  const idp = await startIdp();
  const bin = process.env.INTERLINEA_SERVER;
  if (!bin || !existsSync(bin))
    throw new Error("set INTERLINEA_SERVER to a built interlinea-server");
  if (!existsSync(join(dist, "index.html")))
    throw new Error("dist/ is missing: run `make wasm` and `npm run build` first");
  const probe = createServer();
  await new Promise((r) => probe.listen(0, "127.0.0.1", r));
  const port = probe.address().port;
  await new Promise((r) => probe.close(r));
  const data = mkdtempSync(join(tmpdir(), "interlinea-srv-"));
  const log = [];
  const proc = spawn(
    bin,
    [
      "-addr", `127.0.0.1:${port}`, "-data", data, "-web", dist, "-public-url", `http://127.0.0.1:${port}`,
      "-oidc-issuer", idp.issuer, "-oidc-client-id", idp.clientId, "-oidc-name", "Test IdP", "-oidc-create-users",
    ],
    {
      env: {
        ...process.env,
        INTERLINEA_ADMIN_USER: "anna",
        INTERLINEA_ADMIN_PASSWORD: ADMIN_PASSWORD,
      },
      stdio: ["ignore", "pipe", "pipe"],
    },
  );
  proc.stdout.on("data", (b) => log.push(String(b)));
  proc.stderr.on("data", (b) => log.push(String(b)));
  const url = `http://127.0.0.1:${port}`;
  for (let i = 0; i < 300; i++) {
    try {
      if ((await fetch(`${url}/healthz`)).ok)
        return {
          url,
          idp,
          close: () => {
            proc.kill();
            idp.close();
          },
          log: () => log.join(""),
        };
    } catch {
      // Starting.
    }
    await sleep(100);
  }
  proc.kill();
  idp.close();
  throw new Error(`the team server did not start:\n${log.join("")}`);
}

export const ADMIN_PASSWORD = "a long enough password";

/** Calls the team server's API from the test, as another person would. */
export async function call(url, method, path, token, body) {
  const res = await fetch(url + path, {
    method,
    headers: {
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...(body !== undefined ? { "Content-Type": "application/json" } : {}),
    },
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });
  const text = await res.text();
  let json = null;
  try {
    json = text ? JSON.parse(text) : null;
  } catch {
    json = text;
  }
  if (!res.ok) throw new Error(`${method} ${path}: ${res.status} ${text}`);
  return json;
}

export async function start({ teamServer = false } = {}) {
  const team = teamServer ? await startTeamServer() : null;
  const server = team ? null : await serve();
  const base = team ? team.url : `http://127.0.0.1:${server.address().port}`;
  const profile = mkdtempSync(join(tmpdir(), "interlinea-e2e-"));
  const downloads = mkdtempSync(join(tmpdir(), "interlinea-dl-"));
  const chrome = spawn(
    findChrome(),
    [
      "--headless=new",
      "--no-sandbox",
      "--disable-gpu",
      // A free port, which Chrome writes in DevToolsActivePort: a port
      // picked here may be taken.
      "--remote-debugging-port=0",
      `--user-data-dir=${profile}`,
      "--window-size=1440,1000",
      "about:blank",
    ],
    { stdio: ["ignore", "ignore", "pipe"] },
  );
  // What Chrome says, for when it does not start.
  let chromeSaid = "";
  let chromeExit = null;
  chrome.stderr.on("data", (d) => (chromeSaid = (chromeSaid + d).slice(-4000)));
  chrome.on("exit", (code, signal) => (chromeExit = signal || code));

  let ws;
  let id = 0;
  const pending = new Map();
  const errors = [];
  let failed = 0;
  let passed = 0;

  // A protocol call that gets no answer in 30 seconds fails the test
  // instead of hanging it.
  const send = (method, params = {}) =>
    new Promise((res, rej) => {
      const i = ++id;
      const timer = setTimeout(() => {
        pending.delete(i);
        rej(new Error(`${method} got no answer in 30 s`));
      }, 30000);
      pending.set(i, {
        res: (v) => {
          clearTimeout(timer);
          res(v);
        },
        rej,
      });
      ws.send(JSON.stringify({ id: i, method, params }));
    });
  const evaluate = async (expr) => {
    const r = await send("Runtime.evaluate", {
      expression: expr,
      awaitPromise: true,
      returnByValue: true,
    });
    if (r.exceptionDetails)
      throw new Error(
        r.exceptionDetails.exception?.description ??
          JSON.stringify(r.exceptionDetails),
      );
    return r.result.value;
  };
  // What is clicked may still be on its way after a page load or a step,
  // or greyed out while a file is read: it is waited for, as a person
  // waits for the button. It is clicked as a person clicks: scrolled into
  // view, then pressed with the mouse at its middle, which fails when
  // something else stands there and would take the click.
  const click = async (sel, txt) => {
    const script = `(() => {
      const els = [...document.querySelectorAll(${JSON.stringify(sel)})];
      const el = ${txt ? `els.find(e => e.textContent.includes(${JSON.stringify(txt)}))` : "els[0]"};
      if (!el) return { why: "not found" };
      if (el.disabled) return { why: "disabled" };
      el.scrollIntoView({ block: "center", inline: "center" });
      // A link that wraps has a box per line: its first line is pressed.
      const r = [...el.getClientRects()].find((b) => b.width && b.height);
      if (!r) return { why: "not shown" };
      const x = r.left + r.width / 2, y = r.top + r.height / 2;
      const hit = document.elementFromPoint(x, y);
      const mine = hit && (hit === el || el.contains(hit) || (el.labels && [...el.labels].some((l) => l.contains(hit))));
      if (!mine) return { why: "covered by " + (hit ? hit.tagName.toLowerCase() + (hit.className ? "." + String(hit.className).split(" ").join(".") : "") + " " + JSON.stringify((hit.textContent || "").trim().slice(0, 40)) : "nothing") };
      return { x, y };
    })()`;
    let last = "not found";
    for (let t = 0; t < 10000; t += 100) {
      const r = await evaluate(script);
      if (r.x !== undefined) {
        await send("Input.dispatchMouseEvent", { type: "mouseMoved", x: r.x, y: r.y });
        await send("Input.dispatchMouseEvent", { type: "mousePressed", x: r.x, y: r.y, button: "left", clickCount: 1 });
        await send("Input.dispatchMouseEvent", { type: "mouseReleased", x: r.x, y: r.y, button: "left", clickCount: 1 });
        return true;
      }
      last = r.why;
      await sleep(100);
    }
    throw new Error(`cannot click ${sel} ${txt ?? ""}: ${last}`);
  };
  const text = () => evaluate("document.querySelector('main').innerText");
  const body = () => evaluate("document.body.innerText");
  const dlg = () =>
    evaluate("document.querySelector('dialog[open]')?.innerText ?? ''");
  const check = (cond, msg) => {
    if (!cond) {
      failed++;
      console.log("FAIL", msg);
    } else {
      passed++;
      console.log("ok  ", msg);
    }
  };
  const setFile = async (sel, path) => {
    if (!existsSync(path)) throw new Error(`no such file: ${path}`);
    const doc = await send("DOM.getDocument", { depth: -1, pierce: true });
    const q = await send("DOM.querySelector", {
      nodeId: doc.root.nodeId,
      selector: sel,
    });
    if (!q.nodeId) throw new Error(`not found: ${sel}`);
    await send("DOM.setFileInputFiles", { nodeId: q.nodeId, files: [path] });
    await sleep(500);
  };
  /** Starts a new project from a file, as choosing it on the Projects page does. */
  const startFrom = async (path, { keep = true } = {}) => {
    await open("/projects", { keep, wait: 0 });
    await waitFor("!!document.querySelector('.dropzone input[type=file]')", 15000);
    await setFile(".dropzone input[type=file][multiple]:not([webkitdirectory])", path);
    if (!(await waitFor("location.hash.startsWith('#/new') && [...document.querySelectorAll('button')].some(b => b.textContent.includes('Continue to files and languages'))", 15000)))
      throw new Error(`the new project flow did not open for ${path}: ` + (await evaluate("location.hash + ' ' + document.body.innerText.slice(0, 300)")));
  };
  const setValue = (sel, v) =>
    evaluate(
      `(() => { const el = document.querySelector(${JSON.stringify(sel)}); if (!el) throw new Error(${JSON.stringify(`not found: ${sel}`)}); const proto = el.tagName === "SELECT" ? HTMLSelectElement.prototype : el.tagName === "TEXTAREA" ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype; Object.getOwnPropertyDescriptor(proto, "value").set.call(el, ${JSON.stringify(v)}); el.dispatchEvent(new Event(el.tagName === "SELECT" ? "change" : "input", { bubbles: true })); return true; })()`,
    );
  const key = async (k, code, vk, modifiers = 0) => {
    await send("Input.dispatchKeyEvent", {
      type: "keyDown",
      key: k,
      code,
      windowsVirtualKeyCode: vk,
      modifiers,
    });
    await send("Input.dispatchKeyEvent", {
      type: "keyUp",
      key: k,
      code,
      windowsVirtualKeyCode: vk,
      modifiers,
    });
    await sleep(250);
  };
  /**
   * Opens a route on a fresh page load, starting from the sample project
   * alone (the page saves work between visits). keep: true reloads without
   * resetting, to see what was saved; reload: false changes the route
   * within the current page.
   */
  let loads = 0;
  const open = async (
    route,
    { keep = false, wait = 800, reload = true, sample = true } = {},
  ) => {
    if (!reload) {
      await evaluate(`location.hash = ${JSON.stringify(route)}`);
      await sleep(wait);
      return;
    }
    // The page saves a moment after each change; a reload that keeps the
    // work waits for that, as a person's next click does.
    if (keep) await sleep(500);
    const q = new URLSearchParams({ load: String(++loads) });
    if (!keep) {
      q.set("reset", "1");
      if (sample) q.set("sample", "1");
    }
    await send("Page.navigate", { url: `${base}/?${q}#${route}` });
    await sleep(wait);
  };
  /** Waits until a script returns a truthy value. */
  const waitFor = async (expr, ms = 8000) => {
    for (let t = 0; t < ms; t += 100) {
      if (await evaluate(expr).catch(() => false)) return true;
      await sleep(100);
    }
    return false;
  };

  // Up to 30 seconds: a busy machine starts Chrome slowly.
  for (let i = 0; i < 300 && chromeExit === null; i++) {
    try {
      const port = readFileSync(join(profile, "DevToolsActivePort"), "utf8").split("\n")[0].trim();
      const list = await (await fetch(`http://127.0.0.1:${port}/json`)).json();
      const page = list.find((t) => t.type === "page");
      if (page) {
        ws = new WebSocket(page.webSocketDebuggerUrl);
        break;
      }
    } catch {
      // Chrome is still starting.
    }
    await sleep(100);
  }
  if (!ws)
    throw new Error(
      `Chrome did not start${chromeExit !== null ? ` (it stopped: ${chromeExit})` : " within 30 seconds"}${chromeSaid ? `:\n${chromeSaid}` : ""}`,
    );
  await new Promise((r) => (ws.onopen = r));
  ws.addEventListener("message", (m) => {
    const d = JSON.parse(m.data);
    if (d.id && pending.has(d.id)) {
      pending.get(d.id).res(d.result ?? {});
      pending.delete(d.id);
    }
    if (d.method === "Runtime.exceptionThrown")
      errors.push(
        d.params.exceptionDetails.exception?.description ??
          d.params.exceptionDetails.text,
      );
    if (d.method === "Runtime.consoleAPICalled" && d.params.type === "error")
      errors.push(d.params.args.map((a) => a.value ?? a.description).join(" "));
    // What the Content-Security-Policy blocked.
    if (d.method === "Log.entryAdded" && d.params.entry.source === "security")
      errors.push(d.params.entry.text);
  });
  await send("Runtime.enable");
  await send("Page.enable");
  await send("Log.enable");
  // In every page of every test: a choice shown with nothing to choose
  // (a select without options, a list box without options) that stays
  // so is an error, which fails the test as any console error does.
  await send("Page.addScriptToEvaluateOnNewDocument", { source: EMPTY_CHOICES });
  await send("Page.setDownloadBehavior", {
    behavior: "allow",
    downloadPath: downloads,
  });

  const finish = () => {
    chrome.kill();
    server?.close();
    if (team) {
      if (failed) console.log(`team server log:\n${team.log()}`);
      team.close();
    }
    return { passed, failed };
  };
  return {
    base,
    send,
    evaluate,
    click,
    text,
    body,
    dlg,
    check,
    setFile,
    startFrom,
    setValue,
    key,
    open,
    waitFor,
    sleep,
    errors,
    downloads,
    fixtures,
    samples,
    // The team server's test identity provider, with teamServer.
    idp: team?.idp,
    finish,
  };
}

// Watches the page for choices shown with nothing in them: a select
// without options, a list box without options. One still so after a
// moment (lists loaded as the page opens fill in by then) is reported
// once, as a console error naming it.
const EMPTY_CHOICES = `(() => {
  const seen = new Map();
  const told = new WeakSet();
  const shown = (el) => !!(el.offsetWidth || el.offsetHeight || el.getClientRects().length) && getComputedStyle(el).visibility !== "hidden";
  const named = (el) => el.getAttribute("aria-label") || (el.id && document.querySelector('label[for="' + el.id + '"]')?.textContent) || el.closest("label")?.textContent || el.id || el.name || el.className || el.tagName;
  const empty = () => [
    ...[...document.querySelectorAll("select")].filter((el) => !el.disabled && el.options.length === 0),
    ...[...document.querySelectorAll('[role="listbox"]')].filter((el) => !el.querySelector('[role="option"]')),
  ].filter(shown);
  setInterval(() => {
    const now = Date.now();
    const current = empty();
    for (const el of [...seen.keys()]) if (!current.includes(el)) seen.delete(el);
    for (const el of current) {
      if (!seen.has(el)) seen.set(el, now);
      else if (now - seen.get(el) > 1500 && !told.has(el)) {
        told.add(el);
        console.error("a choice is shown with nothing to choose: " + String(named(el)).trim().slice(0, 80));
      }
    }
  }, 250);
})();`;

/** Runs a test function with a fresh browser and reports its result. */
export async function run(name, fn, opts) {
  const h = await start(opts);
  console.log(`\n# ${name}`);
  try {
    await fn(h);
    h.check(
      h.errors.length === 0,
      `no console errors: ${h.errors.join(" | ")}`,
    );
  } catch (e) {
    h.check(false, `${name} stopped: ${e.message}`);
  }
  return h.finish();
}
