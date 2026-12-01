// Till, kitchen and guest helpers for the simulation, an independent check of
// every order's arithmetic, and a ledger the Z-report is checked against.
import { state, http, money, finding, override, eq, csvRows } from "./lib.mjs";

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
// mods(["Oat milk", "Large"]): choices by name, or as {modifier_id} where a
// name is in more than one group.
export function mods(names) {
  return names.map((n) => {
    if (n && typeof n === "object") return { modifier_id: n.modifier_id };
    for (const g of Object.values(state.menu.groups)) if (g.mods[n]) return { modifier_id: g.mods[n].id };
    throw new Error("no choice " + n);
  });
}

// loadMenu reads the menu as the till sees it into state.menu, by name.
export async function loadMenu(device = "till") {
  const r = await http("GET", "/api/v1/menu", { device });
  if (r.status !== 200) throw new Error(`the menu: ${r.status} ${r.code || ""}`);
  const menu = r.json;
  state.menu = {
    items: Object.fromEntries(menu.items.map((i) => [i.name, { id: i.id, price: i.price.minor, station: i.station, course: i.course, tax_rate: i.tax_rate, exempt: !!i.tax_exempt, groups: i.modifier_groups }])),
    groups: Object.fromEntries(menu.modifier_groups.map((g) => [g.name, { id: g.id, min: g.min_select, max: g.max_select, mods: Object.fromEntries(g.modifiers.map((m) => [m.name, { id: m.id, price: m.price.minor, kind: m.kind, def: m.is_default }])) }])),
  };
  return menu;
}

const modPrice = (n) => { for (const g of Object.values(state.menu.groups)) if (g.mods[n]) return g.mods[n].price; throw new Error("no choice " + n); };
export const lineGross = (name, qty, modNames = [], price) => qty * ((price ?? item(name).price) + modNames.reduce((s, n) => s + modPrice(n), 0));

// ---- How a dish's rate is charged (internal/domain/tax) -----------------------------
// Rates are per 100,000: 5000 is 5%.
export const RATE_SCALE = 100000;
// Each tax profile turns a dish (its rate, and whether it is exempt) into the
// components that tax it. GST within one state is CGST and SGST (UTGST in a
// union territory) at half the rate each, to another state IGST at the rate;
// VAT one component at the rate; US sales tax the venue's jurisdiction rates
// on every dish not exempt, whatever its class's rate; composition and no tax
// none. Under GST and VAT a dish at 0 has none.
const UNION_TERRITORIES = ["04", "26", "31", "35", "38"];
export function gstIn({ state, supply } = {}) {
  const stateTax = UNION_TERRITORIES.includes(state) ? "UTGST" : "SGST";
  const across = supply && state && supply !== state;
  return (r, exempt) => {
    if (exempt || r === 0) return [];
    if (across) return [{ name: "IGST", rate: r }];
    if (r % 2 !== 0) throw new Error(`a GST rate of ${r} cannot be split into CGST and ${stateTax}: mez refuses it`);
    return [{ name: "CGST", rate: r / 2 }, { name: stateTax, rate: r / 2 }];
  };
}
export const usSalesTax = (jurisdiction) => (r, exempt) => (exempt ? [] : jurisdiction.map((c) => ({ name: c.name, rate: c.rate })));
export const SPLITS = {
  gst_in: gstIn(),
  vat_uk: (r, exempt) => (exempt || r === 0 ? [] : [{ name: "VAT", rate: r }]),
  gst_in_composition: () => [],
  none: () => [],
};
const PRICINGS = ["exclusive", "inclusive", "none"];

// allocate is money.Allocate: total spread over the weights by the largest
// remainder, each part total x weight / sum rounded down, the units left one
// each to the largest remainders, earliest first on a tie. How an order
// discount is shared over the lines (domain/order/totals.go, taxFigures).
export function allocate(total, weights) {
  const sum = weights.reduce((s, w) => s + w, 0);
  if (sum === 0) return total === 0 ? weights.map(() => 0) : null;
  const T = BigInt(total), S = BigInt(sum);
  let given = 0;
  const parts = [], rem = [];
  weights.forEach((w, i) => { const p = T * BigInt(w); parts.push(Number(p / S)); given += Number(p / S); rem.push({ i, r: p % S }); });
  rem.sort((a, b) => (a.r === b.r ? a.i - b.i : a.r > b.r ? -1 : 1));
  for (let k = 0; k < total - given; k++) parts[rem[k].i]++;
  return parts;
}

// reconcile is internal/domain/tax's settling, for one component on the
// lines of one set: each line's tax is its base x rate, half to even; the
// set's is their summed base x rate rounded once; the difference goes a unit
// at a time to the lines rounded furthest the other way, earliest first.
function reconcile(lines, j, rate) {
  let rounded = 0, sum = 0;
  const cands = lines.map((x) => { const t = halfEven(x.base * rate, RATE_SCALE); x.tax[j] = t; rounded += t; sum += x.base; return { x, res: x.base * rate - t * RATE_SCALE }; });
  let diff = halfEven(sum * rate, RATE_SCALE) - rounded;
  const step = diff < 0 ? -1 : 1; diff = Math.abs(diff);
  cands.sort((a, b) => (step > 0 ? b.res - a.res : a.res - b.res)); // stable: line order on a tie
  for (let k = 0; k < diff && k < cands.length; k++) cands[k].x.tax[j] += step;
  return diff <= cands.length;
}

// ---- The independent check of one order ---------------------------------------
// It works the order out again from what it is made of, the way mez does:
// each line's price and choices, the discounts the order lists, the menu's
// rates and the venue's profile; and holds every figure the server answered
// to it. What a line says it comes to is never the starting point.
// rates: item_id -> {rate, exempt}, as the menu has them (or as they were,
// where a script changed a rate with the order open).
function currentRates() {
  const m = {}; for (const i of Object.values(state.menu.items)) m[i.id] = { rate: i.exempt ? 0 : i.tax_rate, exempt: i.exempt };
  return m;
}

// packing is what the check knows of the dishes' packing, by item id, in
// minor units (ADR-627): a script that gave a dish one says so, and the check
// prices a takeaway's or a delivery's line with it and a table's without,
// by its own reading of the order's service. With none, no line may have any.
export function audit(order, where, { pricing = "exclusive", rates, split = SPLITS.gst_in, packing = {} } = {}) {
  if (!PRICINGS.includes(pricing)) throw new Error(`audit: pricing is one of ${PRICINGS.join(", ")}, not ${JSON.stringify(pricing)}`);
  const bad = (text) => finding("CALC", "P0", `${where} ${order.id} #${order.number}: ${text}`);
  const R = rates || currentRates();
  const t = order.totals; let ok = true;
  const check = (a, b, text) => { if (a !== b) { ok = false; bad(`${text}: ${a} != ${b}`); } };
  const missing = TOTALS.filter((k) => !t || !(k in t));
  if (missing.length) { bad(`${missing.map((k) => "totals." + k).join(", ")} not in the order: the server's shape has changed under the check`); return false; }

  // The discounts the order lists, each with the value mez gave it; a line's
  // own is the sum of those on it, and a line not active has none.
  const listed = order.discounts || [];
  const orderOff = listed.filter((d) => d.scope === "order").reduce((s, d) => s + M(d.value), 0);
  const onLine = (id) => listed.filter((d) => d.scope === "line" && d.line_id === id).reduce((s, d) => s + M(d.value), 0);

  let gross = 0, voided = 0, comped = 0, ownDisc = 0, packed = 0;
  const active = [];
  const leaves = order.service !== "dine_in";
  for (const l of order.lines) {
    const pack = leaves ? (packing[l.item_id] || 0) : 0;
    check(M(l.packing), pack, `line ${l.id} ${l.name} packing in its price`);
    const g = l.qty * (M(l.unit_price) + pack + (l.modifiers || []).reduce((s, m) => s + M(m.price), 0));
    check(M(l.gross), g, `line ${l.id} ${l.name} gross`);
    if (l.status === "active") packed += l.qty * pack;
    if (!LINE_STATUSES.includes(l.status)) { ok = false; bad(`line ${l.id} ${l.name} is ${JSON.stringify(l.status)}, which the check does not know`); continue; }
    if (l.status !== "active") {
      if (l.status === "voided") voided += g; else comped += g;
      check(M(l.due), 0, `${l.status} line ${l.id} due`); check(M(l.tax), 0, `${l.status} line ${l.id} tax`);
      check(onLine(l.id), 0, `${l.status} line ${l.id}: a discount listed on it with a value`);
      continue;
    }
    const own = onLine(l.id);
    check(M(l.discount), own, `line ${l.id} ${l.name} discount = the line discounts listed on it`);
    if (own > g) { ok = false; bad(`line ${l.id} ${l.name}: worth ${g}, its own discount ${own}`); }
    gross += g; ownDisc += own;
    const rr = R[l.item_id];
    // A dish the check has no rate for is not passed as untaxed.
    if (!Number.isInteger(rr?.rate)) { ok = false; bad(`line ${l.id} ${l.name}: no tax rate known for item ${l.item_id}`); continue; }
    active.push({ l, net: g - own, rate: rr.rate, exempt: !!rr.exempt, tax: [] });
  }
  check(M(t.gross), gross, "totals.gross");
  check(M(t.packing), packed, "totals.packing");
  check(M(t.voided), voided, "totals.voided");
  check(M(t.comped), comped, "totals.comped");
  check(M(t.line_discounts), ownDisc, "line discounts = the line discounts listed");
  check(M(t.order_discounts), orderOff, "order discounts = the order discounts listed");
  const sub = gross - ownDisc - orderOff;
  check(M(t.subtotal), sub, "subtotal");

  // The order discount shared over the active lines by what each is worth,
  // and each line's amount before tax what that leaves it.
  const shares = allocate(orderOff, active.map((x) => x.net));
  if (!shares) { ok = false; bad(`an order discount of ${orderOff} on lines worth nothing`); return false; }
  active.forEach((x, i) => { x.share = shares[i]; x.amount = x.net - x.share; });

  // Tax, as internal/domain/tax works it out: a line's base is its amount, or
  // with tax inside its amount with the tax backed out (x 100% / (100% + its
  // rates), half to even); the lines sharing one set of components are taxed
  // together, settled line by line (reconcile); with tax inside a line's
  // taxable value is its amount less its tax, so it comes to its price.
  const sets = new Map();
  for (const x of active) {
    x.cs = split(x.rate, x.exempt);
    if (!x.cs.length) continue;
    const all = x.cs.reduce((s, c) => s + c.rate, 0);
    x.base = pricing === "inclusive" ? halfEven(x.amount * RATE_SCALE, RATE_SCALE + all) : x.amount;
    const key = x.cs.map((c) => `${c.name}@${c.rate}`).join("|");
    if (!sets.has(key)) sets.set(key, { cs: x.cs, lines: [] });
    sets.get(key).lines.push(x);
  }
  for (const s of sets.values()) s.cs.forEach((c, j) => { if (c.rate && !reconcile(s.lines, j, c.rate)) { ok = false; bad(`${c.name} ${c.rate} cannot be settled over its ${s.lines.length} line(s)`); } });
  const want = new Map(); // "CGST@2500" -> its taxable value and tax, as the check works them out
  let tax = 0, total = 0;
  for (const x of active) {
    const { l } = x;
    const tx = x.cs.reduce((s, c, j) => s + (c.rate ? x.tax[j] : 0), 0);
    const taxable = pricing === "exclusive" ? x.amount : x.amount - tx;
    const due = taxable + tx;
    if (!x.cs.length && M(l.tax) !== 0) {
      ok = false;
      bad(x.rate === 0 || x.exempt ? `line ${l.id} ${l.name} is untaxed (rate 0) and carries tax ${M(l.tax)}` : `line ${l.id} ${l.name} carries tax ${M(l.tax)} where the venue's profile charges none at ${x.rate}`);
    } else if (M(l.tax) !== tx) {
      ok = false;
      bad(`line ${l.id} ${l.name}: tax ${M(l.tax)} on a base of ${x.base} at ${x.cs.map((c) => `${c.name} ${c.rate}`).join(" + ")}, which comes to ${tx}`);
    }
    if (M(l.due) !== due) { ok = false; bad(`line ${l.id} ${l.name} comes to ${M(l.due)}; worth ${x.net} after its own discount, less its fair share ${x.share} of the order's ${orderOff}, with tax ${tx}, it comes to ${due}`); }
    tax += tx; total += due;
    x.cs.forEach((c, j) => { const k = `${c.name}@${c.rate}`, w = want.get(k) || { taxable: 0, amount: 0 }; w.taxable += taxable; w.amount += c.rate ? x.tax[j] : 0; want.set(k, w); });
  }
  check(M(t.tax), tax, "totals.tax = the lines' tax");
  check(M(t.total), total, "totals.total = what the lines come to");
  check(M(t.taxable), total - tax, "taxable = total - tax");
  if (pricing === "exclusive") check(M(t.taxable), sub, "taxable = subtotal (tax added on top)");
  else check(M(t.total), sub, "total = subtotal (tax inside)");

  // The breakdown by component, as the receipt prints it.
  const comps = order.tax?.components || [];
  if (M(t.tax) !== 0 && !comps.length) { ok = false; bad(`tax of ${M(t.tax)} with no breakdown by component`); }
  let compSum = 0; const atRate = new Map();
  for (const c of comps) {
    compSum += M(c.amount);
    if (!Number.isInteger(c.rate)) { ok = false; bad(`${c.name} has no whole-number rate: ${JSON.stringify(c.rate)}`); continue; }
    if (!atRate.has(c.rate)) atRate.set(c.rate, []);
    atRate.get(c.rate).push(c);
    const w = want.get(`${c.name}@${c.rate}`);
    if (!w) { if (M(c.amount) || M(c.taxable)) { ok = false; bad(`${c.name} ${c.rate} (taxable ${M(c.taxable)}, tax ${M(c.amount)}) is a component of no dish on the order`); } continue; }
    check(M(c.taxable), w.taxable, `${c.name} ${c.rate} taxable = its lines' taxable value`);
    check(M(c.amount), w.amount, `${c.name} ${c.rate} = its lines' base x rate, rounded once`);
  }
  for (const [k, w] of want) if ((w.amount || w.taxable) && !comps.some((c) => `${c.name}@${c.rate}` === k)) { ok = false; bad(`no ${k} component for taxable ${w.taxable}`); }
  check(compSum, M(t.tax), "sum of tax components = tax");
  for (const [rate, cs] of atRate) {
    const c = cs.find((x) => x.name === "CGST"), s = cs.find((x) => x.name === "SGST" || x.name === "UTGST");
    if (c && s) { check(M(c.amount), M(s.amount), `CGST = SGST at ${rate}`); check(M(c.taxable), M(s.taxable), `CGST/SGST taxable at ${rate}`); }
  }
  const paid = (order.tenders || []).filter((x) => x.status !== "voided").reduce((s, x) => s + M(x.amount), 0);
  const tips = (order.tenders || []).filter((x) => x.status !== "voided").reduce((s, x) => s + M(x.tip), 0);
  const refunded = (order.refunds || []).reduce((s, x) => s + M(x.amount), 0);
  // A note's TOTAL as printed is its total with the round-off it booked back, on the one that took a
  // rounded bill to nothing (ADR-695); an older build's has neither the round-off nor the refund.
  const credited = (order.credits || []).reduce((s, x) => s + M(x.total) + M(x.round_off), 0);
  for (const x of order.credits || []) if (x.refund !== undefined) check(M(x.refund), M(x.total) + M(x.round_off), `${x.credit_no}: what it gave back = its total + its round-off`);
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
    this.packing = { count: 0, amount: 0 };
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
    // The packing in the bill's gross, which audit() worked out for itself (ADR-632).
    if (M(t.packing) > 0) { this.packing.count++; this.packing.amount += M(t.packing); }
  }
  credit(note) { this.credits.count++; this.credits.amount += M(note.total); for (const c of note.components || []) { const k = c.name + "@" + c.rate; const e = this.tax.get(k) || { taxable: 0, amount: 0 }; e.taxable -= M(c.taxable); e.amount -= M(c.amount); this.tax.set(k, e); } }
  get sales() { const s = { bills: this.invoices.length, gross: 0, discounts: 0, taxable: 0, tax: 0, total: 0, covers: 0 }; for (const i of this.invoices) { s.gross += i.gross; s.discounts += i.discounts; s.taxable += i.taxable; s.tax += i.tax; s.total += i.total; s.covers += i.covers; } s.net = s.gross - s.discounts; s.net_of_credits = s.total - this.credits.amount; return s; }
  get expectedCash() { const c = this.m("cash"); return this.float + this.cashIn - this.cashOut + c.taken + this.cashTips - c.voided - c.refunded; }
}

// checkLedgers holds a shift's ledger entries file (the "tally" export) to
// its Z-report (RC-5, Phase 20 Task 65b): each voucher, by its type and
// number, balances; each payment ledger comes to the report's payments by
// that method, and Round off to its cash rounding. It gives the vouchers
// that are not a document's, the moves, as "Receipt #0060 open".
export function checkLedgers(text, report, where) {
  const rows = csvRows(text), head = rows[0], col = (n) => head.indexOf(n);
  const paise = (s) => Math.round(Number(String(s || "").replace(/,/g, "")) * 100) || 0;
  const voucher = (r) => `${r[col("Voucher Type")]} ${r[col("Voucher No")]}`;
  const sums = new Map(), about = new Map();
  for (const r of rows.slice(1)) {
    sums.set(voucher(r), (sums.get(voucher(r)) || 0) + paise(r[col("Debit")]) - paise(r[col("Credit")]));
    // One voucher is one date and one invoice: two bills under one number are two vouchers merged.
    const what = `${r[col("Date")]} ${r[col("Reference")]}`;
    if (about.has(voucher(r)) && about.get(voucher(r)) !== what) finding("TALLY", "P0", `${where}: ${voucher(r)} is two vouchers, ${about.get(voucher(r))} and ${what}`);
    about.set(voucher(r), what);
  }
  const off = [...sums].filter(([, s]) => s !== 0);
  if (off.length) finding("TALLY", "P0", `${where}: ${off.length} vouchers do not balance, e.g. ${off.slice(0, 3).map(([k, s]) => `${k} off by ${s}`).join("; ")}`);
  const ledger = (name) => rows.slice(1).filter((r) => r[col("Ledger")] === name).reduce((s, r) => s + paise(r[col("Debit")]) - paise(r[col("Credit")]), 0);
  for (const [name, method] of [["Cash", "cash"], ["Card", "card"], ["UPI", "upi"], ["Other payments", "other"]]) {
    const p = (report.payments || []).find((x) => x.method === method);
    eq(ledger(name), p ? M(p.net) : 0, "TALLY-PAID", "P1", `${where}: the ledger entries file's ${name} ledger is the Z-report's ${method} payments`);
  }
  eq(-ledger("Round off"), M(report.balance.parts.rounding), "TALLY-PAID", "P1", `${where}: the ledger entries file's Round off is the Z-report's cash rounding`);
  return [...new Set(rows.slice(1).filter((r) => !["Sales", "Credit Note"].includes(r[col("Voucher Type")])).map(voucher))];
}

// Compare a Z-report (or a range report's totals) with the ledger.
// A report issued before the parts were counted (opts.before, a shift an
// older build closed) keeps its one figure and has no parts (ADR-549); one
// that has them is held to them all the same.
export function checkZ(z, L, where, opts = {}) {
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
  // A report issued before packing was counted has none, and sold none (ADR-632).
  c(r.packing?.count ?? 0, L.packing.count, "bills with packing", "P1"); c(M(r.packing?.amount), L.packing.amount, "packing in the gross", "P1");
  c(M(r.tips), L.tips, "tips");
  const removedCount = (r.removed || []).reduce((a, x) => a + x.count, 0), removedAmt = (r.removed || []).reduce((a, x) => a + M(x.amount), 0);
  c(removedCount, L.removed.count, "removed-before-kitchen count", "P2"); c(removedAmt, L.removed.amount, "removed-before-kitchen amount", "P2");
  // Where payments and sales differ (EC-6, ADR-549): the parts make the
  // difference to the paisa, and their rounding is the simulation's own.
  const bal = r.balance, parts = bal && bal.parts;
  if (!parts) { if (!opts.before) { ok = false; finding("Z-PARTS", "P1", `${where}: the balance does not say where its difference came from`); } }
  else {
    c(M(parts.rounding) + M(parts.taken_on_open) - M(parts.taken_earlier) + M(parts.other), M(bal.difference), "the balance's parts against its difference");
    c(M(parts.rounding), L.rounding, "cash rounding", "P1");
  }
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
  // received is the cash handed over (ADR-624); none says nothing of the notes, as a till from before.
  async pay(o, method, amount, { tip = 0, by, reference, received } = {}) {
    const body = { method, amount: money(amount) }; if (tip) body.tip = money(tip); if (reference) body.reference = reference; if (received) body.received = money(received); if (by) Object.assign(body, override(by));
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
    // pay the credit back against the tenders, in order, as far as each allows: what goes back, its
    // round off with it on the note that takes a rounded bill to nothing (ADR-695); an older build's
    // preview, driven by the upgrade test, has only its total
    let left = M(prev.refund ?? prev.total); const refunds = [];
    for (const tnd of order.tenders.filter((x) => x.status !== "voided" && (!refundsOf || refundsOf.includes(x.method)))) {
      if (left <= 0) break; const room = M(tnd.amount) - M(tnd.refunded); const take = Math.min(room, left); if (take <= 0) continue;
      refunds.push({ payment_id: tnd.id, amount: money(take), method: tnd.method }); left -= take;
    }
    const r = await this.a.req("POST", `/api/v1/orders/${o.id}/credit-notes`, { ...override(by), credit, refunds: refunds.map(({ payment_id, amount }) => ({ payment_id, amount })), reason });
    if (r.status >= 300) return { failed: r, preview: prev, refunds };
    this.L.credit({ total: prev.total, components: prev.components });
    // A round-off booked back undoes the invoice's in the balance (ADR-695), as the Z-report does.
    if (M(prev.round_off)) this.L.addRounding(-M(prev.round_off));
    for (const f of refunds) this.L.refund(f.method, M(f.amount));
    return { order: r.json.order, preview: prev, refunds };
  }
}

// ---- Kitchen ---------------------------------------------------------------------
// setPacking saves a dish's packing as the owner's form does: the whole
// dish, as the editor has it, with the packing (0 clears it).
export async function setPacking(owner, name, minor) {
  const it = (await owner.must("GET", "/api/v1/menu/editor")).items.find((i) => i.name === name);
  if (!it) throw new Error("no item " + name);
  const body = { category_id: it.category_id, name: it.name, price: it.price, hsn: it.hsn, tax_class_id: it.tax_class_id, station_id: it.station_id, course_id: it.course_id,
    description: it.description, diet: it.diet, gluten_free: it.gluten_free, popular: it.popular, shortcode: it.shortcode };
  if (minor > 0) body.packing = { minor, currency: it.price.currency };
  await owner.must("PUT", `/api/v1/menu/items/${it.id}`, body);
}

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
