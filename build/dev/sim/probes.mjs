// Probes the days did not reach (the audit's probes.mjs, ADR-537): cash on
// an exact half rupee, one order from many hands at once (24 lines and 8
// payments at the same instant, two closes), a bill of 120 lines, a bill that
// comes to nothing, credit notes on bills rounded in cash (EC-1, ADR-544),
// a dish and a choice sold out by their stock (EC-8, ADR-618), and the
// shift counted and closed from two tills at once.
// sim.mjs runs it on the venue after the days; alone, on a venue whose days
// have run:
//
//   node build/dev/sim/probes.mjs --dir <venue folder> [--bin <mez-sim>] [--port <n>]
import fs from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";
import { state, save, Actor, INR, finding, findings, eq, assert, expectStatus, scenario, override, setClock, sleep, ROOT, options } from "./lib.mjs";
import { Till, Kitchen, audit, item, mods, M } from "./pos.mjs";
import { alone } from "./alone.mjs";

// A ledger that keeps nothing: the probes hold each answer to itself, not a
// shift's books.
const stub = { payment() {}, paymentVoid() {}, refund() {}, invoice() {}, credit() {}, addVoid() {}, addComp() {}, addRemoved() {}, addTipApproved() {}, addRounding() {}, addCash() {} };

export async function probes() {
  if (!state.fyEdge) throw new Error(`the days after have not run on ${ROOT}: the probes start where they left off (sim.mjs runs them in order)`);
  if (state.probed) throw new Error(`the probes have already run on ${ROOT}: a venue's clock does not go back`);
  const seenBefore = findings.length;
  const notes = [];
  const note = (s) => { notes.push(s); if (options.echo && options.notes) console.log("   " + s); };
  await setClock("2027-04-02 09:00");
  const meera = await new Actor("meera", "till").signIn(), arjun = await new Actor("arjun", "till").signIn(), kabir = await new Actor("kabir", "tablet").signIn(), lakshmi = await new Actor("lakshmi", "tablet").signIn();
  const till = new Till(meera, stub);
  const sh = await meera.post("/api/v1/shift/open", { total: INR(200000) });
  note(`the probes' shift: ${sh.status} ${sh.json?.id}`);

  await scenario("cash on an exact half rupee", async () => {
    // 130.00 + 5% = 136.50 ; 110.00 + 5% = 115.50 ; 90 + 5% = 94.50 ; 150 + 5% = 157.50
    const rows = [];
    for (const [name, m] of [["Masala Omelette", ["Medium"]], ["Idli Sambar", []], ["Fresh Lime Soda", []], ["Chocolate Brownie", []], ["Gulab Jamun", []]]) {
      let o = await till.open(); ({ order: o } = await till.add(o, name, 1, m));
      rows.push(`${(M(o.totals.total) / 100).toFixed(2)} -> ${(M(o.totals.cash_due) / 100).toFixed(2)}`);
      o = await till.pay(o, "cash", M(o.totals.cash_due));
    }
    note("total -> cash asked: " + rows.join(" | "));
    const downs = rows.filter((r) => { const [a, b] = r.split(" -> ").map(Number); return Math.round(a * 100) % 100 === 50 && b < a; });
    const ups = rows.filter((r) => { const [a, b] = r.split(" -> ").map(Number); return Math.round(a * 100) % 100 === 50 && b > a; });
    // Half up is the venue's rule unless the owner chooses (ADR-548): no exact half goes down.
    if (downs.length) finding("ROUND-HALF", "P2", `cash on an exact 50 paise rounds down: ${downs.join(", ")}${ups.length ? `, while ${ups.join(", ")} round up` : ""}. A cashier and a guest expect 50 paise to round up every time (the usual practice in India), and the venue's rule is half up`);
    if (!ups.length) finding("ROUND-HALF", "P2", `no bill in the probe came to an exact 50 paise to show the rule (${rows.join(" | ")}): the probe's dishes have changed`);

    // The owner's other choice, half to even, rounds the next 136.50 down, and
    // an order opened before the change keeps half up (ADR-548).
    const priya = await new Actor("priya", "office").signIn();
    const num = (await priya.get("/api/v1/settings/numbering")).json;
    const save = (rule) => priya.put("/api/v1/settings/numbering", {
      invoice_series: num.invoice_series, credit_series: num.credit_series, invoice_prefix: num.invoice_prefix, credit_prefix: num.credit_prefix,
      template: num.template, financial_year_start_month: num.financial_year_start_month, cash_rounding_step: num.cash_rounding_step,
      cash_rounding_rule: rule,
    });
    let kept = await till.open(); ({ order: kept } = await till.add(kept, "Masala Omelette", 1, ["Medium"]));
    try {
      const chose = await save("half_even");
      let even = await till.open(); ({ order: even } = await till.add(even, "Masala Omelette", 1, ["Medium"]));
      kept = await till.get(kept);
      note(`half to even chosen (${chose.status}): a new 136.50 asks ${M(even.totals.cash_due)}, one opened before asks ${M(kept.totals.cash_due)}`);
      if (chose.status !== 200 || M(even.totals.cash_due) !== 13600 || M(kept.totals.cash_due) !== 13700) {
        finding("ROUND-HALF", "P2", `the venue's choice of half to even is not what the next order rounds by, or an open order took it: ${chose.status}, new ${M(even.totals.cash_due)}, open ${M(kept.totals.cash_due)}`);
      }
      for (const o of [kept, even]) await till.pay(o, "cash", M(o.totals.cash_due));
    } finally {
      // Half up again whatever happened, or every probe after would round by the wrong rule.
      const back = await save("half_up");
      if (back.status !== 200) finding("ROUND-HALF", "P2", `half up could not be chosen again: ${back.status}`);
    }
  });

  await scenario("one order, many hands at once", async () => {
    let o = await new Till(kabir, stub).open({ table: "T6", covers: 6 });
    const body = (n) => ({ item_id: item(n).id, qty: 1, course: item(n).course, modifiers: [] });
    const rs = await Promise.all(Array.from({ length: 24 }, (_, i) => (i % 2 ? kabir : lakshmi).post(`/api/v1/orders/${o.id}/lines`, body(["Espresso", "Idli Sambar", "Gulab Jamun", "Masala Chai"][i % 4]))));
    const okc = rs.filter((r) => r.status === 200).length; const codes = [...new Set(rs.filter((r) => r.status !== 200).map((r) => `${r.status} ${r.code}`))];
    o = await till.get(o);
    note(`24 lines added at the same instant from two tablets: ${okc} accepted${codes.length ? ", refused: " + codes.join(", ") : ""}; the order holds ${o.lines.length} lines, last_seq ${o.last_seq}`);
    eq(o.lines.length, okc, "CONCURRENT-LINES", "P0", "every accepted line is on the order");
    if (okc < 24) finding("CONCURRENT-LINES", "P1", `${24 - okc} of 24 lines added to one order at the same instant were refused (${codes.join(", ")}): two waiters ringing the same table lose dishes unless the till retries`);
    audit(o, "concurrent adds");
    o = (await kabir.post(`/api/v1/orders/${o.id}/send`)).json.order;
    // The jamuns are dessert: fired, or no close can win (the audit's probe
    // left them waiting, and both closes were refused, lines_waiting).
    const fired = await kabir.post(`/api/v1/orders/${o.id}/courses/2/fire`);
    if (expectStatus(fired, 200, null, "FIRE", "P1", "firing the dessert course on the shared bill")) o = fired.json.order;
    await new Kitchen("kitchen", "kitchen").makeAll(); await new Kitchen("bar", "bar").makeAll({ start: false });
    // four people pay a quarter each at the same instant, then all four again: never more than the bill
    const total = M(o.totals.total); const q = Math.floor(total / 4);
    const pays = await Promise.all([q, q, q, total - 3 * q, q, q, q, q].map((a, i) => (i % 2 ? kabir : lakshmi).post(`/api/v1/orders/${o.id}/payments`, { method: "card", amount: INR(a) })));
    o = await till.get(o);
    note(`eight card payments at once for a bill of ${total}: ${pays.filter((r) => r.status === 200).length} taken, ${pays.filter((r) => r.status !== 200).map((r) => r.code).join(",")}; paid ${M(o.totals.paid)} balance ${M(o.totals.balance_due)} invoices ${o.invoices.length}`);
    assert(M(o.totals.paid) <= total, "CONCURRENT-PAY", "P0", `payments at the same instant took more than the bill: ${M(o.totals.paid)} of ${total}`);
    assert(o.invoices.length <= 1, "CONCURRENT-INVOICE", "P0", `a bill has ${o.invoices.length} invoices`);
    if (M(o.totals.balance_due) > 0) o = (await kabir.post(`/api/v1/orders/${o.id}/payments`, { method: "card", amount: INR(M(o.totals.balance_due)) })).json.order;
    const [c1, c2] = await Promise.all([kabir.post(`/api/v1/orders/${o.id}/close`), lakshmi.post(`/api/v1/orders/${o.id}/close`)]);
    // A close of a closed bill is answered as done with nothing appended
    // (service/order Close), so both may say 200: what must hold is one
    // close, one invoice, and the bill as the last answer left it.
    const after = await till.get(o);
    note(`two closes at once: ${c1.status} ${c1.code || ""} / ${c2.status} ${c2.code || ""}; the bill ${after.status}, ${after.invoices.length} invoice(s), last_seq ${after.last_seq}`);
    assert([c1, c2].some((r) => r.status === 200), "CLOSE-RACE", "P0", `neither of two closes of a paid bill went through (${c1.code}, ${c2.code})`);
    assert(after.status === "closed" && after.invoices.length === 1, "CLOSE-RACE", "P0", `two closes at once left the bill ${after.status} with ${after.invoices.length} invoices`);
    assert([c1, c2].every((r) => r.status !== 200 || r.json.order.last_seq === after.last_seq), "CLOSE-RACE", "P0", `two closes at once both appended: last_seq ${c1.json?.order?.last_seq} and ${c2.json?.order?.last_seq}, now ${after.last_seq}`);
    await kabir.post(`/api/v1/floor/tables/${state.tables.T6}/clear`);
  });

  await scenario("a very long bill", async () => {
    let o = await new Till(kabir, stub).open({ table: "T7", covers: 8 }); const names = Object.keys(state.menu.items).filter((n) => !state.menu.items[n].groups.length && n !== "Banana");
    const t0 = performance.now();
    for (let i = 0; i < 120; i++) { const r = await kabir.post(`/api/v1/orders/${o.id}/lines`, { item_id: item(names[i % names.length]).id, qty: 1 + (i % 3), course: item(names[i % names.length]).course, modifiers: [] }); if (r.status !== 200) { note(`line ${i + 1} refused: ${r.status} ${r.code} ${r.json?.error?.message}`); break; } o = r.json.order; }
    const addMs = Math.round(performance.now() - t0);
    o = (await kabir.post(`/api/v1/orders/${o.id}/send`, { })).json?.order || o; const f = await kabir.post(`/api/v1/orders/${o.id}/courses/2/fire`); if (f.status === 200) o = f.json.order;
    audit(o, "long bill");
    const b = await kabir.post(`/api/v1/orders/${o.id}/bill`);
    const t1 = performance.now(); const g = await kabir.get(`/api/v1/orders/${o.id}`); const getMs = Math.round(performance.now() - t1);
    note(`${o.lines.length} lines, total ${M(o.totals.total)}; adding took ${addMs} ms in all, reading the order ${getMs} ms, ${JSON.stringify(g.json).length} bytes; bill print ${b.status}`);
    await new Kitchen("kitchen", "kitchen").makeAll(); await new Kitchen("bar", "bar").makeAll({ start: false });
    o = (await kabir.post(`/api/v1/orders/${o.id}/payments`, { method: "upi", amount: INR(M(o.totals.total)) })).json.order;
    await kabir.post(`/api/v1/orders/${o.id}/close`); await kabir.post(`/api/v1/floor/tables/${state.tables.T7}/clear`);
    await sleep(1500);
    const idx = fs.readFileSync(path.join(ROOT, "prints", "index.log"), "utf8").trim().split("\n").slice(-6).map((l) => l.slice(25, 120)); note("last prints: " + idx.join(" ; "));
  });

  await scenario("a bill that comes to nothing", async () => {
    let o = await till.open(); let l; ({ order: o, line: l } = await till.add(o, "Espresso", 2));
    o = await till.comp(o, l, "arjun", "staff_meal");
    eq(M(o.totals.total), 0, "ZERO", "P1", "a fully comped bill");
    const p = await meera.post(`/api/v1/orders/${o.id}/payments`, { method: "cash", amount: INR(0) }); note(`paying nothing on a zero bill: ${p.status} ${p.code || ""}`);
    const c = await meera.post(`/api/v1/orders/${o.id}/close`); note(`closing it: ${c.status} status ${c.json?.order?.status} invoices ${c.json?.order?.invoices?.length} sent ${c.json?.order?.lines?.every((x) => x.sent)}`);
    if (c.status === 200 && !c.json.order.lines.every((x) => x.sent)) finding("ZERO-KITCHEN", "P1", "a counter order comped in full and closed never reaches the kitchen: the staff meal is not made (a paid counter sale is sent by its payment; a zero one has no payment)");
    // 100% off
    o = await till.open(); ({ order: o } = await till.add(o, "Masala Chai", 1));
    const d = await meera.post(`/api/v1/orders/${o.id}/discounts`, { ...override("arjun"), scope: "order", kind: "pct", basis_points: 10000, reason: "owner's guest" });
    note(`100% off: ${d.status} total ${M(d.json?.order?.totals?.total)}`);
    const c2 = await meera.post(`/api/v1/orders/${o.id}/close`); note(`closing a 100% discounted bill: ${c2.status} invoices ${c2.json?.order?.invoices?.length} status ${c2.json?.order?.status}`);
  });

  await scenario("credit notes on bills rounded in cash (EC-1)", async () => {
    // In place of the audit's soak, whose credits on bills rounded down were
    // refused 21 times: two brownies (315.00), the card paying all but 100
    // rupees and f paise, cash the rest as asked, rounded to the rupee down
    // (f under 50) or up. Then 50.00 back in cash, and the rest: on a bill
    // rounded up it goes back as it is; on one rounded down the rest reaches
    // past what was paid and is refused (credit_over_paid, ADR-544) until
    // Task 2b, and what was paid goes back by amount.
    const rows = [], parts = [], rests = [];
    for (const f of [2, 20, 43, 49, 51, 77, 98]) {
      let o = await till.open(); ({ order: o } = await till.add(o, "Chocolate Brownie", 2));
      o = await till.pay(o, "card", M(o.totals.total) - 10000 - f);
      o = await till.pay(o, "cash", M(o.totals.cash_due));
      const rounding = M(o.totals.rounding);
      if (!rounding || o.status !== "closed") { finding("CN-ROUNDED-SETUP", "P1", `a bill paid in rounded cash is ${o.status} with rounding ${rounding}: the probe expects one rounded and closed`); continue; }
      let cn = await till.creditNote(o, "arjun", { amount: INR(5000) }, ["cash"], "probe: some back in cash");
      if (cn.failed) { parts.push(`${rounding}: ${cn.failed.status} ${cn.failed.code}`); continue; }
      o = cn.order; audit(o, `rounded ${rounding}, part credit`);
      eq(M(o.totals.balance_due), 0, "CN-ROUNDED-BALANCE", "P0", `a bill rounded by ${rounding} owes nothing after a part credit`);
      eq(M(o.totals.rounding), rounding, "CN-ROUNDED-BALANCE", "P0", "the bill's rounding stands after a credit");
      const rest = M(o.totals.total) - M(o.totals.credited), paid = M(o.totals.net_paid);
      const pr = await meera.post(`/api/v1/orders/${o.id}/credit-notes/preview`, { amount: INR(rest) });
      let back = rest;
      if (pr.status === 409 && pr.code === "credit_over_paid") { rests.push(`${rounding}: ${rest} left, ${paid} paid`); back = paid; }
      else if (pr.status !== 200) finding("CN-ROUNDED-REST", "P1", `the rest of a bill rounded by ${rounding}: ${pr.status} ${pr.code} ${pr.json?.error?.message}`);
      cn = await till.creditNote(o, "arjun", { amount: INR(back) }, null, "probe: the rest");
      if (cn.failed) { finding("CN-ROUNDED-REST", "P1", `the rest of a bill rounded by ${rounding}, ${back} back: ${cn.failed.status} ${cn.failed.code} ${cn.failed.json?.error?.message}`); continue; }
      o = cn.order; audit(o, `rounded ${rounding}, credited in full`);
      eq(M(o.totals.balance_due), 0, "CN-ROUNDED-BALANCE", "P0", `a bill rounded by ${rounding} owes nothing once all of it went back`);
      rows.push(`${rounding}: paid ${paid + 5000}, back ${back + 5000}`);
    }
    note("credited in part, then the rest: " + rows.join(" | "));
    if (parts.length) finding("CN-ROUNDED", "P1", `a part credit note is refused on a bill rounded in cash (${parts.join("; ")}): its refund is not its own total (EC-1, ADR-544)`);
    if (rests.length) finding("CN-ROUNDED-FULL", "P1", `the whole of a bill rounded down in cash cannot be credited: the rest reaches past what was paid and is refused, credit_over_paid (${rests.join("; ")}); what was paid goes back by amount, and the round-off stays on the invoice until the accountant's answer (Task 2b, ADR-544)`);
  });

  await scenario("stock that has run out (EC-8)", async () => {
    // The owner sets brownies and almond milk to sell out when none is left
    // (ADR-618), both counted at none: the till then refuses the dish, and
    // the choice by name while the dish sells with another, until stock
    // comes in; the menu's version moves when it does. Both are set back
    // after, so nothing later is held up by them.
    const priya = await new Actor("priya", "office").signIn();
    const stockOf = async (n) => (await priya.get("/api/v1/stock")).json.items.find((s) => s.name === n);
    const choose = (s, on) => priya.put(`/api/v1/stock/items/${s.id}`, { name: s.name, unit: s.unit, low_level: s.low_level, count_at_close: s.count_at_close, cost: s.cost, sold_out_at_zero: on });
    const tillMenu = async () => (await meera.get("/api/v1/menu")).json;
    const dish = (m, n) => m.items.find((i) => i.name === n);
    const choice = (m, n) => m.modifier_groups.flatMap((g) => g.modifiers).find((x) => x.name === n);
    const size = { modifier_id: state.menu.groups["Size"].mods["Regular"].id };
    const line = (o, n, choices = []) => meera.post(`/api/v1/orders/${o.id}/lines`, { item_id: item(n).id, qty: 1, course: item(n).course, modifiers: mods(choices) });
    const brownie = await stockOf("Brownie"), almond = await stockOf("Almond milk");
    try {
      for (const s of [brownie, almond]) {
        const c = await priya.post(`/api/v1/stock/items/${s.id}/movements`, { kind: "counted", qty: 0 });
        const r = await choose(s, true);
        if (c.status !== 201 || r.status !== 200) finding("STOCK-RUNOUT", "P2", `${s.name} counted at none (${c.status} ${c.code || ""}) and set to sell out when none is left (${r.status} ${r.code || ""} ${r.json?.error?.message || ""})`);
      }
      let m = await tillMenu();
      const before = m.version, cake = dish(m, "Chocolate Brownie"), nut = choice(m, "Almond milk");
      note(`brownies and almond milk at none, set to sell out: the till's brownie ${JSON.stringify(cake?.run_out)} sold out ${cake?.sold_out_by_stock}, its almond milk ${JSON.stringify(nut?.run_out)} sold out ${nut?.sold_out_by_stock}, menu ${before}`);
      if (!cake?.sold_out_by_stock || !cake.run_out?.includes("Brownie") || !nut?.sold_out_by_stock) finding("STOCK-RUNOUT", "P2", `the till's menu does not say the brownie and the almond milk are sold out by their stock: ${JSON.stringify(cake)} ${JSON.stringify(nut)}`);
      let o = await till.open();
      let r = await line(o, "Chocolate Brownie");
      note(`a brownie rung: ${r.status} ${r.code || ""} "${r.json?.error?.message || ""}"`);
      if (r.status !== 409 || r.code !== "dish_unavailable") finding("STOCK-RUNOUT", "P2", `a brownie with none left, set to sell out, is not refused: ${r.status} ${r.code || ""}`);
      r = await line(o, "Cappuccino", ["Almond milk", size]);
      note(`a cappuccino with almond milk rung: ${r.status} ${r.code || ""} "${r.json?.error?.message || ""}"`);
      if (r.status !== 409 || r.code !== "choices_invalid" || !(r.json?.error?.message || "").includes("Almond milk has run out")) finding("STOCK-RUNOUT", "P2", `a cappuccino with almond milk, none left and set to sell out, is not refused by its choice's name: ${r.status} ${r.code || ""} "${r.json?.error?.message || ""}"`);
      r = await line(o, "Cappuccino", ["Regular milk", size]);
      if (r.status !== 200) finding("STOCK-RUNOUT", "P2", `a cappuccino with regular milk is refused while only the almond milk is out: ${r.status} ${r.code || ""}`);
      const rec = await priya.post(`/api/v1/stock/items/${brownie.id}/movements`, { kind: "received", qty: 10000 });
      m = await tillMenu();
      const back = dish(m, "Chocolate Brownie");
      note(`ten brownies received (${rec.status}): the till's brownie ${JSON.stringify(back?.run_out)} sold out ${back?.sold_out_by_stock}, menu ${before} -> ${m.version}`);
      if (rec.status !== 201 || back?.sold_out_by_stock || back?.run_out || m.version === before) finding("STOCK-RUNOUT", "P2", `ten brownies received, and the till's menu still has it sold out or its version stood: ${JSON.stringify(back)}, ${before} -> ${m.version}`);
      r = await line(o, "Chocolate Brownie");
      if (r.status !== 200) finding("STOCK-RUNOUT", "P2", `a brownie rung once ten came in: ${r.status} ${r.code || ""}`);
      o = await till.get(o);
      await till.pay(o, "cash", M(o.totals.cash_due));
    } finally {
      for (const s of [brownie, almond]) {
        const r = await choose(s, false);
        if (r.status !== 200) finding("STOCK-RUNOUT", "P2", `${s.name} could not be set back to sell on at none: ${r.status} ${r.code || ""}`);
      }
    }
  });

  await scenario("the shift, from two tills at once", async () => {
    const id = sh.json.id;
    const [a, b] = await Promise.all([meera.post(`/api/v1/shift/${id}/count`, { total: INR(300000) }), arjun.post(`/api/v1/shift/${id}/count`, { total: INR(310000) })]);
    note(`two counts at once: ${a.status} ${a.code || ""} / ${b.status} ${b.code || ""}`);
    eq([a, b].filter((r) => r.status === 200).length, 1, "COUNT-RACE", "P0", "exactly one of two counts at the same instant is taken");
    await meera.post(`/api/v1/shift/${id}/reason`, { reason: "probe" });
    const [c, d] = await Promise.all([arjun.post(`/api/v1/shift/${id}/close`), arjun.post(`/api/v1/shift/${id}/close`)]);
    note(`two closes at once: ${c.status} ${c.code || "Z " + c.json?.z_report} / ${d.status} ${d.code || "Z " + d.json?.z_report}`);
    const z = (await arjun.get("/api/v1/z-reports")).json.reports.map((x) => x.number); note("Z numbers now: " + z.join(","));
    assert(new Set(z).size === z.length && z[0] === z.length, "Z-GAPLESS", "P0", "Z-report numbers are 1..n with none repeated: " + z);
  });

  state.probed = true; save();
  const mine = findings.slice(seenBefore);
  fs.writeFileSync(path.join(ROOT, "logs", "probes-findings.json"), JSON.stringify({ findings: mine, notes }, null, 1));
  return { findings: mine, notes };
}

if (import.meta.url === pathToFileURL(process.argv[1] || "").href) await alone("probes", probes);
