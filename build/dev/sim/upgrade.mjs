// The upgrade a venue makes (the audit's upgrade.mjs, ADR-537, ADR-542): a
// venue made and traded on a release binary, then the sim build started on
// the same data mid-shift, with a table part paid, another's food at the
// kitchen and a sale half rung. Every bill must come to the same money after
// as before, the trading carry on where it stopped, and the shift close to
// the books. Then the way back: the release on the data this build migrated,
// and this build on a database a newer build migrated, which it should refuse
// (EO-1, Task 8). The database is checked on the old build's data and after
// the close.
//
//   make sim-upgrade FROM=<a release binary>
//   node build/dev/sim/upgrade.mjs --from <a release binary> [--bin <mez-sim>] [--dir <new folder>] [--keep] [--quiet]
//
// Not in make sim: a clone has no old binary (dist/ after `make dist` on an
// old tag, or a release's download). A release's clock is the PC's, so the
// venue trades on today's date, and the sim build is given a clock of 0.
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { parseArgs } from "node:util";
import { pathToFileURL } from "node:url";
import { state, save, setBase, useVenue, http, Actor, money, finding, findings, scenario, writeClock, gstin, options, venueNow } from "./lib.mjs";
import { Till, Books, audit, checkZ, loadMenu, M, gstIn } from "./pos.mjs";
import { start, freePort, mez } from "./server.mjs";
import { holdDatabase, versionOf, pretendNewer, sqliteMissing, DB_FILE } from "./dbcheck.mjs";

const PIN = "246810";
const FLOAT = 200000;
// The audit's venue: GST with tax inside the price, the demo menu, its seed.
const SETUP = ["-demo-menu", "-name", "Upgrade Cafe", "-owner", "Priya", "-owner-pin", PIN, "-device-name", "Till", "-device-kind", "terminal",
  "-tax-profile", "gst_in", "-tax-registration", gstin("29ABCDE1234F1Z"), "-tax-pricing", "inclusive", "-timezone", "Asia/Kolkata"];
const SEED = 99;

// The server running, if one is: a Ctrl-C stops it (the CLI below).
export const live = { server: null };

// changed lists where after differs from before, reading only what before
// holds: a newer build may add to what a bill says, never change it. One
// widening is allowed, at a choice only: a choice's name that became an
// object holding it as its name (a kitchen ticket's choice was "Oat milk"
// and is {name, kind} since Phase 19 Task 13b1, read by the kitchen screen
// the same binary serves).
const WIDENS = /\.modifiers\[\d+\]$/;
export function changed(before, after, at = "", out = [], max = 5) {
  if (out.length >= max) return out;
  const show = (v) => (v === undefined ? "absent" : JSON.stringify(v).slice(0, 120));
  if (before === null || typeof before !== "object") {
    const widened = WIDENS.test(at) && typeof before === "string" && after !== null && typeof after === "object" && !Array.isArray(after) && after.name === before;
    if (before !== after && !widened) out.push(`${at || "it"} was ${show(before)}, is ${show(after)}`);
    return out;
  }
  if (after === null || typeof after !== "object" || Array.isArray(before) !== Array.isArray(after)) {
    out.push(`${at || "it"} was ${show(before)}, is ${show(after)}`);
    return out;
  }
  if (Array.isArray(before) && before.length !== after.length) {
    out.push(`${at || "it"} had ${before.length} entries, has ${after.length}`);
    return out;
  }
  for (const k of Object.keys(before)) changed(before[k], after[k], Array.isArray(before) ? `${at}[${k}]` : at ? `${at}.${k}` : k, out, max);
  return out;
}

// A number of a series, "UC/2026-27/000041", as its prefix and its count.
export function seqOf(no) {
  const m = /^(.*?)(\d+)$/.exec(no || "");
  return m ? { prefix: m[1], n: Number(m[2]) } : null;
}
// The highest of numbers by prefix.
export const highest = (nos) => {
  const by = new Map();
  for (const s of nos.map(seqOf).filter(Boolean)) by.set(s.prefix, Math.max(by.get(s.prefix) || 0, s.n));
  return by;
};

// Files under dir, by path from it. One gone between the listing and its
// look (a journal the running server removed) is not there.
const filesIn = (dir) => new Set(fs.readdirSync(dir, { recursive: true }).map(String).filter((f) => {
  try { return fs.statSync(path.join(dir, f)).isFile(); } catch (e) { if (e.code === "ENOENT") return false; throw e; }
}));
const isSqlite = (file) => {
  const fd = fs.openSync(file, "r");
  try { const b = Buffer.alloc(16); fs.readSync(fd, b, 0, 16, 0); return b.toString("latin1") === "SQLite format 3\0"; } finally { fs.closeSync(fd); }
};
// What the server wrote to its log since offset: its JSON lines, and the
// last few lines as written (a Go panic is not JSON).
const logText = (file, offset) => (fs.existsSync(file) ? fs.readFileSync(file, "utf8").slice(offset) : "");
const logSince = (file, offset) => logText(file, offset).split("\n").map((l) => { try { return JSON.parse(l); } catch { return null; } }).filter(Boolean);
const rawTail = (file, offset, n = 5) => logText(file, offset).split("\n").map((l) => l.trim()).filter(Boolean).slice(-n).map((l) => l.slice(0, 300)).join(" | ");
const logSize = (file) => logText(file, 0).length;
// refusal is the error of the last "startup failed" line since offset, the
// whole of it (the server writes that line as text, not JSON), or null.
const refusal = (file, offset) => {
  const line = logText(file, offset).split("\n").filter((l) => l.includes('msg="startup failed"')).pop();
  const m = line && /error="((?:[^"\\]|\\.)*)"/.exec(line);
  return m ? m[1].replace(/\\(.)/g, "$1") : null;
};
const said = (lines) => lines.filter((l) => l.level !== "DEBUG").slice(-4).map((l) => [l.msg, l.version !== undefined && `version ${l.version}`, l.err || l.error].filter(Boolean).join(", ")).join(" / ");

// upgrade makes the venue in root (a new folder), runs the upgrade from the
// release `from` to the sim build `bin`, and returns {findings, notes}.
export async function upgrade({ root, from, bin }) {
  if (sqliteMissing) throw new Error(`${sqliteMissing}: the upgrade test holds the database, and does not run without it`);
  const seenBefore = findings.length, notes = [];
  const note = (s) => { notes.push(s); if (options.echo && options.notes) console.log("   " + s); };
  const dataDir = path.join(root, "venue"), serverLog = path.join(root, "logs", "server.log");
  for (const d of ["logs", "prints"]) fs.mkdirSync(path.join(root, d), { recursive: true });
  // The release's clock is the PC's, so the sim build's is too, and the
  // trading day is today's. A run across 04:00 IST or 31 March splits the
  // books or the series, and fails: it never passes wrongly.
  writeClock(0, path.join(root, "clock.txt"));
  const tradingDay = () => new Date(venueNow().getTime() + 5.5 * 3600e3 - 4 * 3600e3).toISOString().slice(0, 10);
  const ctx = { books: new Books(tradingDay), ids: [], closed: 0 };
  let seed = SEED;
  const rnd = () => { seed = (seed * 1103515245 + 12345) & 0x7fffffff; return seed / 0x7fffffff; };
  const pick = (a) => a[Math.floor(rnd() * a.length)];
  const run = async (b, build) => { live.server = await start({ bin: b, dir: root, port: ctx.port, build }); setBase(live.server.base); return live.server; };
  const stop = async () => { if (live.server) { const s = live.server; live.server = null; await s.stop(); } };

  // The database, checked with its server stopped, and held to the
  // simulation's own count: every order it opened, every invoice and credit
  // note it saw issued, every shift it closed; and nothing of what was there
  // before lost (events, print jobs).
  const dbCheck = (when, was) => {
    const r = holdDatabase(dataDir, when);
    note(r.said);
    const c = r.check.counts, B = ctx.books.all;
    const own = { orders: ctx.ids.length, invoices: B.invoices.length, credit_notes: B.credits.count, z_reports: ctx.closed };
    for (const [t, n] of Object.entries(own)) if (c[t] !== n) finding("DB-COUNT", "P0", `the database ${when} holds ${c[t]} ${t}; the simulation made ${n}`);
    if (was) {
      for (const t of ["order_events", "print_jobs"]) {
        const now = new Set(r.check.ids[t]), lost = was.ids[t].filter((id) => !now.has(id));
        if (lost.length) finding("DB-COUNT", "P0", `the database ${when} has lost ${lost.length} of the ${was.ids[t].length} ${t} it held on the old build, the first id ${lost[0]}`);
      }
    }
    return r.check;
  };
  const byId = async (id) => { const r = await ctx.priya.must("GET", `/api/v1/orders/${id}`); return r.order || r; };
  const label = (o) => o.invoices?.[0]?.invoice_no || `the open bill ${o.id}${o.table_id ? " at a table" : ""}`;

  // One counter sale, seeded: one to three dishes with their choices, a
  // discount now and then, paid in full.
  const ring = async (o, n) => {
    for (let k = 0; k < n; k++) {
      const it = pick(ctx.menu.items), ms = [];
      for (const gid of it.modifier_groups || []) {
        const g = ctx.groups[gid], opts = g.modifiers.filter((m) => M(m.price) >= 0);
        for (let x = 0; x < g.min_select; x++) ms.push({ modifier_id: opts[x % opts.length].id });
      }
      ({ order: o } = await ctx.till.add(o, it.name, 1 + Math.floor(rnd() * 2), ms));
    }
    return o;
  };
  const sale = async (method) => {
    let o = await ring(await ctx.till.open(), 1 + Math.floor(rnd() * 3));
    if (rnd() < 0.3) o = await ctx.till.discount(o, "priya", { scope: "order", kind: "pct", basis_points: 1000, reason: "regular" });
    const m = method || pick(["cash", "card", "upi"]);
    o = await ctx.till.pay(o, m, M(m === "cash" ? o.totals.cash_due ?? o.totals.balance_due : o.totals.balance_due));
    ctx.ids.push(o.id);
    return o;
  };
  const credit = async (o, when) => {
    const cn = await ctx.till.creditNote(o, "priya", { amount: money(Math.max(1, Math.floor(M(o.totals.total) / 3))) }, null, "test");
    if (cn.failed) { finding("CN", "P1", `${when}: a credit note for a third of ${label(o)} refused: ${cn.failed.status} ${cn.failed.code} ${cn.failed.json?.error?.message || ""}`); return null; }
    return cn.order;
  };
  const closeShift = async (id, when) => {
    const L = ctx.books.shift;
    const cnt = await ctx.priya.must("POST", `/api/v1/shift/${id}/count`, { total: money(L.expectedCash) });
    if (M(cnt.reconciliation.variance) !== 0) finding("DRAWER", "P0", `${when}: the drawer expected ${M(cnt.reconciliation.expected)}, the books ${L.expectedCash}`);
    await ctx.priya.must("POST", `/api/v1/shift/${id}/close`);
    ctx.closed++;
  };
  const openShift = async () => {
    const sh = await ctx.priya.must("POST", "/api/v1/shift/open", { total: money(FLOAT) });
    ctx.books.startShift(sh.id, FLOAT);
    return sh.id;
  };
  // What the upgrade must not change: every bill, the closed shift's
  // Z-report, the kitchen's boards and the shift still open.
  const snapshot = async (when) => {
    const orders = {};
    for (const id of ctx.ids) orders[id] = await byId(id);
    const boards = {};
    for (const st of ctx.stations) {
      const b = await ctx.priya.must("GET", `/api/v1/kitchen/${st}/tickets`);
      if (!Array.isArray(b.tickets)) throw new Error(`the ${st} board ${when} has no list of tickets: ${JSON.stringify(b).slice(0, 200)}`);
      boards[st] = b.tickets;
    }
    const z1 = await ctx.priya.must("GET", `/api/v1/shift/${ctx.shift1}/z-report`);
    const shift = (await ctx.priya.must("GET", "/api/v1/shift")).shift;
    if (!shift) throw new Error(`no open shift ${when}: the shift open across the upgrade cannot be compared`);
    return { orders, boards, z1, shift };
  };

  // ---- On the old build: the venue made, a shift traded and closed, and a
  // second one open with a table part paid, a table's food sent and a sale
  // half rung, as a cafe is when the PC is restarted into the new version.
  const onOld = async () => {
    const out = mez(from, root, ["setup", "-data-dir", dataDir, ...SETUP]);
    const owner = (/Owner\s+(stf_\w+)/.exec(out) || [])[1], code = (/Pairing code\s+([A-Z0-9]{4}-[A-Z0-9]{4})/.exec(out) || [])[1];
    if (!owner || !code) throw new Error(`no owner or pairing code in what the old build's setup printed:\n${out}`);
    useVenue(root, { fresh: true });
    Object.assign(state, { currency: "INR", staff: { priya: { id: owner, pin: PIN, role: "owner", name: "Priya" } }, devices: {} });
    ctx.port = await freePort();
    ctx.from = (await run(from, "release")).version;
    note(`the old build: ${ctx.from}`);
    const pr = await http("POST", "/api/v1/devices/pair", { body: { code }, key: false });
    if (pr.status !== 201) throw new Error(`pairing the till on the old build: ${pr.status} ${pr.code || ""}`);
    state.devices.till = { token: pr.json.token, id: pr.json.device.id, kind: "terminal", name: "Till" };
    ctx.priya = await new Actor("priya", "till").signIn();
    const tax = await ctx.priya.must("GET", "/api/v1/settings/tax");
    ctx.split = gstIn({ state: tax.state_code, supply: tax.place_of_supply });
    ctx.menu = await loadMenu("till");
    ctx.groups = Object.fromEntries(ctx.menu.modifier_groups.map((g) => [g.id, g]));
    ctx.stations = ctx.menu.stations.map((s) => s.code);
    const tables = (await ctx.priya.must("GET", "/api/v1/floor/live")).tables;
    if (tables.length < 2) throw new Error(`the demo venue has ${tables.length} tables; the upgrade wants two`);
    state.tables = Object.fromEntries(tables.map((t) => [t.name, t.id]));
    save();
    ctx.till = new Till(ctx.priya, ctx.books);

    ctx.shift1 = await openShift();
    for (let i = 0; i < 15; i++) await sale(i === 0 ? "card" : undefined);
    await credit(await byId(ctx.ids[0]), "on the old build");
    await closeShift(ctx.shift1, "the old build's shift");

    ctx.shift2 = await openShift();
    for (let i = 0; i < 6; i++) await sale(i === 0 ? "card" : undefined);
    ctx.creditLater = ctx.ids[ctx.ids.length - 6];
    const [t1, t2] = tables.map((t) => t.name).sort((a, b) => a.localeCompare(b, "en", { numeric: true }));
    let o = await ring(await ctx.till.open({ table: t1, covers: 3 }), 4);
    o = await ctx.till.send(o);
    o = await ctx.till.pay(o, "card", Math.min(10000, Math.floor(M(o.totals.balance_due) / 2)));
    ctx.partPaid = o.id; ctx.ids.push(o.id);
    o = await ctx.till.send(await ring(await ctx.till.open({ table: t2, covers: 2 }), 3));
    ctx.sent = o.id; ctx.ids.push(o.id);
    o = await ring(await ctx.till.open(), 2);
    ctx.rung = o.id; ctx.ids.push(o.id);

    ctx.before = await snapshot("before the upgrade");
    const tickets = Object.values(ctx.before.boards).reduce((n, b) => n + b.length, 0);
    if (!tickets) throw new Error("no ticket on any kitchen board before the upgrade, with a table's food sent: the boards would compare nothing");
    note(`${ctx.ids.length} bills on the old build, shift ${ctx.shift1} closed, shift ${ctx.shift2} open with ${t1} part paid, ${t2} sent and a sale half rung`);
    await stop();
    ctx.dbBefore = dbCheck("on the old build");
  };

  // ---- The upgrade: the sim build on the same data, mid-shift.
  const upgradeIt = async () => {
    const files = filesIn(dataDir), offset = logSize(serverLog);
    ctx.to = (await run(bin, "sim")).version;
    const lines = logSince(serverLog, offset);
    const m = lines.find((l) => l.msg === "database schema migrated"), cur = lines.find((l) => l.msg === "database schema is current");
    ctx.migrated = m ? { from: m.from, to: m.to, applied: m.applied } : { from: cur?.version, to: cur?.version, applied: 0 };
    note(`this build: ${ctx.to}; ${m ? `${m.applied} migrations, version ${m.from} to ${m.to}` : `nothing migrated (version ${cur?.version})`}`);
    if (!m && !cur) throw new Error(`this build said nothing of the database's version as it started: ${said(lines) || rawTail(serverLog, offset)}`);
    if (!m) finding("NOT-UPGRADE", "P1", `${ctx.from} and this build are both at version ${cur.version}: nothing migrated, so this was a restart and tested nothing of an upgrade. Name an older release`);
    // A copy taken before migrating (Task 9) is a new database file beside
    // the venue's, at the version it was before.
    const copies = [...filesIn(dataDir)].filter((f) => !files.has(f) && path.basename(f) !== DB_FILE && isSqlite(path.join(dataDir, f)))
      .map((f) => ({ f, version: versionOf(path.join(dataDir, f)) }));
    const good = copies.filter((c) => c.version === ctx.migrated.from);
    if (good.length) note(`a copy before migrating: ${good.map((c) => c.f).join(", ")}`);
    else if (ctx.migrated.applied > 0) {
      finding("NO-COPY", "P1", `no copy of the database at version ${ctx.migrated.from} was made before ${ctx.migrated.applied} migrations took it to ${ctx.migrated.to}${copies.length ? ` (new database files: ${copies.map((c) => `${c.f} at ${c.version}`).join(", ")})` : ""}: a bad upgrade has no way back`);
    }

    const me = await http("GET", "/api/v1/devices/me", { device: "till" });
    if (me.status !== 200) throw new Error(`the till paired before the upgrade is refused after it: ${me.status} ${me.code || ""}`);
    const s = await ctx.priya.get("/api/v1/shift");
    if (s.status === 401) { finding("SESSION-LOST", "P2", "the owner signed in before the upgrade is signed out by it"); await ctx.priya.signIn(); }
    else if (s.status !== 200) throw new Error(`the owner's session after the upgrade: ${s.status} ${s.code || ""}`);

    const after = await snapshot("after the upgrade"), before = ctx.before;
    for (const id of ctx.ids) {
      const diff = changed(before.orders[id], after.orders[id]);
      if (diff.length) finding("BILL-CHANGED", "P0", `${label(before.orders[id])} reads differently after the upgrade: ${diff.join("; ")}`);
      audit(after.orders[id], `${label(after.orders[id])}, after the upgrade`, { pricing: "inclusive", split: ctx.split });
    }
    const zdiff = changed(before.z1, after.z1);
    if (zdiff.length) finding("Z-CHANGED", "P0", `the Z-report of the shift closed before the upgrade reads differently after it: ${zdiff.join("; ")}`);
    // A report the old build issued before ADR-549 has no parts, and keeps
    // its one figure; one that had them is held to them.
    const partsBefore = Boolean((before.z1.report || before.z1).balance?.parts);
    checkZ(after.z1, ctx.books.shifts[0], "the Z-report of the shift closed before the upgrade, read by this build", { before: !partsBefore });
    for (const st of ctx.stations) {
      const key = (t) => `${t.order_id}#${t.ticket_seq}`;
      const was = new Map(before.boards[st].map((t) => [key(t), t])), is = new Map(after.boards[st].map((t) => [key(t), t]));
      for (const [k, t] of was) {
        if (!is.has(k)) { finding("KDS-CHANGED", "P1", `${st}: ticket ${k} was on the board before the upgrade, and is not after`); continue; }
        const diff = changed(t, is.get(k));
        if (diff.length) finding("KDS-CHANGED", "P1", `${st}: ticket ${k} reads differently after the upgrade: ${diff.join("; ")}`);
      }
      for (const k of is.keys()) if (!was.has(k)) finding("KDS-CHANGED", "P1", `${st}: ticket ${k} is on the board after the upgrade and was not before`);
    }
    const sdiff = changed(before.shift, after.shift);
    if (sdiff.length) finding("SHIFT-LOST", "P0", `the shift open before the upgrade reads differently after it: ${sdiff.join("; ")}`);
    note(`${ctx.ids.length} bills, the closed shift's Z-report, ${ctx.stations.length} kitchen boards (${ctx.stations.map((st) => `${st} ${before.boards[st].length}`).join(", ")} tickets) and the open shift compared`);
    await secondServer();
  };

  // ---- A second server on the same data, on a port of its own, as the old
  // advice for a port in use led to (EO-5, Task 11): refused, naming the
  // one serving, which serves on (ADR-556).
  const secondServer = async () => {
    const first = live.server, offset = logSize(serverLog);
    let second = null;
    try {
      second = await start({ bin, dir: root, port: await freePort(), build: "sim" });
    } catch (e) {
      if (e.exited === undefined) throw e;
    }
    if (second) {
      await second.stop();
      finding("TWO-SERVERS", "P2", `a second server started on the venue's data on port ${second.port}, beside the one on ${first.port}, and served`);
      return;
    }
    const words = refusal(serverLog, offset) ?? rawTail(serverLog, offset);
    const names = words.includes("already running on this data directory") && words.includes(`process ${first.pid}`) && words.includes(`127.0.0.1:${first.port}`);
    if (!names) finding("TWO-SERVERS-WORDS", "P3", `a second server on the venue's data was refused without naming the one serving (process ${first.pid}, port ${first.port}): ${words}`);
    note(`a second server on the same data was refused: ${words.slice(0, 150)}...`);
    const h = await fetch(first.base + "/api/v1/health", { signal: AbortSignal.timeout(5000) }).then((r) => r.status, (e) => e.message);
    if (h !== 200) finding("TWO-SERVERS", "P2", `the server serving the venue stopped answering when a second was refused beside it: ${h}`);
  };

  // ---- Trading on: the next numbers, the bills left open, a credit note on
  // a bill from before, the shift closed and held to the books.
  const tradeOn = async () => {
    const before = Object.values(ctx.before.orders);
    const lastInvoice = highest(before.flatMap((o) => (o.invoices || []).map((i) => i.invoice_no)));
    const lastCredit = highest(before.flatMap((o) => (o.credits || []).map((c) => c.credit_no)));
    const carries = (no, last, what) => {
      const s = seqOf(no);
      if (!s || !last.has(s.prefix)) { finding("NUMBER-SKIP", "P0", `the first ${what} after the upgrade is ${no}, in no series used before it (${[...last.keys()].join(", ")})`); return; }
      if (s.n !== last.get(s.prefix) + 1) finding("NUMBER-SKIP", "P0", `the first ${what} after the upgrade is ${no}; the last before it was ${s.prefix}${last.get(s.prefix)}`);
    };
    const firstNew = ctx.ids.length;
    const o1 = await sale("card");
    carries(o1.invoices?.[0]?.invoice_no, lastInvoice, "invoice");
    ctx.firstAfter = o1.invoices?.[0]?.invoice_no;

    let o = await byId(ctx.rung);
    o = await ctx.till.pay(o, "cash", M(o.totals.cash_due));
    o = await byId(ctx.partPaid);
    o = await ctx.till.pay(o, "cash", M(o.totals.cash_due));
    await ctx.till.close(o, { send_waiting: true });
    o = await byId(ctx.sent);
    o = await ctx.till.pay(o, "upi", M(o.totals.balance_due));
    await ctx.till.close(o, { send_waiting: true });
    for (let i = 0; i < 4; i++) await sale();

    const cn = await credit(await byId(ctx.creditLater), "after the upgrade, on a bill from before it");
    if (cn) carries(cn.credits[cn.credits.length - 1].credit_no, lastCredit, "credit note");

    // The day's numbers: those opened after the upgrade follow on.
    const numbers = [];
    for (const id of ctx.ids.slice(firstNew)) numbers.push((await byId(id)).number);
    const top = Math.max(0, ...before.map((x) => x.number || 0));
    if (numbers.some((n, i) => n !== top + 1 + i)) finding("ORDER-NUMBER", "P2", `the orders opened after the upgrade are numbered ${numbers.join(", ")}; the highest before it was ${top}`);
    note(`after the upgrade: invoice ${o1.invoices?.[0]?.invoice_no}, orders numbered ${numbers.join(", ")}${cn ? `, credit note ${cn.credits[cn.credits.length - 1].credit_no}` : ""}`);

    for (const id of ctx.ids) { const x = await byId(id); audit(x, `${label(x)}, at the close`, { pricing: "inclusive", split: ctx.split }); }
    await closeShift(ctx.shift2, "the shift open across the upgrade");
    const z2 = await ctx.priya.must("GET", `/api/v1/shift/${ctx.shift2}/z-report`);
    checkZ(z2, ctx.books.shift, "the Z-report of the shift open across the upgrade");
    for (const [day, L] of ctx.books.days) {
      const r = await ctx.priya.must("GET", `/api/v1/reports/sales?from=${day}&to=${day}`);
      checkZ(r.totals, L, `the sales report of ${day}`);
    }
    note(`the shift open across the upgrade closed: ${z2.report.sales.bills} bills, total ${M(z2.report.sales.total)}`);
    await stop();
    ctx.dbAfter = dbCheck("after the upgrade and the close", ctx.dbBefore);
  };

  // ---- The way back. The old build on the data this build migrated, as an
  // owner whose upgrade went badly runs the old installer again: a release
  // made before Task 8 serves, and nothing can change that now, so it is
  // said, not found. Then what Task 8 changed: this build on a database a
  // newer build migrated, a version past every migration it carries, with
  // that build's release recorded beside it. It refuses, in words naming
  // the release (EO-1, ADR-552).
  const goBack = async () => {
    let offset = logSize(serverLog);
    try {
      await run(from, "release");
      note(`${ctx.from} served on the database this build migrated to version ${ctx.migrated.to} (${said(logSince(serverLog, offset))}), as every release before Task 8 does`);
    } catch (e) {
      if (e.exited === undefined) throw e;
      note(`${ctx.from} refused the database this build migrated (exit ${e.exited}): ${rawTail(serverLog, offset)}`);
    } finally { await stop(); }

    const newer = ctx.migrated.to + 1, release = "v9.9.9-sim";
    const named = pretendNewer(dataDir, newer, release);
    note(`the version table given a row ${newer}${named ? `, ${release} recorded beside it,` : ""} as a newer build's migration would leave it`);
    offset = logSize(serverLog);
    try {
      await run(bin, "sim");
      finding("OLD-ON-NEW", "P1", `this build, whose newest migration is ${ctx.migrated.to}, started on a database at version ${newer}, as a newer build leaves it, and served; it said: ${said(logSince(serverLog, offset))}`);
    } catch (e) {
      if (e.exited === undefined) throw e;
      const words = refusal(serverLog, offset) ?? rawTail(serverLog, offset);
      if (/panic|goroutine \d+/.test(logText(serverLog, offset))) finding("NEWER-CRASH", "P1", `this build crashed on a database at version ${newer}, rather than refuse it in words: ${words}`);
      else {
        note(`this build refused a database at version ${newer} (exit ${e.exited}): ${words}`);
        if (named && !words.includes(release)) finding("NEWER-WORDS", "P2", `this build refused a database at version ${newer} without naming ${release}, the release recorded as having upgraded it: ${words}`);
      }
    } finally { await stop(); }

    // Then back for real (ADR-554): this build's go-back puts the copy
    // from before the upgrade in place, and the release the venue had
    // starts on it and holds what it held as the upgrade began.
    let out;
    try { out = mez(bin, root, ["go-back", "-data-dir", dataDir]); } catch (e) {
      finding("GO-BACK", "P1", `go-back did not put the copy from before the upgrade back: ${e.message}`);
      return;
    }
    note(`go-back: ${out.split("\n").map((l) => l.trim()).filter(Boolean).slice(0, 4).join(" / ")}`);
    // The invoices issued after the upgrade are not in the copy, which
    // will number them again: go-back says which (ADR-342).
    const again = out.split("\n").find((l) => l.startsWith("Invoices issued after the copy"));
    if (again) note(again.trim());
    if (ctx.firstAfter && !out.includes(`issue ${ctx.firstAfter} again`)) finding("GO-BACK-WORDS", "P2", `go-back did not say the copy will issue ${ctx.firstAfter} again, the first invoice after the upgrade: ${out}`);
    offset = logSize(serverLog);
    try {
      await run(from, "release");
      note(`${ctx.from} serves on the copy go-back put back (${said(logSince(serverLog, offset))})`);
    } catch (e) {
      if (e.exited === undefined) throw e;
      finding("GO-BACK", "P1", `${ctx.from} would not start on the copy go-back put back (exit ${e.exited}): ${rawTail(serverLog, offset)}`);
      return;
    } finally { await stop(); }
    const back = holdDatabase(dataDir, "after going back");
    note(back.said);
    if (!back.check) return;
    for (const t of ["orders", "invoices", "credit_notes", "z_reports", "order_events"]) {
      if (back.check.counts[t] !== ctx.dbBefore.counts[t]) finding("GO-BACK", "P1", `after going back the database holds ${back.check.counts[t]} ${t}; as the upgrade began it held ${ctx.dbBefore.counts[t]}`);
    }
  };

  try {
    for (const [name, fn] of [["the venue made and traded on the old build", onOld], ["the upgrade, mid-shift", upgradeIt],
      ["trading on after the upgrade", tradeOn], ["the way back", goBack]]) {
      const at = findings.length;
      await scenario(name, fn);
      if (findings.slice(at).some((f) => f.id === "SCENARIO")) break;
    }
  } finally {
    await stop();
  }
  const mine = findings.slice(seenBefore);
  fs.writeFileSync(path.join(root, "logs", "upgrade-findings.json"), JSON.stringify({ from: ctx.from, to: ctx.to, migrated: ctx.migrated, findings: mine, notes }, null, 1));
  return { findings: mine, notes };
}

if (import.meta.url === pathToFileURL(process.argv[1] || "").href) {
  const { readKnown, compare, report } = await import("./known.mjs");
  const { DEFAULT_BIN } = await import("./venue.mjs");
  const usage = "Options: --from <a release binary> --bin <mez-sim> --dir <new folder> --keep --quiet";
  let opt;
  try {
    ({ values: opt } = parseArgs({ options: { from: { type: "string" }, bin: { type: "string" }, dir: { type: "string" }, keep: { type: "boolean" }, quiet: { type: "boolean" } } }));
  } catch (e) { console.error(`${e.message}. ${usage}`); process.exit(2); }
  if (!opt.from) { console.error(`upgrade from what? --from <a release binary> (make sim-upgrade FROM=<path>). ${usage}`); process.exit(2); }
  if (sqliteMissing) { console.error(`${sqliteMissing}. The upgrade test holds the database, and does not run without it.`); process.exit(2); }
  const from = path.resolve(opt.from), bin = path.resolve(opt.bin || DEFAULT_BIN);
  for (const [b, what] of [[from, "--from"], [bin, "--bin"]]) if (!fs.existsSync(b)) { console.error(`${what}: no binary at ${b}`); process.exit(2); }
  if (opt.quiet) options.notes = false;
  let known;
  try { known = readKnown(); } catch (e) { console.error(e.message); process.exit(2); }
  let root;
  if (opt.dir) {
    root = path.resolve(opt.dir);
    if (fs.existsSync(path.join(root, "venue")) || fs.existsSync(path.join(root, "state.json"))) { console.error(`${root} holds a venue already: the upgrade makes its own, in a new folder`); process.exit(2); }
    fs.mkdirSync(root, { recursive: true });
  } else root = fs.mkdtempSync(path.join(os.tmpdir(), "mez-upgrade-"));
  process.on("SIGINT", async () => {
    if (live.server) await live.server.stop();
    console.log(`\nStopped. The venue and its log are in ${root}`);
    process.exit(130);
  });
  console.log(`The upgrade from ${from}\n  to ${bin}\n  in ${root}`);
  const t0 = Date.now();
  const out = await upgrade({ root, from, bin });
  const verdict = compare({ found: out.findings.map((f) => ({ ...f, stage: "upgrade" })), known, ran: ["upgrade"] });
  console.log("");
  report(verdict);
  const secs = Math.round((Date.now() - t0) / 1000);
  fs.writeFileSync(path.join(root, "logs", "upgrade-result.json"), JSON.stringify({ clean: verdict.clean, seconds: secs, unlisted: verdict.unlisted, gone: verdict.gone }, null, 1));
  console.log(`\nupgrade: ${verdict.clean ? "as known" : "NOT AS KNOWN"}, ${secs} s.`);
  if (verdict.clean && !opt.keep && !opt.dir) {
    try { fs.rmSync(root, { recursive: true, force: true, maxRetries: 10, retryDelay: 200 }); } catch (e) { console.log(`(the folder ${root} was not removed: ${e.message})`); }
  } else console.log(`The venue, its log and its findings: ${root}`);
  process.exitCode = verdict.clean ? 0 : 1;
}
