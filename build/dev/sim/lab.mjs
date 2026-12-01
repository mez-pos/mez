// A lab for a hand walk (ADR-543): a copy of a venue a run kept, on a
// loopback port of its own, with its own stand-in printers and its own
// headless browsers, each paired as one of the venue's devices, so walks run
// side by side without touching each other or the folder they were copied
// from. The audit's walkers each had one (ADR-537); LAB-GUIDE.md is their brief.
//
//   node build/dev/sim/lab.mjs make --from <venue folder> --dir <new folder> [--at "2026-11-17 09:00"]
//        [--devices pc,tablet,office,kitchen,bar,phone1,phone2] [--port <n>] [--printers 127.0.N]
//        [--bin <mez-sim>] [--chrome <program>] [--playwright <folder>]
//   node build/dev/sim/lab.mjs make --empty --dir <new folder> [...]   no venue yet: the setup wizard's walk
//   node build/dev/sim/lab.mjs status | stop | start [--dir <lab>]
//   node build/dev/sim/lab.mjs server stop | server start [--dir <lab>]
//   node build/dev/sim/lab.mjs clock ["2026-11-17 13:00" | +1800] [--dir <lab>]
//
// --from     a folder a run kept, its server stopped: `sim.mjs --until monday --dir X`,
//            or `venue.mjs --dir X`. It is copied, never changed.
// --at       the lab's clock, IST; never before the venue's own (default: where it is)
// --devices  which browsers (default all seven; with --empty, pc alone)
// --printers the stand-ins' loopback set (default: the first free from 127.0.10)
// --chrome, --playwright  the browser and playwright-core, when not found (MEZ_CHROME, MEZ_PLAYWRIGHT)
// --dir      the lab, or MEZ_LAB for every command but make
//
// The lab keeps its own copy of the sim binary, so `make sim-build` can
// replace bin/mez-sim while a walk goes on.
import fs from "node:fs";
import net from "node:net";
import os from "node:os";
import path from "node:path";
import { spawn } from "node:child_process";
import { parseArgs } from "node:util";
import { fileURLToPath, pathToFileURL } from "node:url";
import { state, save, setBase, useVenue, Actor, writeClock, clockOffset, setClock, advance, venueNow, sleep } from "./lib.mjs";
import { freePort, mez } from "./server.mjs";
import { DEFAULT_BIN, printerAddresses } from "./venue.mjs";
import { findPlaywright, findChromium, loadPlaywright, venueClock } from "./pw.mjs";
import { killTree, writeAtomic } from "./keeper.mjs";

const HERE = path.dirname(fileURLToPath(import.meta.url));

// The devices a lab can have: what each is, the app it opens and its size,
// as the audit's walkers had them. A phone is not paired: it opens a
// table's link, as a guest's does.
export const DEVICES = {
  pc: { kind: "terminal", path: "/", width: 1366, height: 768, touch: false, what: "the counter till on the venue's PC" },
  tablet: { kind: "terminal", path: "/", width: 1024, height: 768, touch: true, what: "a waiter's tablet" },
  office: { kind: "back_office", path: "/backoffice/", width: 1920, height: 1080, touch: false, what: "the owner's laptop, in the back office" },
  kitchen: { kind: "kitchen", path: "/kitchen", station: "Kitchen", width: 1920, height: 1080, touch: false, what: "the kitchen's display" },
  bar: { kind: "kitchen", path: "/kitchen", station: "Bar", width: 1366, height: 768, touch: false, what: "the bar's display" },
  phone1: { kind: null, path: null, width: 390, height: 844, touch: true, what: "a guest's phone" },
  phone2: { kind: null, path: null, width: 390, height: 844, touch: true, what: "a second guest's phone" },
};

// labDevices is each device asked for with its debugging port.
export function labDevices(names, ports) {
  const unknown = names.filter((n) => !DEVICES[n]);
  if (unknown.length) throw new Error(`no such device: ${unknown.join(", ")} (a lab has ${Object.keys(DEVICES).join(", ")})`);
  if (new Set(names).size !== names.length) throw new Error(`a device is named twice in ${names.join(",")}`);
  if (ports.length !== names.length || new Set(ports).size !== ports.length) throw new Error("each device wants a debugging port of its own");
  return Object.fromEntries(names.map((n, i) => [n, { ...DEVICES[n], cdp: ports[i] }]));
}

export const ist = (ms) => new Date(ms + 5.5 * 3600 * 1000).toISOString().slice(0, 16).replace("T", " ");

// clockFor is the lab's clock in seconds ahead of the PC's: at, an IST wall
// time, or the venue's own when at is not given. A time before the venue's
// own is refused: the venue has events up to it, and a clock that goes back
// writes events out of order (ADR-538). current is null for a lab with no
// venue, which has no time to keep to.
export function clockFor(current, at, nowMs = Date.now()) {
  if (!at) return current ?? 0;
  const want = Date.parse(at.replace(" ", "T") + ":00+05:30");
  if (Number.isNaN(want)) throw new Error(`a time is "YYYY-MM-DD HH:MM", IST, not ${at}`);
  const next = Math.round((want - nowMs) / 1000);
  if (current === null) return next;
  if (next < current - 60) throw new Error(`the venue's clock does not go back: ${at} is before its own, ${ist(nowMs + current * 1000)} IST`);
  return Math.max(next, current);
}

// checkVenue reads a folder a run kept, or says why it is not one.
export function checkVenue(from) {
  const dir = path.resolve(from);
  for (const f of ["state.json", "clock.txt", path.join("venue", "mez.db")]) {
    if (!fs.existsSync(path.join(dir, f))) {
      throw new Error(`${dir} is not a venue a run kept: it has no ${f} (keep one with sim.mjs --until monday --dir <folder>, or venue.mjs --dir <folder>)`);
    }
  }
  const st = JSON.parse(fs.readFileSync(path.join(dir, "state.json"), "utf8"));
  if (!st.devices?.office || !st.staff?.priya) throw new Error(`${dir}/state.json has no office device or owner: it is not the simulation's venue`);
  return st;
}

export const canListen = (host, port) => new Promise((resolve) => {
  const s = net.createServer();
  s.once("error", () => resolve(false));
  s.listen(port, host, () => s.close(() => resolve(true)));
});

// A printer set is held by a lab while its folder stands: a file per set in
// the OS's temp folder names the lab's folder, taken with wx, so two labs
// made at the same moment cannot both have it. The file of a lab whose
// folder is gone, or whose lab.json names another set, is stale and taken
// over; a folder with no lab.json yet is a lab being made, and holds it.
export const HELD = path.join(os.tmpdir(), "mez-sim-labs");

function holder(lock) {
  try { return fs.readFileSync(lock, "utf8").trim(); } catch { return null; }
}
function holds(owner, set) {
  if (!owner || !fs.existsSync(owner)) return false;
  const lab = read(path.join(owner, "lab.json"));
  return !lab || Object.values(lab.printers || {}).some((h) => h.startsWith(set + "."));
}

// takeSet holds a printer set for the lab in dir, or says who holds it.
export function takeSet(set, dir, { held = HELD } = {}) {
  fs.mkdirSync(held, { recursive: true });
  const lock = path.join(held, `printers-${set}`);
  for (let i = 0; i < 2; i++) {
    try { fs.writeFileSync(lock, dir, { flag: "wx" }); return { ok: true }; } catch (e) { if (e.code !== "EEXIST") throw e; }
    const owner = holder(lock);
    if (owner === dir) return { ok: true };
    if (holds(owner, set)) return { ok: false, owner };
    fs.rmSync(lock, { force: true }); // stale: taken over on the next try
  }
  return { ok: false, owner: holder(lock) };
}

// reservePrinterSet holds the first loopback set, from 127.0.10, that no
// lab holds and whose .1, .2 and .3 are free at port 9100. 127.0.0 is left
// to make sim.
export async function reservePrinterSet(dir, { first = 10, last = 254, free = canListen, held = HELD } = {}) {
  for (let n = first; n <= last; n++) {
    const set = `127.0.${n}`;
    if (!takeSet(set, dir, { held }).ok) continue;
    const ok = await Promise.all([1, 2, 3].map((h) => free(`${set}.${h}`, 9100)));
    if (ok.every(Boolean)) return set;
    fs.rmSync(path.join(held, `printers-${set}`), { force: true }); // in use by something that is not a lab
  }
  throw new Error(`no free loopback set for the stand-in printers in 127.0.${first} to 127.0.${last} (macOS answers only 127.0.0.1 unless each address is aliased): name one with --printers 127.0.N`);
}

// parsePort is a --port given: a whole number a server can listen on.
export function parsePort(s) {
  const n = Number(s);
  if (!/^\d+$/.test(String(s)) || n < 1 || n > 65535) throw new Error(`--port is a port number, 1 to 65535, not ${s}`);
  return n;
}

// ---- A lab's files and its keeper ---------------------------------------------------

const read = (file) => { try { return JSON.parse(fs.readFileSync(file, "utf8")); } catch { return null; } };
export const readLab = (dir) => {
  const lab = read(path.join(dir, "lab.json"));
  if (!lab) throw new Error(`${dir} is not a lab: it has no lab.json (make one with lab.mjs make)`);
  return lab;
};
const readKeeper = (dir) => read(path.join(dir, "keeper.json"));
const alive = (pid) => { try { process.kill(pid, 0); return true; } catch (e) { return e.code === "EPERM"; } };
const answers = async (url) => {
  try { return (await fetch(url, { signal: AbortSignal.timeout(1000) })).ok; } catch { return false; }
};

// keeperOf is the lab's keeper's own account of itself, when it is alive
// and answers as the one keeper.json names (the same process id and start),
// else null. A process id alone proves nothing: after a restart the system
// gives it to any program.
export async function keeperOf(dir) {
  const k = readKeeper(dir);
  if (!k?.control || !["starting", "ready"].includes(k.state) || !alive(k.pid)) return null;
  try {
    const s = await (await fetch(`http://127.0.0.1:${k.control}/status`, { signal: AbortSignal.timeout(3000) })).json();
    return s.pid === k.pid && s.started === k.started ? s : null;
  } catch { return null; }
}

function spawnKeeper(dir) {
  fs.rmSync(path.join(dir, "keeper.json"), { force: true });
  const out = fs.openSync(path.join(dir, "logs", "keeper.log"), "a");
  const c = spawn(process.execPath, [path.join(HERE, "keeper.mjs"), dir], { detached: true, stdio: ["ignore", out, out], windowsHide: true });
  fs.closeSync(out);
  c.unref();
  return c.pid;
}

async function waitKeeper(dir, pid, wait = 60000) {
  const until = Date.now() + wait;
  const log = path.join(dir, "logs", "keeper.log");
  for (;;) {
    const k = readKeeper(dir);
    if (k?.pid === pid && k.state === "ready") return k;
    if (k?.pid === pid && k.state === "failed") throw new Error(`the lab did not start: ${k.error} (see ${log})`);
    if (k?.pid === pid && k.state === "stopped") throw new Error("the lab was stopped (lab.mjs stop) before it was ready");
    if (!alive(pid)) throw new Error(`the lab's keeper stopped as it started: see ${log}`);
    if (Date.now() > until) throw new Error(`the lab was not ready within ${wait / 1000}s: see ${log}`);
    await sleep(200);
  }
}

// control asks the lab's keeper to do something.
async function control(dir, method, route) {
  const k = await keeperOf(dir);
  if (!k) throw new Error(`the lab in ${dir} is not running: node build/dev/sim/lab.mjs start --dir ${dir}`);
  const r = await fetch(`http://127.0.0.1:${k.control}${route}`, { method, signal: AbortSignal.timeout(30000) });
  const j = await r.json();
  if (!r.ok) throw new Error(j.error || `${route}: ${r.status}`);
  return j;
}

export async function startLab(dir) {
  const k = await keeperOf(dir);
  if (k) throw new Error(`the lab in ${dir} is ${k.state === "ready" ? "running" : "starting"} already`);
  readLab(dir);
  return waitKeeper(dir, spawnKeeper(dir));
}

// stopLab asks the keeper to stop everything, starting or ready. A keeper
// that does not answer as itself is never stopped by its old process id,
// which may be another program's now. What a keeper killed outright left
// running (on Linux and macOS: on Windows its children end with it) is
// stopped by the ids it wrote, each only while its own port still answers.
export async function stopLab(dir) {
  const lab = readLab(dir);
  const k = readKeeper(dir);
  if (!k) return "never started";
  const said = [];
  const live = await keeperOf(dir);
  if (live) {
    try { await fetch(`http://127.0.0.1:${live.control}/stop`, { method: "POST", signal: AbortSignal.timeout(30000) }); } catch { /* it may go before it answers */ }
    const until = Date.now() + 15000;
    while (alive(k.pid) && Date.now() < until) await sleep(200);
    if (alive(k.pid)) { killTree(k.pid); said.push(`its keeper did not stop when asked and was ended (process ${k.pid})`); }
  } else if (["starting", "ready"].includes(k.state) && alive(k.pid)) {
    said.push(`process ${k.pid}, its keeper's old id, does not answer as its keeper and is left alone`);
  }
  const left = [];
  if (k.server?.pid && alive(k.server.pid) && (await answers(`${lab.base}/api/v1/health`))) left.push(["server", k.server.pid]);
  for (const [name, b] of Object.entries(k.browsers || {})) {
    if (b.pid && alive(b.pid) && (await answers(`http://127.0.0.1:${b.cdp}/json/version`))) left.push([name, b.pid]);
  }
  for (const [, pid] of left) killTree(pid);
  if (left.length) said.push(`stopped what its keeper left running: ${left.map(([n]) => n).join(", ")}`);
  // The keeper's own last word stands; one that could not say it is said for it.
  const now = readKeeper(dir);
  if (!now || !["stopped", "failed"].includes(now.state) || now.pid !== k.pid) {
    writeAtomic(path.join(dir, "keeper.json"), JSON.stringify({ ...(now || k), state: "stopped", control: null }, null, 1));
  }
  return ["stopped", ...said].join("; ");
}

// ---- Making one ----------------------------------------------------------------------

async function freePorts(n, taken = new Set()) {
  const out = [];
  while (out.length < n) {
    const p = await freePort();
    if (!taken.has(p)) { taken.add(p); out.push(p); }
  }
  return out;
}

// openIn opens url in a device's browser, on the venue's clock, and waits
// until done() holds on the page; then() is done on it after, if given.
// gotoPast opens url, again once if the first is aborted: a Chromium on
// Windows restarts its network service a moment after it starts ("Network
// service crashed or was terminated, restarting service" in
// logs/chrome-*.log), and a page opened in that moment is aborted
// (net::ERR_ABORTED). An empty lab's single page lost the race eight times
// running on 2026-12-01. Any other failure, or a second abort, is thrown.
async function gotoPast(page, url) {
  try {
    await page.goto(url);
  } catch (e) {
    if (!String(e?.message).includes("net::ERR_ABORTED")) throw e;
    await sleep(1000);
    await page.goto(url);
  }
}

async function openIn(pw, dir, d, url, done, { wait = 15000, then } = {}) {
  const b = await pw.chromium.connectOverCDP(`http://127.0.0.1:${d.cdp}`);
  try {
    const ctx = b.contexts()[0];
    const page = ctx.pages().find((p) => !p.url().startsWith("devtools://")) || (await ctx.newPage());
    await page.setViewportSize({ width: d.width, height: d.height });
    await venueClock(ctx, path.join(dir, "clock.txt"));
    await gotoPast(page, url);
    const until = Date.now() + wait;
    while (Date.now() < until) {
      // Awaited here: a promise returned from inside try is still running
      // when finally lets go of the browser.
      if (await page.evaluate(done).catch(() => false)) return then ? await then(page) : true;
      await sleep(250);
    }
    return false;
  } finally {
    await b.close(); // over CDP this lets go of the browser; it keeps running
  }
}

// retarget points the venue's printers at the lab's own stand-ins, as the
// owner would in the back office, so two labs from one venue print apart.
async function retarget(owner, to) {
  const was = state.printerAddrs || {};
  const { printers } = await owner.must("GET", "/api/v1/printers");
  const host = (a) => String(a).replace(/:9100$/, "");
  for (const [role, from] of Object.entries(was)) {
    for (const p of printers.filter((x) => host(x.address) === from)) {
      await owner.must("PUT", `/api/v1/printers/${p.id}`, { name: p.name, transport: p.transport || "tcp", address: to[role], paper_mm: p.paper_mm, columns: p.columns });
    }
  }
  state.printerAddrs = to;
  save();
}

// pair makes a pairing code for each device and opens its app with it, as a
// tablet scanning the code does; a device is paired once its app keeps the
// token (mez.<app>.device).
async function pair(owner, lab, pw, dir) {
  const out = {};
  for (const [name, d] of Object.entries(lab.devices)) {
    if (!d.kind) { out[name] = "not paired, it opens a table's link"; continue; }
    const c = await owner.must("POST", "/api/v1/devices/codes", { name: `Lab ${name}`, kind: d.kind });
    // A display asks once which station it is: answered as its name says.
    const station = d.station && (async (page) => {
      try {
        await page.getByRole("button", { name: d.station, exact: true }).click({ timeout: 5000 });
        return `paired as "Lab ${name}", the ${d.station} station`;
      } catch (e) { return `paired as "Lab ${name}"; its station NOT chosen (${String(e.message).split("\n")[0]})`; }
    });
    const ok = await openIn(pw, dir, d, `${lab.browserBase}${d.path}#code=${c.code}`, () => Object.keys(localStorage).some((k) => k.endsWith(".device")), { then: station });
    out[name] = typeof ok === "string" ? ok : ok ? `paired as "Lab ${name}"` : `NOT paired (code ${c.code}; see logs/chrome-${name}.log)`;
  }
  return out;
}

// The simulation's client pointed at this lab, for a walk's own scripts.
function writeClient(dir) {
  const url = (f) => JSON.stringify(pathToFileURL(path.join(HERE, f)).href);
  fs.writeFileSync(path.join(dir, "client.mjs"), [
    "// The simulation's client, pointed at this lab (written by lab.mjs make):",
    "//   import { Actor, Till, Kitchen, Phone, Ledger, state } from \"./client.mjs\";",
    `import { useVenue } from ${url("lib.mjs")};`,
    `export * from ${url("lib.mjs")};`,
    `export * from ${url("pos.mjs")};`,
    `useVenue(${JSON.stringify(dir)});`,
    "",
  ].join("\n"));
}

export async function makeLab(o) {
  if (!o.dir) throw new Error("make wants --dir <a new folder> for the lab");
  if (!o.empty === !o.from) throw new Error("make wants --from <a venue folder a run kept>, or --empty for a lab with no venue (not both)");
  const dir = path.resolve(o.dir);
  if (fs.existsSync(dir) && fs.readdirSync(dir).length) throw new Error(`${dir} is not empty: a lab is made in a new folder`);

  // What it needs first, so nothing is copied for a lab that cannot run.
  const found = findPlaywright({ named: o.playwright });
  const pw = await loadPlaywright(found.entry);
  const chrome = findChromium({ named: o.chrome, playwright: pw });
  const bin = path.resolve(o.bin || DEFAULT_BIN);
  if (!fs.existsSync(bin)) throw new Error(`no sim binary at ${bin}: run \`make sim-build\`, or pass --bin`);
  let from = null, current = null;
  if (!o.empty) {
    from = path.resolve(o.from);
    const st = checkVenue(from);
    if (st.base && (await answers(`${st.base}/api/v1/health`))) {
      throw new Error(`the venue in ${from} looks to be running at ${st.base}: stop it first (a database copied while it is written is not whole)`);
    }
    const raw = fs.readFileSync(path.join(from, "clock.txt"), "utf8").trim();
    if (!/^-?\d+$/.test(raw)) throw new Error(`${from}/clock.txt holds ${JSON.stringify(raw)}, not whole seconds`);
    current = Number(raw);
  }
  const offset = clockFor(current, o.at);
  const names = o.devices ? o.devices.split(",").map((s) => s.trim()).filter(Boolean) : o.empty ? ["pc"] : Object.keys(DEVICES);
  if (o.empty && !names.includes("pc")) throw new Error("a lab with no venue walks the setup wizard on its pc: --devices must have pc");
  const taken = new Set();
  const port = o.port ? parsePort(o.port) : (await freePorts(1, taken))[0];
  if (o.port && !(await canListen("127.0.0.1", port))) throw new Error(`--port ${port} is in use on 127.0.0.1`);
  taken.add(port);
  const devices = labDevices(names, await freePorts(names.length, taken));
  if (o.printers) printerAddresses(o.printers); // said wrong before anything is made

  // From here a failure removes what it made, until the keeper runs; after,
  // the lab is stopped and its folder kept for its logs.
  fs.mkdirSync(dir, { recursive: true });
  let lab;
  try {
    let set = o.printers;
    if (set) {
      const t = takeSet(set, dir);
      if (!t.ok) throw new Error(`--printers ${set} is held by the lab in ${t.owner}`);
    } else set = await reservePrinterSet(dir);
    const printers = printerAddresses(set);
    for (const d of ["logs", "prints", "shots", "profiles"]) fs.mkdirSync(path.join(dir, d), { recursive: true });
    if (from) {
      fs.cpSync(path.join(from, "venue"), path.join(dir, "venue"), { recursive: true });
      fs.copyFileSync(path.join(from, "state.json"), path.join(dir, "state.json"));
    } else {
      fs.mkdirSync(path.join(dir, "venue"));
      fs.writeFileSync(path.join(dir, "state.json"), "{}");
    }
    writeClock(offset, path.join(dir, "clock.txt"));
    const labBin = path.join(dir, path.basename(bin));
    fs.copyFileSync(bin, labBin);
    lab = {
      made: new Date().toISOString(), from, empty: !!o.empty, bin: labBin, port,
      base: `http://127.0.0.1:${port}`,
      // The browsers open localhost: the wizard is refused at any other name
      // (ADR-266), and a device's pairing is kept by the name it was opened at.
      browserBase: `http://localhost:${port}`,
      printers, chrome: chrome.path, playwright: found.entry, devices,
    };
    fs.writeFileSync(path.join(dir, "lab.json"), JSON.stringify(lab, null, 1));
    useVenue(dir);
    setBase(lab.base);
    save();
  } catch (e) {
    fs.rmSync(dir, { recursive: true, force: true, maxRetries: 5 });
    throw e;
  }

  const done = { lab, dir, chrome, playwright: found };
  const { printers } = lab;
  try {
    await startLab(dir);
    if (from) {
      const owner = await new Actor("priya", "office").signIn();
      await retarget(owner, printers);
      done.devices = await pair(owner, lab, pw, dir);
      writeClient(dir);
    } else {
      const link = mez(lab.bin, dir, ["setup-link", "-data-dir", path.join(dir, "venue")]).trim();
      const token = (/#token=([0-9a-fA-F]+)/.exec(link) || [])[1];
      if (!token) throw new Error(`mez setup-link gave no setup token: ${link}`);
      done.setup = `${lab.browserBase}/setup#token=${token}`;
      await openIn(pw, dir, devices.pc, done.setup, () => document.readyState === "complete");
      done.devices = Object.fromEntries(names.map((n) => [n, n === "pc" ? "at the setup wizard" : "not paired until the venue is made"]));
    }
  } catch (e) {
    let stopped;
    try { stopped = `The lab is ${await stopLab(dir)}`; } catch (s) { stopped = `The lab could not be stopped (${s.message}): node build/dev/sim/lab.mjs stop --dir ${dir}`; }
    throw new Error(`${e.message}\n${stopped}; its folder and logs are left in ${dir}`);
  }
  // A device not paired, or a display not on its station, is the lab not
  // ready: said, and make exits 1, so a walk does not start on it.
  done.problems = Object.entries(done.devices).filter(([, s]) => s.includes("NOT")).map(([n, s]) => `${n}: ${s}`);
  return done;
}

// ---- Run by hand ------------------------------------------------------------------------

async function status(dir) {
  const lab = readLab(dir);
  const st = await keeperOf(dir);
  useVenue(dir);
  const lines = [
    `lab      ${dir}${lab.from ? `, from ${lab.from}` : ", no venue (the setup wizard's)"}`,
    `clock    ${ist(venueNow().getTime())} IST`,
    `state    ${st ? (st.state === "ready" ? "running" : "starting") : "not running"}`,
    `server   ${lab.base} (browsers open ${lab.browserBase})${st ? (st.server?.running ? (st.server.answering ? ", answering" : ", NOT answering") : ", stopped") : ""}`,
    `printers ${Object.entries(lab.printers).map(([n, h]) => `${n} ${h}`).join(", ")} (port 9100), in prints/`,
  ];
  for (const [name, d] of Object.entries(lab.devices)) {
    const b = st?.browsers?.[name];
    lines.push(`${name.padEnd(8)} ${`${d.width}x${d.height}`.padEnd(10)} ${d.what}${b ? (b.running ? "" : `, its browser STOPPED (exit ${b.exit})`) : ""}`);
  }
  return lines.join("\n");
}

async function clock(dir, arg) {
  const lab = readLab(dir);
  useVenue(dir);
  setBase(lab.base);
  if (arg && /^\+\d+$/.test(arg)) await advance(Number(arg.slice(1)));
  else if (arg) {
    clockFor(clockOffset(), arg); // said in IST, before setClock says it in UTC
    await setClock(arg);
  }
  return `the venue's clock: ${ist(venueNow().getTime())} IST`;
}

function summary(done) {
  const { lab, dir } = done;
  useVenue(dir);
  const rows = Object.entries(lab.devices).map(([n, d]) => `  ${n.padEnd(8)} ${`${d.width}x${d.height}`.padEnd(10)} ${done.devices[n].padEnd(28)} (${d.what})`);
  return [
    `The lab is ${done.problems.length ? "made, NOT READY," : "ready"} in ${dir}, its clock at ${ist(venueNow().getTime())} IST.`,
    `  server   ${lab.base}, its own copy of ${path.basename(lab.bin)}; the browsers open ${lab.browserBase}`,
    `  printers ${Object.entries(lab.printers).map(([n, h]) => `${n} ${h}`).join(", ")} (port 9100): what they print is in prints/`,
    `  browser  ${done.chrome.path} (${done.chrome.from})`,
    `  driver   playwright-core ${done.playwright.version || ""} (${done.playwright.from})`,
    ...rows,
    ...(done.setup ? [`  the setup wizard: ${done.setup}`] : []),
    "",
    `A walk (from the repository's root; build/dev/sim/LAB-GUIDE.md is the brief):`,
    `  export MEZ_LAB=${dir}`,
    `  node build/dev/sim/do.mjs pc -e 'return outline(page, { maxText: 600 })'`,
    `  node build/dev/sim/lab.mjs clock +1800 | server stop | server start | status | stop`,
  ].join("\n");
}

const USAGE = "lab.mjs make --from <venue folder> | --empty --dir <new folder> [--at \"YYYY-MM-DD HH:MM\"] [--devices a,b] [--port n] [--printers 127.0.N] [--bin p] [--chrome p] [--playwright p]\n" +
  "lab.mjs status | stop | start | server stop | server start | clock [\"YYYY-MM-DD HH:MM\" | +seconds]  [--dir <lab>, or MEZ_LAB]";

async function main(argv) {
  const { values: o, positionals: [cmd, sub, ...rest] } = parseArgs({
    args: argv, allowPositionals: true,
    options: Object.fromEntries([...["from", "dir", "at", "devices", "port", "printers", "bin", "chrome", "playwright"].map((k) => [k, { type: "string" }]), ["empty", { type: "boolean" }]]),
  });
  if (cmd === "make") {
    const done = await makeLab(o);
    if (!done.problems.length) return summary(done);
    console.log(summary(done));
    throw new Error(`the lab is running but not ready: ${done.problems.join("; ")}. Stop it (lab.mjs stop --dir ${done.dir}) or set it right by hand`);
  }
  const dir = path.resolve(o.dir || process.env.MEZ_LAB || "");
  if (!o.dir && !process.env.MEZ_LAB) throw new Error(`which lab? --dir <lab>, or MEZ_LAB\n${USAGE}`);
  if (cmd === "status") return status(dir);
  if (cmd === "stop") return `${dir}: ${await stopLab(dir)}`;
  if (cmd === "start") { await startLab(dir); return status(dir); }
  if (cmd === "clock" && !rest.length) return clock(dir, sub);
  if (cmd === "server" && ["stop", "start"].includes(sub) && !rest.length) {
    const s = await control(dir, "POST", `/server/${sub}`);
    return s.running ? `the server is running at ${s.base}, pid ${s.pid}` : "the server is stopped (a hard stop, as a power cut is)";
  }
  throw new Error(`${[cmd, sub].filter(Boolean).join(" ") || "no command"}?\n${USAGE}`);
}

if (import.meta.url === pathToFileURL(process.argv[1] || "").href) {
  // The process ends by itself, never by process.exit(): on Windows, exit
  // while a fetch's connection is closing trips an assertion in libuv and
  // the exit code is 127 whatever the command did.
  try {
    console.log(await main(process.argv.slice(2)));
    process.exitCode = 0;
  } catch (e) {
    console.error(`lab.mjs: ${e.message}`);
    process.exitCode = e.code === "ERR_PARSE_ARGS_UNKNOWN_OPTION" ? 2 : 1;
  }
}
