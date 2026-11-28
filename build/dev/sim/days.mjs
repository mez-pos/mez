// The days after Monday: Tuesday's two shifts and the table carried over the
// night, a sale past midnight, Wednesday's shift that runs past the 04:00
// day start, 31 March into 1 April (the financial year's turn), then every
// report and export held to the simulation's own books (the audit's
// days.mjs, ADR-537). The sales are drawn from a seeded generator, so a run
// repeats. sim.mjs runs it after Monday (`make sim`); alone, on a venue
// whose Monday has run:
//
//   node build/dev/sim/days.mjs --dir <venue folder> [--bin <mez-sim>] [--port <n>]
import fs from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";
import { state, save, Actor, INR, finding, findings, assert, eq, expectStatus, scenario, setClock, advance, log, ROOT, venueNow, options, seenAtRisk, csvRows } from "./lib.mjs";
import { Till, Kitchen, Books, audit, checkZ, M } from "./pos.mjs";
import { alone } from "./alone.mjs";
import { DB_FILE, readLive, sqliteMissing } from "./dbcheck.mjs";

export async function daysAfter() {
  if (!state.shift1 || !state.t8) throw new Error(`Monday has not run on ${ROOT}: run day1.mjs on it first (or sim.mjs, which runs both)`);
  if (state.fyEdge) throw new Error(`the days after have already run on ${ROOT}: a day runs once on a venue (the clock does not go back)`);
  const seenBefore = findings.length, askedBefore = log.length;
  const notes = [];
  const note = (s) => { notes.push(s); if (options.echo && options.notes) console.log("   " + s); };

  // the trading day of the venue's clock: the date, in IST, four hours ago
  const tradingDay = () => new Date(venueNow().getTime() + 5.5 * 3600e3 - 4 * 3600e3).toISOString().slice(0, 10);
  const B = new Books(tradingDay);

  const A = {};
  async function signIn() {
    for (const [n, d] of [["meera", "till"], ["arjun", "till"], ["priya", "office"], ["kabir", "tablet"], ["lakshmi", "tablet"], ["anna", "till"]]) A[n] = await new Actor(n, d).signIn();
  }
  const kds = new Kitchen("kitchen", "kitchen"), bar = new Kitchen("bar", "bar");
  const cook = async () => { await kds.makeAll(); await bar.makeAll({ start: false }); };

  // a small seeded generator, so a run can be repeated
  let seed = 20261117;
  const rnd = () => { seed |= 0; seed = (seed + 0x6d2b79f5) | 0; let t = Math.imul(seed ^ (seed >>> 15), 1 | seed); t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t; return ((t ^ (t >>> 14)) >>> 0) / 4294967296; };
  const pick = (a) => a[Math.floor(rnd() * a.length)];
  const names = Object.keys(state.menu.items);
  function choicesFor(name) {
    const out = [];
    for (const gid of state.menu.items[name].groups) {
      const g = Object.values(state.menu.groups).find((x) => x.id === gid); if (!g) continue;
      const opts = Object.keys(g.mods);
      if (g.min >= 1) out.push(pick(opts)); else if (rnd() < 0.3 && opts.length) out.push(pick(opts));
    }
    return out;
  }
  const freeTables = ["T1", "T2", "T3", "T4", "T5", "T6", "T7", "P1", "P2", "P3", "P4"];
  let tableTurn = 0;

  async function counterSale(who) {
    const t = new Till(A[who], B); let o = await t.open();
    const n = 1 + Math.floor(rnd() * 3);
    for (let i = 0; i < n; i++) { const nm = pick(names); ({ order: o } = await t.add(o, nm, 1 + Math.floor(rnd() * 2), choicesFor(nm))); }
    audit(o, "counter");
    const method = pick(["cash", "cash", "card", "upi"]);
    const tip = method === "card" && rnd() < 0.3 ? Math.floor(M(o.totals.total) / 1000) * 100 : 0;
    o = await t.pay(o, method, method === "cash" ? M(o.totals.cash_due) : M(o.totals.total), { tip });
    audit(o, "counter paid");
    if (o.status !== "closed") finding("COUNTER-CLOSE", "P0", `a generated counter sale did not close: ${o.id} ${o.status}`);
    return o;
  }
  async function tableSale(who) {
    const table = freeTables[tableTurn++ % freeTables.length];
    const t = new Till(A[who], B); let o = await t.open({ table, covers: 1 + Math.floor(rnd() * 5) });
    const n = 2 + Math.floor(rnd() * 4); const lines = [];
    for (let i = 0; i < n; i++) { const nm = pick(names); const r = await t.add(o, nm, 1 + Math.floor(rnd() * 3), choicesFor(nm)); o = r.order; lines.push(r.line); }
    o = await t.send(o);
    if (o.lines.some((l) => !l.sent)) { const r = await A[who].post(`/api/v1/orders/${o.id}/courses/2/fire`); if (r.status === 200) o = r.json.order; }
    await cook();
    const roll = rnd();
    if (roll < 0.15) o = await t.discount(o, "arjun", { scope: "order", kind: "pct", basis_points: pick([500, 1000, 1250, 2000]), reason: "regular" });
    else if (roll < 0.25) o = await t.discount(o, "arjun", { scope: "line", line_id: lines[0], kind: "amount", amount: INR(1000), reason: "voucher" });
    else if (roll < 0.33 && lines.length > 2) o = await t.voidLine(o, lines[1], "arjun", "guest_changed_mind");
    else if (roll < 0.38) o = await t.comp(o, lines[0], "arjun", "regular");
    audit(o, "table");
    if (M(o.totals.total) === 0) { o = await t.close(o); await A[who].post(`/api/v1/floor/tables/${state.tables[table]}/clear`); return o; }
    if (rnd() < 0.35) { // two tenders
      const half = Math.floor(M(o.totals.total) / 2);
      o = await t.pay(o, "card", half, { tip: rnd() < 0.5 ? 2000 : 0 });
      o = await t.pay(o, "cash", M(o.totals.cash_due));
    } else { const method = pick(["cash", "card", "upi"]); o = await t.pay(o, method, method === "cash" ? M(o.totals.cash_due) : M(o.totals.total)); }
    audit(o, "table paid");
    o = await t.close(o);
    await A[who].post(`/api/v1/floor/tables/${state.tables[table]}/clear`);
    return o;
  }
  async function trade(n, { minutes = 5 } = {}) {
    const out = [];
    for (let i = 0; i < n; i++) { await advance(minutes * 60); out.push(rnd() < 0.6 ? await counterSale(pick(["meera", "arjun", "anna"])) : await tableSale(pick(["kabir", "lakshmi"]))); }
    return out;
  }
  async function openShift(who, float, expectDay) {
    const r = await A[who].post("/api/v1/shift/open", { total: INR(float) });
    if (r.status !== 201) throw new Error(`open shift: ${r.status} ${JSON.stringify(r.json)}`);
    B.startShift(r.json.id, float);
    eq(r.json.trading_day, expectDay, "TRADING-DAY", "P1", `shift ${r.json.id} trading day`);
    return r.json.id;
  }
  // What no backup holds, as the till that closes and the owner's office are told (ADR-557 points 3
  // to 5, ADR-561): this venue never backs up, so every trading day it has a bill on, and every
  // invoice, by the bills the simulation saw.
  async function backupRisk(when) {
    // A venue made before the simulation kept what it saw has no count to hold the server's to.
    if (!state.seen || Object.keys(state.seen.orders ?? {}).length === 0) {
      note(`backup: not held, ${when}: this venue's folder has no record of the bills it saw`);
      return;
    }
    const want = seenAtRisk();
    for (const who of ["arjun", "priya"]) {
      const r = await A[who].get("/api/v1/backup/risk");
      if (!expectStatus(r, 200, null, "BACKUP-RISK", "P1", `${who} reading what no backup holds, ${when}`)) continue;
      eq(r.json.state, "off", "BACKUP-RISK", "P1", `the backup's state as ${who} is told it, ${when}`);
      eq(r.json.days_at_risk, want.days, "BACKUP-RISK-DAYS", "P1", `the trading days no backup holds, as ${who} is told them, ${when}`);
      eq(r.json.invoices_at_risk, want.invoices, "BACKUP-RISK-INVOICES", "P1", `the invoices no backup holds, as ${who} is told them, ${when}`);
    }
    note(`backup: ${want.days} days and ${want.invoices} invoices at risk, ${when}`);
  }

  const zs = [];
  async function closeShift(id, { short = 0, expectZ } = {}) {
    const L = B.shift; const counted = L.expectedCash - short;
    let r = await A.meera.post(`/api/v1/shift/${id}/count`, { total: INR(counted) });
    if (!expectStatus(r, 200, null, "COUNT", "P0", `counting shift ${id}`)) return null;
    eq(M(r.json.reconciliation.expected), L.expectedCash, "DRAWER", "P0", `shift ${id} expected cash`);
    if (r.json.reconciliation.reason_required) await A.meera.post(`/api/v1/shift/${id}/reason`, { reason: "small change" });
    // Read as the close's second step reads it, before the day is closed.
    await backupRisk(`at the close of shift ${id}`);
    r = await A.arjun.post(`/api/v1/shift/${id}/close`);
    if (!expectStatus(r, 200, null, "CLOSE", "P0", `closing shift ${id}`)) return null;
    if (expectZ) eq(r.json.z_report, expectZ, "Z-NO", "P1", `shift ${id}'s Z-report number`);
    const z = (await A.arjun.get(`/api/v1/shift/${id}/z-report`)).json;
    checkZ(z, L, `Z-report ${z.number} (shift ${id}, ${z.shift.trading_day})`);
    zs.push({ z, L }); B.shift = null;
    note(`Z ${z.number}: day ${z.shift.trading_day} bills ${z.report.sales.bills} total ${M(z.report.sales.total)} difference ${M(z.report.balance.difference)} carried ${z.carried.count} invoices ${z.report.invoices.first}..${z.report.invoices.last}`);
    return z;
  }

  // =========================== Tuesday 17 November ===========================
  await setClock("2026-11-17 07:50"); await signIn();
  let s2, s3, s4, s5, s6;

  await scenario("Tuesday: open, and settle the table carried from Monday", async () => {
    s2 = await openShift("meera", 200000, "2026-11-17");
    const t = new Till(A.kabir, B);
    let o = await t.get(state.t8);
    eq(o.status, "settling", "CARRIED", "P1", "T8 is still open on Tuesday"); eq(M(o.totals.balance_due), state.t8owed, "CARRIED", "P0", "what T8 still owes");
    await advance(600);
    o = await t.pay(o, "cash", M(o.totals.cash_due));
    eq(o.invoiced, true, "CARRIED-INVOICE", "P0", "T8 is invoiced on Tuesday");
    note(`T8's invoice ${o.invoices[0].invoice_no} (Monday's last was SLC/26-27/000054: S25's joined bill is one invoice)`);
    // Monday issued 53: fifty, S23's two (the packed takeaway and the one after it) and S24's, to a registered buyer.
    eq(o.invoices[0].invoice_no, "SLC/26-27/000055", "INVOICE-NO", "P0", "invoice numbers carry on over the night");
    o = await t.close(o); await A.kabir.post(`/api/v1/floor/tables/${state.tables.T8}/clear`);
    // the day's order numbers start again
    const c = await counterSale("meera");
    eq(c.number, 1, "ORDER-NO-DAY", "P1", "Tuesday's first new order is #1");
  });

  await scenario("Tuesday morning trade", async () => { await setClock("2026-11-17 08:30"); await trade(22, { minutes: 12 }); });

  await scenario("a credit note on Tuesday against Monday's invoice, and Monday's Z corrected", async () => {
    const t = new Till(A.meera, B);
    const bills = (await A.meera.get("/api/v1/orders/closed?q=SLC/26-27/000009")).json.bills;
    assert(bills.length === 1, "BILL-SEARCH", "P1", `searching closed bills by invoice number found ${bills.length}`);
    let o = await t.get(bills[0].id);
    const cn = await t.creditNote(o, "arjun", { amount: INR(20000) }, null, "beans were stale");
    if (cn.failed) finding("CN-NEXTDAY", "P1", `a credit note the next day refused: ${cn.failed.status} ${cn.failed.code} ${cn.failed.json?.error?.message}`);
    else note(`credit note ${cn.order.credits[cn.order.credits.length - 1].credit_no} on Tuesday against Monday's ${bills[0].invoice_no}`);
    // Monday's Z-report as stored, and a correction of it
    const z1 = (await A.arjun.get("/api/v1/z-reports/1")).json;
    const before = M(z1.report.sales.net_of_credits);
    const r = await A.arjun.post(`/api/v1/shift/${state.shift1}/z-report/corrections`, { reason: "credit note keyed the next morning" });
    expectStatus(r, 201, null, "Z-CORRECT", "P1", "a correction of Monday's Z-report");
    if (r.status === 201) {
      note(`correction: Z ${r.json.number} corrects ${r.json.corrects}; net of credits ${before} -> ${M(r.json.report.sales.net_of_credits)}; credit notes ${r.json.report.credit_notes.count}`);
      eq(r.json.number, 2, "Z-NO", "P1", "the correction takes the next Z number");
      // the credit note belongs to Tuesday's shift, so Monday's figures should not move
      eq(M(r.json.report.sales.net_of_credits), before, "Z-CORRECT-SAME", "P2", "a correction with nothing new in Monday's shift repeats Monday's figures");
      const again = (await A.arjun.get("/api/v1/z-reports/1")).json; eq(M(again.report.sales.total), M(z1.report.sales.total), "Z-IMMUTABLE", "P0", "Z-report 1 is unchanged by its correction");
    }
  });

  await scenario("Tuesday: the morning shift closes at three, the evening one opens", async () => {
    await setClock("2026-11-17 15:00");
    await closeShift(s2, { expectZ: 3 });
    // Tuesday's morning Z: T8's deposit was taken on Monday, so today's payments are short of today's sales by it
    await setClock("2026-11-17 15:05"); await signIn();
    s3 = await openShift("arjun", 150000, "2026-11-17");
    const c = await counterSale("anna");
    note(`the evening shift's first order is #${c.number} (the morning's count carries on within the day)`);
    assert(c.number > 20, "ORDER-NO-SHIFT", "P1", `a second shift on the same day restarted order numbers: #${c.number}`);
  });

  await scenario("Tuesday evening, and past midnight", async () => {
    await setClock("2026-11-17 18:00"); await trade(14, { minutes: 15 });
    await setClock("2026-11-17 23:40"); await signIn();
    const before = await counterSale("meera");
    await setClock("2026-11-18 00:20");
    const after = await counterSale("meera");
    eq(after.number, before.number + 1, "ORDER-NO-MIDNIGHT", "P1", "an order after midnight carries on the night's count");
    const inv = (await A.meera.get(`/api/v1/orders/${after.id}/invoices/${after.invoices[0].seq}`)).json;
    note(`a sale at 00:20 on Wed 18th: order #${after.number}, invoice ${inv.invoice_no} issued_at ${inv.issued_at} (trading day Tuesday)`);
    state.afterMidnight = after.id; state.afterMidnightInvoice = inv.invoice_no;
    const today = (await A.meera.get("/api/v1/orders/today")).json;
    eq(today.day, "2026-11-17", "TODAY-DAY", "P1", "at 00:20 'today' is still Tuesday's trading day");
    await setClock("2026-11-18 01:30"); await trade(3, { minutes: 4 });
    await setClock("2026-11-18 02:00");
    const z = await closeShift(s3, { short: 0, expectZ: 4 });
    if (z) eq(z.shift.trading_day, "2026-11-17", "Z-DAY", "P1", "a shift closed at 2 AM belongs to the day before");
  });

  // =========================== Wednesday 18 November ===========================
  await scenario("Wednesday: tips by role weight, a new item, a retired one, and a shift that runs past 4 AM", async () => {
    await setClock("2026-11-18 09:00"); await signIn();
    const rules = (weights) => ({ day_start: "04:00", variance_threshold: 2000, tip_rule: "role_weight", tip_role_weights: weights, ticket_late_minutes: 20, tips_max_percent: 25, opening_hours: Object.fromEntries(["mon", "tue", "wed", "thu", "fri", "sat", "sun"].map((d) => [d, { open: "08:00", close: "23:00" }])) });
    // The manager left out of the pool by a weight of 0, as an owner would
    // try first. The audit saw it refused (EC-15); a role left out of the
    // list weighs 1, so that never left it out. Since Task 52 (ADR-698) a
    // role at 0 takes no share: TIP-WEIGHT-ZERO, below, if it does.
    let r = await A.priya.put("/api/v1/settings/rules", rules({ waiter: 3, cashier: 2, barista: 2, kitchen: 1, manager: 0 }));
    expectStatus(r, 200, null, "RULES", "P1", "changing the tip rule, the manager at 0");
    // retire Banana (it sold on Monday and Tuesday): it must stay on old bills and reports
    const ed = (await A.priya.get("/api/v1/menu/editor")).json;
    r = await A.priya.post(`/api/v1/menu/items/${ed.items.find((i) => i.name === "Banana").id}/retire`); expectStatus(r, 200, null, "RETIRE", "P1", "retiring an item");
    names.splice(names.indexOf("Banana"), 1);
    s4 = await openShift("meera", 200000, "2026-11-18");
    await trade(20, { minutes: 20 });
    await setClock("2026-11-18 23:30"); await signIn();
    await trade(2, { minutes: 5 });
    await setClock("2026-11-19 03:50");
    const a = await counterSale("meera");
    await setClock("2026-11-19 04:10"); // the day has turned; the shift is still open
    const b = await counterSale("meera");
    note(`03:50 order #${a.number}; 04:10 order #${b.number} (the trading day turned at 04:00 with Wednesday's shift still open)`);
    eq(b.number, 1, "ORDER-NO-ROLL", "P2", "the first order after 04:00 is #1 of the new day, though the shift is the old day's");
    const sh = (await A.meera.get("/api/v1/shift")).json.shift;
    note(`the open shift says trading_day ${sh.trading_day} at 04:10 on the 19th`);
    state.rollOrder = b.id;
    await setClock("2026-11-19 04:30");
    const z = await closeShift(s4, { short: 500 });
    // tips by role weight. Arjun, the manager at 0, is never suggested; put
    // in by hand, he takes nothing and the others share it all.
    const pv = (await A.arjun.get(`/api/v1/shift/${s4}/tips`)).json;
    const suggested = (pv?.members ?? []).find((m) => m.staff_id === state.staff.arjun.id);
    assert(!suggested?.in_pool, "TIP-WEIGHT-ZERO", "P2", `the manager, at 0, is suggested for the pool: ${JSON.stringify(suggested)}`);
    const tp = await A.arjun.post(`/api/v1/shift/${s4}/tips`, { members: ["meera", "kabir", "lakshmi", "anna", "dev", "arjun"].map((n) => ({ staff_id: state.staff[n].id, minutes: 480 })) });
    expectStatus(tp, 200, null, "TIPS-WEIGHT", "P1", "pooling by role weight");
    const boss = tp.json?.members?.find((m) => m.staff_id === state.staff.arjun.id);
    if (tp.json?.members) assert(boss && boss.in_pool && boss.weight === 0 && M(boss.share) === 0, "TIP-WEIGHT-ZERO", "P2", `the manager, at 0, put in the pool: ${JSON.stringify(boss)}; a role at 0 takes no share`);
    if (tp.json?.members) { const sum = tp.json.members.reduce((x, m) => x + M(m.share), 0); eq(sum, M(tp.json.total), "TIPS-SUM", "P0", "role-weighted shares add up"); note(`tips ${M(tp.json.total)}: ${tp.json.members.map((m) => `${m.name} w${m.weight} ${M(m.share)}`).join(", ")}`); eq(M(tp.json.total), B.shifts[B.shifts.length - 1].tips, "TIPS-TOTAL", "P0", "the pool is the shift's tips"); }
  });

  // =========================== The financial year turns ===========================
  await scenario("31 March to 1 April 2027: invoice numbers start again", async () => {
    await setClock("2027-03-31 20:00"); await signIn();
    s5 = await openShift("meera", 200000, "2027-03-31");
    const a = await counterSale("meera");
    note(`31 March 20:00: ${a.invoices[0].invoice_no}`);
    await setClock("2027-03-31 23:58");
    const b = await counterSale("meera");
    await setClock("2027-04-01 00:05");
    const c = await counterSale("meera");
    const invC = (await A.meera.get(`/api/v1/orders/${c.id}/invoices/${c.invoices[0].seq}`)).json;
    note(`23:58 on 31 March: ${b.invoices[0].invoice_no}; 00:05 on 1 April (trading day 31 March): ${c.invoices[0].invoice_no}, issued_at ${invC.issued_at}`);
    state.fyEdge = { before: b.invoices[0].invoice_no, after: c.invoices[0].invoice_no, afterId: c.id };
    if (c.invoices[0].invoice_no.includes("/26-27/")) finding("FY-EDGE", "P1", `an invoice issued at 00:05 on 1 April 2027 is numbered in the OLD financial year (${c.invoices[0].invoice_no}) because the trading day is still 31 March: its date is in FY 2027-28 and its number in FY 2026-27`);
    else if (c.invoices[0].invoice_no.endsWith("/000001")) note("the invoice at 00:05 on 1 April opens the new year's series: by the calendar date, not the trading day");
    await setClock("2027-04-01 01:00");
    await closeShift(s5);
    await setClock("2027-04-01 09:00"); await signIn();
    s6 = await openShift("meera", 200000, "2027-04-01");
    const d = await counterSale("meera");
    note(`1 April 09:00: ${d.invoices[0].invoice_no}`);
    assert(d.invoices[0].invoice_no.includes("/27-28/"), "FY-NEW", "P0", `an invoice on 1 April 2027 at 09:00 is not in FY 27-28: ${d.invoices[0].invoice_no}`);
    // a credit note in the new year against an invoice of the old one
    const t = new Till(A.meera, B); const old = await t.get(a.id);
    const cn = await t.creditNote(old, "arjun", { amount: INR(M(old.totals.total) - M(old.totals.rounding) > 0 ? Math.min(5000, M(old.totals.total)) : 5000) }, null, "new year credit");
    if (cn.failed) note(`a credit note in the new FY against an old-FY invoice: ${cn.failed.status} ${cn.failed.code} ${cn.failed.json?.error?.message}`);
    else note(`credit note in the new FY against ${old.invoices[0].invoice_no}: ${cn.order.credits[cn.order.credits.length - 1].credit_no}`);
    const num = (await A.priya.get("/api/v1/settings/numbering")).json; note(`numbering now: next invoice ${num.next_invoice_no}, next credit ${num.next_credit_no}, fy_locked ${num.fy_locked}`);
    await trade(4, { minutes: 10 });
    // Signed in at 09:00, so thirteen hours ago: the sessions have lapsed
    // (the audit's run counted this drawer with a dead one, and its last
    // shift stayed open).
    await setClock("2027-04-01 22:00"); await signIn();
    await closeShift(s6);
  });

  // =========================== The reports ===========================
  const paise = (s) => Math.round(Number(String(s).replace(/,/g, "")) * 100) || 0;

  // Each close sums the days before it, behind it (ADR-567): the reports
  // below read those stored days, and the rest live. Every traded day but
  // the last should be stored by now, or within the minute.
  await scenario("the days summed behind the closes", async () => {
    const want = [...B.days.keys()].sort().slice(0, -1);
    const file = path.join(ROOT, "venue", DB_FILE);
    let got = [];
    for (const until = Date.now() + 60000; ;) {
      let rows;
      try { rows = readLive(file, "SELECT trading_day FROM report_days ORDER BY trading_day"); } catch { rows = undefined; } // busy a moment: read again
      if (rows === null) { note(`the stored days are not read: ${sqliteMissing}`); return; }
      if (rows) got = rows.map((r) => r.trading_day);
      if (want.every((d) => got.includes(d)) || Date.now() > until) break;
      await new Promise((r) => setTimeout(r, 250));
    }
    const missing = want.filter((d) => !got.includes(d));
    if (missing.length) finding("REPORT-DAYS", "P2", `${missing.length} traded days were not summed behind the closes within a minute: ${missing.join(", ")}`);
    note(`stored days: ${got.length}, ${got[0]} to ${got[got.length - 1]} (traded before the last close: ${want.join(", ")})`);
  });

  await scenario("reports against the simulation's own books", async () => {
    await signIn();
    // each trading day on its own
    for (const [day, L] of B.days) {
      const t0 = performance.now();
      const r = await A.arjun.get(`/api/v1/reports/sales?from=${day}&to=${day}`);
      if (!expectStatus(r, 200, null, "REPORT", "P0", `the sales report for ${day}`)) continue;
      checkZ(r.json.totals, L, `sales report ${day}`);
      const s = r.json.series[0];
      if (s) { eq(s.sales.bills, L.sales.bills, "REPORT-SERIES", "P0", `${day} series bills`); eq(M(s.sales.total), L.sales.total, "REPORT-SERIES", "P0", `${day} series total`); }
      note(`${day}: bills ${r.json.totals.sales.bills} total ${M(r.json.totals.sales.total)} (${Math.round(performance.now() - t0)} ms)`);
      // by item: units and gross
      for (const g of r.json.totals.by_item || []) { const e = L.items[g.name]; if (!e) { finding("REPORT-ITEMS", "P1", `${day}: the report lists ${g.name} (${g.qty}) which the simulation did not sell that day`); continue; } if (g.qty !== e.qty || M(g.gross) !== e.gross) finding("REPORT-ITEMS", "P1", `${day} ${g.name}: report qty ${g.qty} gross ${M(g.gross)}, simulation qty ${e.qty} gross ${e.gross}`); }
      for (const [n, e] of Object.entries(L.items)) if (!(r.json.totals.by_item || []).find((g) => g.name === n)) finding("REPORT-ITEMS", "P1", `${day}: ${n} (${e.qty} sold) is missing from the report's items`);
    }
    // Monday against its own Z-report (the day had one shift)
    const mon = (await A.arjun.get("/api/v1/reports/sales?from=2026-11-16&to=2026-11-16")).json; const z1 = (await A.arjun.get("/api/v1/z-reports/1")).json;
    for (const k of ["bills", "gross", "discounts", "net", "taxable", "tax", "total", "net_of_credits"]) { const a = typeof mon.totals.sales[k] === "number" ? mon.totals.sales[k] : M(mon.totals.sales[k]); const b = typeof z1.report.sales[k] === "number" ? z1.report.sales[k] : M(z1.report.sales[k]); if (a !== b) finding("REPORT-VS-Z", "P0", `Monday: the sales report's ${k} (${a}) is not Z-report 1's (${b})`); }
    // the whole stretch since Tuesday, by day, week and month
    const from = "2026-11-17", to = "2027-04-01";
    for (const every of ["day", "week", "month"]) {
      const t0 = performance.now(); const r = await A.arjun.get(`/api/v1/reports/sales?from=${from}&to=${to}&every=${every}`); const ms = Math.round(performance.now() - t0);
      if (!expectStatus(r, 200, null, "REPORT", "P0", `the ${every} report`)) continue;
      if (every === "day") checkZ(r.json.totals, B.all, `sales report ${from}..${to}`);
      const bills = r.json.series.reduce((s, p) => s + p.sales.bills, 0), total = r.json.series.reduce((s, p) => s + M(p.sales.total), 0), net = r.json.series.reduce((s, p) => s + M(p.sales.net_of_credits), 0);
      eq(bills, B.all.sales.bills, "REPORT-SERIES", "P0", `every=${every}: the periods' bills add up to the total`); eq(total, B.all.sales.total, "REPORT-SERIES", "P0", `every=${every}: the periods' totals add up`); eq(net, B.all.sales.net_of_credits, "REPORT-SERIES", "P0", `every=${every}: the periods' net of credit notes add up`);
      note(`every=${every}: ${r.json.series.length} periods (${r.json.series.filter((p) => p.sales.bills).length} with sales), ${ms} ms; first ${r.json.series[0]?.start}..${r.json.series[0]?.end}`);
    }
    // a range of more than a year, backwards, nonsense
    expectStatus(await A.arjun.get("/api/v1/reports/sales?from=2026-01-01&to=2027-12-31"), 400, "invalid_filter", "REPORT-RANGE", "P2", "a range over 366 days");
    expectStatus(await A.arjun.get("/api/v1/reports/sales?from=2026-11-18&to=2026-11-16"), 400, "invalid_filter", "REPORT-RANGE", "P2", "a range that runs backwards");
    // every CSV
    for (const rep of ["summary", "over_time", "items", "categories", "channels", "staff", "payments", "taxes", "hours"]) {
      const r = await A.arjun.get(`/api/v1/reports/sales/csv?from=${from}&to=${to}&every=day&report=${rep}`);
      if (!expectStatus(r, 200, null, "REPORT-CSV", "P1", `the ${rep} CSV`)) continue;
      fs.writeFileSync(path.join(ROOT, "logs", `report-${rep}.csv`), r.json.text);
      const rows = csvRows(r.json.text); note(`csv ${rep}: ${rows.length - 1} rows; header ${rows[0].join("|").slice(0, 150)}`);
    }
    // the other reports
    for (const [nm, url] of [["items", `/api/v1/reports/items?from=${from}&to=${to}`], ["wastage", `/api/v1/reports/wastage?from=2026-11-16&to=${to}`], ["closing-stock", `/api/v1/reports/closing-stock?from=2026-11-16&to=${to}`], ["today", "/api/v1/reports/today"], ["audit", `/api/v1/audit?from=2026-11-16&to=${to}&limit=100`], ["audit-analysis", `/api/v1/audit/analysis?from=2026-11-16&to=${to}`], ["z-reports", "/api/v1/z-reports"]]) {
      const t0 = performance.now(); const r = await A.arjun.get(url); const ms = Math.round(performance.now() - t0);
      expectStatus(r, 200, null, "REPORT", "P1", `the ${nm} report`);
      fs.writeFileSync(path.join(ROOT, "logs", `report-${nm}.json`), JSON.stringify(r.json, null, 1));
      note(`${nm}: ${ms} ms, ${JSON.stringify(r.json).length} bytes`);
    }
  });

  await scenario("the audit trail has every void, comp, discount, refund and payment void", async () => {
    const an = (await A.arjun.get("/api/v1/audit/analysis?from=2026-11-17&to=2027-04-01")).json;
    const kinds = Object.fromEntries((an.by_kind || []).map((k) => [k.kind || k.key, k]));
    note("audit by kind since Tuesday: " + JSON.stringify((an.by_kind || []).map((k) => [k.kind || k.key, k.count, M(k.amount)])));
    const want = { void: B.all.voids, comp: B.all.comps };
    for (const [k, w] of Object.entries(want)) { const g = kinds[k]; if (!g) { if (w.count) finding("AUDIT", "P1", `the audit analysis has no ${k} row (the simulation made ${w.count})`); continue; } if (g.count !== w.count || M(g.amount) !== w.amount) finding("AUDIT", "P1", `audit ${k}: ${g.count} for ${M(g.amount)}; the simulation made ${w.count} for ${w.amount}`); }
  });

  // A file's documents in number order (EC-14, ADR-551): its invoices, then
  // its credit notes, each by number as a person reads it. docs is a row's
  // number and whether it is a credit note, a document's rows together.
  // byNumber reads a number as the export does (compareNumbers): runs of
  // digits by value and the rest by its text, a shorter padding first.
  const byNumber = (a, b) => {
    const x = a.match(/\d+|\D+/g) || [], y = b.match(/\d+|\D+/g) || [];
    for (let i = 0; i < Math.min(x.length, y.length); i++) {
      const p = x[i], q = y[i]; let c;
      if (/^\d/.test(p) && /^\d/.test(q)) { const u = p.replace(/^0+/, ""), v = q.replace(/^0+/, ""); c = u.length - v.length || (u < v ? -1 : u > v ? 1 : 0) || p.length - q.length; }
      else c = p < q ? -1 : p > q ? 1 : 0;
      if (c) return c;
    }
    return x.length - y.length;
  };
  const inNumberOrder = (z, file, docs) => {
    if (docs.some(([n]) => n === undefined)) { finding("EXPORT-ORDER", "P3", `Z ${z.number}: ${file} has no number column`); return; }
    const seen = docs.filter(([n], i) => i === 0 || docs[i - 1][0] !== n);
    const want = [...seen].sort(([a, ca], [b, cb]) => (ca === cb ? byNumber(a, b) : ca ? 1 : -1));
    const at = seen.findIndex(([n], i) => n !== want[i][0]);
    if (at >= 0) finding("EXPORT-ORDER", "P3", `Z ${z.number}: ${file} has ${seen[at][0]} where ${want[at][0]} comes in number order`);
    note(`Z ${z.number} ${file}: ${seen.length} documents, ${seen[0]?.[0]} to ${seen[seen.length - 1]?.[0]}`);
  };

  await scenario("the accountant's files for every shift: do they add up?", async () => {
    for (const { z, L } of zs) {
      const ex = (await A.arjun.get(`/api/v1/shift/${z.shift_id}/exports`)).json;
      const texts = {}; for (const f of ex.files || []) texts[f.id] = (await A.arjun.get(`/api/v1/exports/${f.id}`)).json.text;
      // The shift's credit notes, by the sales file's Type: a register row
      // does not say, and a credit note of nothing has no sign.
      const credits = new Set(); const sf = (ex.files || []).find((f) => f.kind === "sales");
      if (sf) { const s = csvRows(texts[sf.id]); for (const r of s.slice(1)) if (r[s[0].indexOf("Type")] === "Credit note") credits.add(r[s[0].indexOf("Number")]); }
      for (const f of ex.files || []) {
        const file = { text: texts[f.id] }; const rows = csvRows(file.text); const head = rows[0]; const col = (n) => head.indexOf(n);
        fs.writeFileSync(path.join(ROOT, "logs", `z${z.number}-${f.kind}.csv`), file.text);
        if (f.kind === "tally") {
          const by = new Map(); for (const r of rows.slice(1)) { const k = r[col("Voucher No")]; const e = by.get(k) || { d: 0, c: 0 }; e.d += paise(r[col("Debit")]); e.c += paise(r[col("Credit")]); by.set(k, e); }
          const off = [...by].filter(([, e]) => e.d !== e.c);
          if (off.length) finding("TALLY", "P0", `Z ${z.number}: ${off.length} Tally vouchers do not balance, e.g. ${off.slice(0, 3).map(([k, e]) => `${k} debit ${e.d} credit ${e.c}`).join("; ")}`);
          inNumberOrder(z, "the Tally file", rows.slice(1).map((r) => [r[col("Voucher No")], credits.has(r[col("Voucher No")])]));
        }
        if (f.kind === "tax_register") {
          let taxable = 0, tax = 0; for (const r of rows.slice(1)) { taxable += paise(r[col("Taxable value")]); tax += paise(r[col("CGST")]) + paise(r[col("SGST/UTGST")]) + paise(r[col("IGST")]); }
          const zt = (z.report.taxes || []).reduce((s, t) => s + M(t.amount), 0);
          eq(tax, zt, "TAXREG", "P0", `Z ${z.number}: the tax register's tax equals the Z-report's taxes`);
          const wantTaxable = L.sales.taxable - [...L.tax].reduce((s) => s, 0);
          note(`Z ${z.number} tax register: ${rows.length - 1} rows, taxable ${taxable}, tax ${tax}`);
          inNumberOrder(z, "the tax register", rows.slice(1).map((r) => [r[col("Invoice No.")], credits.has(r[col("Invoice No.")])]));
        }
        if (f.kind === "sales") {
          const inv = rows.slice(1).filter((r) => r[col("Type")] === "Invoice"); const tot = inv.reduce((s, r) => s + paise(r[col("Total")]), 0);
          eq(inv.length, z.report.sales.bills, "SALESCSV", "P0", `Z ${z.number}: the sales file's invoices`); eq(tot, M(z.report.sales.total), "SALESCSV", "P0", `Z ${z.number}: the sales file's total`);
          // Each payment column comes to the Z-report's payments by that
          // method, and the round-off to its cash rounding (EC-6, ADR-550).
          const sum = (name) => rows.slice(1).reduce((s, r) => s + paise(r[col(name)]), 0);
          for (const [name, method] of [["Cash", "cash"], ["Card", "card"], ["UPI", "upi"], ["Other", "other"]]) {
            const p = (z.report.payments || []).find((x) => x.method === method);
            eq(sum(name), p ? M(p.net) : 0, "SALESCSV-PAID", "P1", `Z ${z.number}: the sales file's ${name} column is the Z-report's ${method} payments`);
          }
          eq(sum("Round off"), M(z.report.balance.parts.rounding), "SALESCSV-PAID", "P1", `Z ${z.number}: the sales file's round-off is the Z-report's cash rounding`);
          // Who opened each bill, by name (EC-14, ADR-551).
          const people = new Set(Object.values(state.staff).map((s) => s.name));
          const unnamed = [...new Set(rows.slice(1).map((r) => r[col("Opened by")]).filter((n) => !people.has(n)))];
          if (unnamed.length) finding("SALESCSV-NAMES", "P3", `Z ${z.number}: the sales file's Opened by has ${unnamed.slice(0, 5).map((n) => JSON.stringify(n)).join(", ")}, not a name of the venue's staff`);
          note(`Z ${z.number} sales file rows: ${[...new Set(rows.slice(1).map((r) => r[col("Type")]))].map((k) => `${k} ${rows.slice(1).filter((r) => r[col("Type")] === k).length}`).join(", ")}`);
          const dates = [...new Set(rows.slice(1).map((r) => r[col("Date")]))]; note(`Z ${z.number} sales file dates: ${dates.join(", ")}`);
        }
      }
    }
  });

  await scenario("stock after three days", async () => {
    const stock = (await A.arjun.get("/api/v1/stock")).json;
    note("stock: " + stock.items.map((s) => `${s.name} ${s.on_hand / 1000}${s.unit === "each" ? "" : s.unit}${s.low ? " LOW" : ""}`).join(", "));
    // What has run out is on the menu every till reads (EC-8, ADR-618): each
    // dish and choice on sale whose own recipe uses an item with none left
    // names it. Stock below zero is the ledger's to explain; silence at the
    // till is the finding.
    const out = stock.items.filter((s) => s.active && s.on_hand <= 0);
    const misread = stock.items.filter((s) => s.none_left !== (s.active && s.on_hand <= 0));
    if (misread.length) finding("STOCK-NEGATIVE", "P2", `the stock page's "none left" is not what is on hand: ${misread.map((s) => `${s.name} ${s.on_hand / 1000} none_left ${s.none_left}`).join(", ")}`);
    const recipes = (await A.arjun.get("/api/v1/stock/recipes")).json;
    const menu = (await A.arjun.get("/api/v1/menu")).json;
    const choices = menu.modifier_groups.flatMap((g) => g.modifiers);
    const said = [], unsaid = [];
    for (const s of out) {
      const uses = (rs, list) => rs.filter((r) => r.parts.some((p) => p.stock_item_id === s.id)).map((r) => list.find((x) => x.id === r.id)).filter(Boolean);
      for (const x of [...uses(recipes.items, menu.items), ...uses(recipes.modifiers, choices)]) {
        ((x.run_out || []).includes(s.name) ? said : unsaid).push(`${x.name} (${s.name})`);
      }
    }
    note(`run out after three days: ${out.map((s) => `${s.name} ${s.on_hand / 1000}`).join(", ") || "nothing"}; the till's menu names it on ${said.join(", ") || "nothing"}`);
    if (unsaid.length) finding("STOCK-NEGATIVE", "P2", `stock has run out with no word at the till: the menu the till reads does not name it on ${unsaid.join(", ")}`);
    if (!said.length) finding("STOCK-NEGATIVE", "P2", `nothing on sale ran out in three days to show the till's word (${out.map((s) => s.name).join(", ") || "nothing out"}): the days have changed, and EC-8 goes unchecked`);
    const mv = (await A.arjun.get(`/api/v1/stock/items/${state.stock.Milk}/movements?limit=5`)).json;
    note("milk's last movements: " + mv.movements.map((m) => `${m.kind} ${m.delta / 1000}`).join(", "));
  });

  save();
  const mine = findings.slice(seenBefore);
  fs.writeFileSync(path.join(ROOT, "logs", "days-findings.json"), JSON.stringify({ findings: mine, notes }, null, 1));
  const byPath = {}; for (const x of log.slice(askedBefore)) { const k = x.method + " " + x.path.replace(/ord_\w+/g, "ord").replace(/\d+/g, "N").split("?")[0]; (byPath[k] ||= []).push(x.ms); }
  const slow = Object.entries(byPath).map(([k, v]) => [k, v.length, Math.max(...v), Math.round(v.reduce((a, b) => a + b, 0) / v.length)]).sort((a, b) => b[2] - a[2]).slice(0, 8);
  if (options.echo) console.log(`\n${log.length - askedBefore} requests; slowest (count, max ms, mean ms): ${slow.map((x) => `${x[0]} ${x[1]}/${x[2]}/${x[3]}`).join("; ")}`);
  return { findings: mine, notes };
}

if (import.meta.url === pathToFileURL(process.argv[1] || "").href) await alone("days", daysAfter);
