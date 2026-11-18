// make sim: the audit's simulation from nothing (Phase 20 Tasks 1c and 1d1).
// A new venue in the OS's temp folder (venue.mjs), its Monday (day1.mjs),
// the days after (days.mjs) and the probes (probes.mjs) on the sim build's
// moved clock, then the five other tax profiles, each a venue of its own
// (profiles.mjs); every finding held to known.json: the run fails on one the
// list does not name and on one the list names that no longer shows.
//
//   node build/dev/sim/sim.mjs [--bin <mez-sim>] [--dir <new folder>] [--until venue|monday|days|probes|profiles]
//                              [--keep] [--notes] [--printers 127.0.N]
//
// --dir      make the venue there (kept); by default a new temp folder,
//            removed after a run that is as known and kept after one that is not
// --until    stop after that stage (default profiles, the last); with
//            --keep, a folder to copy and run a day on alone (README.md)
// --keep     keep the temp folder after a clean run too
// --notes    say each day's notes as they come (they are in logs/ either way)
// --printers the stand-in printers' loopback set (default 127.0.0)
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { parseArgs } from "node:util";
import { options, findings, log } from "./lib.mjs";
import { makeVenue, printerAddresses, DEFAULT_BIN } from "./venue.mjs";
import { monday } from "./day1.mjs";
import { daysAfter } from "./days.mjs";
import { probes } from "./probes.mjs";
import { profiles } from "./profiles.mjs";
import { holdDatabase } from "./dbcheck.mjs";
import { readKnown, compare, report, STAGES } from "./known.mjs";

const usage = "Options: --bin <mez-sim> --dir <new folder> --until venue|monday|days|probes|profiles --keep --notes --printers 127.0.N";
let opt;
try {
  ({ values: opt } = parseArgs({ options: {
    bin: { type: "string" }, dir: { type: "string" }, until: { type: "string" }, keep: { type: "boolean" },
    notes: { type: "boolean" }, printers: { type: "string" },
  } }));
} catch (e) {
  console.error(`sim.mjs: ${e.message}. ${usage}`);
  process.exit(2);
}
const until = opt.until || STAGES[STAGES.length - 1];
if (!STAGES.includes(until)) { console.error(`sim.mjs: --until is one of ${STAGES.join(", ")}. ${usage}`); process.exit(2); }
options.notes = !!opt.notes;

const secs = (ms) => { const s = Math.round(ms / 1000); return s >= 60 ? `${Math.floor(s / 60)}m ${String(s % 60).padStart(2, "0")}s` : `${s}s`; };
const NAMES = { venue: "the venue", monday: "Monday", days: "the days after", probes: "the probes", profiles: "the profiles" };

let known;
try { known = readKnown(); } catch (e) { console.error(`sim.mjs: ${e.message}`); process.exit(2); }

// The folder is made here, not by makeVenue, so a run that stops at once
// still says where it was; the binary and the printers' addresses are
// looked at first, so a mistake in either leaves no folder behind.
const bin = path.resolve(opt.bin || DEFAULT_BIN);
if (!fs.existsSync(bin)) { console.error(`sim.mjs: no sim binary at ${bin}: run \`make sim-build\`, or pass --bin`); process.exit(2); }
try { printerAddresses(opt.printers); } catch (e) { console.error(`sim.mjs: ${e.message}`); process.exit(2); }
const dir = path.resolve(opt.dir || fs.mkdtempSync(path.join(os.tmpdir(), "mez-sim-")));

const ran = [], found = [], took = {};
let venue, broke, running = "venue";
const stopAll = async () => { if (venue) { const v = venue; venue = undefined; await v.stop(); } };
process.on("SIGINT", async () => {
  await stopAll();
  console.log(`\nStopped. The venue, its prints and its logs are in ${dir}`);
  process.exit(130);
});

const t0 = performance.now();
let t = t0;
// Each stage's findings are the ones it added to lib's one list, in order.
const stage = (name, raised) => {
  ran.push(name);
  took[name] = performance.now() - t;
  for (const f of raised) found.push({ ...f, stage: name });
  t = performance.now();
};
try {
  console.log(`== making the venue in ${dir}`);
  venue = await makeVenue({ dir, bin, printers: opt.printers, quiet: true });
  console.log(`   serving at ${venue.server.base}`);
  stage("venue", venue.findings);
  if (STAGES.indexOf(until) >= 1) { running = "monday"; stage("monday", (await monday()).findings); }
  if (STAGES.indexOf(until) >= 2) { running = "days"; stage("days", (await daysAfter()).findings); }
  if (STAGES.indexOf(until) >= 3) {
    running = "probes";
    const at = findings.length;
    await probes();
    // The venue is done with: its database, read from a copy with the
    // server stopped, held to what must always hold (dbcheck.mjs).
    await stopAll();
    const db = holdDatabase(path.join(dir, "venue"), "after the probes");
    console.log(`   ${db.said}`);
    stage("probes", findings.slice(at));
  }
  // Last: each profile points the client at a venue of its own.
  if (STAGES.indexOf(until) >= 4) { running = "profiles"; stage("profiles", (await profiles({ root: dir, bin })).findings); }
} catch (e) {
  broke = e;
} finally {
  try { await stopAll(); } catch (e) { broke ||= e; }
}
// A stage that threw returned nothing: what it had found is still in the
// list after the stages that finished, and is its own.
for (const f of findings.slice(found.length)) found.push({ ...f, stage: running });

const verdict = compare({ found, known, ran });
const clean = !broke && verdict.clean;
const partial = clean && until !== STAGES[STAGES.length - 1];
console.log(`\n==== make sim: ${secs(performance.now() - t0)} (${ran.map((s) => `${NAMES[s]} ${secs(took[s])}`).join(", ") || "nothing ran"})`);
report(verdict);
if (broke) console.log(`\nTHE RUN STOPPED${ran.length ? ` after ${NAMES[ran[ran.length - 1]]}` : ""}: ${broke.stack || broke}`);
const logs = path.join(dir, "logs");
if (fs.existsSync(logs)) {
  fs.writeFileSync(path.join(logs, "sim-result.json"), JSON.stringify({
    clean, ran, took, unlisted: verdict.unlisted, gone: verdict.gone, broke: broke ? String(broke.stack || broke) : undefined,
  }, null, 1));
  // Every request, with what it took: what a measurement of the server's
  // latency reads (ADR-562), an order's id put as "ord".
  fs.writeFileSync(path.join(logs, "requests.json"), JSON.stringify(log.map((x) => ({ ...x, path: x.path.replace(/ord_\w+/g, "ord") }))));
}
const said = clean ? (partial ? `As known, up to ${NAMES[until]} (a part of the run: --until ${until}).` : "As known.") : "NOT AS KNOWN.";
if (clean && !opt.dir && !opt.keep) {
  // The server has exited; Windows may still hold its files for a moment.
  try {
    fs.rmSync(dir, { recursive: true, force: true, maxRetries: 10, retryDelay: 200 });
    console.log(`\n${said} The venue's folder is removed (--keep keeps it).`);
  } catch (e) {
    console.log(`\n${said} The venue's folder ${dir} could not be removed (${e.code || e.message}); remove it by hand.`);
  }
} else {
  console.log(`\n${said} The venue, its prints and its logs are in ${dir}`);
}
process.exitCode = clean ? 0 : 1;
