// Drive one of a lab's browsers, a step at a time (ADR-543).
//
//   node build/dev/sim/do.mjs <device> -e '<code>'    [--lab <folder>]
//   node build/dev/sim/do.mjs <device> <step.mjs>     [--lab <folder>]
//
// The lab is --lab, or MEZ_LAB. The code is the body of an async function
// with these in scope:
//   page, ctx, browser   Playwright's, for the device's browser
//   outline(page, {maxText, rootSel})  a short account of the screen (pw.mjs)
//   shot(name, {fullPage})   saves <lab>/shots/<name>.png and returns its path
//   sleep(ms), pin(digits)   pin taps a PIN pad's digits
//   api(method, url, body, headers)  the venue's API from inside the page,
//                        with the page's own device token and staff session
//   BASE                 the address the lab's browsers open
//   lab, fs, errs        the lab's folder, node:fs, what went wrong on the page
// What it returns is printed. The browser keeps running between calls, so the
// next call finds the page as this one left it, signed in or not. The page's
// clock is the venue's (the lab's clock.txt), as a tablet's agrees with its PC.
import fs from "node:fs";
import path from "node:path";
import { parseArgs } from "node:util";
import { loadPlaywright, outline, shot, sleep, pin, watch, api, venueClock } from "./pw.mjs";

function fail(text, code = 1) {
  console.error(`do.mjs: ${text}`);
  process.exit(code);
}

const { values: o, positionals: [device, file] } = parseArgs({
  args: process.argv.slice(2), allowPositionals: true,
  options: { e: { type: "string", short: "e" }, lab: { type: "string" } },
});
const dir = o.lab || process.env.MEZ_LAB;
if (!dir) fail("which lab? --lab <folder>, or MEZ_LAB (a folder lab.mjs make made)", 2);
let lab;
try { lab = JSON.parse(fs.readFileSync(path.join(dir, "lab.json"), "utf8")); } catch { fail(`${dir} is not a lab: it has no lab.json`, 2); }
const dev = lab.devices[device];
if (!dev) fail(`no device ${device || "named"} in this lab (it has ${Object.keys(lab.devices).join(", ")})`, 2);
if (!o.e && !file) fail("what to do? -e '<code>' or a step file", 2);
const code = o.e ?? fs.readFileSync(file, "utf8");

const { chromium } = await loadPlaywright(lab.playwright);
let browser;
try {
  browser = await chromium.connectOverCDP(`http://127.0.0.1:${dev.cdp}`, { timeout: 10000 });
} catch (e) {
  fail(`the lab's ${device} browser does not answer on port ${dev.cdp} (${String(e.message).split("\n")[0]}): node build/dev/sim/lab.mjs status --dir ${dir}`);
}
const ctx = browser.contexts()[0];
const page = ctx.pages().find((p) => !p.url().startsWith("devtools://")) || (await ctx.newPage());
await page.setViewportSize({ width: dev.width, height: dev.height });

// The page's Date runs at the venue's clock, read on every call, so a clock
// moved between calls is followed.
await venueClock(ctx, path.join(dir, "clock.txt"));

const errs = [];
watch(page, device, errs);
const shotOf = (name, opts) => shot(page, path.join(dir, "shots", `${name}.png`), opts);
const AsyncFunction = Object.getPrototypeOf(async function () {}).constructor;
let failed = false;
try {
  const fn = new AsyncFunction("page", "ctx", "browser", "outline", "shot", "sleep", "pin", "api", "BASE", "lab", "fs", "errs", code);
  const result = await fn(page, ctx, browser, outline, shotOf, sleep, (d) => pin(page, d), (m, u, b, x) => api(page, m, u, b, x), lab.browserBase, dir, fs, errs);
  if (result !== undefined) console.log(typeof result === "string" ? result : JSON.stringify(result, null, 1));
} catch (e) {
  failed = true;
  console.log("ERROR " + String(e.message || e).split("\n").slice(0, 6).join("\n"));
  try { console.log("  the screen then: " + (await shotOf(`errors/${device}-${Date.now()}`))); } catch { /* no page to show */ }
}
if (errs.length) console.log("PAGE-ERRS " + JSON.stringify(errs, null, 1));
await browser.close(); // over CDP this lets go of the browser; it keeps running
process.exit(failed ? 1 : 0);
