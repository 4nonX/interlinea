// Takes the screenshots of the browser client used in the docs, and the
// pictures of the website's front page:
//   npm run build && npm run screenshots
// The website's pictures are taken at twice the pixels they are drawn
// with, so they are sharp on screens of twice the pixels; the site's
// check (site/scripts/check-images.mjs) holds every picture to that.
// The printed glossary is the sample glossary of term/glossary, drawn
// with pdftoppm, so Go and poppler-utils are needed for it.
import { spawnSync } from "node:child_process";
import { mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { start } from "./harness.mjs";

const dir = resolve(process.argv[2] ?? "../docs/screenshots");
const siteDir = resolve(process.argv[3] ?? "../site/public/shots");
const repo = resolve(new URL("../..", import.meta.url).pathname);
const fixtures = new URL("./fixtures", import.meta.url).pathname;
const h = await start();
const { send, open, waitFor, sleep, click, evaluate, setValue, setFile, startFrom, finish } = h;

const shot = async (name) => {
  const { data } = await send("Page.captureScreenshot", { format: "png" });
  writeFileSync(join(dir, name), Buffer.from(data, "base64"));
  console.log("saved", join(dir, name));
};

try {
  await send("Emulation.setDeviceMetricsOverride", {
    width: 1440,
    height: 900,
    deviceScaleFactor: 1,
    mobile: false,
  });

  // The editor on the sample lease, on the segment it opens on, with a
  // recognized term beside it. A fresh load starts on Projects while the
  // sample data is set up, so the route is set once the page is there.
  await open("/projects", { wait: 2500 });
  await open("/editor/p-hofmann", { reload: false, wait: 500 });
  if (!(await waitFor("!!document.querySelector('.seg.is-active .term-hit')", 20000)))
    throw new Error("the editor did not open");
  await sleep(1500);
  await shot("editor.png");

  // Terminology, with the first entry of the sample termbase open.
  await open("/terminology", { reload: false, wait: 500 });
  if (!(await waitFor("document.querySelector('main')?.innerText.length > 200", 15000)))
    throw new Error("terminology did not open");
  await sleep(1500);
  await shot("terminology.png");

  // A glossary of the termbase, at the step that lays it out.
  await click(".pane-tools button", "Export");
  await sleep(300);
  await click("dialog label.choice", ".pdf");
  await click("dialog button", "Continue");
  await sleep(200);
  await click("dialog button", "Continue");
  await sleep(600);
  await shot("glossary-export.png");
  await click("dialog button", "Cancel");
  await sleep(300);

  // The review of what the project termbase changed, before it goes into
  // the master.
  await open("/merge/p-hofmann", { reload: false, wait: 500 });
  if (!(await waitFor("document.querySelector('main')?.innerText.length > 200", 15000)))
    throw new Error("the merge review did not open");
  await sleep(1500);
  await shot("merge-review.png");

  // A new master at the step of its fields, with three groups ticked.
  // The steps are worked in its own dialog, as others may stay in the page.
  const ntb = "[...document.querySelectorAll('dialog[open]')].find(d => d.innerText.includes('New termbase'))";
  const next = async () => {
    for (let t = 0; t < 10000; t += 100) {
      if (await evaluate(`(() => { const b = [...${ntb}.querySelectorAll('button')].find(b => b.textContent === 'Continue'); if (!b || b.disabled) return false; b.click(); return true; })()`)) return;
      await sleep(100);
    }
    throw new Error("Continue of the new termbase stays greyed out");
  };
  await open("/terminology", { reload: false, wait: 500 });
  await click("button", "New master");
  if (!(await waitFor(`!!${ntb}`, 10000))) throw new Error("the new termbase dialog did not open");
  await setValue("#ntb-name", "Arbeitsrecht");
  await next();
  await waitFor(`${ntb}.querySelectorAll('.lang-pick-list label.check').length > 50`);
  for (const code of ["de-DE", "en-GB"]) {
    await evaluate(`(() => { const i = ${ntb}.querySelector('.search-field input'); Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(i, '${code.toLowerCase()}'); i.dispatchEvent(new Event('input', { bubbles: true })); })()`);
    await sleep(150);
    await evaluate(`[...${ntb}.querySelectorAll('.lang-pick-list label.check')].find(l => l.textContent.includes('${code}')).querySelector('input').click()`);
    await sleep(150);
  }
  await next();
  await waitFor(`!!${ntb}.querySelector('input[name=ntb-group]')`);
  for (const id of ["definitions", "grammar", "usage"])
    await evaluate(`${ntb}.querySelector('input[name=ntb-group][value=${id}]').click()`);
  if (!(await waitFor(`${ntb}.querySelectorAll('.field-table tbody tr').length === 7`, 5000)))
    throw new Error("the groups did not give their fields");
  await sleep(500);
  await shot("termbase-fields.png");
  await evaluate(`[...${ntb}.querySelectorAll('button')].find(b => b.textContent === 'Cancel').click()`);
  await sleep(300);

  // The projects, and the memories with their units.
  await open("/projects", { reload: false, wait: 500 });
  await sleep(1500);
  await shot("projects.png");
  await open("/memories", { reload: false, wait: 500 });
  await sleep(1500);
  await shot("memories.png");

  await sitePictures();
} finally {
  finish();
}

// The part of the page a picture shows: the box around the elements
// sel finds (each its first match), widened by pad, in page pixels.
function around(sels, pad = 0) {
  return `(() => {
    const rs = ${JSON.stringify(sels)}.map((s) => document.querySelector(s)?.getBoundingClientRect()).filter(Boolean);
    if (rs.length !== ${sels.length}) return null;
    const p = ${JSON.stringify(typeof pad === "number" ? [pad, pad] : pad)};
    const l = Math.min(...rs.map((r) => r.left)) - p[0], t = Math.min(...rs.map((r) => r.top)) - p[1];
    const r = Math.max(...rs.map((r) => r.right)) + p[0], b = Math.max(...rs.map((r) => r.bottom)) + p[1];
    return { x: Math.max(0, l + scrollX), y: Math.max(0, t + scrollY), width: Math.round(r - Math.max(0, l)), height: Math.round(b - Math.max(0, t)) };
  })()`;
}

// A picture of a part of the page, at the scale the page is drawn at (two
// pixels to one), as WebP.
async function cut(file, box, label) {
  const clip = await evaluate(box);
  if (!clip || clip.width < 50 || clip.height < 50) throw new Error(`${label}: nothing to picture (${JSON.stringify(clip)})`);
  const { data } = await send("Page.captureScreenshot", { format: file.endsWith(".png") ? "png" : "webp", quality: 92, captureBeyondViewport: true, clip: { ...clip, scale: 1 } });
  writeFileSync(file, Buffer.from(data, "base64"));
  console.log("saved", file, `${clip.width * 2}x${clip.height * 2}`);
}

// The front page's pictures and the sharp ones of the docs, at twice the
// pixels.
async function sitePictures() {
  await send("Emulation.setDeviceMetricsOverride", { width: 1440, height: 900, deviceScaleFactor: 2, mobile: false });
  const site = (name) => join(siteDir, name);

  await open("/projects", { reload: false, wait: 500 });
  await sleep(1200);
  await cut(site("projects.webp"), around([".dropzone", "section[aria-labelledby=recent-title]"], 18), "projects");

  await open("/memories", { reload: false, wait: 500 });
  await sleep(1200);
  await cut(site("memories.webp"), around([".page"], [52, 20]), "memories");

  await open("/merge/p-hofmann", { reload: false, wait: 500 });
  await waitFor("!!document.querySelector('ul.changes > li')", 15000);
  await sleep(1200);
  await cut(site("merge-review.webp"), around([".merge-head", "section.notice", ".segmented", "ul.changes > li"], 3), "merge review");

  await open("/editor/p-hofmann", { reload: false, wait: 500 });
  await waitFor("!!document.querySelector('.seg.is-active .term-hit')", 20000);
  await sleep(1500);
  await cut(site("editor.webp"), `(() => { const r = document.querySelector(".editor").getBoundingClientRect(); return { x: r.left, y: 0, width: Math.round(r.width), height: 700 }; })()`, "editor");
  // The front page's first picture: the whole app, as its window shows it.
  await cut(site("hero.webp"), "({ x: 0, y: 0, width: innerWidth, height: innerHeight })", "the whole app");

  await open("/terminology", { reload: false, wait: 500 });
  await waitFor("document.querySelector('main')?.innerText.length > 200", 15000);
  await sleep(1500);
  await cut(site("terminology.webp"), around([".workspace"], 2), "terminology");

  // A new project at its memories step, for the client's memories.
  await startFrom(`${fixtures}/documents/Kaufvertrag_Mueller_Entwurf.txt`, { keep: true });
  await click("button", "Continue to files and languages");
  await sleep(400);
  await setValue("#client", "Kanzlei Weber");
  await sleep(200);
  await click("button", "Continue to memories");
  await waitFor("!!document.querySelector('.memory-set')", 10000);
  await sleep(800);
  await cut(site("new-project.webp"), around([".page.page-narrow"], [20, 24]), "new project");
  await open("/projects", { reload: false, wait: 500 });

  // A German lease aligned with its French translation, into a new memory.
  await open("/memories", { reload: false, wait: 500 });
  await click("button", "Align documents");
  // Its own dialog, marked, as others may stay open in the page.
  if (!(await waitFor("(() => { const d = [...document.querySelectorAll('dialog[open]')].find((d) => d.innerText.includes('Pair the sentences')); if (d) d.setAttribute('data-shot', 'align'); return !!d; })()", 10000)))
    throw new Error("the alignment dialog did not open");
  const ad = 'dialog[data-shot="align"]';
  await evaluate(`(() => { const s = document.querySelector('${ad} select'); s.value = "new"; s.dispatchEvent(new Event("change", { bubbles: true })); })()`);
  await waitFor(`document.querySelectorAll('${ad} select').length === 3`, 5000);
  await evaluate(`(() => {
    const d = document.querySelector('${ad}');
    const name = d.querySelector("input:not([type]), input[type=text]");
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value").set.call(name, "Weber DE-FR");
    name.dispatchEvent(new Event("input", { bubbles: true }));
    const [, src, tgt] = d.querySelectorAll("select");
    const pick = (s, code) => { s.value = [...s.options].find((o) => o.value === code || o.textContent.includes(code)).value; s.dispatchEvent(new Event("change", { bubbles: true })); };
    pick(src, "de-DE");
    pick(tgt, "fr-FR");
    d.querySelectorAll("input[type=file]").forEach((f, i) => f.setAttribute("data-shot", String(i + 1)));
  })()`);
  await sleep(200);
  await setFile(`${ad} input[data-shot="1"]`, `${fixtures}/align/Mietvertrag_de.txt`);
  await setFile(`${ad} input[data-shot="2"]`, `${fixtures}/align/Mietvertrag_fr.txt`);
  await sleep(300);
  await click(`${ad} button`, "Pair the sentences");
  if (!(await waitFor(`document.querySelectorAll('${ad} svg [data-line]').length === 5`, 20000)))
    throw new Error("the alignment did not pair the sentences: " + (await evaluate(`document.querySelector('${ad}').innerText.slice(0, 400)`)));
  await sleep(800);
  await cut(site("align.webp"), around([`${ad} .align-board`], 2), "alignment");
  await cut(join(dir, "align-documents.png"), around([ad], 0), "alignment dialog");
  await evaluate(`document.querySelector('${ad}').close()`);

  // The first page of the sample glossary, drawn at 220 dots an inch.
  const out = mkdtempSync(join(tmpdir(), "glossary-"));
  const go = spawnSync("go", ["test", "-count=1", "-run", "TestSamplePages", "./term/glossary"], { cwd: repo, env: { ...process.env, INTERLINEA_GLOSSARY_OUT: out }, stdio: "inherit" });
  if (go.status !== 0) throw new Error("the sample glossary was not made (go test ./term/glossary)");
  const ppm = spawnSync("pdftoppm", ["-r", "220", "-png", "-f", "1", "-l", "1", "-singlefile", join(out, "dictionary.pdf"), join(out, "page")], { stdio: "inherit" });
  if (ppm.status !== 0) throw new Error("pdftoppm did not draw the glossary (poppler-utils)");
  const page = readFileSync(join(out, "page.png"));
  writeFileSync(join(dir, "glossary-page.png"), page);
  console.log("saved", join(dir, "glossary-page.png"));
  // Its top, cut where its text begins, for the front page and the README.
  await send("Emulation.setDeviceMetricsOverride", { width: 1000, height: 1400, deviceScaleFactor: 2, mobile: false });
  await send("Page.navigate", { url: "about:blank" });
  await sleep(300);
  await evaluate(`new Promise((done) => {
    document.body.style.margin = "0";
    const img = new Image();
    img.onload = () => {
      img.style.width = img.naturalWidth / 2 + "px";
      img.id = "page";
      document.body.append(img);
      // Where the ink begins, read from the picture's pixels.
      const c = document.createElement("canvas");
      c.width = img.naturalWidth; c.height = img.naturalHeight;
      const g = c.getContext("2d");
      g.drawImage(img, 0, 0);
      const px = g.getImageData(0, 0, c.width, c.height).data;
      let left = c.width, top = c.height;
      for (let y = 0; y < c.height; y += 2)
        for (let x = 0; x < c.width; x += 2) {
          const i = (y * c.width + x) * 4;
          if (px[i] < 200 || px[i + 1] < 200 || px[i + 2] < 200) { if (x < left) left = x; if (y < top) top = y; }
        }
      window.ink = { left: left / 2, top: top / 2 };
      setTimeout(done, 100);
    };
    img.src = "data:image/png;base64,${page.toString("base64")}";
  })`);
  await cut(site("glossary.webp"), `(() => ({ x: Math.max(0, ink.left - 27), y: Math.max(0, ink.top - 24), width: 820, height: 627 }))()`, "glossary page");
  // The README's: its top in a thin frame, as the dialog beside it.
  await evaluate(`(() => {
    const top = document.createElement("div");
    top.id = "top";
    top.style.cssText = "position:absolute;left:0;top:0;width:" + document.getElementById("page").getBoundingClientRect().width + "px;height:655px;overflow:hidden;border:1px solid #d0d7de;background:#fff";
    top.append(document.getElementById("page").cloneNode());
    document.body.append(top);
  })()`);
  await cut(join(dir, "glossary-page-top.png"), around(["#top"]), "glossary page top");
}
