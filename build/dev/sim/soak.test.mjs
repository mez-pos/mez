// The soak's own checks, checked: how a day's bills are spread over its
// hours, the times it says, when payments count as slower, a credit note's
// even split, and what it holds the database's counts and log to. `make
// test` runs these; the soak itself needs the sim build (make sim-soak).
import { test } from "node:test";
import assert from "node:assert/strict";
import { options, findings } from "./lib.mjs";
import { dayPlan, HOUR_WEIGHTS, latency, isPay, slower, uneven, addDays, heldCounts, route, slowest, heardAfter } from "./soak.mjs";
import { Heard } from "./stream.mjs";
import { lockedLines, crashLines } from "./server.mjs";
import { overCeiling } from "./trade.mjs";

options.echo = false;

const inr = (minor) => ({ minor, currency: "INR" });

test("a day's bills are all in some hour, 08:00 to 21:00, and the busy hours have more", () => {
  const plan = dayPlan(220);
  assert.deepEqual(plan.map((p) => p.hour), [8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21]);
  assert.equal(plan.reduce((s, p) => s + p.bills, 0), 220);
  const at = (h) => plan.find((p) => p.hour === h).bills;
  assert.ok(at(13) > at(15), "lunch is busier than the afternoon");
  assert.ok(at(21) < at(19), "the last hour is quieter than the evening");
  for (const n of [0, 1, 7, 13, 221]) assert.equal(dayPlan(n).reduce((s, p) => s + p.bills, 0), n, `${n} bills`);
});

test("a plan's weights are the hours'; a day of no bills has none", () => {
  assert.deepEqual(dayPlan(10, { 9: 1, 12: 1 }), [{ hour: 9, bills: 5 }, { hour: 12, bills: 5 }]);
  assert.ok(dayPlan(0).every((p) => p.bills === 0));
  assert.equal(Object.keys(HOUR_WEIGHTS).length, 14);
});

test("bills that are not a whole number are refused", () => {
  for (const bad of [-1, 2.5, "220", NaN]) assert.throws(() => dayPlan(bad), /whole number/);
});

test("the times said are by nearest rank: one of the times, never between two", () => {
  const ms = Array.from({ length: 20 }, (_, i) => 20 - i);
  assert.deepEqual(latency(ms), { count: 20, p50: 10, p95: 19, max: 20 });
  assert.deepEqual(ms.slice(0, 2), [20, 19], "the times given are left in their order");
  assert.deepEqual(latency([7]), { count: 1, p50: 7, p95: 7, max: 7 });
  assert.deepEqual(latency([]), { count: 0, p50: null, p95: null, max: null });
});

test("a payment is a POST to an order's payments, and nothing else is", () => {
  assert.ok(isPay({ method: "POST", path: "/api/v1/orders/ord_abc/payments" }));
  assert.ok(!isPay({ method: "GET", path: "/api/v1/orders/ord_abc/payments" }));
  assert.ok(!isPay({ method: "POST", path: "/api/v1/orders/ord_abc/payments/3/void" }));
  assert.ok(!isPay({ method: "POST", path: "/api/v1/orders/ord_abc/lines" }));
  assert.ok(!isPay({ method: "POST", path: "/api/v1/orders/ord_abc/credit-notes" }));
});

const days = (p95s) => p95s.map((p) => ({ payMs: Array.from({ length: 20 }, () => p) }));

test("payments are slower when the last days' p95 is over twice the first days' and over the floor", () => {
  assert.equal(slower(days([10, 10, 10, 10, 10, 10, 10, 10, 10, 10])), null, "flat");
  assert.equal(slower(days([10, 10, 10, 10, 10, 30, 30, 30, 30, 30])), null, "three times as slow, and under 50 ms");
  assert.deepEqual(slower(days([20, 20, 20, 20, 20, 60, 60, 60, 60, 60])), { first: 20, last: 60 });
  assert.equal(slower(days([30, 30, 30, 30, 30, 55, 55, 55, 55, 55])), null, "over 50 ms, and less than twice");
  assert.equal(slower(days([10, 10, 10, 90])), null, "too few days to tell");
});

test("a credit note's CGST is its SGST, or UTGST, at each rate", () => {
  const c = (name, rate, amount, taxable = 10000) => ({ name, rate, amount: inr(amount), taxable: inr(taxable) });
  assert.deepEqual(uneven([c("CGST", 2500, 250), c("SGST", 2500, 250), c("CGST", 9000, 900), c("SGST", 9000, 900)]), []);
  assert.deepEqual(uneven([c("CGST", 2500, 251), c("SGST", 2500, 250)]), [{ rate: 2500, cgst: 251, sgst: 250 }]);
  assert.deepEqual(uneven([c("CGST", 2500, 250), c("UTGST", 2500, 249)]), [{ rate: 2500, cgst: 250, sgst: 249 }]);
  assert.equal(uneven([c("CGST", 2500, 250, 10000), c("SGST", 2500, 250, 10001)]).length, 1, "the taxable value split too");
  assert.deepEqual(uneven([c("IGST", 5000, 500)]), [], "IGST has no other half");
  assert.deepEqual(uneven(), []);
});

test("a day after a day, across a month and a year", () => {
  assert.equal(addDays("2026-11-16", 0), "2026-11-16");
  assert.equal(addDays("2026-11-16", 29), "2026-12-15");
  assert.equal(addDays("2026-12-31", 1), "2027-01-01");
});

test("the database's counts are held to the books, each one apart", () => {
  const counts = { invoices: 6600, credit_notes: 60, z_reports: 30 };
  assert.deepEqual(heldCounts(counts, { bills: 6600, credits: 60, days: 30 }), []);
  assert.deepEqual(heldCounts({ ...counts, invoices: 6601 }, { bills: 6600, credits: 60, days: 30 }), ["6601 invoices where the soak was told of 6600"]);
  assert.equal(heldCounts({ invoices: 1, credit_notes: 1, z_reports: 1 }, { bills: 2, credits: 2, days: 2 }).length, 3);
});

test("a request is named by its kind: no order's id, no number, no query", () => {
  assert.equal(route({ method: "POST", path: "/api/v1/orders/ord_7KQ2/lines/12/void" }), "POST /api/v1/orders/ord/lines/N/void");
  assert.equal(route({ method: "GET", path: "/api/v1/reports/sales?from=2026-11-16&to=2026-11-16" }), "GET /api/v1/reports/sales");
});

test("the slowest routes are by p95, the busier first on a tie", () => {
  const x = (path, ms) => ({ method: "GET", path, ms });
  const got = slowest([x("/a", 5), x("/a", 9), x("/b", 9), x("/c", 1), x("/b", 9), x("/b", 2)], 2);
  assert.deepEqual(got.map((r) => [r.route, r.p95, r.count]), [["GET /b", 9, 3], ["GET /a", 9, 2]]);
  assert.deepEqual(slowest([]), []);
});

test("a tip needs a manager's approval over a quarter of its payment, rounded up, as order.TipCeiling", () => {
  assert.equal(overCeiling(2000, 8000), false, "a quarter exactly");
  assert.equal(overCeiling(2000, 7999), false, "7999 at 25% is 1999.75, rounded up to 2000");
  assert.equal(overCeiling(2000, 7996), true);
  assert.equal(overCeiling(0, 0), false, "no tip, no approval");
});

test("the server's log is read for a database that was locked, and nothing else", () => {
  const text = "a request\nERROR pay: database is locked (5) (SQLITE_BUSY)\r\nwarn: SQLITE_BUSY on read\nDatabase Is Locked\nall well";
  assert.equal(lockedLines(text).length, 3);
  assert.deepEqual(lockedLines("all well\nprinted"), []);
});

test("the server's log is read for a crash: Go's own words, or a handler's panic recovered", () => {
  const text = 'time=12:00 level=INFO msg="request" path=/api/v1/health\npanic: runtime error: index out of range\ngoroutine 12 [running]:\nfatal error: concurrent map writes\ntime=12:01 level=ERROR msg="handler panicked" err=boom';
  assert.deepEqual(crashLines(text), ["panic: runtime error: index out of range", "fatal error: concurrent map writes", 'time=12:01 level=ERROR msg="handler panicked" err=boom']);
  assert.deepEqual(crashLines("level=INFO msg=\"print queue: printed\" job=7\nexpanicked"), []);
});

test("a pay heard on the stream is timed from when it was sent; one with no pay is not timed, one never heard is a finding", async () => {
  const stream = { heard: new Heard() };
  const pay = { method: "POST", path: "/api/v1/orders/ord_A/payments", status: 201, ms: 4, at: 100 };
  stream.heard.event({ type: "event", id: 9, order_id: "ord_A", event: { type: "payment.tendered" } }, 112.4);
  assert.equal(await heardAfter(stream, [{ method: "POST", path: "/api/v1/orders/ord_A/lines", at: 90 }, pay], { id: "ord_A" }, "2026-11-16"), 12);
  assert.equal(await heardAfter(stream, [{ method: "POST", path: "/api/v1/orders/ord_B/close", at: 90 }], { id: "ord_B" }, "2026-11-16"), null);
  // A bill whose id another's begins with is not taken for it.
  assert.equal(await heardAfter(stream, [{ ...pay, path: "/api/v1/orders/ord_AB/payments" }], { id: "ord_A" }, "2026-11-16"), null);
  const before = findings.length;
  const unheard = { heard: { when: async () => null } };
  assert.equal(await heardAfter(unheard, [{ ...pay, path: "/api/v1/orders/ord_C/payments" }], { id: "ord_C" }, "2026-11-16"), null);
  assert.equal(findings.at(-1).id, "STREAM-UNHEARD");
  assert.equal(findings.length, before + 1);
  // A pay refused is no pay taken: nothing is waited for, nothing found.
  assert.equal(await heardAfter(unheard, [{ ...pay, path: "/api/v1/orders/ord_D/payments", status: 409 }], { id: "ord_D" }, "2026-11-16"), null);
  // A stream given up for dead has said so itself; no pay waits on it.
  assert.equal(await heardAfter({ ...unheard, dead: true }, [{ ...pay, path: "/api/v1/orders/ord_E/payments" }], { id: "ord_E" }, "2026-11-16"), null);
  assert.equal(findings.length, before + 1);
});
