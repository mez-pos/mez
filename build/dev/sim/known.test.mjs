// The known list and what a run is held to (Phase 20 Task 1c): `make test`
// runs these. A comparison that lets a new finding through, or keeps a
// cleared one listed, would pass every run of `make sim`.
import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { compare, validate, readKnown, report } from "./known.mjs";

const HERE = path.dirname(fileURLToPath(import.meta.url));
const REPO = path.resolve(HERE, "..", "..", "..");

const entry = (o) => ({ stage: "monday", id: "CN-ROUNDED", audit: "EC-1", task: "2", what: "a part credit refused", ...o });
const found = (o) => ({ stage: "monday", id: "CN-ROUNDED", sev: "P1", text: "409 over_refund: owed 15748", ...o });

test("a finding on the list is listed, one off it is not", () => {
  const v = compare({ found: [found(), found({ id: "CALC-S7", text: "total" })], known: [entry()], ran: ["monday"] });
  assert.equal(v.listed.length, 1);
  assert.deepEqual(v.unlisted.map((f) => f.id), ["CALC-S7"]);
  assert.equal(v.gone.length, 0);
  assert.equal(v.clean, false);
});

test("a listed finding the run no longer raises is gone, and the run is not clean", () => {
  const v = compare({ found: [], known: [entry()], ran: ["monday"] });
  assert.deepEqual(v.gone.map((e) => e.id), ["CN-ROUNDED"]);
  assert.equal(v.clean, false);
});

test("a stage that did not run loses nothing", () => {
  const v = compare({ found: [], known: [entry({ stage: "days" })], ran: ["venue", "monday"] });
  assert.equal(v.gone.length, 0);
  assert.equal(v.clean, true);
});

test("the same id from another stage is not the listed one", () => {
  const v = compare({ found: [found({ stage: "days" })], known: [entry()], ran: ["monday", "days"] });
  assert.equal(v.unlisted.length, 1);
  assert.equal(v.gone.length, 1);
});

test("an entry's words must be in the finding: another refusal under its id is new", () => {
  const v = compare({ found: [found({ text: "500 internal" })], known: [entry({ says: "over_refund" })], ran: ["monday"] });
  assert.equal(v.unlisted.length, 1);
  assert.equal(v.gone.length, 1);
  const ok = compare({ found: [found()], known: [entry({ says: "over_refund" })], ran: ["monday"] });
  assert.equal(ok.clean, true);
});

test("a finding raised twice is one entry seen twice", () => {
  const v = compare({ found: [found(), found()], known: [entry()], ran: ["monday"] });
  assert.equal(v.clean, true);
  const lines = [];
  report(v, (s) => lines.push(s));
  assert.ok(lines.some((l) => l.includes("CN-ROUNDED") && l.includes("(2 times)")), lines.join("\n"));
});

test("a broken script is always new", () => {
  const v = compare({ found: [found({ id: "SCENARIO", sev: "??", text: "S12: TypeError" })], known: [entry()], ran: ["monday"] });
  assert.equal(v.unlisted.length, 1);
  assert.ok(validate({ findings: [entry({ id: "SCENARIO" })] }).some((p) => p.includes("broken script")));
});

test("validate names every problem with an entry", () => {
  const bad = { findings: [
    entry({ stage: "tuesday" }), entry({ audit: "1" }), entry({ task: 2 }), entry({ task: null }),
    entry({ what: "" }), entry({ says: "" }), entry({ id: "cn rounded" }), entry(), entry(),
  ] };
  const p = validate(bad);
  for (const want of ["stage is one of", "audit is the audit's ID", "task is the phase's task", "says why", "what says", "says, when given", "id is the simulation's id", "listed twice"]) {
    assert.ok(p.some((x) => x.includes(want)), `no problem says "${want}": ${p.join(" | ")}`);
  }
  assert.deepEqual(validate({ findings: [entry(), entry({ task: null, why: "P3, no task" , id: "ERR-WORDS" })] }), []);
  assert.deepEqual(validate({}), ["known.json has no findings list"]);
});

test("a misspelt key is refused, not read as a line with no words", () => {
  const p = validate({ findings: [entry({ say: "over_refund" })] });
  assert.ok(p.some((x) => x.includes('no such key "say"')), p.join(" | "));
  assert.ok(validate({ findings: [entry({ why: "because" })] }).some((x) => x.includes("why is for a line no task clears")));
});

test("two lines of one id each say which, or the looser hides the other", () => {
  const p = validate({ findings: [entry(), entry({ says: "over_refund" })] });
  assert.ok(p.some((x) => x.includes("each says which")), p.join(" | "));
  assert.deepEqual(validate({ findings: [entry({ says: "over_refund" }), entry({ says: "refunds_mismatch" })] }), []);
});

// The repository's own list, against the documents it points at.
const known = readKnown();
const audit = fs.readFileSync(path.join(REPO, "docs", "e2e-audit-2026-11-16.md"), "utf8");
const phase = fs.readFileSync(path.join(REPO, "docs", "phases", "phase-20.md"), "utf8");
const scripts = fs.readdirSync(HERE).filter((f) => f.endsWith(".mjs") && !f.endsWith(".test.mjs")).map((f) => fs.readFileSync(path.join(HERE, f), "utf8")).join("\n");

test("every known finding is a row of the audit", () => {
  for (const e of known) assert.match(audit, new RegExp(`^\\| ${e.audit} \\|`, "m"), `${e.id}: ${e.audit} is not a row of the audit`);
});

test("every known finding's task is still open: the task that clears it takes its line out", () => {
  for (const e of known.filter((k) => k.task)) {
    const open = new RegExp(`\\[ \\] \\*\\*(Task )?${e.task} -`).test(phase);
    const done = new RegExp(`\\[x\\] \\*\\*(Task )?${e.task} -`).test(phase);
    assert.ok(open || done, `${e.id}: there is no Task ${e.task} in phase-20.md`);
    assert.ok(!done, `${e.id}: Task ${e.task} is ticked, so ${e.id} should be gone from known.json`);
  }
});

test("every known finding is one a script can raise", () => {
  for (const e of known) assert.ok(scripts.includes(`"${e.id}"`), `${e.id} is raised by no script in build/dev/sim`);
});
