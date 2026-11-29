// Starting and stopping a venue's server: the sim build (`make sim-build`,
// bin/mez-sim), on a loopback port, with its clock moved by the folder's
// clock.txt (ADR-538). A binary that is not a sim build is refused, since
// its clock would not move and every date the simulation checks would be
// the PC's.
import fs from "node:fs";
import net from "node:net";
import path from "node:path";
import { spawn, spawnSync } from "node:child_process";

const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

// The environment every command of a sim binary is run with, so that `mez
// setup`, `mez pair` and the server read one clock.
export function simEnv(dir) {
  return { ...process.env, MEZ_DEV_CLOCK_FILE: path.join(dir, "clock.txt") };
}

// What a server's log says went wrong, line by line: the database locked
// (a write that waited past its timeout), and a crash (Go's panic or fatal
// error, or a handler's panic recovered and logged).
export const lockedLines = (text) => text.split(/\r?\n/).filter((l) => /database is locked|SQLITE_BUSY/i.test(l));
export const crashLines = (text) => text.split(/\r?\n/).filter((l) => /^(panic|fatal error): |\bpanic(ked)?\b/i.test(l));

// A port nobody is listening on, on loopback, for a moment.
export function freePort() {
  return new Promise((resolve, reject) => {
    const s = net.createServer();
    s.once("error", reject);
    s.listen(0, "127.0.0.1", () => { const { port } = s.address(); s.close(() => resolve(port)); });
  });
}

// mez runs one of its commands (setup, pair, ...) on the venue folder and
// returns what it printed. It throws with that output if the command fails.
export function mez(bin, dir, args) {
  const r = spawnSync(bin, args, { env: simEnv(dir), encoding: "utf8" });
  if (r.error) throw new Error(`${bin} ${args[0]}: ${r.error.message}`);
  const out = (r.stdout || "") + (r.stderr || "");
  if (r.status !== 0) throw new Error(`${path.basename(bin)} ${args[0]} failed (exit ${r.status}):\n${out}`);
  return out;
}

// binaryVersion is the build a binary says it is, from its first line,
// "mez v0.2.0-beta.4+devclock": what health said until ADR-703.
export function binaryVersion(bin, dir) {
  const first = mez(bin, dir, ["version"]).split(/\r?\n/)[0].trim();
  return first.replace(/^mez\s+/, "");
}

// start runs the server on dir/venue at 127.0.0.1:port, its log in
// dir/logs/server.log, and resolves once /api/v1/health answers.
// build is what the binary must be: "sim", the sim build, or "release", a
// build a venue runs (the upgrade test's old binary), whose clock is the
// PC's. A server that exits as it starts throws with `exited` set to its
// exit code, so a caller expecting a refusal can tell it from a fault.
// `gone` resolves with the exit code when it stops, by stop() or by itself.
export async function start({ bin, dir, port, wait = 20000, build = "sim" }) {
  if (!["sim", "release"].includes(build)) throw new Error(`start: build is "sim" or "release", not ${build}`);
  if (!fs.existsSync(bin)) throw new Error(build === "sim" ? `no sim binary at ${bin}: run \`make sim-build\`` : `no binary at ${bin}`);
  fs.mkdirSync(path.join(dir, "logs"), { recursive: true });
  const out = fs.openSync(path.join(dir, "logs", "server.log"), "a");
  const child = spawn(bin, ["-data-dir", path.join(dir, "venue"), "-listen-addr", `127.0.0.1:${port}`, "-cloud-url", "https://cloud.invalid"],
    { env: simEnv(dir), stdio: ["ignore", out, out] });
  fs.closeSync(out);
  let exited = null, spawnError = null;
  const gone = new Promise((resolve) => {
    child.once("exit", (code) => { exited = code ?? -1; resolve(exited); });
    child.once("error", (e) => { spawnError = e; exited = -1; resolve(exited); });
  });
  // A driver that dies leaves no server behind it.
  const orphan = () => { if (exited === null) child.kill(); };
  process.once("exit", orphan);
  // A hard stop, as a power cut or a killed service is: mez is made to come
  // back from it, and Windows has no gentler signal to send a child.
  const stop = async () => {
    process.removeListener("exit", orphan);
    if (exited === null) child.kill();
    return gone;
  };
  // kill stops it by its own process id with SIGKILL, which no program can
  // catch: what stop is on Windows, where Node ends a child by
  // TerminateProcess either way. Elsewhere stop's SIGTERM is caught and mez
  // shuts down cleanly, which the kills test (kills.mjs) must not let it do.
  const kill = async () => {
    process.removeListener("exit", orphan);
    if (exited === null) child.kill("SIGKILL");
    return gone;
  };
  const log = path.join(dir, "logs", "server.log");
  const base = `http://127.0.0.1:${port}`;
  const until = Date.now() + wait;
  let version = "";
  for (;;) {
    if (exited !== null) {
      await stop();
      if (spawnError) throw new Error(`${bin} did not start: ${spawnError.message}`);
      throw Object.assign(new Error(`the server stopped as it started (exit ${exited}): see ${log}`), { exited });
    }
    let h = null;
    try {
      const r = await fetch(base + "/api/v1/health", { signal: AbortSignal.timeout(2000) });
      if (r.ok) h = await r.json();
    } catch { /* not listening yet */ }
    if (h) {
      // Another server already on the port would answer as well: it is ours
      // only if ours is still running.
      if (exited !== null) continue;
      // Health tells the build no more (ADR-703); a build from before says it.
      if (h.version === undefined) h.version = binaryVersion(bin, dir);
      const sim = String(h.version).endsWith("+devclock");
      if (build === "sim" && !sim) {
        await stop();
        throw new Error(`${bin} is version ${h.version}, not a sim build: its clock cannot be moved. Run \`make sim-build\` and use bin/mez-sim`);
      }
      if (build === "release" && sim) {
        await stop();
        throw new Error(`${bin} is version ${h.version}, a sim build, not a build a venue runs: name a release binary`);
      }
      version = h.version;
      break;
    }
    if (Date.now() > until) {
      await stop();
      throw new Error(`the server did not answer on ${base} within ${wait / 1000}s: see ${log}`);
    }
    await sleep(150);
  }
  // running is whether it has not exited, by stop, kill or itself; exitCode
  // what it exited with, null while it runs.
  return { base, port, pid: child.pid, version, stop, kill, gone, running: () => exited === null, exitCode: () => exited };
}
