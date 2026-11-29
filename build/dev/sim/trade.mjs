// A day's ordinary trade, drawn from a seeded generator so a run repeats:
// counter sales of one to three dishes paid in cash, card or UPI, and table
// sales of two to five sent to the kitchen, cooked, sometimes discounted,
// voided or comped, paid in one or two tenders and cleared. The days after
// Monday (days.mjs) trade with it, and so does the soak (soak.mjs).
import { state, INR, finding, advance } from "./lib.mjs";
import { Till, Kitchen, audit, M } from "./pos.mjs";
import { TIPS_MAX_PERCENT } from "./configure.mjs";

// rng is a small seeded generator (mulberry32): the same seed, the same
// draws, so a run can be repeated.
export function rng(seed) {
  let s = seed;
  return () => {
    s |= 0; s = (s + 0x6d2b79f5) | 0;
    let t = Math.imul(s ^ (s >>> 15), 1 | s);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

// The tables a generated table sale takes in turn.
export const FREE_TABLES = ["T1", "T2", "T3", "T4", "T5", "T6", "T7", "P1", "P2", "P3", "P4"];

// choicesFor draws a dish's choices: one of each group it must choose from,
// and now and then one of a group it may.
export function choicesFor(name, rnd) {
  const pick = (a) => a[Math.floor(rnd() * a.length)];
  const out = [];
  for (const gid of state.menu.items[name].groups) {
    const g = Object.values(state.menu.groups).find((x) => x.id === gid); if (!g) continue;
    const opts = Object.keys(g.mods);
    if (g.min >= 1) out.push(pick(opts)); else if (rnd() < 0.3 && opts.length) out.push(pick(opts));
  }
  return out;
}

// overCeiling is whether a tip on a payment of amount needs a manager's
// approval: over TIPS_MAX_PERCENT of it, rounded up (order.TipCeiling).
export const overCeiling = (tip, amount) => tip > Math.ceil((amount * TIPS_MAX_PERCENT) / 100);

// trader sells with the actors in A (by name, signed in; an actor signed in
// again later is read from A at each sale) into the books B. names is the
// dishes it picks from, every one on the menu unless given; the caller may
// take a retired one out of the list it returns. manager approves the
// discounts, voids and comps.
export function trader({ A, B, seed, names = Object.keys(state.menu.items), manager = "arjun", counter = ["meera", "arjun", "anna"], waiters = ["kabir", "lakshmi"] }) {
  const rnd = rng(seed);
  const pick = (a) => a[Math.floor(rnd() * a.length)];
  const kds = new Kitchen("kitchen", "kitchen"), bar = new Kitchen("bar", "bar");
  const cook = async () => { await kds.makeAll(); await bar.makeAll({ start: false }); };
  let tableTurn = 0;

  async function counterSale(who) {
    const t = new Till(A[who], B); let o = await t.open();
    const n = 1 + Math.floor(rnd() * 3);
    for (let i = 0; i < n; i++) { const nm = pick(names); ({ order: o } = await t.add(o, nm, 1 + Math.floor(rnd() * 2), choicesFor(nm, rnd))); }
    audit(o, "counter");
    const method = pick(["cash", "cash", "card", "upi"]);
    const tip = method === "card" && rnd() < 0.3 ? Math.floor(M(o.totals.total) / 1000) * 100 : 0;
    o = await t.pay(o, method, method === "cash" ? M(o.totals.cash_due) : M(o.totals.total), { tip });
    audit(o, "counter paid");
    if (o.status !== "closed") finding("COUNTER-CLOSE", "P0", `a generated counter sale did not close: ${o.id} ${o.status}`);
    return o;
  }

  async function tableSale(who) {
    const table = FREE_TABLES[tableTurn++ % FREE_TABLES.length];
    const t = new Till(A[who], B); let o = await t.open({ table, covers: 1 + Math.floor(rnd() * 5) });
    const n = 2 + Math.floor(rnd() * 4); const lines = [];
    for (let i = 0; i < n; i++) { const nm = pick(names); const r = await t.add(o, nm, 1 + Math.floor(rnd() * 3), choicesFor(nm, rnd)); o = r.order; lines.push(r.line); }
    o = await t.send(o);
    if (o.lines.some((l) => !l.sent)) { const r = await A[who].post(`/api/v1/orders/${o.id}/courses/2/fire`); if (r.status === 200) o = r.json.order; }
    await cook();
    const roll = rnd();
    if (roll < 0.15) o = await t.discount(o, manager, { scope: "order", kind: "pct", basis_points: pick([500, 1000, 1250, 2000]), reason: "regular" });
    else if (roll < 0.25) o = await t.discount(o, manager, { scope: "line", line_id: lines[0], kind: "amount", amount: INR(1000), reason: "voucher" });
    else if (roll < 0.33 && lines.length > 2) o = await t.voidLine(o, lines[1], manager, "guest_changed_mind");
    else if (roll < 0.38) o = await t.comp(o, lines[0], manager, "regular");
    audit(o, "table");
    if (M(o.totals.total) === 0) { o = await t.close(o); await A[who].post(`/api/v1/floor/tables/${state.tables[table]}/clear`); return o; }
    if (rnd() < 0.35) { // two tenders
      const half = Math.floor(M(o.totals.total) / 2);
      // a tip over the ceiling, on a small bill's half, is approved by the manager, as at the till
      const tip = rnd() < 0.5 ? 2000 : 0;
      o = await t.pay(o, "card", half, { tip, by: overCeiling(tip, half) ? manager : undefined });
      o = await t.pay(o, "cash", M(o.totals.cash_due));
    } else { const method = pick(["cash", "card", "upi"]); o = await t.pay(o, method, method === "cash" ? M(o.totals.cash_due) : M(o.totals.total)); }
    audit(o, "table paid");
    o = await t.close(o);
    await A[who].post(`/api/v1/floor/tables/${state.tables[table]}/clear`);
    return o;
  }

  // sale is one generated sale: at the counter six times in ten, else at a table.
  const sale = async () => (rnd() < 0.6 ? counterSale(pick(counter)) : tableSale(pick(waiters)));

  // trade makes n sales, the venue's clock moved on by minutes before each.
  async function trade(n, { minutes = 5 } = {}) {
    const out = [];
    for (let i = 0; i < n; i++) { await advance(minutes * 60); out.push(await sale()); }
    return out;
  }

  return { rnd, pick, names, cook, counterSale, tableSale, sale, trade };
}
