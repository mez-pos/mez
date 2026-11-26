// The upgrade test's own checks, checked: what it calls the same after an
// upgrade, and the database's checks on a small database spoiled one thing
// at a time. `make test` runs these; the upgrade itself needs a release
// binary (make sim-upgrade FROM=<path>).
import { test } from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { options } from "./lib.mjs";
import { changed, seqOf, highest } from "./upgrade.mjs";
import { checkFile, gaps, sqliteMissing, versionOf, pretendNewer } from "./dbcheck.mjs";

options.echo = false;

const bill = () => ({ id: "ord_1", status: "closed", table: null, totals: { total: { minor: 31500, currency: "INR" }, tax: { minor: 1500, currency: "INR" } },
  lines: [{ name: "Masala chai", qty: 2, modifiers: ["Less sugar"] }], invoices: [{ invoice_no: "INV/26-27/000041" }] });

test("a bill read the same is the same", () => {
  assert.deepEqual(changed(bill(), bill()), []);
});

test("a paisa of a total is found, with where it is", () => {
  const after = bill(); after.totals.total.minor = 31501;
  assert.deepEqual(changed(bill(), after), ["totals.total.minor was 31500, is 31501"]);
});

test("what a newer build adds is not a change; what it drops is", () => {
  const added = bill(); added.number = 7; added.totals.rounding = { minor: 0, currency: "INR" };
  assert.deepEqual(changed(bill(), added), []);
  const dropped = bill(); delete dropped.totals.tax;
  assert.deepEqual(changed(bill(), dropped), ["totals.tax was {\"minor\":1500,\"currency\":\"INR\"}, is absent"]);
});

test("a nothing that became something, and a list that became an object, are changes", () => {
  const filled = bill(); filled.table = { id: 3 };
  assert.equal(changed(bill(), filled).length, 1);
  const flat = bill(); flat.lines = { 0: flat.lines[0] };
  assert.deepEqual(changed(bill(), flat), [`lines was ${JSON.stringify(bill().lines)}, is ${JSON.stringify(flat.lines)}`]);
});

test("a line more or fewer is found", () => {
  const after = bill(); after.lines.push({ name: "Samosa", qty: 1, modifiers: [] });
  assert.deepEqual(changed(bill(), after), ["lines had 1 entries, has 2"]);
});

test("a choice's name widened to an object holding it is the same; another name is not", () => {
  const widened = bill(); widened.lines[0].modifiers = [{ name: "Less sugar", kind: "less" }];
  assert.deepEqual(changed(bill(), widened), []);
  const other = bill(); other.lines[0].modifiers = [{ name: "No sugar", kind: "remove" }];
  assert.equal(changed(bill(), other).length, 1);
});

test("only a choice widens: a status or a line's name in an object is a change", () => {
  const status = bill(); status.status = { name: "closed" };
  assert.deepEqual(changed(bill(), status), ["status was \"closed\", is {\"name\":\"closed\"}"]);
  const name = bill(); name.lines[0].name = { name: "Masala chai" };
  assert.equal(changed(bill(), name).length, 1);
  assert.equal(changed({ modifiers: [2] }, { modifiers: [{ name: 2 }] }).length, 1, "only a name in words widens, not a number");
});

test("a number of a series is its prefix and its count, and the highest by prefix", () => {
  assert.deepEqual(seqOf("INV/26-27/000041"), { prefix: "INV/26-27/", n: 41 });
  assert.deepEqual(seqOf("CN/26-27/000002"), { prefix: "CN/26-27/", n: 2 });
  assert.equal(seqOf(undefined), null);
  assert.deepEqual([...highest(["INV/26-27/000009", "INV/26-27/000041", "CN/26-27/000002", "INV/27-28/000001"])],
    [["INV/26-27/", 41], ["CN/26-27/", 2], ["INV/27-28/", 1]]);
});

test("a series' gaps: a number skipped, a number twice", () => {
  assert.deepEqual(gaps([1, 2, 3]), { missing: [], twice: [] });
  assert.deepEqual(gaps([3, 1, 4]), { missing: [2], twice: [] });
  assert.deepEqual(gaps([1, 2, 2, 3]), { missing: [], twice: [2] });
});

// A database with the columns the checks read, as mez's migrations make
// them, holding one sound day: two bills invoiced, one credited, one shift
// closed with its Z-report.
async function sampleDb(spoil = () => {}) {
  const { DatabaseSync } = await import("node:sqlite");
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "mez-dbcheck-test-"));
  const file = path.join(dir, "mez.db");
  const db = new DatabaseSync(file);
  // A scratch file: not waiting on the disk for each statement keeps a test
  // in milliseconds on Windows.
  db.exec("PRAGMA synchronous = OFF");
  db.exec(`
    CREATE TABLE goose_db_version (id INTEGER PRIMARY KEY AUTOINCREMENT, version_id INTEGER NOT NULL, is_applied INTEGER NOT NULL, tstamp TIMESTAMP DEFAULT (datetime('now')));
    INSERT INTO goose_db_version (version_id, is_applied) VALUES (0, 1), (1, 1), (71, 1);
    CREATE TABLE orders (id INTEGER PRIMARY KEY, last_seq INTEGER NOT NULL);
    CREATE TABLE shifts (id INTEGER PRIMARY KEY);
    CREATE TABLE print_jobs (id INTEGER PRIMARY KEY);
    CREATE TABLE order_events (id INTEGER PRIMARY KEY, order_id INTEGER, seq INTEGER, type TEXT, payload TEXT);
    CREATE TABLE invoice_series (series TEXT, fy_start INTEGER, last_seq INTEGER);
    CREATE TABLE invoices (id INTEGER PRIMARY KEY, series TEXT, fy_start INTEGER, seq INTEGER, invoice_no TEXT);
    CREATE TABLE credit_notes (id INTEGER PRIMARY KEY, series TEXT, fy_start INTEGER, seq INTEGER, credit_no TEXT);
    CREATE TABLE z_reports (id INTEGER PRIMARY KEY, number INTEGER);
    CREATE TABLE z_report_series (venue_id INTEGER PRIMARY KEY, last INTEGER);
    INSERT INTO orders (id, last_seq) VALUES (1, 2), (2, 3);
    INSERT INTO shifts (id) VALUES (1);
    INSERT INTO print_jobs (id) VALUES (1), (2);
    INSERT INTO order_events (order_id, seq, type, payload) VALUES
      (1, 1, 'line.added', '{}'), (1, 2, 'invoice.issued', '{"invoice_no":"INV/26-27/000001"}'),
      (2, 1, 'line.added', '{}'), (2, 2, 'invoice.issued', '{"invoice_no":"INV/26-27/000002"}'),
      (2, 3, 'credit_note.issued', '{"credit_no":"CN/26-27/000001"}');
    INSERT INTO invoice_series (series, fy_start, last_seq) VALUES ('INV', 2026, 2), ('CN', 2026, 1);
    INSERT INTO invoices (series, fy_start, seq, invoice_no) VALUES ('INV', 2026, 1, 'INV/26-27/000001'), ('INV', 2026, 2, 'INV/26-27/000002');
    INSERT INTO credit_notes (series, fy_start, seq, credit_no) VALUES ('CN', 2026, 1, 'CN/26-27/000001');
    INSERT INTO z_reports (number) VALUES (1);
    INSERT INTO z_report_series (venue_id, last) VALUES (1, 1);
  `);
  spoil(db);
  db.close();
  return { file, done: () => fs.rmSync(dir, { recursive: true, force: true }) };
}
const ids = (r) => r.problems.map((p) => p.id).sort();
const skip = sqliteMissing || false;
async function found(sql) {
  const s = await sampleDb((db) => db.exec(sql));
  try { return checkFile(s.file); } finally { s.done(); }
}

test("a sound database has no problems, and its version and counts", { skip }, async () => {
  const r = await found("");
  assert.deepEqual(r.problems, []);
  assert.equal(r.version, 71);
  assert.deepEqual(r.counts, { orders: 2, order_events: 5, invoices: 2, credit_notes: 1, shifts: 1, z_reports: 1, print_jobs: 2 });
  assert.deepEqual(r.ids.print_jobs, [1, 2]);
});

test("an invoice number skipped is found, with the event left without its row", { skip }, async () => {
  const r = await found("UPDATE invoices SET seq = 3, invoice_no = 'INV/26-27/000003' WHERE seq = 2; UPDATE invoice_series SET last_seq = 3 WHERE series = 'INV'");
  assert.deepEqual(ids(r), ["DB-ROWS", "DB-ROWS", "DB-SERIES"]);
  assert.match(r.problems.find((p) => p.id === "DB-SERIES").text, /skips 2/);
});

test("a credit note number given twice is found", { skip }, async () => {
  const r = await found("INSERT INTO credit_notes (series, fy_start, seq, credit_no) VALUES ('CN', 2026, 1, 'CN/26-27/000001')");
  assert.deepEqual(ids(r), ["DB-SERIES"]);
  assert.match(r.problems[0].text, /credit note series .* gives 1 twice/);
});

test("a number whose digits are not its place in the series is found", { skip }, async () => {
  const r = await found("UPDATE invoices SET invoice_no = 'INV/26-27/000007' WHERE seq = 2; UPDATE order_events SET payload = '{\"invoice_no\":\"INV/26-27/000007\"}' WHERE order_id = 2 AND seq = 2");
  assert.deepEqual(ids(r), ["DB-SERIES"]);
  assert.match(r.problems[0].text, /INV\/26-27\/000007 is number 2/);
});

test("a counter ahead of its series, or behind it, is found", { skip }, async () => {
  const ahead = await found("UPDATE invoice_series SET last_seq = 5 WHERE series = 'INV'");
  assert.deepEqual(ids(ahead), ["DB-COUNTER"]);
  assert.match(ahead.problems[0].text, /counter is at 5, its last number is 2: the next is skipped ahead/);
  const behind = await found("UPDATE invoice_series SET last_seq = 0 WHERE series = 'CN'");
  assert.match(behind.problems[0].text, /the next is one given before/);
  const none = await found("DELETE FROM invoice_series WHERE series = 'CN'");
  assert.match(none.problems[0].text, /no counter/);
});

test("a series starts again each financial year", { skip }, async () => {
  const r = await found(`
    INSERT INTO invoices (series, fy_start, seq, invoice_no) VALUES ('INV', 2027, 1, 'INV/27-28/000001');
    INSERT INTO invoice_series (series, fy_start, last_seq) VALUES ('INV', 2027, 1);
    INSERT INTO order_events (order_id, seq, type, payload) VALUES (1, 3, 'invoice.issued', '{"invoice_no":"INV/27-28/000001"}');
    UPDATE orders SET last_seq = 3 WHERE id = 1;`);
  assert.deepEqual(r.problems, []);
});

// Two more orders: 3, which joined 4's bill with one dish of its two (the other voided before), and 4, which took it in.
const joined = `
  ALTER TABLE orders ADD COLUMN public_id TEXT; ALTER TABLE orders ADD COLUMN status TEXT;
  UPDATE orders SET public_id = 'ord_' || id, status = 'closed';
  INSERT INTO orders (id, last_seq, public_id, status) VALUES (3, 4, 'ord_GOES', 'closed'), (4, 3, 'ord_STAYS', 'open');
  INSERT INTO order_events (order_id, seq, type, payload) VALUES
    (3, 1, 'line.added', '{}'), (3, 2, 'line.added', '{}'), (3, 3, 'line.voided', '{"line_id":2}'), (3, 4, 'order.joined_into', '{"order":"ord_STAYS"}'),
    (4, 1, 'line.added', '{}'), (4, 2, 'order.took_in', '{"order":"ord_GOES"}'), (4, 3, 'line.carried', '{"from_order":"ord_GOES","from_line":1}');`;

test("a joined order is held to no invoice, a bill that took it in once, and its dishes on that bill once", { skip }, async () => {
  assert.deepEqual((await found(joined)).problems, []);
  const wrong = [
    ["UPDATE orders SET status = 'open' WHERE id = 3", /it is open, not closed/],
    ["UPDATE order_events SET type = 'invoice.issued', payload = '{\"invoice_no\":\"INV/26-27/000001\"}' WHERE order_id = 3 AND seq = 2", /an invoice of its own/],
    ["UPDATE order_events SET payload = '{\"order\":\"ord_NOBODY\"}' WHERE order_id = 3 AND seq = 4", /no such bill/],
    ["UPDATE order_events SET payload = '{\"order\":\"ord_OTHER\"}' WHERE order_id = 4 AND seq = 2", /took it in 0 times/],
    ["UPDATE order_events SET payload = '{\"from_order\":\"ord_GOES\",\"from_line\":2}' WHERE order_id = 4 AND seq = 3", /lines 1 are on neither bill/],
    ["INSERT INTO order_events (order_id, seq, type, payload) VALUES (4, 4, 'line.carried', '{\"from_order\":\"ord_GOES\",\"from_line\":1}'); UPDATE orders SET last_seq = 4 WHERE id = 4", /carries lines 1 twice/],
    ["DELETE FROM order_events WHERE order_id = 3 AND seq = 3; UPDATE order_events SET seq = 3 WHERE order_id = 3 AND seq = 4; UPDATE orders SET last_seq = 3 WHERE id = 3", /lines 2 are on neither bill/],
  ];
  for (const [sql, says] of wrong) {
    const r = await found(joined + sql);
    const join = r.problems.filter((p) => p.id === "DB-JOIN");
    assert.ok(join.length > 0 && join.some((p) => says.test(p.text)), `${sql}: ${JSON.stringify(r.problems)}`);
  }
});

test("an event lost or written twice in an order is found, and the last events lost", { skip }, async () => {
  for (const sql of ["DELETE FROM order_events WHERE order_id = 2 AND seq = 2", "UPDATE order_events SET seq = 1 WHERE order_id = 1 AND seq = 2"]) {
    assert.ok(ids(await found(sql)).includes("DB-EVENT-SEQ"), sql);
  }
  const tail = await found("UPDATE orders SET last_seq = 5 WHERE id = 1");
  assert.deepEqual(ids(tail), ["DB-EVENT-SEQ"]);
  assert.match(tail.problems[0].text, /last_seq 5, events to 2/);
});

test("a Z-report's number skipped, or its counter elsewhere, is found", { skip }, async () => {
  const skipped = await found("INSERT INTO z_reports (number) VALUES (3); UPDATE z_report_series SET last = 3");
  assert.deepEqual(ids(skipped), ["DB-Z-SERIES"]);
  assert.match(skipped.problems[0].text, /skip 2/);
  const counter = await found("UPDATE z_report_series SET last = 6");
  assert.match(counter.problems[0].text, /counter is at 6, the last Z-report is 1/);
});

test("a row with no event that issued it, and a number two events issued, are found", { skip }, async () => {
  const orphan = await found("DELETE FROM order_events WHERE type = 'credit_note.issued'; UPDATE orders SET last_seq = 2 WHERE id = 2");
  assert.deepEqual(ids(orphan), ["DB-ROWS"]);
  assert.match(orphan.problems[0].text, /a row and no event .* CN\/26-27\/000001/);
  const twice = await found("INSERT INTO order_events (order_id, seq, type, payload) VALUES (1, 3, 'invoice.issued', '{\"invoice_no\":\"INV/26-27/000002\"}'); UPDATE orders SET last_seq = 3 WHERE id = 1");
  assert.deepEqual(ids(twice), ["DB-ROWS"]);
  assert.match(twice.problems[0].text, /more than one event: INV\/26-27\/000002/);
});

test("a file that is not a database is found, not thrown", { skip }, () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "mez-dbcheck-test-"));
  try {
    const file = path.join(dir, "mez.db");
    fs.writeFileSync(file, "SQLite format 3\0 and then nothing a database holds".padEnd(4096, "x"));
    assert.deepEqual(ids(checkFile(file)), ["DB-INTEGRITY"]);
  } finally { fs.rmSync(dir, { recursive: true, force: true }); }
});

test("a database pretended newer reads at that version, from a copy", { skip }, async () => {
  const s = await sampleDb();
  try {
    assert.equal(versionOf(s.file), 71);
    assert.equal(pretendNewer(path.dirname(s.file), 72, "v9.9.9"), false, "no releases table, so none recorded");
    assert.equal(versionOf(s.file), 72);
    assert.equal(checkFile(s.file).version, 72);
  } finally { s.done(); }
});

test("a database pretended newer records the newer release where it keeps them", { skip }, async () => {
  const { DatabaseSync } = await import("node:sqlite");
  const s = await sampleDb((db) => db.exec("CREATE TABLE schema_releases (version INTEGER PRIMARY KEY, release TEXT NOT NULL)"));
  try {
    assert.equal(pretendNewer(path.dirname(s.file), 73, "v9.9.9"), true);
    const db = new DatabaseSync(s.file);
    try { assert.deepEqual(db.prepare("SELECT version, release FROM schema_releases").all().map((r) => [r.version, r.release]), [[73, "v9.9.9"]]); } finally { db.close(); }
    assert.equal(versionOf(s.file), 73);
  } finally { s.done(); }
});
