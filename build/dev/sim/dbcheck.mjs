// What must always hold in a venue's database, read from a copy of it: the
// audit's dbcheck.py (ADR-537), in Node so the simulation needs nothing but
// Node. It uses node:sqlite, built into Node 22.13 and later. The upgrade
// test refuses to run without it; make sim, which says Node 20 or later,
// says the check is left out (sqliteMissing) and goes on.
//
// It reads a copy, never the venue's own file: the copy is taken with the
// server stopped (the database, its -wal and its -shm together), so what it
// reads is what the next start would find, and opening it cannot touch the
// venue's.
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { finding } from "./lib.mjs";

export const DB_FILE = "mez.db";

// node:sqlite says it is experimental each time it is loaded. That warning
// alone is kept quiet; every other warning is said as Node says it.
async function loadSqlite() {
  const emit = process.emitWarning;
  process.emitWarning = function (w, ...rest) {
    if (String(w?.message ?? w).includes("SQLite is an experimental feature")) return;
    return emit.call(process, w, ...rest);
  };
  try { return { mod: await import("node:sqlite") }; } catch (e) { return { err: e }; } finally { process.emitWarning = emit; }
}
const loaded = await loadSqlite();
const sqlite = loaded.mod;
export const sqliteMissing = sqlite ? null
  : `the database's own checks need node:sqlite (Node 22.13 or later); this is Node ${process.versions.node}, which said: ${loaded.err?.code || loaded.err?.message}`;

// copyDatabase copies the database file and its WAL beside it into a new
// temporary folder and returns the copy's path. Its server must be stopped.
export function copyDatabase(src) {
  if (!fs.existsSync(src)) throw new Error(`no database at ${src}`);
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "mez-dbcheck-"));
  try {
    for (const suffix of ["", "-wal", "-shm"]) if (fs.existsSync(src + suffix)) fs.copyFileSync(src + suffix, path.join(dir, path.basename(src) + suffix));
  } catch (e) {
    fs.rmSync(dir, { recursive: true, force: true });
    throw e;
  }
  return path.join(dir, path.basename(src));
}
const removeCopy = (copy) => fs.rmSync(path.dirname(copy), { recursive: true, force: true, maxRetries: 10, retryDelay: 100 });

// readLive runs one query on the venue's own database, read only, while
// its server runs: for what the server writes behind a request, the range
// reports' stored days (ADR-567). null when node:sqlite is missing.
export function readLive(file, query, ...params) {
  if (!sqlite) return null;
  const db = new sqlite.DatabaseSync(file, { readOnly: true });
  try { return db.prepare(query).all(...params); } finally { db.close(); }
}

// gaps returns the numbers missing from 1..max and those given twice.
export function gaps(seqs) {
  const sorted = [...seqs].sort((a, b) => a - b), seen = new Set(), twice = [];
  for (const s of sorted) { if (seen.has(s)) twice.push(s); seen.add(s); }
  const missing = [];
  for (let n = 1; n <= (sorted[sorted.length - 1] || 0); n++) if (!seen.has(n)) missing.push(n);
  return { missing, twice };
}
const some = (xs) => `${xs.slice(0, 5).join(", ")}${xs.length > 5 ? ", ..." : ""}`;

// The tables counted, for the caller to hold to its own count.
export const COUNTED = ["orders", "order_events", "invoices", "credit_notes", "shifts", "z_reports", "print_jobs"];

// checkFile holds the database at file to what must always hold. It returns
// {version, counts, ids, problems}: each problem an id, a severity and the
// words, as a finding is, so the caller raises it; ids are the rows of the
// tables a caller may want to see kept (events and print jobs). The file is
// opened as it is (a copy: see copyDatabase).
export function checkFile(file) {
  if (!sqlite) throw new Error(sqliteMissing);
  const problems = [];
  const bad = (id, sev, text) => problems.push({ id, sev, text });
  let db;
  try {
    db = new sqlite.DatabaseSync(file);
    const integrity = db.prepare("PRAGMA integrity_check").all().map((r) => Object.values(r)[0]);
    if (integrity.join() !== "ok") bad("DB-INTEGRITY", "P0", `integrity_check says ${integrity.slice(0, 3).join("; ")}`);
  } catch (e) {
    db?.close();
    return { version: null, counts: {}, ids: {}, problems: [{ id: "DB-INTEGRITY", sev: "P0", text: `the database cannot be read: ${e.message}` }] };
  }
  const all = (sql, ...a) => db.prepare(sql).all(...a);
  try {
    const fk = all("PRAGMA foreign_key_check");
    if (fk.length) bad("DB-FOREIGN-KEY", "P1", `${fk.length} rows refer to a row that is not there, the first in ${fk[0].table} (row ${fk[0].rowid}, to ${fk[0].parent})`);

    // goose's own record of what was applied: the newest is the version.
    const version = Number(all("SELECT max(version_id) AS v FROM goose_db_version WHERE is_applied")[0].v);

    // An order's events are numbered 1, 2, 3 with no gap or repeat, and the
    // order's last_seq is its last: a gap is an event lost, a repeat a fork,
    // a last_seq past its events the last events lost.
    const forked = all("SELECT order_id, count(*) AS n, min(seq) AS lo, max(seq) AS hi, count(DISTINCT seq) AS d FROM order_events GROUP BY order_id")
      .filter((r) => r.lo !== 1 || r.hi !== r.n || r.d !== r.n);
    if (forked.length) bad("DB-EVENT-SEQ", "P0", `${forked.length} orders whose events are not numbered 1 to n, the first order ${forked[0].order_id} (${forked[0].n} events, ${forked[0].lo} to ${forked[0].hi})`);
    const lastOff = all("SELECT o.id, o.last_seq, coalesce(max(e.seq), 0) AS hi FROM orders o LEFT JOIN order_events e ON e.order_id = o.id GROUP BY o.id HAVING o.last_seq != hi");
    if (lastOff.length) bad("DB-EVENT-SEQ", "P0", `${lastOff.length} orders whose last_seq is not their last event, the first order ${lastOff[0].id} (last_seq ${lastOff[0].last_seq}, events to ${lastOff[0].hi})`);

    // Each series, in each financial year, is 1 to n with nothing skipped
    // and nothing twice, each number's digits its place in the series, and
    // the counter the next one is drawn from at the last: the law's
    // requirement of an invoice series. Credit notes share the counters.
    const highest = new Map();
    for (const [table, col, what] of [["invoices", "invoice_no", "the invoice"], ["credit_notes", "credit_no", "the credit note"]]) {
      const by = new Map();
      for (const r of all(`SELECT series, fy_start, seq, ${col} AS no FROM ${table}`)) {
        const k = `${r.series} (year from ${r.fy_start})`;
        if (!by.has(k)) by.set(k, []);
        by.get(k).push(Number(r.seq));
        if (Number((/(\d+)$/.exec(r.no) || [])[1]) !== Number(r.seq)) bad("DB-SERIES", "P0", `${what} ${r.no} is number ${r.seq} of its series`);
        const hk = `${r.series}/${r.fy_start}`;
        highest.set(hk, Math.max(highest.get(hk) || 0, Number(r.seq)));
      }
      for (const [k, seqs] of by) {
        const g = gaps(seqs);
        if (g.missing.length) bad("DB-SERIES", "P0", `${what} series ${k} skips ${some(g.missing)}`);
        if (g.twice.length) bad("DB-SERIES", "P0", `${what} series ${k} gives ${some(g.twice)} twice`);
      }
    }
    const counters = new Map(all("SELECT series, fy_start, last_seq FROM invoice_series").map((r) => [`${r.series}/${r.fy_start}`, Number(r.last_seq)]));
    for (const [k, hi] of highest) {
      if (!counters.has(k)) bad("DB-COUNTER", "P0", `series ${k} has numbers up to ${hi} and no counter`);
      else if (counters.get(k) !== hi) bad("DB-COUNTER", "P0", `series ${k}'s counter is at ${counters.get(k)}, its last number is ${hi}: the next is ${counters.get(k) > hi ? "skipped ahead" : "one given before"}`);
    }
    for (const [k, last] of counters) if (!highest.has(k)) bad("DB-COUNTER", "P0", `series ${k}'s counter is at ${last} and it has no numbers`);

    // The Z-reports are numbered 1 to n too, and their counter is at the last.
    const zs = all("SELECT number FROM z_reports").map((r) => Number(r.number));
    const zg = gaps(zs);
    if (zg.missing.length || zg.twice.length) bad("DB-Z-SERIES", "P0", `the Z-reports' numbers ${zg.missing.length ? `skip ${some(zg.missing)}` : ""}${zg.twice.length ? ` give ${some(zg.twice)} twice` : ""}`.trim());
    const zLast = all("SELECT last FROM z_report_series").map((r) => Number(r.last));
    const zHi = Math.max(0, ...zs);
    if ((zLast[0] ?? 0) !== zHi) bad("DB-Z-SERIES", "P0", `the Z-reports' counter is at ${zLast[0] ?? "nothing"}, the last Z-report is ${zHi}`);

    // Every number an event issued has its row, once, and every row its
    // event: the two are written in one transaction, so either alone is a
    // half-written one, and a number issued twice is two bills on one.
    const fromEvents = new Map();
    for (const r of all("SELECT type, payload FROM order_events WHERE type IN ('invoice.issued', 'credit_note.issued')")) {
      const p = JSON.parse(r.payload), no = r.type === "invoice.issued" ? p.invoice_no : p.credit_no;
      fromEvents.set(no, (fromEvents.get(no) || 0) + 1);
    }
    const fromRows = new Set([...all("SELECT invoice_no AS n FROM invoices"), ...all("SELECT credit_no AS n FROM credit_notes")].map((r) => r.n));
    const onlyEvents = [...fromEvents.keys()].filter((n) => !fromRows.has(n)), onlyRows = [...fromRows].filter((n) => !fromEvents.has(n));
    const twice = [...fromEvents].filter(([, c]) => c > 1).map(([n]) => n);
    if (onlyEvents.length) bad("DB-ROWS", "P0", `numbers issued by an event with no row: ${some(onlyEvents)}`);
    if (onlyRows.length) bad("DB-ROWS", "P0", `numbers with a row and no event that issued them: ${some(onlyRows)}`);
    if (twice.length) bad("DB-ROWS", "P0", `numbers issued by more than one event: ${some(twice)}`);

    // Two parties, one bill (ADR-644): an order that joined another's bill
    // is closed and has no invoice of its own; the bill took it in, once;
    // and every dish it held as it went is on that bill once, and no other
    // is. A dish on neither bill was lost by the join, one on both is sold
    // twice. Held to the events alone: they are what a bill is made from.
    for (const e of all("SELECT order_id AS goes, seq, payload FROM order_events WHERE type = 'order.joined_into'")) {
      const j = { ...e, ...all("SELECT public_id AS name, status FROM orders WHERE id = ?", e.goes)[0] };
      const into = JSON.parse(j.payload).order;
      const say = (text) => bad("DB-JOIN", "P0", `order ${j.name}, which joined ${into}: ${text}`);
      if (j.status !== "closed") say(`it is ${j.status}, not closed`);
      const own = all("SELECT seq, type, payload FROM order_events WHERE order_id = ? ORDER BY seq", j.goes);
      if (own.some((e) => e.type === "invoice.issued")) say("it has an invoice of its own");
      const held = new Set(own.filter((e) => e.seq < j.seq && (e.type === "line.added" || e.type === "line.carried")).map((e) => Number(e.seq)));
      for (const e of own) if (e.seq < j.seq && e.type === "line.voided") held.delete(Number(JSON.parse(e.payload).line_id));
      const bill = all("SELECT id FROM orders WHERE public_id = ?", into)[0];
      if (!bill) { say("there is no such bill"); continue; }
      const theirs = all("SELECT type, payload FROM order_events WHERE order_id = ? AND type IN ('order.took_in', 'line.carried')", bill.id).map((e) => ({ type: e.type, p: JSON.parse(e.payload) }));
      const tookIn = theirs.filter((e) => e.type === "order.took_in" && e.p.order === j.name).length;
      if (tookIn !== 1) say(`the bill took it in ${tookIn} times`);
      const came = theirs.filter((e) => e.type === "line.carried" && e.p.from_order === j.name).map((e) => Number(e.p.from_line));
      const lost = [...held].filter((l) => !came.includes(l)), never = came.filter((l) => !held.has(l)), twice = came.filter((l, i) => came.indexOf(l) !== i);
      if (lost.length) say(`its lines ${some(lost)} are on neither bill`);
      if (never.length) say(`the bill carries lines ${some(never)} it did not hold as it went`);
      if (twice.length) say(`the bill carries lines ${some(twice)} twice`);
    }

    // The buyers the till remembers since 00082 (ADR-642) are what the
    // invoices already say and nothing more: each row is the buyer, name
    // and address, of the last invoice its venue issued to that number. A
    // row no invoice stands behind was written by something that only
    // typed a buyer in, or kept what the invoices do not say.
    if (version >= 82) {
      const last = new Map();
      for (const r of all("SELECT o.venue_id AS venue, e.payload FROM order_events e JOIN orders o ON o.id = e.order_id WHERE e.type = 'invoice.issued' ORDER BY e.id")) {
        const b = JSON.parse(r.payload).prices?.buyer;
        if (b?.registration) last.set(`${r.venue}/${b.registration}`, JSON.stringify([b.name, b.address ?? []]));
      }
      const kept = all("SELECT venue_id AS venue, registration, name, address FROM buyers");
      const astray = kept.filter((r) => last.get(`${r.venue}/${r.registration}`) !== JSON.stringify([r.name, JSON.parse(r.address)]));
      if (astray.length) bad("DB-BUYERS", "P1", `${astray.length} remembered buyers that are not as their last invoice names them, the first ${astray[0].registration} (${astray[0].name})`);
    }

    // On hand is kept beside the stock ledger since 00078 (ADR-618), added
    // to by a trigger on each movement: it is the ledger's sum, or the
    // till's word on what has run out is wrong.
    if (version >= 78) {
      const drift = all("SELECT i.id, i.name, i.on_hand, coalesce(sum(m.delta), 0) AS ledger FROM stock_items i LEFT JOIN stock_movements m ON m.venue_id = i.venue_id AND m.stock_item_id = i.id GROUP BY i.id HAVING i.on_hand != ledger");
      if (drift.length) bad("DB-STOCK-ON-HAND", "P1", `${drift.length} stock items whose kept on hand is not their ledger's sum, the first ${drift[0].name} (${drift[0].on_hand} kept, ${drift[0].ledger} in the ledger)`);
    }

    const counts = {};
    for (const t of COUNTED) counts[t] = Number(all(`SELECT count(*) AS n FROM ${t}`)[0].n);
    const ids = { order_events: all("SELECT id FROM order_events").map((r) => Number(r.id)), print_jobs: all("SELECT id FROM print_jobs").map((r) => Number(r.id)) };
    return { version, counts, ids, problems };
  } finally {
    db.close();
  }
}

// checkVenue copies dataDir's database, checks the copy and removes it.
export function checkVenue(dataDir) {
  const copy = copyDatabase(path.join(dataDir, DB_FILE));
  try { return checkFile(copy); } finally { removeCopy(copy); }
}

// readCopy runs one query on a copy of dataDir's database (its server
// stopped) and removes the copy: what a run holds to its own count, such as
// the invoices it was told were issued.
export function readCopy(dataDir, query, ...params) {
  if (!sqlite) throw new Error(sqliteMissing);
  const copy = copyDatabase(path.join(dataDir, DB_FILE));
  try {
    const db = new sqlite.DatabaseSync(copy);
    try { return db.prepare(query).all(...params); } finally { db.close(); }
  } finally { removeCopy(copy); }
}

// versionOf is the schema version of a database file, read from a copy:
// for a copy mez made before migrating, which should be at the old version.
export function versionOf(file) {
  if (!sqlite) throw new Error(sqliteMissing);
  const copy = copyDatabase(file);
  try {
    const db = new sqlite.DatabaseSync(copy);
    try { return Number(db.prepare("SELECT max(version_id) AS v FROM goose_db_version WHERE is_applied").all()[0].v); } finally { db.close(); }
  } catch { return null; } finally { removeCopy(copy); }
}

// pretendNewer gives dataDir's database a version past every migration
// this build carries, as a newer build's would be, by a row in goose's own
// table: what the audit did by hand to show EO-1. Given a release, it is
// recorded beside the version as that build would record itself (ADR-552),
// where the database has the table; it returns whether it was. The server
// must be stopped.
export function pretendNewer(dataDir, version, release) {
  if (!sqlite) throw new Error(sqliteMissing);
  const db = new sqlite.DatabaseSync(path.join(dataDir, DB_FILE));
  try {
    db.prepare("INSERT INTO goose_db_version (version_id, is_applied) VALUES (?, 1)").run(version);
    if (!release || !db.prepare("SELECT 1 FROM sqlite_schema WHERE type = 'table' AND name = 'schema_releases'").all().length) return false;
    db.prepare("INSERT INTO schema_releases (version, release) VALUES (?, ?)").run(version, release);
    return true;
  } finally { db.close(); }
}

// holdDatabase checks dataDir's database (its server stopped) and raises
// each problem as a finding, said with when. It returns the check and a line
// saying what was read, or {check: null} on a Node without node:sqlite.
export function holdDatabase(dataDir, when) {
  if (sqliteMissing) return { check: null, said: `${sqliteMissing}: the database ${when} is not checked` };
  const check = checkVenue(dataDir);
  for (const p of check.problems) finding(p.id, p.sev, `the database ${when}: ${p.text}`);
  const c = check.counts;
  return { check, said: `the database ${when}: version ${check.version}, ${c.orders} orders, ${c.invoices} invoices, ${c.credit_notes} credit notes, ${c.z_reports} Z-reports, ${c.order_events} events, ${c.print_jobs} print jobs${check.problems.length ? `, ${check.problems.length} problems` : ", sound"}` };
}
