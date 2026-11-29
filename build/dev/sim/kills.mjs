// The kills (Phase 20 Task 41a): four sellers, each at a table of its own,
// sell while the sim binary is killed hard by its own process id at moments
// drawn from a seeded generator, and started again, many times. The audit
// did this by hand (ADR-537: 26 hard kills under four sellers, 2,916 orders,
// the database sound every time, 7 of 7,304 print jobs printed twice); this
// is it in the repository, run apart from make sim (`make sim-kills`).
//
// A seller sends each request with an idempotency key of its own, and one
// the kill left with no answer goes again with the same key once the server
// is back, as the till does: the server either answers it as it did before
// the kill or does it now, never twice. The simulation's books take only
// the answers it was given, so the shift's Z-report at the end holds that
// nothing was lost and nothing taken twice. After each kill, with the
// server down, the database's own checks run on a copy (dbcheck.mjs), and
// every order and invoice a seller was told of must be in it. At the end
// every print job is done, and the stand-in printers' paper is read: a job
// printed twice must say REPEAT on every copy after its first (ADR-591).
//
//   node build/dev/sim/kills.mjs [--kills 30] [--seed n] [--bin <mez-sim>] [--dir <new folder>]
//                                [--keep] [--notes] [--printers 127.0.N]
import crypto from "node:crypto";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { parseArgs } from "node:util";
import { pathToFileURL } from "node:url";
import { state, save, setBase, Actor, INR, money, finding, findings, eq, expectStatus, setClock, venueNow, billDay, options, sleep } from "./lib.mjs";
import { Books, audit, checkZ, item, mods, M } from "./pos.mjs";
import { rng, choicesFor } from "./trade.mjs";
import { makeVenue, printerAddresses, DEFAULT_BIN } from "./venue.mjs";
import { start, freePort, lockedLines, crashLines } from "./server.mjs";
import { DB_FILE, readLive, readCopy, checkVenue, holdDatabase, sqliteMissing } from "./dbcheck.mjs";
import { readKnown, compare, report } from "./known.mjs";

export const DEFAULTS = { kills: 30, seed: 20261202 };
// The sellers: two at the till, two on the waiter's tablet, a table each.
export const SELLERS = [["meera", "till", "T1"], ["anna", "till", "T2"], ["kabir", "tablet", "T3"], ["lakshmi", "tablet", "T4"]];
// How long the sellers sell between kills, in ms: long enough for a few
// sales, short enough that a kill often lands mid-request.
export const SELLING_MS = [300, 3000];

// A gate the sellers pass before each request: shut while the server is
// down, so none of them asks a server that is not there. Ended, with why,
// when the server will not be back: everyone waiting and everyone after is
// turned away with it, so a run that cannot go on stops and does not hang.
export class Gate {
  constructor() { this.open = true; this.waiting = []; this.ended = null; }
  shut() { this.open = false; }
  release() { this.open = true; for (const w of this.waiting.splice(0)) w.go(); }
  end(why) { this.ended = why; for (const w of this.waiting.splice(0)) w.stop(why); }
  pass() {
    if (this.ended) return Promise.reject(this.ended);
    return this.open ? Promise.resolve() : new Promise((go, stop) => this.waiting.push({ go, stop }));
  }
}

// Refused is an answer a seller did not expect: a finding, and that seller stops.
class Refused extends Error {}

// call sends one request with a key of its own and, while no answer comes,
// sends it again with the same key once the gate opens.
export async function call(actor, method, p, body, { gate, stats, triesMax = 300 }) {
  const key = crypto.randomUUID();
  for (let tries = 0; ; tries++) {
    await gate.pass();
    try {
      const r = await actor.req(method, p, body, { key });
      if (tries) stats.answeredAgain++;
      if (r.status >= 500) stats.errors.push(`${method} ${p.replace(/ord_\w+/g, "ord")} ${r.status} ${r.code || ""}`);
      return r;
    } catch (e) {
      stats.unanswered++;
      if (tries >= triesMax) throw new Error(`${method} ${p}: no answer after ${tries + 1} tries (${e.message})`);
      await sleep(100);
    }
  }
}

// lost is what the database lacks of what the sellers were told: rows is
// the orders' ids and the invoices' numbers with their orders, read from it.
export function lost(told, rows) {
  const orders = new Set(rows.orders.map((r) => r.ord)), invoices = new Map(rows.invoices.map((r) => [r.no, r.ord]));
  const out = [];
  for (const o of told.orders) if (!orders.has(o)) out.push(`order ${o}, which a seller was told was opened, is not there`);
  for (const [no, o] of told.invoices) {
    if (!invoices.has(no)) out.push(`invoice ${no} on ${o}, which a seller was told was issued, is not there`);
    else if (invoices.get(no) !== o) out.push(`invoice ${no} is on ${invoices.get(no)}, where a seller was told it was issued on ${o}`);
  }
  return out;
}

// toldRows reads from a copy of the stopped venue's database what lost holds
// the sellers' word to: every order's id, every invoice's number and order.
const toldRows = (data) => ({
  orders: readCopy(data, "SELECT public_id AS ord FROM orders"),
  invoices: readCopy(data, "SELECT i.invoice_no AS no, o.public_id AS ord FROM invoices i JOIN orders o ON o.id = i.order_id"),
});

// The banner a job that may have printed is headed with (ADR-591), and the
// late line a ticket printed two minutes after it was sent carries: "LATE:
// SENT 15:15, PRINTED 15:21", which on a narrow roll with the day in it
// ("SENT 22 NOV 23:50") wraps, its printed time on a line of its own.
const BANNER = new Set(["REPEAT", "MAY HAVE PRINTED ALREADY", "MAKE IT ONCE"]);
const LATE = /^LATE: SENT\b/;
const LATE_WRAPPED = /^PRINTED \d{1,2}:\d{2}$/;

// paper reads one printed copy: its text without the banner or the late
// line, whether it was headed REPEAT, and whether it holds anything but a
// command (a drawer's kick alone prints nothing, and every one reads alike).
export function paper(text) {
  const lines = text.replace(/\r\n/g, "\n").split("\n").map((l) => l.trimEnd());
  const marked = lines.some((l) => l.trim() === "REPEAT");
  const kept = [];
  for (let i = 0; i < lines.length; i++) {
    const l = lines[i].trim();
    if (BANNER.has(l)) continue;
    if (LATE.test(l)) { if (!/PRINTED/.test(l) && LATE_WRAPPED.test((lines[i + 1] || "").trim())) i++; continue; }
    kept.push(lines[i]);
  }
  return { body: kept.join("\n").trim(), marked, content: kept.some((l) => l.trim() && !/^\[\[.*\]\]$/.test(l.trim())) };
}

// repeats reads one printer's copies, in the order they printed ({n, text}):
// each job is the copies of one text, with any copy cut short (its text the
// start of one job's, or of jobs that are each the start of the next) put
// with it. Every copy after a job's first must be headed REPEAT; one that is
// not is an unmarked repeat. A cut copy that could be the start of several
// jobs is counted, and put with none.
export function repeats(copies) {
  const read = copies.map((c) => ({ n: c.n, ...paper(c.text) })).filter((c) => c.content);
  const byBody = new Map();
  for (const c of read) { if (!byBody.has(c.body)) byBody.set(c.body, []); byBody.get(c.body).push(c); }
  const bodies = [...byBody.keys()];
  const into = new Map(); // a cut body -> the body of the job it is the start of
  let unplaced = 0;
  for (const b of bodies) {
    const longer = bodies.filter((x) => x !== b && x.startsWith(b)).sort((x, y) => y.length - x.length);
    if (!longer.length) continue;
    if (longer.every((x) => longer[0].startsWith(x))) into.set(b, longer[0]);
    else unplaced += byBody.get(b).length;
  }
  const jobs = new Map();
  for (const [b, cs] of byBody) {
    if (into.has(b) || bodies.some((x) => x !== b && x.startsWith(b))) continue; // a cut copy, placed or not
    jobs.set(b, [...cs]);
  }
  for (const [b, to] of into) jobs.get(to).push(...byBody.get(b));
  let twice = 0, marked = 0, cut = 0;
  const unmarked = [];
  for (const [b, cs] of jobs) {
    cs.sort((x, y) => x.n - y.n);
    if (cs.length > 1) twice++;
    marked += cs.filter((c) => c.marked).length;
    cut += cs.filter((c) => c.body !== b).length;
    const bad = cs.slice(1).filter((c) => !c.marked);
    // named by its first line of print, not a command such as the drawer's kick
    const first = b.split("\n").map((l) => l.trim()).find((l) => l && !/^\[\[.*\]\]$/.test(l)) || "";
    if (bad.length) unmarked.push({ first, copies: cs.map((c) => c.n), unmarked: bad.map((c) => c.n) });
  }
  return { copies: read.length, jobs: jobs.size, twice, marked, cut, unplaced, unmarked };
}

// readPrinter is a stand-in printer's copies, as it kept them (printers.mjs).
export function readPrinter(dir) {
  return fs.readdirSync(dir).filter((f) => /^\d+\.txt$/.test(f)).map((f) => ({ n: Number(f.slice(0, -4)), text: fs.readFileSync(path.join(dir, f), "utf8") })).sort((a, b) => a.n - b.n);
}

// printedSoFar is the number of the last copy any stand-in printer under
// prints has kept: they number their copies in one series (printers.mjs).
export function printedSoFar(prints) {
  if (!fs.existsSync(prints)) return 0;
  const dirs = fs.readdirSync(prints, { withFileTypes: true }).filter((d) => d.isDirectory());
  return Math.max(0, ...dirs.flatMap((d) => readPrinter(path.join(prints, d.name)).map((c) => c.n)));
}

// kills runs the sellers and the killer on the venue the client is pointed
// at. live.server is its server, the one started after each kill put in its
// place, so a caller whose run stops part way still stops the right one.
// It returns what each kill saw.
export async function kills({ kills: count = DEFAULTS.kills, seed = DEFAULTS.seed, dir, bin, live, notes = false }) {
  const say = (s) => { if (notes) console.log("   " + s); };
  const data = path.join(dir, "venue");
  // What the venue printed as it was made is not the kills' to read.
  const printedBefore = printedSoFar(path.join(dir, "prints"));
  const rnd = rng(seed);
  const gate = new Gate(), stats = { unanswered: 0, answeredAgain: 0, errors: [] };
  const told = { orders: new Set(), invoices: new Map() };
  const B = new Books(() => billDay(venueNow().toISOString()));
  const run = { stopping: false };

  await setClock("2026-11-16 11:00");
  const A = {};
  for (const [name, device] of [...SELLERS.map(([n, d]) => [n, d]), ["arjun", "till"]]) A[name] = await new Actor(name, device).signIn();
  const opened = await A.meera.post("/api/v1/shift/open", { total: INR(200000) });
  if (opened.status !== 201) throw new Error(`opening the shift: ${opened.status} ${JSON.stringify(opened.json)}`);
  B.startShift(opened.json.id, 200000);

  const names = Object.keys(state.menu.items);
  const sellers = SELLERS.map(([name, , table], i) => ({ a: A[name], name, table, rnd: rng(seed + i + 1), sold: 0 }));
  const ask = (s, method, p, body) => call(s.a, method, p, body, { gate, stats });
  const want = (r, what) => { if (r.status >= 300) throw new Refused(`${what}: ${r.status} ${r.code || ""} ${r.json?.error?.message || ""}`.trim()); return r.json; };
  const invoiced = (r) => {
    if (!r.json?.events?.some((e) => e.type === "invoice.issued")) return false;
    const o = r.json.order; B.invoice(o);
    told.invoices.set(o.invoices[o.invoices.length - 1].invoice_no, o.id);
    return true;
  };

  async function sale(s) {
    const pick = (xs) => xs[Math.floor(s.rnd() * xs.length)];
    const where = `${s.name} at ${s.table}`;
    let o = want(await ask(s, "POST", "/api/v1/orders", { channel: "counter", covers: 2, table_id: state.tables[s.table] }), `${where}: opening an order`).order;
    told.orders.add(o.id);
    for (let i = 0, n = 1 + Math.floor(s.rnd() * 3); i < n; i++) {
      const nm = pick(names), it = item(nm);
      o = want(await ask(s, "POST", `/api/v1/orders/${o.id}/lines`, { item_id: it.id, qty: 1 + Math.floor(s.rnd() * 2), course: it.course, modifiers: mods(choicesFor(nm, s.rnd)) }), `${where}: adding ${nm}`).order;
    }
    o = want(await ask(s, "POST", `/api/v1/orders/${o.id}/send`), `${where}: sending`).order;
    if (o.lines.some((l) => !l.sent)) o = want(await ask(s, "POST", `/api/v1/orders/${o.id}/courses/2/fire`), `${where}: firing the second course`).order;
    const method = pick(["cash", "cash", "card", "upi"]);
    const amount = method === "cash" ? M(o.totals.cash_due) : M(o.totals.total);
    const paid = await ask(s, "POST", `/api/v1/orders/${o.id}/payments`, { method, amount: money(amount) });
    o = want(paid, `${where}: paying ${amount} by ${method}`).order;
    B.payment(method, amount, 0);
    if (invoiced(paid) && method === "cash") B.addRounding(M(o.totals.rounding));
    audit(o, `${where}, paid`);
    if (o.status !== "closed") {
      const closed = await ask(s, "POST", `/api/v1/orders/${o.id}/close`);
      o = want(closed, `${where}: closing`).order;
      invoiced(closed);
    }
    eq(o.status, "closed", "KILL-OPEN", "P1", `${where}: the bill paid and closed`);
    const cleared = await ask(s, "POST", `/api/v1/floor/tables/${state.tables[s.table]}/clear`);
    if (cleared.status >= 300 && cleared.status !== 409) want(cleared, `${where}: clearing the table`);
    s.sold++;
  }
  const sell = async (s) => {
    while (!run.stopping) {
      try { await sale(s); } catch (e) {
        if (!(e instanceof Refused)) throw e;
        finding("KILL-REFUSED", "P1", e.message);
        return;
      }
    }
  };

  const restart = async (port) => {
    try { return await start({ bin, dir, port }); } catch (e) {
      if (e.exited === undefined) throw e;
      return start({ bin, dir, port: await freePort() }); // the port not let go of yet: another
    }
  };
  const selling = sellers.map(sell);
  const each = [];
  let failed;
  // A seller that stops with an error stops the run, the server left as it is.
  const stopped = Promise.all(selling.map((p) => p.catch((e) => { failed ||= e; run.stopping = true; })));
  for (let k = 1; k <= count && !failed; k++) {
    const after = SELLING_MS[0] + Math.floor(rnd() * (SELLING_MS[1] - SELLING_MS[0]));
    await sleep(after);
    gate.shut();
    const before = stats.unanswered, soldSoFar = sellers.reduce((n, s) => n + s.sold, 0);
    // A server that stopped by itself would pass for one this run killed.
    if (!live.server.running()) finding("KILL-CRASH", "P0", `before kill ${k} the server had already stopped by itself (exit ${live.server.exitCode()}): see logs/server.log`);
    await live.server.kill();
    const check = checkVenue(data);
    for (const p of check.problems) finding(p.id, p.sev, `after kill ${k}: ${p.text}`);
    for (const m of lost(told, toldRows(data))) finding("KILL-LOST", "P0", `after kill ${k}: ${m}`);
    const t0 = performance.now();
    try { live.server = await restart(live.server.port); } catch (e) {
      finding("KILL-RESTART", "P0", `after kill ${k} the server did not start again: ${e.message}`);
      failed = e;
      gate.end(e); // the sellers waiting at the gate are turned away, and the run stops
      break;
    }
    setBase(live.server.base);
    const restartMs = Math.round(performance.now() - t0);
    // The requests the kill left with no answer, as the sellers found them.
    const cut = stats.unanswered - before;
    gate.release();
    each.push({ kill: k, afterMs: after, unanswered: cut, restartMs, soldSoFar, orders: check.counts.orders, invoices: check.counts.invoices, printJobs: check.counts.print_jobs, sound: check.problems.length === 0 });
    say(`kill ${k}: after ${after} ms, ${cut} requests unanswered; ${check.counts.orders} orders, ${check.counts.invoices} invoices${check.problems.length ? `, ${check.problems.length} problems` : ", sound"}; back in ${restartMs} ms`);
  }
  if (!failed) await sleep(1500);
  run.stopping = true;
  await stopped;
  if (failed) throw failed;
  if (!live.server.running()) throw new Error(`the server stopped by itself after the last kill (exit ${live.server.exitCode()}): see logs/server.log`);

  // The close: the drawer counted as expected, the shift closed, its Z-report held to the books.
  const id = B.shift.id, L = B.shift;
  let r = await A.meera.post(`/api/v1/shift/${id}/count`, { total: INR(L.expectedCash) });
  if (expectStatus(r, 200, null, "COUNT", "P0", "counting the drawer after the kills")) {
    eq(M(r.json.reconciliation.expected), L.expectedCash, "DRAWER", "P0", "the drawer's expected cash after the kills");
    if (r.json.reconciliation.reason_required) await A.meera.post(`/api/v1/shift/${id}/reason`, { reason: "small change" });
    r = await A.arjun.post(`/api/v1/shift/${id}/close`);
    if (expectStatus(r, 200, null, "CLOSE", "P0", "closing the shift after the kills")) {
      const z = (await A.arjun.get(`/api/v1/shift/${id}/z-report`)).json;
      checkZ(z, L, `Z-report ${z.number}, after the kills`);
    }
  }

  // Every print job done, the Z-report's too: the queue sends what the kills left at once.
  const file = path.join(data, DB_FILE);
  let left = [];
  for (const until = Date.now() + 60000; ;) {
    left = readLive(file, "SELECT state, count(*) AS n FROM print_jobs WHERE state NOT IN ('done', 'cancelled') GROUP BY state");
    if (!left.length || Date.now() > until) break;
    await sleep(250);
  }
  if (left.length) finding("KILL-PRINT-LEFT", "P2", `a minute after the last kill, print jobs not printed: ${left.map((r) => `${r.n} ${r.state}`).join(", ")}`);
  if (stats.errors.length) finding("KILL-5XX", "P1", `${stats.errors.length} answers of 500 or more, the first ${stats.errors.slice(0, 3).join("; ")}`);
  // A run whose kills never cut a request has not tried what it is for: a
  // request sent again with its key, answered once.
  if (each.length && stats.answeredAgain === 0) finding("KILL-UNCUT", "P2", `none of the ${each.length} kills left a request unanswered: nothing was sent again`);
  for (const s of sellers) if (s.sold === 0) finding("KILL-IDLE", "P2", `${s.name} at ${s.table} sold nothing across the kills`);
  save();
  return { each, stats, told, printedBefore, sold: sellers.map((s) => ({ name: s.name, table: s.table, sold: s.sold })), invoices: L.sales.bills };
}

// Run by hand, or by make sim-kills.
if (import.meta.url === pathToFileURL(process.argv[1] || "").href) {
  const usage = "Options: --kills <n> --seed <n> --bin <mez-sim> --dir <new folder> --keep --notes --printers 127.0.N";
  let opt;
  try {
    ({ values: opt } = parseArgs({ options: {
      kills: { type: "string" }, seed: { type: "string" }, bin: { type: "string" }, dir: { type: "string" },
      keep: { type: "boolean" }, notes: { type: "boolean" }, printers: { type: "string" },
    } }));
  } catch (e) { console.error(`kills.mjs: ${e.message}. ${usage}`); process.exit(2); }
  const whole = (v, d, name) => { if (v === undefined) return d; if (!/^\d+$/.test(v) || Number(v) < 1) { console.error(`kills.mjs: --${name} is a whole number above 0, not ${v}`); process.exit(2); } return Number(v); };
  const count = whole(opt.kills, DEFAULTS.kills, "kills"), seed = whole(opt.seed, DEFAULTS.seed, "seed");
  if (sqliteMissing) { console.error(`kills.mjs: ${sqliteMissing}: the database is checked after every kill`); process.exit(2); }
  const bin = path.resolve(opt.bin || DEFAULT_BIN);
  if (!fs.existsSync(bin)) { console.error(`kills.mjs: no sim binary at ${bin}: run \`make sim-build\`, or pass --bin`); process.exit(2); }
  try { printerAddresses(opt.printers); } catch (e) { console.error(`kills.mjs: ${e.message}`); process.exit(2); }
  let known;
  try { known = readKnown(); } catch (e) { console.error(`kills.mjs: ${e.message}`); process.exit(2); }
  options.echo = false; // findings are said at the end, with the verdict
  const dir = path.resolve(opt.dir || fs.mkdtempSync(path.join(os.tmpdir(), "mez-kills-")));
  // The server serving now: the kills put each one they start in it.
  const live = { server: undefined };
  let venue, result, broke, madeWith = 0;
  const stopAll = async () => {
    if (live.server) { const s = live.server; live.server = undefined; await s.stop(); }
    if (venue) { const v = venue; venue = undefined; await v.printers.stop(); }
  };
  process.on("SIGINT", async () => { await stopAll(); console.log(`\nStopped. The venue is in ${dir}`); process.exit(130); });
  const t0 = performance.now();
  try {
    console.log(`== making the venue in ${dir}`);
    venue = await makeVenue({ dir, bin, printers: opt.printers, quiet: true });
    madeWith = venue.findings.length;
    live.server = venue.server;
    console.log(`== four sellers, ${count} hard kills`);
    result = await kills({ kills: count, seed, dir, bin, live, notes: opt.notes });
  } catch (e) {
    broke = e;
  } finally {
    try { await stopAll(); } catch (e) { broke ||= e; }
  }
  // What the server said as it went: a panic, or a database locked.
  const serverLog = path.join(dir, "logs", "server.log");
  if (fs.existsSync(serverLog)) {
    const text = fs.readFileSync(serverLog, "utf8"), crashed = crashLines(text), locked = lockedLines(text);
    if (crashed.length) finding("KILL-CRASH", "P0", `the server's log says it crashed ${crashed.length} times, the first: ${crashed[0].slice(0, 200)}`);
    if (locked.length) finding("KILL-LOCKED", "P1", `the server's log says the database was locked ${locked.length} times, the first: ${locked[0].slice(0, 200)}`);
  }
  let db, paperSaid = [];
  if (result) {
    db = holdDatabase(path.join(dir, "venue"), "after the kills");
    const data = path.join(dir, "venue");
    for (const m of lost(result.told, toldRows(data))) finding("KILL-LOST", "P0", `at the end: ${m}`);
    const maybe = readCopy(data, "SELECT count(*) AS n FROM print_jobs WHERE maybe_printed = 1")[0].n;
    const prints = path.join(dir, "prints");
    for (const p of fs.readdirSync(prints, { withFileTypes: true }).filter((d) => d.isDirectory())) {
      const r = repeats(readPrinter(path.join(prints, p.name)).filter((c) => c.n > result.printedBefore));
      paperSaid.push(`${p.name}: ${r.copies} copies of ${r.jobs} jobs, ${r.twice} printed more than once, ${r.marked} headed REPEAT, ${r.cut} cut short${r.unplaced ? `, ${r.unplaced} cut short of no one job` : ""}`);
      for (const u of r.unmarked) finding("KILL-REPRINT", "P2", `the ${p.name} printer printed "${u.first}" again with no REPEAT on it: copies ${u.copies.join(", ")}, unmarked ${u.unmarked.join(", ")}`);
    }
    paperSaid.push(`the queue put ${maybe} jobs back as maybe printed`);
  }
  const found = findings.map((f, i) => ({ ...f, stage: i < madeWith ? "venue" : "kills" }));
  const verdict = compare({ found, known, ran: ["venue", "kills"] });
  const clean = !broke && verdict.clean;
  const secs = Math.round((performance.now() - t0) / 1000);
  if (result) {
    const e = result.each, back = e.map((x) => x.restartMs).sort((a, b) => a - b);
    console.log(`\n==== the kills: ${Math.floor(secs / 60)}m ${String(secs % 60).padStart(2, "0")}s, ${e.length} kills, ${result.sold.reduce((n, s) => n + s.sold, 0)} sales (${result.sold.map((s) => `${s.name} ${s.sold}`).join(", ")}), ${result.invoices} invoices`);
    console.log(`   ${result.stats.unanswered} requests left with no answer by a kill, ${result.stats.answeredAgain} answered when sent again; sound after ${e.filter((x) => x.sound).length} of ${e.length} kills; back in ${back[Math.floor(back.length / 2)]} ms (worst ${back[back.length - 1]} ms)`);
    console.log(`   ${db?.said || ""}`);
    for (const s of paperSaid) console.log(`   ${s}`);
    fs.writeFileSync(path.join(dir, "logs", "kills.json"), JSON.stringify({ each: e, stats: { ...result.stats, errors: result.stats.errors.slice(0, 50) }, sold: result.sold, paper: paperSaid, seconds: secs, findings: found }, null, 1));
  }
  report(verdict);
  if (broke) console.log(`\nTHE KILLS STOPPED: ${broke.stack || broke}`);
  if (clean && !opt.dir && !opt.keep) {
    try { fs.rmSync(dir, { recursive: true, force: true, maxRetries: 10, retryDelay: 200 }); console.log("\nAs known. The venue's folder is removed (--keep keeps it)."); }
    catch (e) { console.log(`\nAs known. The venue's folder ${dir} could not be removed (${e.code || e.message}); remove it by hand.`); }
  } else {
    console.log(`\n${clean ? "As known." : "NOT AS KNOWN."} The venue, its prints and its logs are in ${dir}`);
  }
  process.exitCode = clean ? 0 : 1;
}
