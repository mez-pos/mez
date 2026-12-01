// The soak (Phase 20 Task 41a): thirty trading days at the audit's size, on
// the sim build's moved clock, every day closed and its Z-report held to the
// simulation's own books, the range reports read at the end and held to
// them too. It says how fast a payment is answered, day by day, any answer
// of 500 or more, any "database is locked" in the server's log, whether the
// invoice and credit-note series are whole (dbcheck.mjs), and how large the
// database and its WAL grew. The audit ran its soak by hand (ADR-537: 6,599
// invoices, pay p50 10 ms, p95 17 ms, worst 25 ms on day 30 of 30); this is
// that soak in the repository, run apart from make sim (`make sim-soak`).
//
//   node build/dev/sim/soak.mjs [--days 30] [--bills 220] [--seed n] [--bin <mez-sim>]
//                               [--dir <new folder>] [--keep] [--notes] [--printers 127.0.N]
//
// --days     trading days (default 30), from Monday 16 November 2026
// --bills    bills a day (default 220), spread over 08:00 to 22:00 as a cafe's are
// --seed     the generator's seed (default 20261201), so a run repeats
// --dir      make the venue there (kept); by default a new temp folder,
//            removed after a run that is as known and kept after one that is not
// --keep     keep the temp folder after a clean run too
// --notes    say each day's line as it closes (they are in logs/soak.json either way)
// --printers the stand-in printers' loopback set (default 127.0.0)
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { parseArgs } from "node:util";
import { pathToFileURL } from "node:url";
import { save, Actor, INR, finding, findings, eq, expectStatus, setClock, log, venueNow, billDay, options } from "./lib.mjs";
import { Till, Books, checkZ, allocate, M } from "./pos.mjs";
import { trader } from "./trade.mjs";
import { makeVenue, printerAddresses, DEFAULT_BIN } from "./venue.mjs";
import { DB_FILE, readLive, holdDatabase } from "./dbcheck.mjs";
import { lockedLines } from "./server.mjs";
import { readKnown, compare, report } from "./known.mjs";
import { Stream, HEARD_WITHIN_MS } from "./stream.mjs";

export const FIRST_DAY = "2026-11-16";
export const DEFAULTS = { days: 30, bills: 220, seed: 20261201 };

// How a day's bills fall over its hours, 08:00 to 21:00 (each the hour that
// starts then): a morning's coffee, lunch, a slow afternoon, the evening.
export const HOUR_WEIGHTS = { 8: 7, 9: 9, 10: 7, 11: 6, 12: 9, 13: 10, 14: 7, 15: 5, 16: 5, 17: 6, 18: 8, 19: 9, 20: 8, 21: 4 };

// dayPlan spreads bills over the hours by their weights, as money.Allocate
// shares a discount: every bill in some hour, none lost to rounding.
export function dayPlan(bills, weights = HOUR_WEIGHTS) {
  if (!Number.isInteger(bills) || bills < 0) throw new Error(`a day's bills are a whole number, not ${bills}`);
  const hours = Object.keys(weights).map(Number).sort((a, b) => a - b);
  const parts = allocate(bills, hours.map((h) => weights[h]));
  return hours.map((hour, i) => ({ hour, bills: parts[i] }));
}

// HEARD_ROUTE names, among the requests by day, a pay heard on the stream:
// from when it was sent to when the device on the stream heard it.
export const HEARD_ROUTE = "STREAM a pay, heard";

// isPay is a request that takes a payment: what the audit timed.
export const isPay = (x) => x.method === "POST" && /^\/api\/v1\/orders\/[^/?]+\/payments$/.test(x.path);

// latency is the count, p50, p95 and worst of the times, in ms, by nearest
// rank (the p95 of twenty times is the nineteenth): a figure a person can
// find among the times.
export function latency(ms) {
  if (!ms.length) return { count: 0, p50: null, p95: null, max: null };
  const s = [...ms].sort((a, b) => a - b);
  const at = (p) => s[Math.max(0, Math.ceil((p / 100) * s.length) - 1)];
  return { count: s.length, p50: at(50), p95: at(95), max: s[s.length - 1] };
}

// route names a request as its kind: an order's id as "ord", a part of the
// path that is a number as N.
export const route = (x) => `${x.method} ${x.path.split("?")[0].replace(/ord_\w+/g, "ord").replace(/\/\d+(?=\/|$)/g, "/N")}`;

// slowest is the routes with the highest p95 among the requests, at most n.
export function slowest(entries, n = 5) {
  const by = new Map();
  for (const x of entries) { const k = route(x); if (!by.has(k)) by.set(k, []); by.get(k).push(x.ms); }
  return [...by].map(([r, ms]) => ({ route: r, ...latency(ms) })).sort((a, b) => b.p95 - a.p95 || b.count - a.count).slice(0, n);
}

// slower says whether payments got slower over the run: the p95 of the
// last days' payments is over twice the first days', and over a floor no
// cafe notices (a PC's scheduler alone moves a few ms). Null when it did not.
export function slower(days, { span = 5, floorMs = 50 } = {}) {
  if (days.length < 2 * span) return null;
  const p95 = (ds) => latency(ds.flatMap((d) => d.payMs)).p95;
  const first = p95(days.slice(0, span)), last = p95(days.slice(-span));
  if (first === null || last === null || last <= floorMs || last <= 2 * first) return null;
  return { first, last };
}

// uneven is each rate at which a credit note's CGST is not its SGST (or
// UTGST): the audit's EC-2, mended in Phase 20 Task 3. [] when none.
export function uneven(components = []) {
  const out = [];
  for (const rate of new Set(components.map((c) => c.rate))) {
    const at = components.filter((c) => c.rate === rate);
    const c = at.find((x) => x.name === "CGST"), s = at.find((x) => x.name === "SGST" || x.name === "UTGST");
    if (c && s && (M(c.amount) !== M(s.amount) || M(c.taxable) !== M(s.taxable))) out.push({ rate, cgst: M(c.amount), sgst: M(s.amount) });
  }
  return out;
}

// addDays is the date n days after an ISO date.
export const addDays = (iso, n) => new Date(Date.parse(iso + "T00:00:00Z") + n * 86400e3).toISOString().slice(0, 10);
const hh = (h) => String(h).padStart(2, "0");
const fileSize = (f) => (fs.existsSync(f) ? fs.statSync(f).size : 0);
const mb = (b) => (b / 1048576).toFixed(1);

// heardAfter is how long after a till's pay a device on the stream heard
// it, from when the first pay taken was sent (Task 61, ADR-709); null for
// a sale with no pay taken (a bill of nothing) and on a stream given up
// for dead (its own finding), and a finding for a pay never heard.
export async function heardAfter(stream, asked, o, date) {
  const pay = asked.find((x) => isPay(x) && x.status < 300 && x.path.includes(`/${o.id}/`));
  if (!pay || stream.dead) return null;
  const at = await stream.heard.when(o.id);
  if (at === null) {
    if (!stream.dead) finding("STREAM-UNHEARD", "P1", `${date}: the pay on ${o.id} was not heard on the stream in ${HEARD_WITHIN_MS / 1000}s`);
    return null;
  }
  return Math.max(0, Math.round(at - pay.at));
}

// soak trades the venue the client is pointed at (running), day after day.
// stream is a device held on the venue's live stream (stream.mjs): each
// pay's time to reach it is timed by day; none is timed without it.
export async function soak({ days = DEFAULTS.days, bills = DEFAULTS.bills, seed = DEFAULTS.seed, dir, notes = false, stream } = {}) {
  const seenBefore = findings.length;
  const say = (s) => { if (notes) console.log("   " + s); };
  const B = new Books(() => billDay(venueNow().toISOString()));
  const A = {};
  const signIn = async () => {
    for (const [n, d] of [["meera", "till"], ["arjun", "till"], ["anna", "till"], ["kabir", "tablet"], ["lakshmi", "tablet"]]) A[n] = await new Actor(n, d).signIn();
    // The till on the stream hears the venue's orders with someone signed
    // in on it (ADR-725): Meera, named again with each new session.
    await stream?.signIn(A.meera.token);
  };
  const T = trader({ A, B, seed });
  const data = path.join(dir, "venue");
  const plan = dayPlan(bills);
  const out = [], requests = [];

  for (let d = 0; d < days; d++) {
    const date = addDays(FIRST_DAY, d), at = log.length, t0 = performance.now();
    await setClock(`${date} 07:55`); await signIn();
    const opened = await A.meera.post("/api/v1/shift/open", { total: INR(200000) });
    if (opened.status !== 201) throw new Error(`opening ${date}'s shift: ${opened.status} ${JSON.stringify(opened.json)}`);
    B.startShift(opened.json.id, 200000);
    eq(opened.json.trading_day, date, "TRADING-DAY", "P1", `the shift opened on ${date}: its trading day`);

    const sold = [], heardMs = [];
    for (const { hour, bills: n } of plan) {
      await setClock(`${date} ${hh(hour)}:00`);
      if (hour === 15) await signIn(); // a staff session lasts twelve hours of the venue's clock
      for (let i = 0; i < n; i++) {
        const from = log.length;
        sold.push(await T.sale());
        // How long the pay took to reach the till on the stream, a screen
        // that updates by it (Task 61, ADR-709).
        if (stream) { const ms = await heardAfter(stream, log.slice(from), sold.at(-1), date); if (ms !== null) heardMs.push(ms); }
        // The till's Orders screen, open beside the sales (it reads its
        // list again on every order event), sampled every tenth sale, so
        // its time is seen by day (Task 60, ADR-708).
        if (sold.length % 10 === 0) expectStatus(await A.anna.get("/api/v1/orders/today"), 200, null, "ORDERS-TODAY", "P1", `${date}: the till's orders list`);
      }
      // The back office's Needs attention, which its dashboard reads once a minute: once an hour here.
      expectStatus(await A.arjun.get("/api/v1/orders/waiting"), 200, null, "ORDERS-WAITING", "P2", `${date}: the orders waiting too long`);
    }

    // A few credit notes on the day's bills, by amount, given back against
    // what was paid: about one in a hundred bills.
    await setClock(`${date} 21:45`);
    const credits = Math.max(1, Math.round(bills / 100));
    const worth = sold.filter((o) => M(o.totals.total) >= 4000);
    for (let i = 0; i < credits && worth.length; i++) {
      const o = worth.splice(Math.floor(T.rnd() * worth.length), 1)[0];
      const cn = await new Till(A.meera, B).creditNote(o, "arjun", { amount: INR(Math.min(10000, Math.floor(M(o.totals.total) / 4))) }, null, "soak: the guest was not happy");
      if (cn.failed) { finding("SOAK-CREDIT", "P1", `${date}: a credit note on ${o.invoices?.[0]?.invoice_no} refused: ${cn.failed.status} ${cn.failed.code} ${cn.failed.json?.error?.message}`); continue; }
      for (const u of uneven(cn.preview.components)) finding("CN-SPLIT", "P1", `${date}: the credit note on ${o.invoices?.[0]?.invoice_no} has CGST ${u.cgst} and SGST ${u.sgst} at ${u.rate}`);
    }

    // The close: the drawer counted as expected, the day closed, its Z-report held to the books.
    await setClock(`${date} 22:30`);
    const id = B.shift.id, L = B.shift;
    let r = await A.meera.post(`/api/v1/shift/${id}/count`, { total: INR(L.expectedCash) });
    if (!expectStatus(r, 200, null, "COUNT", "P0", `counting ${date}'s drawer`)) throw new Error(`${date}'s drawer could not be counted`);
    eq(M(r.json.reconciliation.expected), L.expectedCash, "DRAWER", "P0", `${date}: the drawer's expected cash`);
    if (r.json.reconciliation.reason_required) await A.meera.post(`/api/v1/shift/${id}/reason`, { reason: "small change" });
    const tc = performance.now();
    r = await A.arjun.post(`/api/v1/shift/${id}/close`);
    const closeMs = Math.round(performance.now() - tc);
    if (!expectStatus(r, 200, null, "CLOSE", "P0", `closing ${date}`)) throw new Error(`${date} could not be closed`);
    eq(r.json.z_report, d + 1, "Z-NO", "P1", `${date}'s Z-report number`);
    const z = (await A.arjun.get(`/api/v1/shift/${id}/z-report`)).json;
    checkZ(z, L, `Z-report ${z.number} (${date})`);
    B.shift = null;

    const asked = log.slice(at);
    stream?.heard.forget();
    const day = {
      day: date, bills: L.sales.bills, credits: L.credits.count, requests: asked.length,
      payMs: asked.filter(isPay).map((x) => x.ms), heardMs, errors: asked.filter((x) => x.status >= 500).length, closeMs, slowest: slowest(asked),
      db: fileSize(path.join(data, DB_FILE)), wal: fileSize(path.join(data, DB_FILE + "-wal")), seconds: Math.round((performance.now() - t0) / 100) / 10,
    };
    out.push(day);
    for (const x of asked) requests.push({ day: date, route: route(x), status: x.status, ms: x.ms });
    for (const ms of heardMs) requests.push({ day: date, route: HEARD_ROUTE, status: 200, ms });
    const p = latency(day.payMs), h = latency(heardMs);
    say(`${date}: ${day.bills} bills, ${day.credits} credit notes; pay p50 ${p.p50} p95 ${p.p95} worst ${p.max} ms; heard on the stream p50 ${h.p50} p95 ${h.p95} ms; close ${closeMs} ms; database ${mb(day.db)} MB, WAL ${mb(day.wal)} MB; ${day.seconds}s`);
  }

  // Every answer of 500 or more is a finding, with where it was.
  const broke = log.filter((x) => x.status >= 500);
  if (broke.length) finding("SOAK-5XX", "P1", `${broke.length} answers of 500 or more, the first ${broke.slice(0, 3).map((x) => `${x.method} ${x.path.replace(/ord_\w+/g, "ord")} ${x.status}`).join("; ")}`);
  const later = slower(out);
  if (later) finding("SOAK-SLOWER", "P2", `payments got slower: p95 ${later.first} ms over the first five days, ${later.last} ms over the last five`);

  const range = await readRange(A, B, out, say, data);
  save();
  return { days: out, range, requests, findings: findings.slice(seenBefore) };
}

// readRange waits for the closed days to be summed behind the closes
// (ADR-567), then reads each day's sales report, the whole run by day, week
// and month, and the items report, holding each to the books and timing it.
async function readRange(A, B, days, say, data) {
  await setClock(`${addDays(days[days.length - 1].day, 1)} 09:00`); A.arjun = await new Actor("arjun", "till").signIn();
  const from = days[0].day, to = days[days.length - 1].day;
  const file = path.join(data, DB_FILE);
  const want = days.slice(0, -1).map((d) => d.day);
  let stored = [], read = false, failed;
  for (const until = Date.now() + 60000; ;) {
    let rows;
    try { rows = readLive(file, "SELECT trading_day FROM report_days ORDER BY trading_day"); } catch (e) { rows = undefined; failed = e; } // busy a moment: read again
    if (rows === null) break; // no node:sqlite: the reports are read live or stored, as they are
    if (rows) { stored = rows.map((r) => r.trading_day); read = true; }
    if (want.every((d) => stored.includes(d)) || Date.now() > until) break;
    await new Promise((r) => setTimeout(r, 250));
  }
  const missing = want.filter((d) => !stored.includes(d));
  if (!read && failed) finding("REPORT-DAYS", "P2", `the stored days could not be read for a minute: ${failed.message}`);
  else if (read && missing.length) finding("REPORT-DAYS", "P2", `${missing.length} closed days were not summed behind the closes within a minute: ${missing.slice(0, 5).join(", ")}`);

  const timed = async (url) => { const t0 = performance.now(); const r = await A.arjun.get(url); return { r, ms: Math.round(performance.now() - t0) }; };
  const byDay = [];
  for (const [day, L] of B.days) {
    const { r, ms } = await timed(`/api/v1/reports/sales?from=${day}&to=${day}`);
    if (expectStatus(r, 200, null, "REPORT", "P0", `the sales report for ${day}`)) checkZ(r.json.totals, L, `sales report ${day}`);
    byDay.push(ms);
  }
  const range = { from, to, stored: stored.length, eachDay: latency(byDay) };
  for (const every of ["day", "week", "month"]) {
    const { r, ms } = await timed(`/api/v1/reports/sales?from=${from}&to=${to}&every=${every}`);
    range[every] = ms;
    if (!expectStatus(r, 200, null, "REPORT", "P0", `the sales report ${from} to ${to} by ${every}`)) continue;
    checkZ(r.json.totals, B.all, `sales report ${from}..${to} by ${every}`);
    const bills = r.json.series.reduce((s, p) => s + p.sales.bills, 0), total = r.json.series.reduce((s, p) => s + M(p.sales.total), 0);
    eq(bills, B.all.sales.bills, "REPORT-SERIES", "P0", `by ${every}: the periods' bills add up to the run's`);
    eq(total, B.all.sales.total, "REPORT-SERIES", "P0", `by ${every}: the periods' totals add up to the run's`);
  }
  const items = await timed(`/api/v1/reports/items?from=${from}&to=${to}`);
  expectStatus(items.r, 200, null, "REPORT", "P1", `the items report ${from} to ${to}`);
  range.items = items.ms;
  // A year's report is under two seconds (ADR-563); a month's is well under it.
  for (const [what, ms] of [["the sales report by day", range.day], ["by week", range.week], ["by month", range.month], ["the items report", range.items]]) {
    if (ms > 2000) finding("SOAK-REPORT-SLOW", "P2", `${what} over ${days.length} days took ${ms} ms`);
  }
  say(`reports: ${range.stored} days stored; a day's alone p95 ${range.eachDay.p95} ms; ${from} to ${to} by day ${range.day} ms, week ${range.week} ms, month ${range.month} ms; items ${range.items} ms`);
  return range;
}

// heldCounts holds the stopped venue's database counts to the books: every
// bill the soak was told was invoiced, every credit note, every day's
// Z-report, no more and no fewer. [] when they agree.
export function heldCounts(counts, { bills, credits, days }) {
  const off = [];
  if (counts.invoices !== bills) off.push(`${counts.invoices} invoices where the soak was told of ${bills}`);
  if (counts.credit_notes !== credits) off.push(`${counts.credit_notes} credit notes where the soak issued ${credits}`);
  if (counts.z_reports !== days) off.push(`${counts.z_reports} Z-reports where the soak closed ${days} days`);
  return off;
}


// Run by hand, or by make sim-soak.
if (import.meta.url === pathToFileURL(process.argv[1] || "").href) {
  const usage = "Options: --days <n> --bills <n> --seed <n> --bin <mez-sim> --dir <new folder> --keep --notes --printers 127.0.N";
  let opt;
  try {
    ({ values: opt } = parseArgs({ options: {
      days: { type: "string" }, bills: { type: "string" }, seed: { type: "string" }, bin: { type: "string" },
      dir: { type: "string" }, keep: { type: "boolean" }, notes: { type: "boolean" }, printers: { type: "string" },
    } }));
  } catch (e) { console.error(`soak.mjs: ${e.message}. ${usage}`); process.exit(2); }
  const whole = (v, d, name) => { if (v === undefined) return d; if (!/^\d+$/.test(v) || Number(v) < 1) { console.error(`soak.mjs: --${name} is a whole number above 0, not ${v}`); process.exit(2); } return Number(v); };
  const days = whole(opt.days, DEFAULTS.days, "days"), bills = whole(opt.bills, DEFAULTS.bills, "bills"), seed = whole(opt.seed, DEFAULTS.seed, "seed");
  const bin = path.resolve(opt.bin || DEFAULT_BIN);
  if (!fs.existsSync(bin)) { console.error(`soak.mjs: no sim binary at ${bin}: run \`make sim-build\`, or pass --bin`); process.exit(2); }
  try { printerAddresses(opt.printers); } catch (e) { console.error(`soak.mjs: ${e.message}`); process.exit(2); }
  let known;
  try { known = readKnown(); } catch (e) { console.error(`soak.mjs: ${e.message}`); process.exit(2); }
  options.echo = false; // findings are said at the end, with the verdict
  const dir = path.resolve(opt.dir || fs.mkdtempSync(path.join(os.tmpdir(), "mez-soak-")));
  let venue, stream, result, broke, db, madeWith = 0;
  process.on("SIGINT", async () => { stream?.close(); if (venue) await venue.stop(); console.log(`\nStopped. The venue is in ${dir}`); process.exit(130); });
  const t0 = performance.now();
  try {
    console.log(`== making the venue in ${dir}`);
    venue = await makeVenue({ dir, bin, printers: opt.printers, quiet: true });
    madeWith = venue.findings.length;
    // The till on the venue's live stream all through, as a till's screens
    // are (Task 61): no soak held a device on it before.
    stream = await new Stream("till").open();
    console.log(`== ${days} days of ${bills} bills, from ${FIRST_DAY}, the till on the stream`);
    result = await soak({ days, bills, seed, dir, notes: opt.notes, stream });
  } catch (e) {
    broke = e;
  } finally {
    stream?.close();
    if (venue) { await venue.stop(); venue = undefined; }
  }
  if (result) {
    db = holdDatabase(path.join(dir, "venue"), "after the soak");
    if (db.check) for (const off of heldCounts(db.check.counts, { bills: result.days.reduce((s, d) => s + d.bills, 0), credits: result.days.reduce((s, d) => s + d.credits, 0), days: result.days.length })) finding("SOAK-COUNT", "P0", `the database after the soak has ${off}`);
    const serverLog = path.join(dir, "logs", "server.log");
    const locked = fs.existsSync(serverLog) ? lockedLines(fs.readFileSync(serverLog, "utf8")) : [];
    if (locked.length) finding("SOAK-LOCKED", "P1", `the server's log says the database was locked ${locked.length} times, the first: ${locked[0].slice(0, 200)}`);
  }
  // The venue's own findings came first, as it was made; the rest are the soak's.
  const found = findings.map((f, i) => ({ ...f, stage: i < madeWith ? "venue" : "soak" }));
  const verdict = compare({ found, known, ran: ["venue", "soak"] });
  const clean = !broke && verdict.clean;
  const secs = Math.round((performance.now() - t0) / 1000);
  if (result) {
    const all = latency(result.days.flatMap((d) => d.payMs)), last = latency(result.days[result.days.length - 1].payMs), first = latency(result.days[0].payMs);
    const last1 = result.days[result.days.length - 1];
    console.log(`\n==== the soak: ${Math.floor(secs / 60)}m ${String(secs % 60).padStart(2, "0")}s, ${result.days.length} days, ${result.days.reduce((s, d) => s + d.bills, 0)} bills, ${result.days.reduce((s, d) => s + d.requests, 0)} requests`);
    console.log(`   pay: p50 ${all.p50} p95 ${all.p95} worst ${all.max} ms over the run; day 1 p95 ${first.p95} ms, day ${result.days.length} p50 ${last.p50} p95 ${last.p95} worst ${last.max} ms (the audit: p50 10, p95 17, worst 25 on day 30)`);
    const heard1 = latency(result.days[0].heardMs), heardN = latency(last1.heardMs);
    console.log(`   a pay heard on the stream: day 1 p50 ${heard1.p50} p95 ${heard1.p95} ms, day ${result.days.length} p50 ${heardN.p50} p95 ${heardN.p95} worst ${heardN.max} ms, from when it was sent; ${stream?.drops ?? 0} drops`);
    console.log(`   the database ${mb(last1.db)} MB, its WAL ${mb(last1.wal)} MB at the last close (the WAL's largest ${mb(Math.max(...result.days.map((d) => d.wal)))} MB); ${db?.said || ""}`);
    console.log(`   reports over the run: by day ${result.range.day} ms, by week ${result.range.week} ms, by month ${result.range.month} ms, items ${result.range.items} ms`);
    // Every request, its day and what it took: what a measurement of the server's latency reads (ADR-562).
    fs.writeFileSync(path.join(dir, "logs", "requests.json"), JSON.stringify(result.requests));
    fs.writeFileSync(path.join(dir, "logs", "soak.json"), JSON.stringify({ days: result.days.map(({ payMs, heardMs, ...d }) => ({ ...d, pay: latency(payMs), heard: latency(heardMs) })), pay: all, range: result.range, seconds: secs, findings: found }, null, 1));
  }
  report(verdict);
  if (broke) console.log(`\nTHE SOAK STOPPED: ${broke.stack || broke}`);
  if (clean && !opt.dir && !opt.keep) {
    try { fs.rmSync(dir, { recursive: true, force: true, maxRetries: 10, retryDelay: 200 }); console.log("\nAs known. The venue's folder is removed (--keep keeps it)."); }
    catch (e) { console.log(`\nAs known. The venue's folder ${dir} could not be removed (${e.code || e.message}); remove it by hand.`); }
  } else {
    console.log(`\n${clean ? "As known." : "NOT AS KNOWN."} The venue, its prints and its logs are in ${dir}`);
  }
  process.exitCode = clean ? 0 : 1;
}
