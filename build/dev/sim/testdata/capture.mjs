// Records shift.json, the fixture books.test.mjs spoils: one short shift on
// a venue made from nothing, with a line removed before the kitchen, a void,
// a comp, an untaxed dish, one at 40%, an order discount, a tip, cash
// rounded to the rupee, one dish on three lines whose tax is settled on the
// first, and a table bill credited and refunded in part. Every
// order is audited and the Z-report held to the ledger first: a fixture the
// checks do not pass is not written.
//
//   make sim-build && node build/dev/sim/testdata/capture.mjs
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { Actor, INR, setClock, advance, findings, state } from "../lib.mjs";
import { Till, Kitchen, Ledger, audit, checkZ, M } from "../pos.mjs";
import { makeVenue } from "../venue.mjs";

const OUT = path.join(path.dirname(fileURLToPath(import.meta.url)), "shift.json");
const v = await makeVenue({ quiet: true });
const before = findings.length;
let fixture;
try {
  await setClock("2026-11-16 08:00");
  const meera = await new Actor("meera", "till").signIn();
  const arjun = await new Actor("arjun", "till").signIn();
  const L = new Ledger("capture");
  const sh = await meera.must("POST", "/api/v1/shift/open", { total: INR(200000) });
  L.float = 200000;
  const till = new Till(meera, L);
  const line = (o, name) => o.lines.find((l) => l.name === name && l.status === "active").id;

  // A counter sale with everything a bill can have before it is paid.
  await advance(300);
  let mix = await till.open({ covers: 2 });
  for (const [name, qty, choices] of [["Cappuccino", 2, ["Oat milk", "Large"]], ["Banana", 1, []], ["Cola Can 330ml", 1, []], ["Masala Dosa", 1, ["Medium"]], ["Fresh Lime Soda", 1, []]]) {
    ({ order: mix } = await till.add(mix, name, qty, choices));
  }
  mix = await till.remove(mix, line(mix, "Fresh Lime Soda"));
  mix = await till.send(mix);
  mix = await till.voidLine(mix, line(mix, "Cola Can 330ml"), "arjun", "guest_changed_mind");
  mix = await till.comp(mix, line(mix, "Masala Dosa"), "arjun", "long_wait");
  mix = await till.discount(mix, "arjun", { scope: "order", kind: "pct", basis_points: 1000, reason: "regular" });
  mix = await till.pay(mix, "card", M(mix.totals.total), { tip: 2000, reference: "slip 1" });

  // The audit's S1: cash, rounded to the rupee.
  await advance(300);
  let cash = await till.open({ covers: 1 });
  ({ order: cash } = await till.add(cash, "Cappuccino", 1, ["Regular milk", "Regular"]));
  ({ order: cash } = await till.add(cash, "Butter Croissant", 1));
  cash = await till.pay(cash, "cash", M(cash.totals.cash_due));

  // One dish on three lines: each line's CGST rounds 201.25 down, the three
  // together round 603.75 up, so one unit goes to one of three equal lines,
  // the earliest (internal/domain/tax, reconcile).
  await advance(300);
  let tie = await till.open({ covers: 3 });
  for (let i = 0; i < 3; i++) ({ order: tie } = await till.add(tie, "Filter Coffee", 1, ["Regular milk"]));
  tie = await till.pay(tie, "card", M(tie.totals.total), { reference: "slip 3" });

  // A table, paid by card, closed, then one lassi credited back to the card.
  await advance(600);
  let table = await till.open({ table: "T3", covers: 2 });
  ({ order: table } = await till.add(table, "Paneer Tikka Sandwich", 1, ["Cheese slice"]));
  ({ order: table } = await till.add(table, "Mango Lassi", 2));
  table = await till.send(table);
  table = await till.pay(table, "card", M(table.totals.total), { reference: "slip 2" });
  table = await till.close(table);
  const cn = await till.creditNote(table, "arjun", { lines: [{ line_id: line(table, "Mango Lassi"), qty: 1 }] }, ["card"], "too sweet");
  if (cn.failed) throw new Error(`the credit note was refused: ${cn.failed.status} ${cn.failed.code}`);

  for (const k of [new Kitchen("kitchen", "kitchen"), new Kitchen("bar", "bar")]) await k.makeAll();

  await advance(3600);
  const count = await meera.must("POST", `/api/v1/shift/${sh.id}/count`, { total: INR(L.expectedCash) });
  if (count.reconciliation.reason_required) await meera.must("POST", `/api/v1/shift/${sh.id}/reason`, { reason: "none" });
  await arjun.must("POST", `/api/v1/shift/${sh.id}/close`);
  const z = await arjun.must("GET", `/api/v1/shift/${sh.id}/z-report`);

  const orders = {};
  for (const [k, o] of Object.entries({ mix, cash, tie, table })) orders[k] = await arjun.must("GET", `/api/v1/orders/${o.id}`);
  const ids = new Set(Object.values(orders).flatMap((o) => o.lines.map((l) => l.item_id)));
  const rates = Object.fromEntries(Object.values(state.menu.items).filter((i) => ids.has(i.id)).map((i) => [i.id, { rate: i.exempt ? 0 : i.tax_rate, exempt: i.exempt }]));
  for (const [k, o] of Object.entries(orders)) audit(o, `fixture ${k}`, { rates });
  checkZ(z, L, "fixture Z");
  fixture = { recorded: new Date().toISOString().slice(0, 10), version: (await (await fetch(state.base + "/api/v1/health")).json()).version, rates, orders, z, ledger: { ...L, tax: [...L.tax] } };
} finally {
  await v.stop();
  fs.rmSync(v.dir, { recursive: true, force: true });
}
const fresh = findings.slice(before);
if (fresh.length) {
  console.error(`not written: the checks found ${fresh.length} thing(s) in the shift:`);
  for (const f of fresh) console.error(`  ${f.id} [${f.sev}] ${f.text}`);
  process.exit(1);
}
fs.writeFileSync(OUT, JSON.stringify(fixture, null, 1) + "\n");
console.log(`wrote ${OUT}: ${Object.keys(fixture.orders).length} orders and their shift's Z-report, every check passed`);
