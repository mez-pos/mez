// The simulation's own checks, checked: a checker that is wrong passes
// everything. `node --test build/dev/sim/*.test.mjs` (in `make test`).
//
// testdata/shift.json is a real shift, recorded from the server by
// testdata/capture.mjs with every check passing: a counter bill with a line
// removed before the kitchen, a void, a comp, an untaxed dish, an order
// discount and a tip; a cash bill rounded to the rupee; a table bill paid by
// card, closed, and one dish credited and refunded. Each test below spoils
// one thing in it and requires the one finding that names it.
import { test } from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { findings, options, gstin, useVenue, writeClock, setClock, clockOffset, offsetForIST } from "./lib.mjs";
import { halfEven, audit, Ledger, checkZ, checkLedgers } from "./pos.mjs";
import { decode, parseSpec } from "./printers.mjs";
import { printerAddresses } from "./venue.mjs";

options.echo = false; // the spoiled cases make findings on purpose
const FIXTURE = JSON.parse(fs.readFileSync(path.join(path.dirname(fileURLToPath(import.meta.url)), "testdata", "shift.json"), "utf8"));
const m = (minor) => ({ minor, currency: "INR" });
const order = (k) => structuredClone(FIXTURE.orders[k]);
const z = () => structuredClone(FIXTURE.z);
const ledger = () => Object.assign(new Ledger("fixture"), structuredClone(FIXTURE.ledger), { tax: new Map(structuredClone(FIXTURE.ledger.tax)) });
const line = (o, name) => o.lines.find((l) => l.name === name);

// newFindings runs fn and returns the findings it made.
function newFindings(fn) {
  const before = findings.length;
  fn();
  return findings.splice(before);
}
function found(got, says, label) {
  assert.ok(got.length > 0, `${label}: no finding at all`);
  assert.ok(got.some((f) => f.text.includes(says)), `${label}: nothing saying "${says}" in ${JSON.stringify(got.map((f) => f.text))}`);
}

test("halfEven rounds a half to the even neighbour, and the rest to the nearest", () => {
  const cases = [[5, 2, 2], [7, 2, 4], [6875, 10, 688], [6865, 10, 686], [6866, 10, 687], [-5, 2, -2], [-7, 2, -4], [0, 7, 0], [68750000, 100000, 688]];
  for (const [n, d, want] of cases) assert.equal(halfEven(n, d), want, `${n}/${d}`);
});

test("a GSTIN gets the check digit the audit's venue carried", () => {
  assert.equal(gstin("29ABCDE1234F1Z"), "29ABCDE1234F1ZW");
});

test("the fixture is what it says: every kind of line, and every Z-report section non-zero", () => {
  const mix = order("mix");
  assert.deepEqual(new Set(mix.lines.map((l) => l.status)), new Set(["active", "voided", "comped"]));
  assert.equal(FIXTURE.rates[line(mix, "Banana").item_id].rate, 0);
  assert.ok(mix.totals.order_discounts.minor > 0 && mix.totals.tips.minor > 0);
  assert.ok(order("cash").totals.rounding.minor !== 0);
  assert.ok(order("table").totals.credited.minor > 0 && order("table").totals.refunded.minor > 0);
  const r = FIXTURE.z.report;
  for (const k of ["voids", "comps", "credit_notes", "refunds", "discounts"]) assert.ok(r[k].count > 0 && r[k].amount.minor > 0, k);
  assert.ok(r.tips.minor > 0 && r.removed.length > 0 && r.sales.covers > 0 && r.payments.length === 2);
});

test("audit passes every order of a real shift", () => {
  for (const k of Object.keys(FIXTURE.orders)) {
    const got = newFindings(() => assert.equal(audit(order(k), k, { rates: FIXTURE.rates }), true, k));
    assert.deepEqual(got, [], k);
  }
});

test("audit finds each total that does not hold", () => {
  const cases = [
    ["mix", "a voided line that still charges", (o) => { line(o, "Cola Can 330ml").due = m(100); }, "voided line"],
    ["mix", "a comped line that carries tax", (o) => { line(o, "Masala Dosa").tax = m(50); }, "comped line"],
    ["mix", "tax on the untaxed dish", (o) => { line(o, "Banana").tax = m(10); }, "untaxed (rate 0)"],
    ["mix", "an order discount shared unfairly", (o) => { line(o, "Cappuccino").due.minor -= 100; line(o, "Banana").due.minor += 100; }, "fair share"],
    ["mix", "what was voided", (o) => { o.totals.voided.minor += 1; }, "totals.voided"],
    ["mix", "what was comped", (o) => { o.totals.comped.minor -= 1; }, "totals.comped"],
    ["mix", "the order's discounts", (o) => { o.totals.order_discounts.minor += 1; }, "order discounts"],
    ["mix", "the tips", (o) => { o.totals.tips.minor += 1; }, "totals.tips"],
    ["mix", "a total renamed away", (o) => { delete o.totals.rounding; }, "totals.rounding not in the order"],
    ["mix", "tax with its breakdown gone", (o) => { delete o.tax; }, "no breakdown"],
    ["mix", "a line status the check does not know", (o) => { line(o, "Banana").status = "refunded"; }, "does not know"],
    ["mix", "a component with no rate", (o) => { delete o.tax.components[0].rate; }, "no whole-number rate"],
    ["cash", "CGST against SGST", (o) => { o.tax.components.find((c) => c.name === "SGST").amount.minor += 1; }, "CGST = SGST"],
    ["cash", "the balance", (o) => { o.totals.balance_due.minor += 1; }, "balance_due"],
    ["cash", "what cash paid", (o) => { o.totals.paid.minor -= 100; }, "totals.paid"],
    ["table", "what was credited", (o) => { o.totals.credited.minor -= 1; }, "totals.credited"],
    ["table", "what was refunded", (o) => { o.totals.refunded.minor += 1; }, "totals.refunded"],
    ["table", "a line's gross", (o) => { line(o, "Mango Lassi").gross.minor += 1; }, "Mango Lassi gross"],
  ];
  for (const [k, name, spoil, says] of cases) {
    const o = order(k);
    spoil(o);
    const got = newFindings(() => assert.equal(audit(o, k, { rates: FIXTURE.rates }), false, name));
    found(got, says, name);
  }
});

test("a rounding unit settled over equal lines goes to the earliest, as mez puts it", () => {
  // Three of one dish on three lines: 201.25 each rounds down, 603.75 up.
  assert.deepEqual(order("tie").lines.map((l) => l.tax.minor), [404, 402, 402]);
  const o = order("tie");
  o.lines[0].tax.minor -= 2; o.lines[0].due.minor -= 2;
  o.lines[2].tax.minor += 2; o.lines[2].due.minor += 2;
  found(newFindings(() => audit(o, "tie", { rates: FIXTURE.rates })), "which comes to", "the unit on the last of three equal lines");
});

test("audit refuses what it cannot read rather than passing it", () => {
  const o = order("mix");
  o.totals.total = { minor: String(o.totals.total.minor), currency: "INR" };
  assert.throws(() => audit(o, "mix", { rates: FIXTURE.rates }), /not money/);
  const rates = { ...FIXTURE.rates };
  delete rates[line(order("mix"), "Banana").item_id];
  found(newFindings(() => audit(order("mix"), "mix", { rates })), "no tax rate known", "a dish with no known rate");
});

test("checkZ agrees with the shift's Z-report and the ledger kept beside it", () => {
  const got = newFindings(() => assert.equal(checkZ(z(), ledger(), "Z"), true));
  assert.deepEqual(got, []);
});

test("checkZ finds each line of a Z-report the ledger does not have", () => {
  const r = (x) => x.report;
  const cases = [
    ["sales total", (x) => { r(x).sales.total.minor += 1; }, "sales total"],
    ["bills", (x) => { r(x).sales.bills += 1; }, "bills"],
    ["covers", (x) => { r(x).sales.covers -= 1; }, "covers"],
    ["voids", (x) => { r(x).voids.amount.minor += 1; }, "voids amount"],
    ["comps", (x) => { r(x).comps.count += 1; }, "comps count"],
    ["credit notes", (x) => { r(x).credit_notes.amount.minor -= 1; }, "credit notes amount"],
    ["refunds", (x) => { r(x).refunds.count += 1; }, "refunds count"],
    ["discounts", (x) => { r(x).discounts.amount.minor += 1; }, "discounts amount"],
    ["tips", (x) => { r(x).tips.minor += 1; }, "tips"],
    ["removed", (x) => { r(x).removed[0].count += 1; }, "removed-before-kitchen count"],
    ["card refunded", (x) => { r(x).payments.find((p) => p.method === "card").refunded.minor += 1; }, "card refunded"],
    ["a payment row twice", (x) => { r(x).payments.push(structuredClone(r(x).payments[0])); }, "more than one row"],
    ["a payment row gone", (x) => { r(x).payments = r(x).payments.filter((p) => p.method !== "card"); }, "no card row"],
    ["a payment never taken", (x) => { r(x).payments.push({ method: "upi", count: 1, taken: m(100), voided: m(0), refunded: m(0), net: m(100) }); }, "never paid"],
    ["CGST", (x) => { r(x).taxes.find((t) => t.name === "CGST").amount.minor -= 1; }, "tax CGST@2500 amount"],
    ["a tax row gone", (x) => { r(x).taxes = r(x).taxes.filter((t) => t.name !== "SGST"); }, "missing from the report"],
    ["a tax row with taxable and no tax", (x) => { r(x).taxes.push({ name: "IGST", rate: 5000, taxable: m(100), amount: m(0) }); }, "unknown to the simulation"],
    ["expected cash", (x) => { x.drawer.expected.minor -= 100; x.drawer.variance.minor += 100; }, "drawer expected cash"],
    ["the variance", (x) => { x.drawer.variance.minor += 1; }, "variance = counted - expected"],
    ["a shift's Z with no drawer", (x) => { delete x.drawer; }, "no drawer"],
    // Where payments and sales differ (EC-6, ADR-549).
    ["parts that do not make the difference", (x) => { r(x).balance.parts.other.minor += 1; }, "the balance's parts against its difference"],
    ["rounding the ledger did not count", (x) => { r(x).balance.parts.rounding.minor += 1; r(x).balance.parts.other.minor -= 1; }, "cash rounding"],
  ];
  for (const [name, spoil, says] of cases) {
    const x = z();
    spoil(x);
    const got = newFindings(() => assert.equal(checkZ(x, ledger(), "Z"), false, name));
    found(got, says, name);
    assert.ok(got.every((f) => f.id === "Z"), `${name}: ${JSON.stringify(got)}`);
  }
  // A report that does not say where its difference came from.
  const bare = z();
  delete bare.report.balance.parts;
  const noParts = newFindings(() => assert.equal(checkZ(bare, ledger(), "Z"), false));
  assert.ok(noParts.some((f) => f.id === "Z-PARTS"), JSON.stringify(noParts));
  // Unless an older build issued it, before the parts were counted
  // (ADR-549): its one figure stands. Parts it does have are still held.
  assert.deepEqual(newFindings(() => assert.equal(checkZ(bare, ledger(), "Z", { before: true }), true)), []);
  const before = z();
  r(before).balance.parts.other.minor += 1;
  found(newFindings(() => checkZ(before, ledger(), "Z", { before: true })), "the balance's parts against its difference", "parts on a report from before");
  // A range report has no shift and so no drawer, and is not faulted for it.
  const range = z();
  delete range.drawer;
  delete range.shift;
  assert.deepEqual(newFindings(() => checkZ(range, ledger(), "range")), []);
});

// RC-5's bill (Phase 20 Task 65b): 414.76 by card, invoiced, the card voided
// and 415.00 taken in cash; the Z-report's payments and rounding as the
// server counts them.
const RC5 = [
  "Date,Voucher Type,Voucher No,Reference,Ledger,Debit,Credit,Reference date",
  "18-11-2026,Sales,SLC/26-27/000059,,Card,414.76,,",
  "18-11-2026,Sales,SLC/26-27/000059,,Sales @ 5%,,395.01,",
  "18-11-2026,Sales,SLC/26-27/000059,,CGST @ 2.5%,,9.88,",
  "18-11-2026,Sales,SLC/26-27/000059,,SGST @ 2.5%,,9.87,",
  "18-11-2026,Receipt,Z2-1 #0006 other,SLC/26-27/000059,Cash,415.00,,18-11-2026",
  "18-11-2026,Receipt,Z2-1 #0006 other,SLC/26-27/000059,Card,,414.76,18-11-2026",
  "18-11-2026,Receipt,Z2-1 #0006 other,SLC/26-27/000059,Round off,,0.24,18-11-2026",
].join("\r\n");
const rc5Report = () => ({ payments: [{ method: "cash", net: m(41500) }, { method: "card", net: m(0) }], balance: { parts: { rounding: m(24) } } });

test("checkLedgers holds the ledger entries file to its Z-report", () => {
  let moves;
  assert.deepEqual(newFindings(() => { moves = checkLedgers(RC5, rc5Report(), "Z"); }), []);
  assert.deepEqual(moves, ["Receipt Z2-1 #0006 other"]);
  // As the file was before: the cash, the card's void and the round-off in no voucher.
  const before = RC5.split("\r\n").filter((l) => !l.includes("Z2-1 #0006")).join("\r\n");
  const got = newFindings(() => checkLedgers(before, rc5Report(), "Z"));
  found(got, "Cash ledger is the Z-report's cash payments", "the cash in no voucher");
  found(got, "Card ledger is the Z-report's card payments", "the card's void in no voucher");
  found(got, "Round off is the Z-report's cash rounding", "the round-off in no voucher");
  // Two bills' vouchers under one number, each balanced: one voucher to an importer, of two invoices.
  const twice = RC5 + "\r\n" + RC5.split("\r\n").filter((l) => l.includes("Z2-1 #0006")).map((l) => l.replaceAll("000059", "000060")).join("\r\n");
  found(newFindings(() => checkLedgers(twice, rc5Report(), "Z")), "is two vouchers", "two bills under one number");
  // A voucher that does not balance, though the ledgers would.
  found(newFindings(() => checkLedgers(RC5.replace("Round off,,0.24", "Round off,,0.25"), rc5Report(), "Z")), "do not balance", "a voucher off by a paisa");
});

test("the decoder reads the paper mez sends", () => {
  const ESC = 0x1b, GS = 0x1d, DLE = 0x10, DC4 = 0x14;
  const text = (s) => [...Buffer.from(s, "utf8")];
  const qr = Buffer.from("https://x.example/b/1", "utf8");
  const qrStore = [GS, 0x28, 0x6b, (qr.length + 3) & 0xff, (qr.length + 3) >> 8, 49, 80, 48, ...qr];
  const code128 = text("{BSLC/26-27/000001"); // as escpos's Barcode writes CODE128: its code set first
  const job = Buffer.from([
    ESC, 0x40, ESC, 0x61, 1, ...text("Saffron Lane Cafe"), 0x0a,
    ...text("Total ₹288.76"), 0x0a,
    GS, 0x6b, 73, code128.length, ...code128,
    ...qrStore,
    DLE, DC4, 1, 0, 2, // the drawer, as escpos.KickDrawer pulses it
    GS, 0x56, 66, 0,
  ]);
  const { text: got, notes } = decode(job);
  assert.match(got, /Saffron Lane Cafe\n/);
  assert.match(got, /Total ₹288\.76/);
  assert.match(got, /\[\[BARCODE SLC\/26-27\/000001\]\]/);
  assert.match(got, /\[\[QR https:\/\/x\.example\/b\/1\]\]/);
  assert.deepEqual(notes, ["BARCODE", "QR", "DRAWER_KICK", "CUT"]);
  assert.deepEqual(decode(Buffer.from([ESC, 0x70, 0, 25, 250])).notes, ["DRAWER_KICK"]); // ESC p, the other kick
  assert.deepEqual(decode(Buffer.from([DLE, 0x04, 1, ...text("ok")])).notes, []); // a status request is not a kick
});

test("printers are named by address, at port 9100 unless given one", () => {
  assert.deepEqual(parseSpec("receipt=127.0.0.1"), { name: "receipt", host: "127.0.0.1", port: 9100 });
  assert.deepEqual(parseSpec("bar=192.168.1.50:9101"), { name: "bar", host: "192.168.1.50", port: 9101 });
  assert.throws(() => parseSpec("receipt:9101"), /name=host/);
  assert.deepEqual(printerAddresses("127.0.5"), { receipt: "127.0.5.1", kitchen: "127.0.5.2", bar: "127.0.5.3" });
  assert.throws(() => printerAddresses("192.168.1"), /loopback/);
});

test("the venue's clock is written whole and only moves forward", async () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "mez-sim-test-"));
  try {
    useVenue(dir, { fresh: true });
    writeClock(offsetForIST("2026-11-16 08:00"));
    assert.ok(!fs.existsSync(path.join(dir, "clock.txt.new")), "the temporary file is renamed over the clock");
    const at8 = clockOffset();
    await setClock("2026-11-16 09:00");
    assert.ok(Math.abs(clockOffset() - (at8 + 3600)) <= 1, "an hour on");
    const at9 = clockOffset();
    await setClock("2026-11-16 09:00"); // set twice: where the clock already is
    assert.equal(clockOffset(), at9);
    await assert.rejects(setClock("2026-11-16 08:00"), /does not go back/);
    assert.equal(clockOffset(), at9);
    assert.throws(() => offsetForIST("tomorrow"), /not a time/);
    assert.throws(() => writeClock(Number.NaN), /whole seconds/);
    await assert.rejects(Promise.resolve().then(() => import("./lib.mjs").then((l) => l.advance(undefined))), /forward by whole seconds/);
    fs.writeFileSync(path.join(dir, "clock.txt"), "");
    assert.throws(() => clockOffset(), /not whole seconds/);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});
