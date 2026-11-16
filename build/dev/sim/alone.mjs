// One day run by itself on a venue folder: its printers and server started,
// the day run, both stopped, and the day's findings held to known.json's
// lines for that day. day1.mjs and days.mjs call it when run by hand.
import { parseArgs } from "node:util";
import { options } from "./lib.mjs";
import { runVenue, DEFAULT_BIN } from "./venue.mjs";
import { readKnown, compare, report } from "./known.mjs";

export async function alone(stage, day) {
  let opt;
  try {
    ({ values: opt } = parseArgs({ options: { dir: { type: "string" }, bin: { type: "string" }, port: { type: "string" }, quiet: { type: "boolean" } } }));
  } catch (e) {
    console.error(`${e.message}. Options: --dir <venue folder> --bin <mez-sim> --port <n> --quiet`);
    process.exit(2);
  }
  const dir = opt.dir || process.env.MEZ_SIM_DIR;
  if (!dir) {
    console.error("which venue? --dir <the folder venue.mjs or sim.mjs made> (or MEZ_SIM_DIR)");
    process.exit(2);
  }
  if (opt.quiet) options.notes = false;
  let known, v, out;
  process.on("SIGINT", async () => { if (v) await v.stop(); process.exit(130); });
  try {
    known = readKnown();
    v = await runVenue(dir, { bin: opt.bin || DEFAULT_BIN, port: opt.port ? Number(opt.port) : undefined });
    out = await day();
  } catch (e) {
    console.error(`${stage}: ${e.message}`);
    process.exitCode = 1;
  } finally {
    if (v) await v.stop();
  }
  if (!out) return;
  const verdict = compare({ found: out.findings.map((f) => ({ ...f, stage })), known, ran: [stage] });
  console.log("");
  report(verdict);
  console.log(verdict.clean ? `\n${stage}: as known.` : `\n${stage}: not as known.`);
  process.exitCode = verdict.clean ? 0 : 1;
}
