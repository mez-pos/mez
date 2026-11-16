// Records profiles.json, the orders profiles.test.mjs spoils: from four of
// the tax profiles (GST with tax inside, composition, UK VAT, US sales tax),
// orders that between them show an order discount, a comp, two rates on one
// bill, an untaxed dish, cash rounding and a credit note. They are made by
// profiles.mjs in a temp folder; nothing is written unless every order check
// passed on them (the known findings, EC-2 and ES-1, are the credit notes'
// and the set-up's, not the orders').
//
//   make sim-build && node build/dev/sim/testdata/capture-profiles.mjs
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { options } from "../lib.mjs";
import { profiles } from "../profiles.mjs";
import { DEFAULT_BIN } from "../venue.mjs";
import { readKnown, compare } from "../known.mjs";

const OUT = path.join(path.dirname(fileURLToPath(import.meta.url)), "profiles.json");
const ONLY = ["gst-incl", "gst-comp", "vat-uk", "tax-us"];
options.notes = false;
const root = fs.mkdtempSync(path.join(os.tmpdir(), "mez-sim-capture-"));
let out;
try {
  out = await profiles({ root, bin: DEFAULT_BIN, only: ONLY });
} catch (e) {
  fs.rmSync(root, { recursive: true, force: true });
  throw e;
}
const fresh = compare({ found: out.findings.map((f) => ({ ...f, stage: "profiles" })), known: readKnown(), ran: [] }).unlisted;
if (fresh.length) {
  console.error(`not written: the checks found ${fresh.length} thing(s) not known (the venues are in ${root}):`);
  for (const f of fresh) console.error(`  ${f.id} [${f.sev}] ${f.text}`);
  process.exit(1);
}
const fixture = { recorded: new Date().toISOString().slice(0, 10), profiles: {} };
for (const k of ONLY) {
  const kept = JSON.parse(fs.readFileSync(path.join(root, "profiles", k, "logs", "orders-kept.json"), "utf8"));
  fixture.profiles[k] = { code: kept.code, pricing: kept.pricing, jurisdiction: kept.jurisdiction, rates: kept.rates, orders: kept.orders };
}
fs.rmSync(root, { recursive: true, force: true, maxRetries: 10, retryDelay: 200 });
fs.writeFileSync(OUT, JSON.stringify(fixture, null, 1) + "\n");
console.log(`wrote ${OUT}: ${ONLY.map((k) => `${k} ${fixture.profiles[k].orders.length}`).join(", ")} orders, every check passed`);
