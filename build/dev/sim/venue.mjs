// Make the simulation's venue, Saffron Lane Cafe, with no browser: `mez
// setup` and `mez pair` on a moved clock, the stand-in printers, the server,
// what the owner set by hand (backoffice.mjs), and the rest of the owner's
// first day (configure.mjs). The audit made the same venue through the
// wizard and the back office's pages (ADR-537).
//
//   node build/dev/sim/venue.mjs [--dir <folder>] [--bin <mez-sim>] [--at "2026-11-15 20:00"]
//                                [--printers 127.0.0] [--port <n>] [--keep-running]
//
// --dir     a folder that has no venue in it yet (default: a new one in the
//           OS's temp folder); what is in it is listed in lib.mjs
// --bin     the sim build, `make sim-build` (default: bin/mez-sim beside the repository's build/)
// --at      the venue's clock when it is set up, IST (default: the evening
//           before the scripted Monday, 16 November 2026)
// --printers the first three numbers of the stand-ins' loopback addresses:
//           receipt .1, kitchen .2, bar .3, each at port 9100 (default 127.0.0)
// --port    the server's loopback port (default: a free one)
// --keep-running  leave the server and the printers running, and say how to stop them
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { state, save, setBase, useVenue, http, findings, writeClock, offsetForIST, gstin } from "./lib.mjs";
import { startPrinters } from "./printers.mjs";
import { start, freePort, mez } from "./server.mjs";
import { backOffice } from "./backoffice.mjs";
import { configure } from "./configure.mjs";

const HERE = path.dirname(fileURLToPath(import.meta.url));
export const DEFAULT_BIN = path.resolve(HERE, "..", "..", "..", "bin", "mez-sim" + (process.platform === "win32" ? ".exe" : ""));

// Who the venue is: the names, the owner, the GSTIN with its real check digit.
export const SAFFRON = {
  name: "Saffron Lane Cafe",
  legalName: "Saffron Lane Hospitality LLP",
  timezone: "Asia/Kolkata",
  gstin: gstin("29ABCDE1234F1Z"),
  owner: { key: "priya", name: "Priya Nair", pin: "482913" },
  till: "Front Counter",
  office: "Office",
};

const codeIn = (out) => {
  const m = /Pairing code\s+([A-Z0-9]{4}-[A-Z0-9]{4})/.exec(out);
  if (!m) throw new Error(`no pairing code in what mez printed:\n${out}`);
  return m[1];
};

// printerAddresses are the three stand-ins' addresses on a loopback network.
export function printerAddresses(net = "127.0.0") {
  if (!/^127\.\d{1,3}\.\d{1,3}$/.test(net)) throw new Error(`--printers is three numbers of a loopback address, such as 127.0.0, not ${net}`);
  return { receipt: `${net}.1`, kitchen: `${net}.2`, bar: `${net}.3` };
}

// runVenue starts a venue folder's printers and server, on a new port if one
// is not given, and points the client at it. stop() stops both.
export async function runVenue(dir, { bin = DEFAULT_BIN, port } = {}) {
  useVenue(dir);
  const addrs = state.printerAddrs;
  let printers;
  try {
    printers = await startPrinters(path.join(dir, "prints"), Object.entries(addrs).map(([name, host]) => ({ name, host, port: 9100 })));
  } catch (e) {
    if (!String(e.message).includes("EADDRINUSE")) throw e;
    throw new Error(`${e.message}: another venue's stand-in printers are there. Make this one with --printers 127.0.N, another loopback set (the venue folder ${dir} is left as it is)`);
  }
  let server;
  try {
    server = await start({ bin, dir, port: port || (await freePort()) });
  } catch (e) {
    await printers.stop();
    throw e;
  }
  setBase(server.base);
  save();
  return { server, printers, stop: async () => { await server.stop(); await printers.stop(); } };
}

// makeVenue makes the venue in dir and leaves it running; stop() stops it.
export async function makeVenue({ dir, bin = DEFAULT_BIN, at = "2026-11-15 20:00", printers: net = "127.0.0", port, quiet = false } = {}) {
  const log = quiet ? () => {} : console.log;
  const seenBefore = findings.length; // this venue's findings only, in a process that makes several
  if (!fs.existsSync(bin)) throw new Error(`no sim binary at ${bin}: run \`make sim-build\`, or pass --bin`);
  const addrs = printerAddresses(net);
  dir = path.resolve(dir || fs.mkdtempSync(path.join(os.tmpdir(), "mez-sim-")));
  if (fs.existsSync(path.join(dir, "venue")) || fs.existsSync(path.join(dir, "state.json"))) {
    throw new Error(`${dir} already has a venue in it: give a new folder`);
  }
  for (const d of ["logs", "prints"]) fs.mkdirSync(path.join(dir, d), { recursive: true });
  const data = path.join(dir, "venue");

  // The clock first: every command below reads it.
  writeClock(offsetForIST(at), path.join(dir, "clock.txt"));
  log(`venue folder ${dir}, its clock at ${at} IST`);

  const setupOut = mez(bin, dir, ["setup", "-data-dir", data, "-name", SAFFRON.name, "-legal-name", SAFFRON.legalName,
    "-timezone", SAFFRON.timezone, "-tax-profile", "gst_in", "-tax-registration", SAFFRON.gstin, "-tax-pricing", "exclusive",
    "-owner", SAFFRON.owner.name, "-owner-pin", SAFFRON.owner.pin, "-device-name", SAFFRON.till, "-device-kind", "terminal"]);
  const ownerID = (/Owner\s+(stf_\w+)/.exec(setupOut) || [])[1];
  if (!ownerID) throw new Error(`no owner in what mez setup printed:\n${setupOut}`);
  const tillCode = codeIn(setupOut);
  const officeCode = codeIn(mez(bin, dir, ["pair", "-data-dir", data, "-device-kind", "back_office", "-device-name", SAFFRON.office]));

  useVenue(dir, { fresh: true });
  Object.assign(state, {
    printerAddrs: addrs,
    staff: { [SAFFRON.owner.key]: { id: ownerID, pin: SAFFRON.owner.pin, role: "owner", name: SAFFRON.owner.name } },
    devices: {},
  });
  save();

  const running = await runVenue(dir, { bin, port });
  try {
    for (const [key, code, kind, name] of [["till", tillCode, "terminal", SAFFRON.till], ["office", officeCode, "back_office", SAFFRON.office]]) {
      const r = await http("POST", "/api/v1/devices/pair", { body: { code }, key: false });
      if (r.status !== 201) throw new Error(`pairing ${name}: ${r.status} ${r.code || ""}`);
      state.devices[key] = { token: r.json.token, id: r.json.device.id, kind, name };
    }
    save();
    log("set up, the till and the office paired; the back office's first hour:");
    await backOffice({ printers: addrs });
    log("and the rest of the owner's day:");
    await configure({ printers: addrs, quiet });
    save();
    fs.writeFileSync(path.join(dir, "logs", "venue-findings.json"), JSON.stringify(findings.slice(seenBefore), null, 1));
  } catch (e) {
    await running.stop();
    throw e;
  }
  return { dir, ...running, findings: findings.slice(seenBefore) };
}

// Run by hand.
if (import.meta.url === pathToFileURL(process.argv[1] || "").href) {
  const args = process.argv.slice(2);
  const opt = {};
  for (let i = 0; i < args.length; i++) {
    const a = args[i];
    if (a === "--keep-running") { opt.keepRunning = true; continue; }
    const key = { "--dir": "dir", "--bin": "bin", "--at": "at", "--printers": "printers", "--port": "port" }[a];
    if (!key || i + 1 >= args.length) {
      console.error(`venue.mjs: ${key ? `${a} wants a value` : `no such option ${a}`}. Options: --dir --bin --at --printers --port --keep-running`);
      process.exit(2);
    }
    opt[key] = key === "port" ? Number(args[++i]) : args[++i];
  }
  let v;
  try {
    v = await makeVenue(opt);
  } catch (e) {
    console.error(`venue.mjs: ${e.message}`);
    process.exit(1);
  }
  console.log(`\nSaffron Lane Cafe is made in ${v.dir}: ${Object.keys(state.devices).length} devices, ${Object.keys(state.staff).length} staff, ${Object.keys(state.menu.items).length} dishes, ${Object.keys(state.tables).length} tables.`);
  console.log(v.findings.length ? `${v.findings.length} finding(s), in logs/venue-findings.json:` : "No findings.");
  for (const f of v.findings) console.log(`  ${f.id} [${f.sev}] ${f.text}`);
  if (opt.keepRunning) {
    console.log(`\nRunning at ${v.server.base}, server pid ${v.server.pid}. Ctrl-C stops it and the printers.`);
    console.log(`For the client: MEZ_SIM_DIR=${v.dir}`);
    process.on("SIGINT", async () => { await v.stop(); process.exit(0); });
  } else {
    await v.stop();
  }
}
