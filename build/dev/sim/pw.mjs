// The browser driver's own parts (ADR-543): finding playwright-core and a
// Chromium to drive, and what a walk does on a page (outline, shot, watch,
// pin, api). Neither playwright-core nor a browser is a dependency of the
// repository: both are found where something else installed them, or named
// by a flag or an environment variable. Nothing here loads playwright-core
// until asked, so the simulation's checks run without it.
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { spawnSync } from "node:child_process";
import { fileURLToPath, pathToFileURL } from "node:url";

const HERE = path.dirname(fileURLToPath(import.meta.url));

// env reads a variable by name whatever its case, as Windows does
// (ProgramFiles(x86), LocalAppData), from a plain object too.
function env(vars, name) {
  const key = Object.keys(vars).find((k) => k.toUpperCase() === name.toUpperCase());
  return key ? vars[key] : undefined;
}
const isFile = (p) => { try { return fs.statSync(p).isFile(); } catch { return false; } };
const isDir = (p) => { try { return fs.statSync(p).isDirectory(); } catch { return false; } };

// ---- playwright-core ------------------------------------------------------------

// Where a copy sits inside a node_modules folder: alone, or inside whichever
// of these was installed for something else.
export const NESTED = [
  "playwright-core",
  "playwright/node_modules/playwright-core",
  "@playwright/test/node_modules/playwright-core",
  "@playwright/mcp/node_modules/playwright-core",
];

// playwrightEntry is the file to import for what a person named: the file
// itself, a playwright-core folder, or a node_modules folder holding one.
export function playwrightEntry(named) {
  const p = path.resolve(named);
  if (isFile(p)) return p;
  const own = (dir) => {
    try {
      if (JSON.parse(fs.readFileSync(path.join(dir, "package.json"), "utf8")).name !== "playwright-core") return null;
    } catch { return null; }
    return isFile(path.join(dir, "index.mjs")) ? path.join(dir, "index.mjs") : null;
  };
  if (own(p)) return own(p);
  for (const n of NESTED) if (own(path.join(p, n))) return own(path.join(p, n));
  return null;
}

// nodeRoots are the node_modules folders node would look in from here, and
// npm's global one.
export function nodeRoots() {
  const roots = [];
  for (let d = HERE; ; d = path.dirname(d)) {
    roots.push(path.join(d, "node_modules"));
    if (path.dirname(d) === d) break;
  }
  // One command line, not a list: npm is a .cmd on Windows, which runs
  // only through a shell, and a shell is given a list unquoted.
  const npm = spawnSync("npm root -g", { encoding: "utf8", shell: true, timeout: 15000, windowsHide: true });
  const g = (npm.stdout || "").trim();
  if (npm.status === 0 && g) roots.push(g);
  return roots;
}

// findPlaywright finds playwright-core: the one named (by --playwright, or
// MEZ_PLAYWRIGHT), else the first in roots. It returns {entry, version, from}
// and throws, saying where it looked, when there is none.
export function findPlaywright({ named, vars = process.env, roots } = {}) {
  const which = named ? "--playwright" : env(vars, "MEZ_PLAYWRIGHT") ? "MEZ_PLAYWRIGHT" : null;
  const asked = named || env(vars, "MEZ_PLAYWRIGHT");
  const found = (entry, from) => {
    let version = "";
    try { version = JSON.parse(fs.readFileSync(path.join(path.dirname(entry), "package.json"), "utf8")).version; } catch { /* a file named: no version to read */ }
    return { entry, version, from };
  };
  if (asked) {
    const entry = playwrightEntry(asked);
    if (!entry) throw new Error(`${which} names ${asked}, which holds no playwright-core: name its folder, a node_modules folder that has it, or its index.mjs`);
    return found(entry, which);
  }
  const looked = roots || nodeRoots();
  for (const r of looked) {
    const entry = isDir(r) ? playwrightEntry(r) : null;
    if (entry) return found(entry, r);
  }
  throw new Error(`no playwright-core found (looked in ${looked.join(", ") || "nowhere"}). Install one where node finds it (npm install -g playwright-core), or name one with --playwright <folder> or MEZ_PLAYWRIGHT`);
}

export async function loadPlaywright(entry) {
  return import(pathToFileURL(entry).href);
}

// ---- Chromium -----------------------------------------------------------------------

// The browser's file inside one of Playwright's downloaded revisions, by platform.
const IN_REVISION = {
  win32: ["chrome-win64/chrome.exe", "chrome-win/chrome.exe"],
  linux: ["chrome-linux64/chrome", "chrome-linux/chrome"],
  darwin: [
    "chrome-mac-arm64/Google Chrome for Testing.app/Contents/MacOS/Google Chrome for Testing",
    "chrome-mac/Google Chrome for Testing.app/Contents/MacOS/Google Chrome for Testing",
    "chrome-mac-arm64/Chromium.app/Contents/MacOS/Chromium",
    "chrome-mac/Chromium.app/Contents/MacOS/Chromium",
  ],
};

// playwrightCache is where Playwright keeps the browsers it downloads.
export function playwrightCache({ vars = process.env, platform = process.platform, home = os.homedir() } = {}) {
  const set = env(vars, "PLAYWRIGHT_BROWSERS_PATH");
  if (set && set !== "0") return set;
  if (platform === "win32") return path.join(env(vars, "LOCALAPPDATA") || path.join(home, "AppData", "Local"), "ms-playwright");
  if (platform === "darwin") return path.join(home, "Library", "Caches", "ms-playwright");
  return path.join(env(vars, "XDG_CACHE_HOME") || path.join(home, ".cache"), "ms-playwright");
}

// cachedChromiums are the Chromiums Playwright downloaded, newest revision first.
export function cachedChromiums(cache, platform = process.platform) {
  let names = [];
  try { names = fs.readdirSync(cache); } catch { return []; }
  return names
    .map((n) => [n, /^chromium-(\d+)$/.exec(n)])
    .filter(([, m]) => m)
    .sort((a, b) => Number(b[1][1]) - Number(a[1][1]))
    .flatMap(([n]) => (IN_REVISION[platform] || []).map((f) => path.join(cache, n, f)))
    .filter(isFile);
}

// installedBrowsers are Chrome, Chromium and Edge where their installers put them.
export function installedBrowsers({ vars = process.env, platform = process.platform } = {}) {
  if (platform === "win32") {
    const bases = ["PROGRAMFILES", "PROGRAMFILES(X86)", "LOCALAPPDATA"].map((n) => env(vars, n)).filter(Boolean);
    const apps = ["Google/Chrome/Application/chrome.exe", "Chromium/Application/chrome.exe", "Microsoft/Edge/Application/msedge.exe"];
    return apps.flatMap((a) => bases.map((b) => path.join(b, a))).filter(isFile);
  }
  if (platform === "darwin") {
    return ["Google Chrome.app/Contents/MacOS/Google Chrome", "Chromium.app/Contents/MacOS/Chromium", "Microsoft Edge.app/Contents/MacOS/Microsoft Edge"]
      .map((a) => path.join("/Applications", a)).filter(isFile);
  }
  const dirs = (env(vars, "PATH") || "").split(path.delimiter).filter(Boolean);
  return ["google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "microsoft-edge"]
    .flatMap((n) => dirs.map((d) => path.join(d, n))).filter(isFile);
}

// findChromium finds the browser to drive: the one named (by --chrome, or
// MEZ_CHROME), else playwright-core's own revision if it was downloaded, else
// the newest Playwright downloaded, else an installed Chrome, Chromium or Edge.
// It returns {path, from} and throws, saying where it looked, when there is none.
export function findChromium({ named, vars = process.env, platform = process.platform, home = os.homedir(), playwright } = {}) {
  const which = named ? "--chrome" : env(vars, "MEZ_CHROME") ? "MEZ_CHROME" : null;
  const asked = named || env(vars, "MEZ_CHROME");
  if (asked) {
    if (!isFile(asked)) throw new Error(`${which} names ${asked}, which is not a file: name the browser's program (chrome.exe, chrome, Chromium)`);
    return { path: path.resolve(asked), from: which };
  }
  let own = "";
  try { own = playwright?.chromium?.executablePath() || ""; } catch { /* that revision was never downloaded */ }
  if (own && isFile(own)) return { path: own, from: "playwright-core's own revision" };
  const cache = playwrightCache({ vars, platform, home });
  const cached = cachedChromiums(cache, platform);
  if (cached.length) return { path: cached[0], from: cache };
  const installed = installedBrowsers({ vars, platform });
  if (installed.length) return { path: installed[0], from: "installed" };
  throw new Error(`no Chromium found (not playwright-core's own, none in ${cache}, no Chrome, Chromium or Edge installed). Download one (npx playwright-core install chromium), or name one with --chrome <program> or MEZ_CHROME`);
}

// ---- What a walk does on a page ------------------------------------------------------

export const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

// patchClock runs in a page: its Date reads the venue's clock, off ms ahead
// of the PC's, as a tablet on the venue's network agrees with its PC. Given
// again, it moves the page's clock to the new offset.
export function patchClock(off) {
  if (!window.__mezRealDate) {
    const Real = Date;
    window.__mezRealDate = Real;
    // A function, not a class, so Date() called without new still gives the
    // time as words, as the real one does.
    const Shifted = function Date(...a) {
      const now = Real.now() + window.__mezClockOff;
      if (!new.target) return new Real(now).toString();
      return a.length ? new Real(...a) : new Real(now);
    };
    Object.setPrototypeOf(Shifted, Real); // Date.parse, Date.UTC
    Shifted.prototype = Real.prototype; // instanceof Date holds
    Shifted.now = () => Real.now() + window.__mezClockOff;
    window.Date = Shifted;
  }
  window.__mezClockOff = off;
}

// venueClock gives a browser's pages the venue's clock from a lab's
// clock.txt: the pages open now, and those it opens while this connection
// lasts. A page the app reloads by itself between two connections reads the
// PC's clock until the next.
export async function venueClock(ctx, clockFile) {
  const raw = fs.readFileSync(clockFile, "utf8").trim();
  if (!/^-?\d+$/.test(raw)) throw new Error(`${clockFile} holds ${JSON.stringify(raw)}, not whole seconds`);
  const off = Number(raw) * 1000;
  await ctx.addInitScript(patchClock, off);
  for (const p of ctx.pages()) await p.evaluate(patchClock, off).catch(() => {});
  return off;
}

// outline is a compact, readable account of what is on the page: headings,
// fields with their labels and values, buttons and links, the visible text and
// any alert. It reads the open dialog when there is one, else rootSel.
export async function outline(page, { maxText = 2500, rootSel = "main" } = {}) {
  return page.evaluate(({ maxText, rootSel }) => {
    const vis = (el) => {
      const r = el.getBoundingClientRect();
      const s = getComputedStyle(el);
      return r.width > 0 && r.height > 0 && s.visibility !== "hidden" && s.display !== "none";
    };
    const out = [];
    out.push("URL " + location.pathname + location.hash.replace(/(token|code)=[^&]+/, "$1=..."));
    const dialogs = [...document.querySelectorAll('dialog[open],[role="dialog"],[role="alertdialog"],[aria-modal="true"]')].filter(vis);
    const dialog = dialogs[dialogs.length - 1];
    const root = dialog || (rootSel && document.querySelector(rootSel)) || document.body;
    if (dialog) out.push("(in dialog)");
    for (const h of root.querySelectorAll("h1,h2,h3")) if (vis(h)) out.push(h.tagName + " " + h.textContent.trim().slice(0, 120));
    const labelOf = (el) => {
      if (el.getAttribute("aria-label")) return el.getAttribute("aria-label");
      if (el.id) { const l = document.querySelector(`label[for="${CSS.escape(el.id)}"]`); if (l) return l.textContent.trim(); }
      const l = el.closest("label"); if (l) return l.textContent.trim().slice(0, 80);
      const lb = el.getAttribute("aria-labelledby"); if (lb) { const e = document.getElementById(lb); if (e) return e.textContent.trim(); }
      return el.getAttribute("placeholder") || el.name || "";
    };
    for (const el of root.querySelectorAll("input,select,textarea")) {
      if (!vis(el) && el.type !== "checkbox" && el.type !== "radio" && el.type !== "file") continue;
      let v = el.type === "checkbox" || el.type === "radio" ? (el.checked ? "[x]" : "[ ]") : JSON.stringify(el.value);
      if (el.tagName === "SELECT") v += " options=" + JSON.stringify([...el.options].map((o) => o.textContent.trim()).slice(0, 12));
      out.push(`FIELD ${el.tagName.toLowerCase()}${el.type ? ":" + el.type : ""} "${labelOf(el).slice(0, 80)}" = ${v}${el.disabled ? " (disabled)" : ""}${el.required ? " (required)" : ""}`);
    }
    for (const el of root.querySelectorAll('button,a[href],[role="button"],[role="tab"],[role="switch"],[role="radio"],[role="checkbox"],[role="menuitem"]')) {
      if (!vis(el)) continue;
      const t = (el.getAttribute("aria-label") || el.textContent || "").trim().replace(/\s+/g, " ").slice(0, 70);
      if (!t) continue;
      const on = ["aria-pressed", "aria-checked", "aria-selected"].some((a) => el.getAttribute(a) === "true");
      const st = [el.disabled || el.getAttribute("aria-disabled") === "true" ? "disabled" : "", on ? "on" : ""].filter(Boolean).join(",");
      out.push(`${el.tagName === "A" ? "LINK" : "BTN"} ${t}${st ? " (" + st + ")" : ""}`);
    }
    const optionLines = new Set([...root.querySelectorAll("option")].map((o) => o.textContent.trim()));
    const text = root.innerText.split("\n").map((s) => s.trim()).filter((s) => s && !optionLines.has(s)).join("\n");
    out.push("TEXT " + text.slice(0, maxText));
    for (const el of document.querySelectorAll('[role="alert"],[role="status"]')) if (vis(el) && el.textContent.trim()) out.push("ALERT " + el.textContent.trim().slice(0, 200));
    return out.join("\n");
  }, { maxText, rootSel });
}

// shot saves what the page shows as file (a .png).
export async function shot(page, file, { fullPage = false } = {}) {
  fs.mkdirSync(path.dirname(file), { recursive: true });
  await page.screenshot({ path: file, fullPage });
  return file;
}

// watch collects the page's console errors, page errors and failed or
// 4xx/5xx API calls into sink, each tagged with the device.
export function watch(page, tag, sink) {
  const where = (u) => u.replace(/^https?:\/\/[^/]+/, "");
  page.on("console", (m) => { if (m.type() === "error") sink.push(`[${tag}] console.error: ${m.text().slice(0, 300)}`); });
  page.on("pageerror", (e) => sink.push(`[${tag}] pageerror: ${String(e).slice(0, 300)}`));
  page.on("response", (r) => { if (r.status() >= 400 && r.url().includes("/api/")) sink.push(`[${tag}] ${r.status()} ${r.request().method()} ${where(r.url())}`); });
  page.on("requestfailed", (r) => {
    const u = r.url();
    if (u.includes("/api/") && !u.includes("/stream")) sink.push(`[${tag}] failed ${r.method()} ${where(u)} ${r.failure()?.errorText || ""}`);
  });
}

// pin taps a PIN pad's digits, as a person does: typing does not reach it.
export async function pin(page, digits) {
  for (const d of String(digits)) await page.getByRole("button", { name: d, exact: true }).first().click();
}

// api calls the venue from inside a paired, signed-in page, with the page's
// own device token and staff session, as the app itself would.
export async function api(page, method, url, body, extra = {}) {
  return page.evaluate(async ({ method, url, body, extra }) => {
    const find = (store, suffix) => {
      for (let i = 0; i < store.length; i++) {
        const k = store.key(i);
        if (k.endsWith(suffix)) { try { return JSON.parse(store.getItem(k)); } catch { return null; } }
      }
      return null;
    };
    const dev = find(localStorage, ".device");
    const staff = find(sessionStorage, ".staff");
    const headers = { ...extra };
    if (dev?.token) headers["Authorization"] = "Bearer " + dev.token;
    if (staff?.token) headers["X-Staff-Token"] = staff.token;
    if (body !== undefined && typeof body !== "string") headers["Content-Type"] = "application/json";
    if (method !== "GET" && !headers["Idempotency-Key"]) headers["Idempotency-Key"] = crypto.randomUUID();
    const r = await fetch(url, { method, headers, body: body === undefined ? undefined : typeof body === "string" ? body : JSON.stringify(body) });
    const text = await r.text();
    let json; try { json = JSON.parse(text); } catch { /* not JSON */ }
    return { status: r.status, json, text: json ? undefined : text.slice(0, 4000) };
  }, { method, url, body, extra });
}
