// A lab's keeper (ADR-543): one process that holds the lab's stand-in
// printers, its server and its browsers, and answers lab.mjs on a loopback
// port of its own. lab.mjs starts it, detached, and speaks to it; nobody runs
// it by hand. With one keeper per lab, a lab is stopped by its own folder,
// never by a program's name, which would stop every other lab's as well.
//
//   node build/dev/sim/keeper.mjs <lab folder>
//
// What it is doing is in <lab>/keeper.json (state starting, ready, stopped or
// failed, its process id and when it started, and each part's process id),
// what it said in <lab>/logs/keeper.log. It answers from its first moment, so
// lab.mjs can tell it from a program that has its old process id, and can
// stop it while it is still starting.
import fs from "node:fs";
import http from "node:http";
import path from "node:path";
import { spawn, spawnSync } from "node:child_process";
import { pathToFileURL } from "node:url";
import { startPrinters } from "./printers.mjs";
import { start } from "./server.mjs";

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

// A page sees a coarse pointer and no hover with these, as on a tablet or a
// phone, so the screens that change for touch (a sheet that rises from the
// foot) show as they would there.
export const TOUCH = "--blink-settings=primaryPointerType=2,availablePointerTypes=2,primaryHoverType=1,availableHoverTypes=1";

// chromeArgs starts one device's browser: headless, its own profile (so its
// pairing is its own, as a tablet's is), its own debugging port, its size.
// Chromium will not run as root with its sandbox (a container's Linux).
export function chromeArgs(dir, name, d) {
  return [
    "--headless=new", `--remote-debugging-port=${d.cdp}`, `--user-data-dir=${path.join(dir, "profiles", name)}`,
    "--no-first-run", "--no-default-browser-check", "--disable-gpu", "--disable-extensions", `--window-size=${d.width},${d.height}`,
    ...(d.touch ? [TOUCH] : []), ...(process.getuid?.() === 0 ? ["--no-sandbox"] : []), "about:blank",
  ];
}

// killTree stops a program and the ones it started (a browser's renderers).
export function killTree(pid) {
  if (process.platform === "win32") {
    spawnSync("taskkill", ["/PID", String(pid), "/T", "/F"], { stdio: "ignore", windowsHide: true });
    return;
  }
  try { process.kill(-pid, "SIGKILL"); } catch {
    try { process.kill(pid, "SIGKILL"); } catch { /* already gone */ }
  }
}

// writeAtomic writes a file whole, by rename, so a reader never reads half
// of it. Windows refuses a rename over a file being read for a moment: tried
// again.
export function writeAtomic(file, text) {
  const tmp = `${file}.${process.pid}.new`;
  fs.writeFileSync(tmp, text);
  for (let i = 0; i < 100; i++) {
    try { fs.renameSync(tmp, file); return; } catch (e) {
      if (!["EPERM", "EBUSY", "EACCES"].includes(e.code)) { fs.rmSync(tmp, { force: true }); throw e; }
      Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, 10);
    }
  }
  fs.rmSync(tmp, { force: true });
  throw new Error(`${file} could not be written: something holds it open`);
}

// cdpUp resolves once a browser's debugging port answers.
export async function cdpUp(port, wait = 20000) {
  const until = Date.now() + wait;
  for (;;) {
    try {
      const r = await fetch(`http://127.0.0.1:${port}/json/version`, { signal: AbortSignal.timeout(1000) });
      if (r.ok) return;
    } catch { /* not listening yet */ }
    if (Date.now() > until) throw new Error(`no browser answered on debugging port ${port} within ${wait / 1000}s`);
    await sleep(150);
  }
}

async function keep(dir) {
  const lab = JSON.parse(fs.readFileSync(path.join(dir, "lab.json"), "utf8"));
  const statusFile = path.join(dir, "keeper.json");
  const status = { pid: process.pid, started: new Date().toISOString(), state: "starting", control: null, server: null, browsers: {} };
  const write = () => writeAtomic(statusFile, JSON.stringify(status, null, 1));
  const say = (...a) => console.log(new Date().toISOString(), ...a);

  let printers = null, server = null, closing = false;
  const browsers = new Map();

  // The server it started, and what became of it: stopped on purpose, or by itself.
  const startServer = async () => {
    const s = await start({ bin: lab.bin, dir, port: lab.port });
    if (closing) { await s.stop(); return; }
    server = s;
    status.server = { pid: s.pid, base: s.base, version: s.version, running: true };
    write();
    s.gone.then((code) => {
      if (server !== s) return; // stopped on purpose
      server = null;
      status.server = { ...status.server, running: false, exit: code };
      write();
      if (!closing) say(`the server stopped by itself (exit ${code}): see logs/server.log`);
    });
  };
  const stopServer = async () => {
    const s = server;
    if (!s) return;
    server = null;
    await s.stop();
    status.server = { ...status.server, running: false };
    write();
  };
  // Everything stops, then the keeper: a browser, server or printer it
  // started goes with it (the server by server.mjs's own exit handler).
  const shutdown = async (why, state = "stopped", code = 0) => {
    if (closing) return;
    closing = true;
    say(`stopping: ${why}`);
    for (const c of browsers.values()) if (c.exitCode === null) killTree(c.pid);
    await stopServer();
    if (printers) await printers.stop();
    status.state = state;
    status.control = null;
    write();
    process.exit(code);
  };

  const answer = (res, code, body) => { res.writeHead(code, { "Content-Type": "application/json" }); res.end(JSON.stringify(body)); };
  const control = http.createServer(async (req, res) => {
    try {
      const route = `${req.method} ${req.url}`;
      if (route === "GET /status") {
        if (server) {
          try { status.server.answering = (await fetch(server.base + "/api/v1/health", { signal: AbortSignal.timeout(1000) })).ok; }
          catch { status.server.answering = false; }
        }
        return answer(res, 200, status);
      }
      if (route === "POST /stop") { answer(res, 200, { stopping: true }); return shutdown("asked by lab.mjs"); }
      if (status.state !== "ready") return answer(res, 409, { error: `the lab is ${status.state}, not ready` });
      if (route === "POST /server/stop") {
        if (server) { await stopServer(); say("server stopped (by lab.mjs)"); }
        return answer(res, 200, status.server);
      }
      if (route === "POST /server/start") {
        if (!server) { await startServer(); say("server started again (by lab.mjs)"); }
        return answer(res, 200, status.server);
      }
      return answer(res, 404, { error: `no such command: ${route}` });
    } catch (e) {
      say(`${req.method} ${req.url}: ${e.message}`);
      return answer(res, 500, { error: e.message });
    }
  });
  await new Promise((r) => control.listen(0, "127.0.0.1", r));
  status.control = control.address().port;
  write();
  for (const sig of ["SIGINT", "SIGTERM"]) process.on(sig, () => shutdown(sig));

  try {
    printers = await startPrinters(path.join(dir, "prints"),
      Object.entries(lab.printers).map(([name, host]) => ({ name, host, port: 9100 })), { log: say });
    say(`printers at ${Object.values(lab.printers).join(", ")} (port 9100)`);
    await startServer();
    if (closing) return;
    say(`server ${server.version} at ${server.base}`);
    for (const [name, d] of Object.entries(lab.devices)) {
      if (closing) return;
      const out = fs.openSync(path.join(dir, "logs", `chrome-${name}.log`), "a");
      const c = spawn(lab.chrome, chromeArgs(dir, name, d), { stdio: ["ignore", out, out], detached: process.platform !== "win32", windowsHide: true });
      fs.closeSync(out);
      status.browsers[name] = { pid: c.pid, cdp: d.cdp, running: true };
      c.once("exit", (code) => {
        status.browsers[name] = { ...status.browsers[name], running: false, exit: code };
        if (!closing) { write(); say(`the ${name} browser stopped (exit ${code}): see logs/chrome-${name}.log`); }
      });
      c.once("error", (e) => say(`the ${name} browser did not start: ${e.message}`));
      browsers.set(name, c);
    }
    write();
    await Promise.all(Object.values(lab.devices).map((d) => cdpUp(d.cdp)));
    if (closing) return;
    say(`browsers: ${[...browsers.keys()].join(", ")}`);
  } catch (e) {
    if (closing) return;
    status.error = e.message;
    return shutdown(`did not start: ${e.message}`, "failed", 1);
  }
  status.state = "ready";
  write();
  say(`ready; lab.mjs speaks to it on 127.0.0.1:${status.control}`);
}

if (import.meta.url === pathToFileURL(process.argv[1] || "").href) {
  const dir = process.argv[2];
  if (!dir || !fs.existsSync(path.join(dir, "lab.json"))) {
    console.error("keeper.mjs <lab folder>: a folder lab.mjs made. Start a lab with lab.mjs make or lab.mjs start.");
    process.exit(2);
  }
  await keep(path.resolve(dir));
}
