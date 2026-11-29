// The findings the simulation already knows about, and what a run is held to
// (Phase 20 Task 1c). known.json lists each one the audit of 2026-11-16 has:
// the stage that raises it, the simulation's id for it, the audit's ID and
// the task that clears it. A run fails on a finding the list does not name,
// and on one the list names that the run no longer raised: the task that
// clears a finding takes its line out in the same change.
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

export const KNOWN_FILE = path.join(path.dirname(fileURLToPath(import.meta.url)), "known.json");

// The stages of a run, in order: the venue made, Monday, the days after,
// the probes on the same venue, and the tax profiles, each a venue of its own.
export const STAGES = ["venue", "monday", "days", "probes", "profiles"];
// Stages run apart from make sim: the upgrade test needs a release binary,
// which a clone does not have (make sim-upgrade FROM=<path>); the soak and
// the kills take minutes each (make sim-soak, make sim-kills).
export const APART = ["upgrade", "soak", "kills"];

// The keys a line may have: a misspelt "say" would otherwise be a line with
// no words to match, taking any finding of its id for the known one.
const KEYS = ["stage", "id", "audit", "task", "why", "says", "what"];

// validate returns every problem with a known list, so one edit fixes them all.
export function validate(doc) {
  const problems = [];
  if (!doc || !Array.isArray(doc.findings)) return ["known.json has no findings list"];
  const seen = new Set();
  doc.findings.forEach((e, i) => {
    const at = `findings[${i}]${e?.id ? ` (${e.id})` : ""}`;
    if (!e || typeof e !== "object") { problems.push(`${at} is not an object`); return; }
    for (const k of Object.keys(e)) if (!KEYS.includes(k)) problems.push(`${at}: no such key "${k}" (a line has ${KEYS.join(", ")})`);
    if (e.why !== undefined && e.task !== null) problems.push(`${at}: why is for a line no task clears`);
    if (typeof e.id !== "string" || !/^[A-Z0-9-]+$/.test(e.id)) problems.push(`${at}: id is the simulation's id, such as CN-ROUNDED`);
    if (e.id === "SCENARIO") problems.push(`${at}: a broken script is never a known finding`);
    if (![...STAGES, ...APART].includes(e.stage)) problems.push(`${at}: stage is one of ${[...STAGES, ...APART].join(", ")}`);
    if (typeof e.audit !== "string" || !/^E[A-Z]-\d+$/.test(e.audit)) problems.push(`${at}: audit is the audit's ID, such as EC-1`);
    if (e.task === null) {
      if (typeof e.why !== "string" || !e.why) problems.push(`${at}: a finding no task clears says why`);
    } else if (typeof e.task !== "string" || !/^\d+[a-z0-9]*$/.test(e.task)) {
      problems.push(`${at}: task is the phase's task that clears it, such as "2", or null`);
    }
    if (e.says !== undefined && (typeof e.says !== "string" || !e.says)) problems.push(`${at}: says, when given, is words the finding's text holds`);
    if (typeof e.what !== "string" || !e.what) problems.push(`${at}: what says in a line what it is`);
    const key = `${e.stage} ${e.id} ${e.says || ""}`;
    if (seen.has(key)) problems.push(`${at}: listed twice`);
    seen.add(key);
  });
  // Two lines of one id must both say which: one without words would take
  // the other's findings, and the other would never be reported gone.
  doc.findings.forEach((e, i) => {
    if (!e || e.says) return;
    if (doc.findings.some((o, j) => j !== i && o && o.stage === e.stage && o.id === e.id)) {
      problems.push(`findings[${i}] (${e.id}): another line has this id, so each says which`);
    }
  });
  return problems;
}

export function readKnown(file = KNOWN_FILE) {
  const doc = JSON.parse(fs.readFileSync(file, "utf8"));
  const problems = validate(doc);
  if (problems.length) throw new Error(`${file}:\n  ${problems.join("\n  ")}`);
  return doc.findings;
}

// An entry names a finding by its stage and id, and by words its text holds
// when the id alone could be another fault (a refusal with another code).
const names = (e, f) => e.stage === f.stage && e.id === f.id && (!e.says || f.text.includes(e.says));

// compare holds what a run found (each finding with the stage that raised
// it) to the known list. Only the stages that ran are held: a run that
// stopped after Monday has not "lost" the days' findings.
export function compare({ found, known, ran }) {
  const listed = [], unlisted = [];
  for (const f of found) {
    const e = known.find((k) => names(k, f));
    if (e) listed.push({ finding: f, entry: e }); else unlisted.push(f);
  }
  const gone = known.filter((e) => ran.includes(e.stage) && !found.some((f) => names(e, f)));
  return { listed, unlisted, gone, clean: unlisted.length === 0 && gone.length === 0 };
}

// report prints a comparison for a person: what is known and still seen,
// briefly; what is new or gone, in full.
export function report({ listed, unlisted, gone }, out = console.log) {
  const task = (e) => (e.task ? `Task ${e.task}` : "no task");
  const entries = [...new Map(listed.map(({ entry }) => [entry, listed.filter((x) => x.entry === entry).length])).entries()];
  out(`Known and still seen: ${entries.length}`);
  for (const [e, n] of entries) out(`  ${e.stage.padEnd(8)} ${e.id.padEnd(16)} ${e.audit.padEnd(6)} ${task(e).padEnd(8)} ${e.what}${n > 1 ? ` (${n} times)` : ""}`);
  if (unlisted.length) {
    out(`\nNOT ON THE LIST: ${unlisted.length}. A fault in mez or in the simulation; an old one that should be listed goes in known.json with its audit ID and task.`);
    for (const f of unlisted) out(`  ${f.stage.padEnd(8)} ${f.id} [${f.sev}] ${f.text}`);
  }
  if (gone.length) {
    out(`\nON THE LIST AND NOT SEEN: ${gone.length}. If a task cleared it, that task takes its line out of known.json.`);
    for (const e of gone) out(`  ${e.stage.padEnd(8)} ${e.id.padEnd(16)} ${e.audit.padEnd(6)} ${task(e).padEnd(8)} ${e.what}`);
  }
}
