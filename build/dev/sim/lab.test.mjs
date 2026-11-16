// The lab maker's and the browser driver's own parts, checked with no
// browser: a lab's devices, its clock, its printers' addresses, the folder it
// is made from, and where playwright-core and a Chromium are found. `make
// test` runs these; a lab itself needs both (README.md, "Hand walks").
import { test, after } from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { options } from "./lib.mjs";
import http from "node:http";
import { DEVICES, labDevices, clockFor, checkVenue, reservePrinterSet, takeSet, parsePort, keeperOf, stopLab, ist } from "./lab.mjs";
import { chromeArgs, TOUCH, writeAtomic } from "./keeper.mjs";
import { freePort } from "./server.mjs";
import { findChromium, findPlaywright, playwrightEntry, playwrightCache } from "./pw.mjs";

options.echo = false;

const made = [];
const tmp = () => { const d = fs.mkdtempSync(path.join(os.tmpdir(), "mez-lab-test-")); made.push(d); return d; };
after(() => { for (const d of made) fs.rmSync(d, { recursive: true, force: true }); });
const touch = (file, text = "") => { fs.mkdirSync(path.dirname(file), { recursive: true }); fs.writeFileSync(file, text); return file; };

// ---- The lab ----------------------------------------------------------------------------

test("a lab has the audit's seven devices, each on a debugging port of its own", () => {
  const names = Object.keys(DEVICES);
  const d = labDevices(names, names.map((_, i) => 9300 + i));
  assert.deepEqual(Object.keys(d), ["pc", "tablet", "office", "kitchen", "bar", "phone1", "phone2"]);
  assert.equal(d.office.path, "/backoffice/");
  assert.equal(d.bar.station, "Bar");
  assert.equal(d.phone1.kind, null, "a guest's phone is not paired");
  assert.equal(new Set(Object.values(d).map((x) => x.cdp)).size, 7);
});

test("a device a lab does not have, one named twice, or a port shared is refused", () => {
  assert.throws(() => labDevices(["pc", "printer"], [1, 2]), /no such device: printer/);
  assert.throws(() => labDevices(["pc", "pc"], [1, 2]), /named twice/);
  assert.throws(() => labDevices(["pc", "bar"], [5, 5]), /port of its own/);
});

test("a touch device's browser says it has a coarse pointer; each keeps its own profile", () => {
  const args = (n) => chromeArgs("/lab", n, labDevices([n], [9400])[n]);
  assert.ok(args("tablet").includes(TOUCH));
  assert.ok(args("phone1").includes(TOUCH));
  assert.ok(!args("pc").includes(TOUCH));
  assert.ok(args("pc").includes(`--user-data-dir=${path.join("/lab", "profiles", "pc")}`));
  assert.ok(args("pc").includes("--remote-debugging-port=9400"));
});

const NOW = Date.parse("2026-11-16T18:00:00+05:30");
const VENUE = 4 * 3600; // the venue's clock is at 22:00 IST

test("the lab's clock is the venue's, or a time after it", () => {
  assert.equal(clockFor(VENUE, undefined, NOW), VENUE);
  assert.equal(clockFor(VENUE, "2026-11-17 09:00", NOW), 15 * 3600);
  assert.equal(clockFor(VENUE, "2026-11-16 21:59", NOW), VENUE, "a minute behind is where the clock already is");
});

test("the lab's clock is never before the venue's, and says so in IST", () => {
  assert.throws(() => clockFor(VENUE, "2026-11-16 21:00", NOW), /does not go back: 2026-11-16 21:00 is before its own, 2026-11-16 22:00 IST/);
  assert.throws(() => clockFor(VENUE, "tomorrow", NOW), /YYYY-MM-DD HH:MM/);
});

test("a lab with no venue takes any time, and the PC's when none is given", () => {
  assert.equal(clockFor(null, undefined, NOW), 0);
  assert.equal(clockFor(null, "2026-11-15 20:00", NOW), -22 * 3600);
});

test("ist says a moment as the venue's wall clock", () => {
  assert.equal(ist(Date.parse("2026-11-17T03:30:00Z")), "2026-11-17 09:00");
});

test("the printers take the first loopback set with all three addresses free, from 127.0.10", async () => {
  const held = tmp(), lab = tmp();
  const busy = new Set(["127.0.10.2", "127.0.11.1"]);
  const asked = [];
  const free = async (host, port) => { asked.push(`${host}:${port}`); return !busy.has(host); };
  assert.equal(await reservePrinterSet(lab, { free, held }), "127.0.12");
  assert.ok(asked.every((a) => a.endsWith(":9100") && !a.startsWith("127.0.0.")), "make sim's set is left alone");
  assert.deepEqual(fs.readdirSync(held), ["printers-127.0.12"], "a set in use by something else is not held");
  await assert.rejects(reservePrinterSet(tmp(), { first: 10, last: 11, free, held }), /--printers 127\.0\.N/);
});

test("two labs made at once never hold one printer set", async () => {
  const held = tmp(), a = tmp(), b = tmp();
  const free = async () => true;
  const [sa, sb] = await Promise.all([reservePrinterSet(a, { free, held }), reservePrinterSet(b, { free, held })]);
  assert.notEqual(sa, sb);
  assert.equal(takeSet(sa, b, { held }).owner, a, "a lab still being made (no lab.json yet) holds its set");
  assert.equal(takeSet(sa, a, { held }).ok, true, "and its own lab may take it again");
});

test("a set held by a lab folder that is gone, or that names another set, is taken over", () => {
  const held = tmp(), gone = path.join(tmp(), "deleted-lab"), moved = tmp(), next = tmp();
  fs.writeFileSync(path.join(held, "printers-127.0.10"), gone);
  assert.equal(takeSet("127.0.10", next, { held }).ok, true);
  touch(path.join(moved, "lab.json"), JSON.stringify({ printers: { receipt: "127.0.20.1" } }));
  fs.writeFileSync(path.join(held, "printers-127.0.11"), moved);
  assert.equal(takeSet("127.0.11", next, { held }).ok, true);
  touch(path.join(next, "lab.json"), JSON.stringify({ printers: { receipt: "127.0.11.1" } }));
  assert.deepEqual(takeSet("127.0.11", tmp(), { held }), { ok: false, owner: next });
});

test("--port is a port number", () => {
  assert.equal(parsePort("7811"), 7811);
  for (const bad of ["abc", "0", "65536", "78.5", "-1"]) assert.throws(() => parsePort(bad), /1 to 65535/);
});

test("keeper.json is written whole, by rename, with nothing left beside it", () => {
  const dir = tmp(), file = path.join(dir, "keeper.json");
  writeAtomic(file, "one");
  writeAtomic(file, "two");
  assert.equal(fs.readFileSync(file, "utf8"), "two");
  assert.deepEqual(fs.readdirSync(dir), ["keeper.json"]);
});

// ---- A keeper is who it says it is ------------------------------------------------------

// A lab whose keeper.json names this test's own process, alive and no keeper:
// what a restart leaves when the system gives the old id to another program.
async function staleLab({ control } = {}) {
  const dir = tmp(), shut = await freePort();
  touch(path.join(dir, "lab.json"), JSON.stringify({ base: `http://127.0.0.1:${shut}`, devices: {} }));
  touch(path.join(dir, "keeper.json"), JSON.stringify({
    pid: process.pid, started: "2026-11-16T10:00:00.000Z", state: "ready", control: control ?? shut,
    server: { pid: process.pid, running: true }, browsers: { pc: { pid: process.pid, cdp: shut, running: true } },
  }));
  return dir;
}
const statusServer = async (body) => {
  const s = http.createServer((req, res) => { res.writeHead(200, { "Content-Type": "application/json" }); res.end(JSON.stringify(body)); });
  await new Promise((r) => s.listen(0, "127.0.0.1", r));
  return s;
};

test("an id in keeper.json that does not answer as the keeper is not the keeper", async () => {
  assert.equal(await keeperOf(await staleLab()), null);
});

test("nor is a program that answers with another id or another start", async () => {
  const other = await statusServer({ pid: process.pid, started: "2026-11-16T11:00:00.000Z", state: "ready" });
  try { assert.equal(await keeperOf(await staleLab({ control: other.address().port })), null); }
  finally { other.close(); }
  const same = await statusServer({ pid: process.pid, started: "2026-11-16T10:00:00.000Z", state: "ready" });
  try { assert.equal((await keeperOf(await staleLab({ control: same.address().port }))).state, "ready"); }
  finally { same.close(); }
});

test("stop leaves alone a process that has the old keeper's id, and says so", async () => {
  const dir = await staleLab();
  const said = await stopLab(dir);
  assert.match(said, new RegExp(`process ${process.pid}, its keeper's old id, does not answer as its keeper and is left alone`));
  assert.doesNotMatch(said, /left running/, "nor its server's or browser's ids, whose ports do not answer");
  assert.equal(JSON.parse(fs.readFileSync(path.join(dir, "keeper.json"), "utf8")).state, "stopped");
  // and this test is still running: nothing was killed
});

test("a lab is made only from a folder a run kept", () => {
  const dir = tmp();
  assert.throws(() => checkVenue(dir), /has no state\.json/);
  touch(path.join(dir, "state.json"), JSON.stringify({ devices: { office: {} }, staff: { priya: {} } }));
  touch(path.join(dir, "clock.txt"), "0");
  assert.throws(() => checkVenue(dir), /has no venue.mez\.db/);
  touch(path.join(dir, "venue", "mez.db"));
  assert.ok(checkVenue(dir).staff.priya);
  fs.writeFileSync(path.join(dir, "state.json"), JSON.stringify({ devices: {} }));
  assert.throws(() => checkVenue(dir), /not the simulation's venue/);
});

// ---- Chromium -----------------------------------------------------------------------------

test("Chromium: the one named, by --chrome before MEZ_CHROME; one that is not there is refused", () => {
  const dir = tmp();
  const a = touch(path.join(dir, "a", "chrome.exe")), b = touch(path.join(dir, "b", "chrome.exe"));
  assert.deepEqual(findChromium({ named: a, vars: { MEZ_CHROME: b } }), { path: a, from: "--chrome" });
  assert.deepEqual(findChromium({ vars: { MEZ_CHROME: b } }), { path: b, from: "MEZ_CHROME" });
  assert.throws(() => findChromium({ named: path.join(dir, "none.exe") }), /--chrome names .* not a file/);
});

test("Chromium: playwright-core's own revision, when it was downloaded", () => {
  const dir = tmp();
  const own = touch(path.join(dir, "own", "chrome"));
  const vars = { PLAYWRIGHT_BROWSERS_PATH: tmp() };
  assert.deepEqual(findChromium({ vars, platform: "linux", playwright: { chromium: { executablePath: () => own } } }),
    { path: own, from: "playwright-core's own revision" });
});

test("Chromium: else the newest revision Playwright downloaded, by its number", () => {
  const cache = tmp();
  touch(path.join(cache, "chromium-1194", "chrome-win", "chrome.exe"));
  const newest = touch(path.join(cache, "chromium-1248", "chrome-win64", "chrome.exe"));
  touch(path.join(cache, "chromium-999", "chrome-win64", "chrome.exe")); // after 1248 as text
  touch(path.join(cache, "chromium_headless_shell-1300", "chrome-win64", "chrome.exe"));
  const gone = { chromium: { executablePath: () => path.join(cache, "chromium-1300", "chrome-win64", "chrome.exe") } };
  assert.deepEqual(findChromium({ vars: { PLAYWRIGHT_BROWSERS_PATH: cache }, platform: "win32", playwright: gone }), { path: newest, from: cache });
});

test("Chromium: else an installed Chrome, Chromium or Edge, where its installer puts it", () => {
  const pf = tmp();
  const edge = touch(path.join(pf, "Microsoft", "Edge", "Application", "msedge.exe"));
  const vars = { PLAYWRIGHT_BROWSERS_PATH: tmp(), "ProgramFiles(x86)": pf };
  assert.deepEqual(findChromium({ vars, platform: "win32" }), { path: edge, from: "installed" });
  const bin = tmp();
  const chromium = touch(path.join(bin, "chromium"));
  assert.deepEqual(findChromium({ vars: { PLAYWRIGHT_BROWSERS_PATH: tmp(), PATH: bin }, platform: "linux" }), { path: chromium, from: "installed" });
});

test("Chromium: none anywhere is said, with how to get one", () => {
  const empty = tmp();
  assert.throws(() => findChromium({ vars: { PLAYWRIGHT_BROWSERS_PATH: empty }, platform: "linux", home: empty }),
    (e) => e.message.startsWith("no Chromium found") && e.message.includes(empty) && e.message.includes("MEZ_CHROME"));
});

test("Playwright's cache is where it keeps browsers on each system, or PLAYWRIGHT_BROWSERS_PATH", () => {
  assert.equal(playwrightCache({ vars: { LocalAppData: "C:\\L" }, platform: "win32", home: "C:\\H" }), path.join("C:\\L", "ms-playwright"));
  assert.equal(playwrightCache({ vars: {}, platform: "darwin", home: "/Users/a" }), path.join("/Users/a", "Library", "Caches", "ms-playwright"));
  assert.equal(playwrightCache({ vars: {}, platform: "linux", home: "/home/a" }), path.join("/home/a", ".cache", "ms-playwright"));
  assert.equal(playwrightCache({ vars: { PLAYWRIGHT_BROWSERS_PATH: "/b" }, platform: "linux", home: "/home/a" }), "/b");
});

// ---- playwright-core ------------------------------------------------------------------------

const fakeCore = (dir) => {
  touch(path.join(dir, "package.json"), JSON.stringify({ name: "playwright-core", version: "1.57.0" }));
  return touch(path.join(dir, "index.mjs"), "export const chromium = {};");
};

test("playwright-core: its folder, a node_modules holding it, or its index.mjs", () => {
  const nm = tmp();
  const entry = fakeCore(path.join(nm, "@playwright", "mcp", "node_modules", "playwright-core"));
  assert.equal(playwrightEntry(nm), entry, "inside @playwright/mcp, installed for something else");
  assert.equal(playwrightEntry(path.dirname(entry)), entry);
  assert.equal(playwrightEntry(entry), entry);
  assert.equal(playwrightEntry(tmp()), null);
  const other = tmp();
  touch(path.join(other, "package.json"), JSON.stringify({ name: "not-playwright" }));
  touch(path.join(other, "index.mjs"));
  assert.equal(playwrightEntry(other), null, "a folder of another package");
});

test("playwright-core: the one named, by --playwright before MEZ_PLAYWRIGHT", () => {
  const a = tmp(), b = tmp();
  const ea = fakeCore(path.join(a, "playwright-core")), eb = fakeCore(path.join(b, "playwright-core"));
  assert.deepEqual(findPlaywright({ named: a, vars: { MEZ_PLAYWRIGHT: b } }), { entry: ea, version: "1.57.0", from: "--playwright" });
  assert.deepEqual(findPlaywright({ vars: { MEZ_PLAYWRIGHT: b } }), { entry: eb, version: "1.57.0", from: "MEZ_PLAYWRIGHT" });
});

test("playwright-core: a folder named that holds none is refused, not passed over", () => {
  const found = tmp();
  fakeCore(path.join(found, "playwright-core"));
  assert.throws(() => findPlaywright({ named: tmp(), vars: {}, roots: [found] }), /--playwright names .* holds no playwright-core/);
});

test("playwright-core: else the first of node's folders that has one; none is said, with where it looked", () => {
  const a = tmp(), b = tmp();
  const entry = fakeCore(path.join(b, "playwright-core"));
  assert.equal(findPlaywright({ vars: {}, roots: [path.join(a, "missing"), a, b] }).entry, entry);
  assert.throws(() => findPlaywright({ vars: {}, roots: [a] }),
    (e) => e.message.includes(`looked in ${a})`) && e.message.includes("npm install -g playwright-core") && e.message.includes("MEZ_PLAYWRIGHT"));
});
