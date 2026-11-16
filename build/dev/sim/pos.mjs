// Till, kitchen and guest helpers for the simulation, an independent check of
// every order's arithmetic, and a ledger the Z-report is checked against.
import { state, http, INR, finding, override, rupees } from "./lib.mjs";

// M reads money, {minor, currency}, as its minor units. Absent is nothing, as
// a tender with no tip; present and not a whole number of minor units is the
// server's shape changed under the checks, which would otherwise read as 0
// everywhere and agree with itself, so it is thrown.
const M = (x) => {
  if (x === undefined || x === null) return 0;
  if (typeof x !== "object" || !Number.isInteger(x.minor)) throw new Error(`not money: ${JSON.stringify(x)}`);
  return x.minor;
};

// Every total an order answers with (api/order_response.go): one not there is
// a renamed field, never a zero.
const TOTALS = ["gross", "line_discounts", "order_discounts", "subtotal", "taxable", "tax", "total", "paid", "refunded", "net_paid",
  "credited", "balance_due", "cash_due", "rounding", "tips", "voided", "comped"];
const LINE_STATUSES = ["active", "voided", "comped"];

// Banker's rounding of n/d to an integer (n, d integers, d > 0).
export function halfEven(n, d) {
  const neg = n < 0; if (neg) n = -n;
  let q = Math.floor(n / d); const r = n - q * d;
  if (2 * r > d || (2 * r === d && q % 2 === 1)) q += 1;
  return neg ? -q : q;
}

export const item = (name) => { const i = state.menu.items[name]; if (!i) throw new Error("no item " + name); return i; };
export function mods(names) {
  return names.map((n) => {
    for (const g of Object.values(state.menu.groups)) if (g.mods[n]) return { modifier_id: g.mods[n].id };
    throw new Error("no choice " + n);
  });
}
const modPrice = (n) => { for (const g of Object.values(state.menu.groups)) if (g.mods[n]) return g.mods[n].price; throw new Error("no choice " + n); };
export const lineGross = (name, qty, modNames = [], price) => qty * ((price ?? item(name).price) + modNames.reduce((s, n) => s + modPrice(n), 0));

// ---- The independent check of one order ---------------------------------------
// Uses only the order as the API returned it and the menu's tax rates.
// rates: item_id -> {rate, exempt} as they were when the order opened.
let rateOf = null;
export function setRates(map) { rateOf = map; }
function currentRates() {
  if (rateOf) return rateOf;
  const m = {}; for (const i of Object.values(state.menu.items)) m[i.id] = { rate: i.exempt ? 0 : i.tax_rate, exempt: i.exempt };
  return m;
}

export function audit(order, where, { pricing = "exclusive", rates } = {}) {
  const bad = (text) => finding("CALC", "P0", `${where} ${order.id} #${order.number}: ${text}`);
  const R = rates || currentRates();
  const t = order.totals; let ok = true;
  const check = (a, b, text) => { if (a !== b) { ok = false; bad(`${text}: ${a} != ${b}`); } };
  const missing = TOTALS.filter((k) => !t || !(k in t));
  if (missing.length) { bad(`${missing.map((k) => "totals." + k).join(", ")} not in the order: the server's shape has changed under the check`); return false; }
  let gross = 0, voided = 0, comped = 0, ownDisc = 0, orderDisc = 0, tax = 0, due = 0;
  const byRate = new Map(); const shares = [];
  for (const l of order.lines) {
    const g = l.qty * (M(l.unit_price) + (l.modifiers || []).reduce((s, m) => s + M(m.price), 0));
    check(M(l.gross), g, `line ${l.id} ${l.name} gross`);
    if (!LINE_STATUSES.includes(l.status)) { ok = false; bad(`line ${l.id} ${l.name} is ${JSON.stringify(l.status)}, which the check does not know`); continue; }
    if (l.status === "voided") { voided += g; check(M(l.due), 0, `voided line ${l.id} due`); check(M(l.tax), 0, `voided line ${l.id} tax`); continue; }
    if (l.status === "comped") { comped += g; check(M(l.due), 0, `comped line ${l.id} due`); check(M(l.tax), 0, `comped line ${l.id} tax`); continue; }
    gross += g; tax += M(l.tax); due += M(l.due);
    // A line's `discount` is its own; its share of an order discount shows
    // only in what it comes to. net = what the line keeps before tax.
    const own = M(l.discount);
    const net = pricing === "exclusive" ? M(l.due) - M(l.tax) : M(l.due);
    const share = g - own - net;
    if (own > g || share < 0) { ok = false; bad(`line ${l.id} ${l.name}: gross ${g}, own discount ${own}, comes to ${net} before tax`); }
    ownDisc += own; orderDisc += share; shares.push({ base: g - own, share, id: l.id });
    const r = R[l.item_id]?.rate;
    // A dish the check has no rate for is not passed as untaxed, and an
    // untaxed one (exempt, or at 0) carries no tax at all.
    if (!Number.isInteger(r)) { ok = false; bad(`line ${l.id} ${l.name}: no tax rate known for item ${l.item_id}`); continue; }
    if (r === 0 && M(l.tax) !== 0) { ok = false; bad(`line ${l.id} ${l.name} is untaxed (rate 0) and carries tax ${M(l.tax)}`); }
    byRate.set(r, (byRate.get(r) || 0) + net);
  }
  const disc = ownDisc + orderDisc;
  check(M(t.gross), gross, "totals.gross");
  check(M(t.voided), voided, "totals.voided");
  check(M(t.comped), comped, "totals.comped");
  check(M(t.line_discounts), ownDisc, "line discounts = sum of the lines' own");
  check(M(t.order_discounts), orderDisc, "order discounts = sum of the lines' shares");
  const baseSum = shares.reduce((s, x) => s + x.base, 0);
  if (orderDisc > 0 && baseSum > 0) for (const x of shares) { const exact = (orderDisc * x.base) / baseSum; if (Math.abs(x.share - exact) > 1.0001) { ok = false; bad(`line ${x.id} carries ${x.share} of an order discount of ${orderDisc}; its fair share is ${exact.toFixed(2)}`); } }
  check(M(t.subtotal), gross - disc, "subtotal");
  check(M(t.tax), tax, "totals.tax = sum of line tax");
  check(M(t.total), due, "totals.total = sum of line due");
  check(M(t.total), M(t.taxable) + M(t.tax), "total = taxable + tax");
  if (pricing === "exclusive") check(M(t.taxable), gross - disc, "taxable = subtotal (tax added on top)");
  else check(M(t.total), gross - disc, "total = subtotal (tax inside)");
  // Tax by component: CGST and SGST each half the rate on the rate's taxable
  // value. Tax with no breakdown is a receipt that cannot be printed right.
  const comps = order.tax?.components;
  if (M(t.tax) !== 0 && !comps?.length) { ok = false; bad(`tax of ${M(t.tax)} with no breakdown by component`); }
  if (comps?.length) {
    let compSum = 0; const seen = new Map();
    for (const c of comps) {
      compSum += M(c.amount);
      if (!Number.isInteger(c.rate)) { ok = false; bad(`${c.name} has no whole-number rate: ${JSON.stringify(c.rate)}`); continue; }
      const k = c.rate; if (!seen.has(k)) seen.set(k, []); seen.get(k).push(c);
      const exact = M(c.taxable) * c.rate; // per 100000
      const want = halfEven(exact, 100000);
      if (Math.abs(M(c.amount) - want) > 0 && pricing === "exclusive") {
        // allow a per-line sum to differ by under a paisa per line, but say so
        const lines = order.lines.filter((l) => l.status === "active").length;
        if (Math.abs(M(c.amount) - want) > lines) { ok = false; bad(`${c.name} ${c.rate}: ${M(c.amount)} on taxable ${M(c.taxable)} (expected about ${want})`); }
        else finding("TAX-ROUND", "P3", `${where} ${order.id}: ${c.name}@${c.rate} is ${M(c.amount)} where taxable ${M(c.taxable)} x rate rounds to ${want} (rounded per line, not once)`);
      }
    }
    check(compSum, M(t.tax), "sum of tax components = tax");
    for (const [rate, cs] of seen) {
      const c = cs.find((x) => x.name === "CGST"), s = cs.find((x) => x.name === "SGST");
      if (c && s) { check(M(c.amount), M(s.amount), `CGST = SGST at ${rate}`); check(M(c.taxable), M(s.taxable), `CGST/SGST taxable at ${rate}`); }
    }
    if (pricing === "exclusive") {
      for (const [r, net] of byRate) {
        if (r <= 0) continue;
        const c = comps.find((x) => x.name === "CGST" && x.rate === r / 2);
        if (!c) { if (net !== 0) { ok = false; bad(`no CGST component at ${r / 2} for taxable ${net}`); } continue; }
        check(M(c.taxable), net, `component taxable at ${r / 2}`);
      }
    }
  }
  const paid = (order.tenders || []).filter((x) => x.status !== "voided").reduce((s, x) => s + M(x.amount), 0);
  const tips = (order.tenders || []).filter((x) => x.status !== "voided").reduce((s, x) => s + M(x.tip), 0);
  const refunded = (order.refunds || []).reduce((s, x) => s + M(x.amount), 0);
  const credited = (order.credits || []).reduce((s, x) => s + M(x.total), 0);
  check(M(t.paid), paid, "totals.paid");
  check(M(t.tips), tips, "totals.tips");
  check(M(t.refunded), refunded, "totals.refunded");
  check(M(t.credited), credited, "totals.credited");
  check(M(t.net_paid), paid - refunded, "net_paid");
  // rounding is what cash added or took off once it settled the bill
  check(M(t.balance_due), M(t.total) - credited - (paid - refunded) + M(t.rounding), "balance_due = total - credited - net_paid (+ rounding)");
  return ok;
}

// ---- The ledger: what the simulation itself saw happen in a shift -----------------
export class Ledger {
  constructor(name) { this.name = name; this.reset(); }
  reset() {
    this.invoices = []; this.pay = {}; this.tips = 0; this.cashTips = 0; this.float = 0; this.cashIn = 0; this.cashOut = 0;
    this.voids = { count: 0, amount: 0 }; this.comps = { count: 0, amount: 0 }; this.removed = { count: 0, amount: 0 };
    this.credits = { count: 0, amount: 0 }; this.refunds = { count: 0, amount: 0 }; this.discounts = { count: 0, amount: 0 };
    this.tax = new Map(); this.rounding = 0; this.reprints = 0; this.tipsApproved = { count: 0, amount: 0 }; this.items = {};
  }
  m(method) { return (this.pay[method] ||= { count: 0, taken: 0, voided: 0, refunded: 0 }); }
  addVoid(amount) { this.voids.count++; this.voids.amount += amount; }
  addComp(amount) { this.comps.count++; this.comps.amount += amount; }
  addRemoved(amount) { this.removed.count++; this.removed.amount += amount; }
  addTipApproved(tip) { this.tipsApproved.count++; this.tipsApproved.amount += tip; }
  addRounding(x) { this.rounding += x; }
  addCash(kind, amount) { if (kind === "cash_in") this.cashIn += amount; else this.cashOut += amount; }
  payment(method, amount, tip = 0) { const p = this.m(method); p.count++; p.taken += amount; this.tips += tip; if (method === "cash") this.cashTips += tip; }
  paymentVoid(method, amount, tip = 0) { this.m(method).voided += amount; this.tips -= tip; if (method === "cash") this.cashTips -= tip; }
  refund(method, amount) { this.m(method).refunded += amount; this.refunds.count++; this.refunds.amount += amount; }
  // order as returned by the command that issued its invoice
  invoice(order) {
    const t = order.totals; const inv = order.invoices[order.invoices.length - 1];
    for (const l of order.lines) if (l.status === "active") { const e = (this.items[l.name] ||= { qty: 0, gross: 0 }); e.qty += l.qty; e.gross += M(l.gross); }
    this.invoices.push({ no: inv.invoice_no, order: order.id, gross: M(t.gross), discounts: M(t.line_discounts) + M(t.order_discounts), taxable: M(t.taxable), tax: M(t.tax), total: M(t.total), covers: order.covers, channel: order.channel, service: order.service });
    for (const c of order.tax?.components || []) { const k = c.name + "@" + c.rate; const e = this.tax.get(k) || { taxable: 0, amount: 0 }; e.taxable += M(c.taxable); e.amount += M(c.amount); this.tax.set(k, e); }
    const nd = (order.discounts || []).filter((d) => M(d.value) !== 0).length;
    this.discounts.count += nd; this.discounts.amount += M(t.line_discounts) + M(t.order_discounts);
  }
  credit(note) { this.credits.count++; this.credits.amount += M(note.total); for (const c of note.components || []) { const k = c.name + "@" + c.rate; const e = this.tax.get(k) || { taxable: 0, amount: 0 }; e.taxable -= M(c.taxable); e.amount -= M(c.amount); this.tax.set(k, e); } }
  get sales() { const s = { bills: this.invoices.length, gross: 0, discounts: 0, taxable: 0, tax: 0, total: 0, covers: 0 }; for (const i of this.invoices) { s.gross += i.gross; s.discounts += i.discounts; s.taxable += i.taxable; s.tax += i.tax; s.total += i.total; s.covers += i.covers; } s.net = s.gross - s.discounts; s.net_of_credits = s.total - this.credits.amount; return s; }
  get expectedCash() { const c = this.m("cash"); return this.float + this.cashIn - this.cashOut + c.taken + this.cashTips - c.voided - c.refunded; }
}

// Compare a Z-report (or a range report's totals) with the ledger.
export function checkZ(z, L, where) {
  const r = z.report || z; const s = L.sales; let ok = true;
  const c = (a, b, text, sev = "P0") => { if (a !== b) { ok = false; finding("Z", sev, `${where}: ${text}: report ${a}, the simulation's own count ${b}`); } };
  c(r.sales.bills, s.bills, "bills");
  c(M(r.sales.gross), s.gross, "sales gross");
  c(M(r.sales.discounts), s.discounts, "sales discounts");
  c(M(r.sales.net), s.net, "sales net");
  c(M(r.sales.taxable), s.taxable, "sales taxable");
  c(M(r.sales.tax), s.tax, "sales tax");
  c(M(r.sales.total), s.total, "sales total");
  c(M(r.sales.net_of_credits), s.net_of_credits, "net of credit notes");
  c(r.sales.covers, s.covers, "covers", "P2");
  c(r.invoices.count, s.bills, "invoice count");
  if (s.bills) { c(r.invoices.first, L.invoices[0].no, "first invoice"); c(r.invoices.last, L.invoices[L.invoices.length - 1].no, "last invoice"); }
  c(r.voids.count, L.voids.count, "voids count", "P1"); c(M(r.voids.amount), L.voids.amount, "voids amount", "P1");
  c(r.comps.count, L.comps.count, "comps count", "P1"); c(M(r.comps.amount), L.comps.amount, "comps amount", "P1");
  c(r.credit_notes.count, L.credits.count, "credit notes count"); c(M(r.credit_notes.amount), L.credits.amount, "credit notes amount");
  c(r.refunds.count, L.refunds.count, "refunds count", "P1"); c(M(r.refunds.amount), L.refunds.amount, "refunds amount");
  c(M(r.discounts.amount), L.discounts.amount, "discounts amount");
  c(r.discounts.count, L.discounts.count, "discounts count", "P2");
  c(M(r.tips), L.tips, "tips");
  const removedCount = (r.removed || []).reduce((a, x) => a + x.count, 0), removedAmt = (r.removed || []).reduce((a, x) => a + M(x.amount), 0);
  c(removedCount, L.removed.count, "removed-before-kitchen count", "P2"); c(removedAmt, L.removed.amount, "removed-before-kitchen amount", "P2");
  const methods = (r.payments || []).map((x) => x.method);
  for (const m of new Set(methods)) if (methods.filter((x) => x === m).length > 1) { ok = false; finding("Z", "P0", `${where}: ${m} has more than one row in payments`); }
  for (const [method, p] of Object.entries(L.pay)) {
    const z1 = (r.payments || []).find((x) => x.method === method);
    if (!z1) { if (p.count || p.taken || p.voided || p.refunded) { ok = false; finding("Z", "P0", `${where}: no ${method} row in payments (took ${p.taken} in ${p.count}, voided ${p.voided}, refunded ${p.refunded})`); } continue; }
    c(M(z1.taken), p.taken, `${method} taken`); c(M(z1.voided), p.voided, `${method} voided`); c(M(z1.refunded), p.refunded, `${method} refunded`);
    c(M(z1.net), p.taken - p.voided - p.refunded, `${method} net`); c(z1.count, p.count, `${method} count`, "P2");
  }
  for (const z1 of r.payments || []) if (!L.pay[z1.method]) { ok = false; finding("Z", "P0", `${where}: a ${z1.method} row the simulation never paid`); }
  for (const tx of r.taxes || []) {
    const e = L.tax.get(tx.name + "@" + tx.rate);
    if (!e) { if (M(tx.amount) || M(tx.taxable)) { ok = false; finding("Z", "P0", `${where}: tax row ${tx.name}@${tx.rate} (taxable ${M(tx.taxable)}, tax ${M(tx.amount)}) unknown to the simulation`); } continue; }
    c(M(tx.amount), e.amount, `tax ${tx.name}@${tx.rate} amount`); c(M(tx.taxable), e.taxable, `tax ${tx.name}@${tx.rate} taxable`);
  }
  for (const [k, e] of L.tax) if ((e.amount || e.taxable) && !(r.taxes || []).find((tx) => tx.name + "@" + tx.rate === k)) { ok = false; finding("Z", "P0", `${where}: tax ${k} (taxable ${e.taxable}, tax ${e.amount}) missing from the report`); }
  // A shift's Z-report has its drawer; a range report (no shift) has none.
  if (z.shift && !z.drawer) { ok = false; finding("Z", "P0", `${where}: a shift's Z-report with no drawer`); }
  if (z.drawer) {
    const d = z.drawer;
    c(M(d.float), L.float, "drawer float"); c(M(d.cash_in), L.cashIn, "drawer cash in"); c(M(d.cash_out), L.cashOut, "drawer cash out");
    c(M(d.expected), L.expectedCash, "drawer expected cash");
    c(M(d.variance), M(d.counted) - M(d.expected), "drawer variance = counted - expected");
  }
  return ok;
}

// ---- Till actions ---------------------------------------------------------------
export class Till {
  constructor(actor, ledger) { this.a = actor; this.L = ledger; }
  async open({ table, covers = 1, service } = {}) {
    const body = { channel: "counter", covers }; if (table) body.table_id = state.tables[table]; if (service) body.service = service;
    return (await this.a.must("POST", "/api/v1/orders", body)).order;
  }
  // add("Cappuccino", 2, ["Oat milk", "Large"]) -> {order, line}
  async add(o, name, qty = 1, modNames = [], extra = {}) {
    const it = item(name);
    const r = await this.a.must("POST", `/api/v1/orders/${o.id}/lines`, { item_id: it.id, qty, course: extra.course ?? it.course, modifiers: mods(modNames) });
    return { order: r.order, line: r.events.find((e) => e.type === "line.added").seq };
  }
  async send(o) { return (await this.a.must("POST", `/api/v1/orders/${o.id}/send`)).order; }
  async get(o) { return (await this.a.must("GET", `/api/v1/orders/${o.id || o}`)); }
  async pay(o, method, amount, { tip = 0, by, reference } = {}) {
    const body = { method, amount: INR(amount) }; if (tip) body.tip = INR(tip); if (reference) body.reference = reference; if (by) Object.assign(body, override(by));
    const r = await this.a.must("POST", `/api/v1/orders/${o.id}/payments`, body);
    this.L.payment(method, amount, tip);
    if (by && tip) this.L.addTipApproved(tip);
    if (r.events.some((e) => e.type === "invoice.issued")) { this.L.invoice(r.order); if (method === "cash") this.L.addRounding(M(r.order.totals.rounding)); }
    return r.order;
  }
  async close(o, body) {
    const before = (await this.get(o));
    const r = await this.a.must("POST", `/api/v1/orders/${o.id}/close`, body);
    if (r.events?.some((e) => e.type === "invoice.issued")) this.L.invoice(r.order);
    return r.order;
  }
  async voidLine(o, line, by, reason = "wrong_item") {
    const before = await this.get(o); const l = before.lines.find((x) => x.id === line);
    const r = await this.a.must("POST", `/api/v1/orders/${o.id}/lines/${line}/void`, { ...override(by), reason_code: reason });
    this.L.addVoid(M(l.gross)); return r.order;
  }
  async comp(o, line, by, reason = "long_wait") {
    const before = await this.get(o); const l = before.lines.find((x) => x.id === line);
    const r = await this.a.must("POST", `/api/v1/orders/${o.id}/lines/${line}/comp`, { ...override(by), reason_code: reason });
    this.L.addComp(M(l.gross)); return r.order;
  }
  async remove(o, line) {
    const before = await this.get(o); const l = before.lines.find((x) => x.id === line);
    const r = await this.a.must("POST", `/api/v1/orders/${o.id}/lines/${line}/remove`);
    this.L.addRemoved(M(l.gross)); return r.order;
  }
  async discount(o, by, d) { return (await this.a.must("POST", `/api/v1/orders/${o.id}/discounts`, { ...override(by), ...d })).order; }
  async creditNote(o, by, credit, refundsOf, reason = "cold food") {
    const prev = await this.a.must("POST", `/api/v1/orders/${o.id}/credit-notes/preview`, credit);
    const order = await this.get(o);
    // pay the credit back against the tenders, in order, as far as each allows
    let left = M(prev.total); const refunds = [];
    for (const tnd of order.tenders.filter((x) => x.status !== "voided" && (!refundsOf || refundsOf.includes(x.method)))) {
      if (left <= 0) break; const room = M(tnd.amount) - M(tnd.refunded); const take = Math.min(room, left); if (take <= 0) continue;
      refunds.push({ payment_id: tnd.id, amount: INR(take), method: tnd.method }); left -= take;
    }
    const r = await this.a.req("POST", `/api/v1/orders/${o.id}/credit-notes`, { ...override(by), credit, refunds: refunds.map(({ payment_id, amount }) => ({ payment_id, amount })), reason });
    if (r.status >= 300) return { failed: r, preview: prev, refunds };
    this.L.credit({ total: prev.total, components: prev.components });
    for (const f of refunds) this.L.refund(f.method, M(f.amount));
    return { order: r.json.order, preview: prev, refunds };
  }
}

// ---- Kitchen ---------------------------------------------------------------------
export class Kitchen {
  constructor(device, station) { this.device = device; this.station = station; }
  async board() { return (await http("GET", `/api/v1/kitchen/${this.station}/tickets`, { device: this.device })).json; }
  move(orderId, seq, what) { return http("POST", `/api/v1/kitchen/orders/${orderId}/tickets/${seq}/${what}`, { device: this.device }); }
  served(orderId, seqs) { return http("POST", `/api/v1/kitchen/orders/${orderId}/served`, { device: this.device, body: { ticket_seqs: seqs } }); }
  // make everything on the board: start, then bump (or bump at once)
  async makeAll({ start = true } = {}) {
    const b = await this.board(); let n = 0;
    for (const t of b.tickets.filter((t) => t.status === "fired" || t.status === "in_progress")) {
      if (start && t.status === "fired" && !b.skip_preparing) { const r = await this.move(t.order_id, t.ticket_seq, "start"); if (r.status !== 200) finding("KDS", "P1", `start refused: ${r.status} ${r.code}`); }
      const r = await this.move(t.order_id, t.ticket_seq, "bump"); if (r.status !== 200) finding("KDS", "P1", `bump refused: ${r.status} ${r.code}`); n++;
    }
    return n;
  }
}

// ---- A guest's phone ----------------------------------------------------------------
export class Phone {
  constructor(table) { this.code = state.tableCodes[table]; this.table = table; this.session = null; this.id = "ph" + Math.random().toString(36).slice(2, 12); }
  h() { return this.session ? { "X-Guest-Session": this.session } : {}; }
  async land() { const r = await http("GET", `/order/api/t/${this.code}`, { headers: this.h(), key: false }); if (r.json?.session) this.session = r.json.session; return r; }
  menu() { return http("GET", `/order/api/t/${this.code}/menu`, { headers: this.h(), key: false }); }
  async order(lines, key) { return http("POST", `/order/api/t/${this.code}/orders`, { headers: this.h(), key, body: { lines: lines.map(([name, qty, m = []]) => ({ item_id: item(name).id, qty, modifier_ids: mods(m).map((x) => x.modifier_id) })) } }); }
  async track(round) { const r = await http("GET", `/order/api/t/${this.code}/orders/${round}`, { headers: this.h(), key: false }); if (r.json?.session) this.session = r.json.session; return r; }
  bill() { return http("GET", `/order/api/t/${this.code}/bill?phone=${this.id}`, { headers: this.h(), key: false }); }
  paid() { return http("POST", `/order/api/t/${this.code}/bill/paid`, { headers: this.h() }); }
  receipt(bill) { return http("GET", `/order/api/t/${this.code}/receipts/${bill}`, { headers: this.h(), key: false }); }
}
export { M };

// Several ledgers kept at once: everything, the open shift, and each trading day.
export class Books {
  constructor(dayOf) { this.all = new Ledger("all"); this.shift = null; this.days = new Map(); this.shifts = []; this.dayOf = dayOf; }
  startShift(id, float) { this.shift = new Ledger("shift " + id); this.shift.float = float; this.shift.id = id; this.shifts.push(this.shift); }
  day(d = this.dayOf()) { if (!this.days.has(d)) this.days.set(d, new Ledger(d)); return this.days.get(d); }
  each(fn) { for (const l of [this.all, this.shift, this.day()]) if (l) fn(l); }
  payment(...a) { this.each((l) => l.payment(...a)); }
  paymentVoid(...a) { this.each((l) => l.paymentVoid(...a)); }
  refund(...a) { this.each((l) => l.refund(...a)); }
  invoice(...a) { this.each((l) => l.invoice(...a)); }
  credit(...a) { this.each((l) => l.credit(...a)); }
  addVoid(...a) { this.each((l) => l.addVoid(...a)); }
  addComp(...a) { this.each((l) => l.addComp(...a)); }
  addRemoved(...a) { this.each((l) => l.addRemoved(...a)); }
  addTipApproved(...a) { this.each((l) => l.addTipApproved(...a)); }
  addRounding(...a) { this.each((l) => l.addRounding(...a)); }
  addCash(...a) { this.each((l) => l.addCash(...a)); }
}
