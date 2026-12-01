// Monday 16 November 2026, the venue's first full trading day: the audit's
// scripted day (ADR-537), twenty-two scenarios on the venue venue.mjs made,
// every bill held to audit() and the close to the simulation's own count.
// sim.mjs runs it (`make sim`); alone, on a venue that has not traded:
//
//   node build/dev/sim/day1.mjs --dir <venue folder> [--bin <mez-sim>] [--port <n>]
import fs from "node:fs";
import path from "node:path";
import { pathToFileURL } from "node:url";
import { state, save, http, Actor, INR, finding, findings, assert, eq, expectStatus, scenario, override, setClock, advance, sleep, rupees, log, ROOT, options, venueNow, csvRows, gstin } from "./lib.mjs";
import { Till, Kitchen, Phone, Ledger, audit, checkZ, checkLedgers, item, mods, setPacking, M } from "./pos.mjs";
import { alone } from "./alone.mjs";

// receiptFor is the receipt an invoice printed, as the stand-in receipt
// printer kept it, once it has: null if none came in a few seconds.
async function receiptFor(invoiceNo) {
  return paperWith((text) => text.includes(invoiceNo));
}

// billFor is the bill an order printed before its payment: it has no
// number of its own, and names its order by the day's number ("#0057").
async function billFor(orderNumber) {
  const name = `#${String(orderNumber).padStart(4, "0")}`;
  return paperWith((text) => text.includes("NOT A TAX INVOICE") && text.split("\n").some((l) => l.trim() === name));
}

// paperWith is the newest paper the stand-in receipt printer kept that
// is the one asked for: null if none came in a few seconds.
async function paperWith(is) {
  const dir = path.join(ROOT, "prints", "receipt");
  for (let i = 0; i < 40; i++) {
    const files = fs.existsSync(dir) ? fs.readdirSync(dir).filter((f) => f.endsWith(".txt")).sort().reverse() : [];
    for (const f of files) {
      const text = fs.readFileSync(path.join(dir, f), "utf8");
      if (is(text)) return text;
    }
    await sleep(200);
  }
  return null;
}

export async function monday() {
  if (state.shift1) throw new Error(`Monday has already run on ${ROOT}: a day runs once on a venue (the clock does not go back). Make a new one, or copy the folder before Monday`);
  const seenBefore = findings.length, askedBefore = log.length;
  const L = new Ledger("day1");
  const notes = [];
  const note = (s) => { notes.push(s); if (options.echo && options.notes) console.log("   " + s); };
  await setClock("2026-11-16 07:55");
  const meera = await new Actor("meera", "till").signIn();
  const arjun = await new Actor("arjun", "till").signIn();
  const priya = await new Actor("priya", "office").signIn();
  const kabir = await new Actor("kabir", "tablet").signIn();
  const lakshmi = await new Actor("lakshmi", "tablet").signIn();
  const dev = await new Actor("dev", "tablet").signIn();
  const anna = await new Actor("anna", "till").signIn();
  state.firstSession = meera.token;
  const till = new Till(meera, L), floor = new Till(kabir, L), floor2 = new Till(lakshmi, L), boss = new Till(arjun, L);
  const kds = new Kitchen("kitchen", "kitchen"), bar = new Kitchen("bar", "bar");
  { const ed = (await priya.get("/api/v1/menu/editor")).json; const b = ed.stations.find((x) => x.code === "bar"); state.barSkipFromUI = b.skip_preparing; if (!b.skip_preparing) await priya.put(`/api/v1/menu/stations/${b.id}`, { code: "bar", name: "Bar", skip_preparing: true, ready_when_done: false }); }
  let shiftId;
  let packedInvoice = ""; // S23's, for the day's files
  let buyerInvoice = "", buyerCredit = ""; // S24's, for the day's files
  const everyone = [meera, arjun, priya, kabir, lakshmi, dev, anna];
  async function signInAgain() { for (const a of everyone) await a.signIn(); }

  await scenario("before the shift: nothing sells", async () => {
    expectStatus(await meera.post("/api/v1/orders", { channel: "counter", covers: 1 }), 409, "no_open_shift", "SHIFT-GATE", "P1", "an order with no shift open");
    expectStatus(await kabir.post("/api/v1/shift/open", { total: INR(200000) }), 403, "forbidden", "PERM", "P1", "a waiter opening the shift");
    expectStatus(await meera.post("/api/v1/shift/open", { total: INR(200000), denominations: [{ face: 50000, count: 3 }] }), 422, "invalid_count", "SHIFT-DENOM", "P2", "denominations that do not add up");
    expectStatus(await meera.post("/api/v1/shift/open", { total: INR(-100) }), 422, null, "SHIFT-NEG", "P2", "a negative float");
  });

  await scenario("open the shift with a 2,000 float", async () => {
    await setClock("2026-11-16 08:00");
    const r = await meera.post("/api/v1/shift/open", { total: INR(200000), denominations: [{ face: 50000, count: 2 }, { face: 10000, count: 5 }, { face: 5000, count: 6 }, { face: 1000, count: 20 }] });
    expectStatus(r, 201, null, "SHIFT-OPEN", "P0", "opening the shift");
    shiftId = r.json.id; state.shift1 = shiftId; save(); L.float = 200000;
    eq(r.json.trading_day, "2026-11-16", "TRADING-DAY", "P1", "the shift's trading day");
    expectStatus(await meera.post("/api/v1/shift/open", { total: INR(100000) }), 409, "shift_open", "SHIFT-TWICE", "P1", "a second shift while one is open");
    const g = await meera.get("/api/v1/shift");
    assert(g.json.shift && g.json.shift.reconciliation === undefined, "BLIND", "P1", "an open shift shows its reconciliation before the count");
    if (JSON.stringify(g.json).includes("expected")) finding("BLIND", "P1", "GET /shift names an expected figure before the count");
  });

  // ---- Counter sales -----------------------------------------------------------------
  let firstInvoice;
  await scenario("S1 counter: cappuccino and a croissant, exact cash", async () => {
    await advance(300);
    let o = await till.open({ covers: 1 });
    eq(o.number, 1, "ORDER-NO", "P1", "the day's first order number");
    eq(o.service, "takeaway", "SERVICE", "P2", "a counter order with no table");
    ({ order: o } = await till.add(o, "Cappuccino", 1, ["Regular milk", "Regular"]));
    ({ order: o } = await till.add(o, "Butter Croissant", 1));
    audit(o, "S1 before pay");
    // 180 + 95 = 275.00, GST 5% = 13.75 -> CGST 6.875 -> 6.88? half-even of 6.875 is 6.88; x2 = 13.76. total 288.76, cash 289
    note(`S1 total ${rupees(M(o.totals.total))} tax ${rupees(M(o.totals.tax))} cash_due ${rupees(M(o.totals.cash_due))} components ${JSON.stringify(o.tax.components.map((c) => [c.name, c.rate, M(c.taxable), M(c.amount)]))}`);
    const over = await meera.post(`/api/v1/orders/${o.id}/payments`, { method: "cash", amount: INR(M(o.totals.cash_due) + 100) });
    expectStatus(over, 409, "over_tender", "OVER-TENDER", "P1", "cash above what is due");
    const due = M(o.totals.cash_due);
    o = await till.pay(o, "cash", due);
    audit(o, "S1 paid");
    eq(o.status, "closed", "COUNTER-CLOSE", "P0", "a counter sale closes with its settling payment");
    eq(o.invoices.length, 1, "INVOICE", "P0", "one invoice");
    firstInvoice = o.invoices[0].invoice_no;
    eq(firstInvoice, "SLC/26-27/000001", "INVOICE-NO", "P0", "the first invoice number");
    assert(o.lines.every((l) => l.sent), "COUNTER-SEND", "P0", "a counter sale sends every line to the kitchen when paid");
    eq(M(o.totals.balance_due), 0, "BALANCE", "P0", "nothing owed after exact cash");
    note(`S1 rounding ${M(o.totals.rounding)} paid ${M(o.totals.paid)}`);
    state.s1 = o.id;
  });

  await scenario("S2 counter: filter coffee at 80.50, cash rounding", async () => {
    await advance(240);
    let o = await till.open();
    ({ order: o } = await till.add(o, "Filter Coffee", 1, ["Regular milk"]));
    audit(o, "S2");
    // 80.50 at 5%: 4.025 tax. CGST 2.0125 -> 2.01, SGST 2.01: 4.02. total 84.52 -> cash 85 (or 84.52 -> 85)
    eq(M(o.totals.total), 8452, "CALC-S2", "P0", "filter coffee total");
    eq(M(o.totals.cash_due), 8500, "ROUND-S2", "P0", "cash due rounds to the rupee");
    // A 100 note for the 85 (ADR-624): the payment keeps the notes, and the receipt says them and the change.
    o = await till.pay(o, "cash", 8500, { received: 10000 });
    audit(o, "S2 paid");
    eq(M(o.totals.rounding), 48, "ROUND-S2", "P0", "rounding recorded");
    eq(o.status, "closed", "COUNTER-CLOSE", "P0", "closed");
    const handed = o.tenders.at(-1);
    eq(M(handed.received), 10000, "CASH-RECEIVED", "P2", "the payment keeps the 100 handed over");
    eq(M(handed.change), 1500, "CASH-RECEIVED", "P2", "and the 15 it left");
    const paper = await receiptFor(o.invoices[0].invoice_no);
    const said = (paper ?? "").split("\n").filter((l) => /Cash received|Change/.test(l)).map((l) => l.trim().replace(/\s+/g, " "));
    note(`S2 on paper: ${said.join(" / ") || "no notes or change"}`);
    assert(said.includes("Cash received 100.00") && said.includes("Change 15.00"), "CASH-RECEIVED", "P2", "the receipt says the 100 handed over and the 15 back");
  });

  await scenario("S3 counter: two large oat lattes with an extra shot, card, a tip under the ceiling", async () => {
    await advance(200);
    let o = await till.open();
    ({ order: o } = await till.add(o, "Cafe Latte", 2, ["Oat milk", "Large", "Extra shot"]));
    audit(o, "S3");
    eq(M(o.totals.gross), 2 * (19000 + 4000 + 3000 + 4000), "CALC-S3", "P0", "latte gross with three paid choices");
    // card pays to the paisa, never rounded
    eq(M(o.totals.balance_due), M(o.totals.total), "CALC-S3", "P0", "balance");
    o = await till.pay(o, "card", M(o.totals.total), { tip: 5000, reference: "slip 4411" });
    audit(o, "S3 paid");
    eq(M(o.totals.rounding), 0, "ROUND-CARD", "P0", "a card payment is never rounded");
    eq(M(o.totals.tips), 5000, "TIP", "P1", "tip recorded");
  });

  await scenario("S4 counter: a choice that takes money off (No fries, -20)", async () => {
    await advance(120);
    let o = await till.open();
    const it = item("Paneer Tikka Sandwich");
    const ed = (await priya.get("/api/v1/menu/editor")).json;
    const edGroup = ed.modifier_groups.find((g) => g.name === "Swap the side");
    const noFries = edGroup.modifiers.find((m) => m.name === "No fries");
    const onTill = !!state.menu.groups["Swap the side"].mods["No fries"];
    note(`"No fries" in the editor: ${JSON.stringify(noFries)}; on the till's menu: ${onTill}`);
    const r = await meera.post(`/api/v1/orders/${o.id}/lines`, { item_id: it.id, qty: 1, course: it.course, modifiers: [{ modifier_id: noFries.id }] });
    if (r.status !== 200) {
      finding("NEG-MODIFIER", "P1", `the import and the editor accept "No fries, -20.00" and show it on the menu's Choices page, but ${onTill ? "the till shows it and" : "the till's menu leaves it out without a word, and"} ringing it is refused: ${r.status} ${r.code} "${r.json?.error?.message}" (KNOWN.md, ADR-257, "noted and not changed")`);
      const r2 = await till.add(o, "Paneer Tikka Sandwich", 1, ["Salad instead", "Cheese slice"]);
      o = r2.order;
    } else { o = r.json.order; eq(M(o.totals.gross), 20000, "NEG-MODIFIER", "P1", "sandwich less 20"); }
    audit(o, "S4");
    {
      // The venue's UPI code on the till (Task 38a, ADR-656): the bill and a tip as one sum to the
      // venue's address, noted with the order's number; a paisa over the bill refused; nothing recorded.
      const total = M(o.totals.total), tip = 2000, sum = total + tip;
      const am = `${Math.trunc(sum / 100)}.${String(sum % 100).padStart(2, "0")}`;
      const c = await meera.get(`/api/v1/orders/${o.id}/upi-code?amount=${total}&tip=${tip}`);
      if (expectStatus(c, 200, null, "TILL-UPI", "P1", "the till's UPI code for a bill")) {
        const q = new URL(c.json.link).searchParams;
        assert(q.get("am") === am && M(c.json.amount) === sum, "TILL-UPI-AMT", "P0", `the till's UPI code carries the bill and the tip, ${am}: it says ${q.get("am")}`);
        assert(q.get("pa") === "saffronlane@okhdfcbank" && c.json.address === q.get("pa"), "TILL-UPI", "P1", "the till's UPI code pays the venue's address");
        assert(q.get("tn") === `Order #${String(o.number).padStart(4, "0")}`, "TILL-UPI", "P2", `the till's UPI code is noted with the order's number: ${q.get("tn")}`);
        assert(String(c.json.svg).startsWith("<svg"), "TILL-UPI", "P1", "the till's UPI code is drawn");
      }
      expectStatus(await meera.get(`/api/v1/orders/${o.id}/upi-code?amount=${total + 1}`), 409, "over_tender", "TILL-UPI-OVER", "P1", "a UPI code for a paisa more than the bill owes");
      eq(M((await till.get(o)).totals.balance_due), total, "TILL-UPI", "P0", "asking for a UPI code moves the bill");
    }
    o = await till.pay(o, "upi", M(o.totals.total), { reference: "UPI 99887766" });
    audit(o, "S4 paid");
  });

  await scenario("S5 counter: four tax classes on one bill", async () => {
    await advance(180);
    let o = await till.open();
    ({ order: o } = await till.add(o, "Espresso", 1));
    ({ order: o } = await till.add(o, "Bottled Water 1L", 2));
    ({ order: o } = await till.add(o, "Cola Can 330ml", 1));
    ({ order: o } = await till.add(o, "Banana", 3));
    audit(o, "S5");
    // 120 @5% = 6.00; 40 @18% = 7.20; 60 @40% = 24.00; 45 exempt. total 265 + 37.20 = 302.20
    eq(M(o.totals.total), 30220, "CALC-S5", "P0", "mixed tax total");
    note("S5 components " + JSON.stringify(o.tax.components.map((c) => [c.name, c.rate, M(c.taxable), M(c.amount)])));
    o = await till.pay(o, "cash", M(o.totals.cash_due));
    audit(o, "S5 paid");
    state.s5 = o.id;
    // The bananas' 45.00 said apart, and the taxable value the rest's, which the taxes were charged on
    // (ADR-696, the audit's EC-16): before, "Taxable value 265.00".
    const paper5 = (await receiptFor(o.invoices[0].invoice_no)) ?? "";
    const said = (label) => paper5.split("\n").map((l) => l.trim().replace(/\s+/g, " ")).find((l) => l.startsWith(label));
    note(`S5 on paper: ${said("Exempt value")} / ${said("Taxable value")}`);
    assert(said("Exempt value") === "Exempt value 45.00" && said("Taxable value") === "Taxable value 220.00", "EXEMPT-VALUE", "P1",
      `S5's receipt says the exempt bananas apart and the taxable value of the rest: ${said("Exempt value")} / ${said("Taxable value")}`);
  });

  await scenario("the kitchen and the bar make the morning's tickets", async () => {
    const b1 = await bar.board(), k1 = await kds.board();
    note(`bar board ${b1.tickets.length} tickets (${b1.tickets.map((t) => t.status).join(",")}), kitchen ${k1.tickets.length}`);
    assert(b1.tickets.length >= 4, "KDS-ROUTE", "P0", `bar tickets expected for 4 counter drinks orders, saw ${b1.tickets.length}`);
    assert(k1.tickets.length >= 2, "KDS-ROUTE", "P0", `kitchen tickets expected (croissant, sandwich), saw ${k1.tickets.length}`);
    if (!b1.skip_preparing) note("the bar is NOT set to skip preparing, though the switch was tapped when the station was added in the back office");
    // a kitchen device may not take a payment or read orders
    const r = await http("GET", "/api/v1/orders", { device: "kitchen" });
    assert(r.status === 401 || r.status === 403, "PERM-KDS", "P1", `a kitchen screen with nobody signed in read the open orders (${r.status})`);
    // a wrong move
    const t = k1.tickets[0];
    const bad = await kds.move(t.order_id, t.ticket_seq, "recall");
    expectStatus(bad, 409, "invalid_transition", "KDS-MOVE", "P2", "recalling a ticket that was never bumped");
    await kds.makeAll(); await bar.makeAll({ start: false });
    const k2 = await kds.board();
    assert(k2.tickets.every((x) => x.status === "ready" || x.status === "collected"), "KDS-BUMP", "P1", "every kitchen ticket ready after the bump");
    // recall one, then bump again
    const rc = await kds.move(t.order_id, t.ticket_seq, "recall"); expectStatus(rc, 200, null, "KDS-RECALL", "P1", "recalling a bumped ticket");
    await kds.move(t.order_id, t.ticket_seq, "bump");
    note(`kitchen stats ${JSON.stringify(k2.stats)}`);
  });

  // ---- Table service ---------------------------------------------------------------------
  let t3;
  await scenario("S6 table T3: three guests, two courses, a second round, split three ways", async () => {
    await setClock("2026-11-16 09:30");
    let o = await floor.open({ table: "T3", covers: 3 });
    eq(o.service, "dine_in", "SERVICE", "P2", "a table order");
    let dosa, omelette, chai, brownie, extra;
    ({ order: o, line: dosa } = await floor.add(o, "Masala Dosa", 1, ["Hot", "No onion"]));
    ({ order: o, line: omelette } = await floor.add(o, "Masala Omelette", 1, ["Medium"]));
    ({ order: o } = await floor.add(o, "Veg Biryani", 1, ["Mild", "Nut allergy"]));
    ({ order: o, line: chai } = await floor.add(o, "Masala Chai", 1));
    ({ order: o, line: brownie } = await floor.add(o, "Chocolate Brownie", 2));
    // change the chai to two before it is sent
    let r = await kabir.post(`/api/v1/orders/${o.id}/lines/${chai}/qty`, { from: 1, to: 2 });
    expectStatus(r, 200, null, "QTY", "P1", "qty change before send"); o = r.json.order;
    r = await kabir.post(`/api/v1/orders/${o.id}/lines/${chai}/qty`, { from: 1, to: 5 });
    expectStatus(r, 409, "qty_mismatch", "QTY-STALE", "P2", "a stale qty change");
    r = await kabir.post(`/api/v1/orders/${o.id}/notes`, { scope: "line", line_id: omelette, text: "well done, no butter" });
    expectStatus(r, 200, null, "NOTE", "P2", "a line note");
    audit(r.json.order, "S6 rung");
    o = await floor.send(o);
    // course 1 goes, the brownies (course 2) wait
    const sent = o.lines.filter((l) => l.sent).map((l) => l.name);
    assert(!sent.includes("Chocolate Brownie") && sent.length === 4, "COURSE", "P1", `Send fires course 1 only; sent: ${sent.join(", ")}`);
    eq(o.tickets.length, 2, "TICKETS", "P1", "one ticket for the kitchen, one for the bar");
    // after send a qty change is refused, and a remove needs a manager
    r = await kabir.post(`/api/v1/orders/${o.id}/lines/${chai}/qty`, { from: 2, to: 3 });
    expectStatus(r, 409, "line_in_kitchen", "QTY-SENT", "P1", "qty change after send");
    r = await kabir.post(`/api/v1/orders/${o.id}/lines/${dosa}/remove`);
    expectStatus(r, 409, "needs_approval", "REMOVE-SENT", "P1", "removing a sent line with no manager");
    // kitchen: start, one dish done, bump; expo serves
    const kb = await kds.board(); const tk = kb.tickets.find((t) => t.order_id === o.id);
    assert(tk && tk.table === "T3" && tk.covers === 3, "KDS-TICKET", "P1", `the kitchen ticket names its table and covers: ${JSON.stringify(tk && [tk.table, tk.covers])}`);
    const dosaLine = tk.lines.find((l) => l.name === "Masala Dosa");
    assert(dosaLine.modifiers.some((m) => m.kind === "removal") && tk.lines.find((l) => l.name === "Veg Biryani").modifiers.some((m) => m.kind === "allergy"), "KDS-KIND", "P1", "removal and allergy marks reach the kitchen ticket");
    assert(tk.lines.find((l) => l.name === "Masala Omelette").notes.length === 1, "KDS-NOTE", "P1", "a line's note reaches the kitchen ticket");
    await advance(120);
    expectStatus(await kds.move(o.id, tk.ticket_seq, "start"), 200, null, "KDS", "P1", "start");
    expectStatus(await http("POST", `/api/v1/kitchen/orders/${o.id}/tickets/${tk.ticket_seq}/lines/${dosaLine.id}/done`, { device: "kitchen" }), 200, null, "KDS-LINE", "P1", "one dish done");
    await advance(360);
    expectStatus(await kds.move(o.id, tk.ticket_seq, "bump"), 200, null, "KDS", "P1", "bump");
    await bar.makeAll({ start: false });
    const ex = (await http("GET", "/api/v1/kitchen/pass/expo", { device: "kitchen" }));
    expectStatus(ex, 200, null, "EXPO", "P1", "the expo board");
    const exo = ex.json?.orders?.find((x) => x.order_id === o.id);
    assert(exo && exo.tickets.length === 2, "EXPO", "P1", "the expo sees both stations' tickets for the table together");
    const fl = (await kabir.get("/api/v1/floor/live")).json.tables.find((t) => t.name === "T3");
    assert(fl.status === "ordered" && fl.at_pass, "FLOOR-PASS", "P2", `the floor shows T3 with food at the pass: ${JSON.stringify([fl.status, fl.at_pass])}`);
    expectStatus(await kds.served(o.id, o.tickets.map((t) => t.seq)), 200, null, "SERVED", "P1", "served from the pass");
    // second round: fire dessert, add a coffee
    await advance(900);
    r = await kabir.post(`/api/v1/orders/${o.id}/courses/2/fire`);
    expectStatus(r, 200, null, "FIRE", "P1", "firing course 2"); o = r.json.order;
    assert(o.lines.find((l) => l.id === brownie).sent, "FIRE", "P1", "firing the course sends its lines");
    expectStatus(await kabir.post(`/api/v1/orders/${o.id}/courses/2/fire`), 409, "course_already_fired", "FIRE-TWICE", "P2", "firing a course twice");
    ({ order: o, line: extra } = await floor.add(o, "Filter Coffee", 3, ["Regular milk"]));
    o = await floor.send(o);
    await kds.makeAll(); await bar.makeAll({ start: false });
    audit(o, "S6 all sent");
    // the bill before payment
    r = await kabir.post(`/api/v1/orders/${o.id}/bill`);
    expectStatus(r, 200, null, "BILL-PRINT", "P1", "printing the bill");
    // split three ways: cash, card, UPI
    const total = M(o.totals.total);
    const sp = await kabir.post(`/api/v1/orders/${o.id}/split`, { kind: "evenly", ways: 3 }, { key: false });
    expectStatus(sp, 200, null, "SPLIT", "P1", "an even split");
    const shares = sp.json.shares.map((s) => M(s.amount));
    eq(shares.reduce((a, b) => a + b, 0), total, "SPLIT-SUM", "P0", "the three shares add up to the bill");
    assert(Math.max(...shares) - Math.min(...shares) <= 1, "SPLIT-FAIR", "P0", `shares differ by at most a paisa: ${shares}`);
    note(`S6 total ${rupees(total)} shares ${shares.join(" / ")}`);
    o = await floor.pay(o, "card", shares[0], { tip: 2000 });
    eq(o.status, "settling", "STATUS", "P2", "a part-paid table");
    // adding a line while part paid is allowed until the invoice
    o = await floor.pay(o, "upi", shares[1]);
    // the last share in cash: what does cash rounding make of it?
    const cashDue = M(o.totals.cash_due), bal = M(o.totals.balance_due);
    note(`S6 last share: balance ${bal} cash_due ${cashDue}`);
    o = await floor.pay(o, "cash", cashDue);
    audit(o, "S6 paid");
    eq(o.invoiced, true, "INVOICE", "P0", "the settling payment issues the invoice");
    eq(o.status, "settling", "TABLE-OPEN", "P1", "a paid table stays open until it is closed");
    // frozen once invoiced
    r = await kabir.post(`/api/v1/orders/${o.id}/lines`, { item_id: item("Espresso").id, qty: 1, course: 1, modifiers: [] });
    expectStatus(r, 409, "order_invoiced", "FROZEN", "P0", "adding a line to an invoiced bill");
    o = await floor.close(o);
    eq(o.status, "closed", "CLOSE", "P0", "closing the table");
    let tb = (await kabir.get("/api/v1/floor/live")).json.tables.find((t) => t.name === "T3");
    eq(tb.status, "dirty", "TABLE-DIRTY", "P2", "a closed table is dirty");
    r = await kabir.post(`/api/v1/floor/tables/${state.tables.T3}/clear`);
    expectStatus(r, 200, null, "TABLE-CLEAR", "P2", "clearing the table");
    t3 = o; state.s6 = o.id;
  });

  await scenario("S7 table T5: a void, a comp and 10% off, all approved by the manager", async () => {
    await setClock("2026-11-16 11:15");
    let o = await floor2.open({ table: "T5", covers: 2 });
    let bowl, pasta, lassi, soda;
    ({ order: o, line: bowl } = await floor2.add(o, "Butter Chicken Bowl", 1, ["Hot"]));
    ({ order: o, line: pasta } = await floor2.add(o, "Pasta Arrabbiata", 1, ["Medium"]));
    ({ order: o, line: lassi } = await floor2.add(o, "Mango Lassi", 2));
    ({ order: o, line: soda } = await floor2.add(o, "Fresh Lime Soda", 1));
    o = await floor2.send(o);
    // a waiter cannot approve her own void
    let r = await lakshmi.post(`/api/v1/orders/${o.id}/lines/${soda}/void`, { ...override("lakshmi"), reason_code: "wrong_item" });
    expectStatus(r, 403, "forbidden", "VOID-SELF", "P0", "a waiter approving her own void");
    r = await lakshmi.post(`/api/v1/orders/${o.id}/lines/${soda}/void`, { authorised_by: state.staff.arjun.id, pin: "000000", reason_code: "wrong_item" });
    expectStatus(r, 401, "invalid_pin", "VOID-BADPIN", "P0", "a void with the manager's PIN wrong");
    o = await floor2.voidLine(o, soda, "arjun", "guest_changed_mind");
    audit(o, "S7 voided");
    // the kitchen sees the void
    const bb = await bar.board(); const bt = bb.tickets.find((t) => t.order_id === o.id);
    assert(bt && bt.lines.find((l) => l.name === "Fresh Lime Soda")?.status === "voided", "KDS-VOID", "P1", "a voided line shows as voided on the bar's ticket");
    o = await floor2.comp(o, lassi, "arjun", "long_wait");
    audit(o, "S7 comped");
    eq(M(o.totals.comped), 28000, "COMP", "P1", "comped at its gross");
    o = await floor2.discount(o, "arjun", { scope: "order", kind: "pct", basis_points: 1000, reason: "regular" });
    audit(o, "S7 discounted");
    // gross of active lines 320 + 280 = 600, 10% = 60, taxable 540, tax 27 -> 567
    eq(M(o.totals.gross), 60000, "CALC-S7", "P0", "gross after a void and a comp");
    eq(M(o.totals.order_discounts), 6000, "CALC-S7", "P0", "10% of 600");
    eq(M(o.totals.total), 56700, "CALC-S7", "P0", "total");
    // a discount of more than the bill
    r = await lakshmi.post(`/api/v1/orders/${o.id}/discounts`, { ...override("arjun"), scope: "order", kind: "amount", amount: INR(9999900), reason: "test" });
    expectStatus(r, 409, "discount_too_large", "DISC-BIG", "P1", "a discount larger than the bill");
    r = await lakshmi.post(`/api/v1/orders/${o.id}/discounts`, { ...override("arjun"), scope: "order", kind: "pct", basis_points: 10001, reason: "test" });
    assert(r.status >= 400, "DISC-PCT", "P1", "a discount over 100% was accepted");
    await kds.makeAll(); await bar.makeAll({ start: false });
    o = await floor2.pay(o, "upi", M(o.totals.total), { reference: "UPI 5567" });
    audit(o, "S7 paid");
    o = await floor2.close(o);
    await lakshmi.post(`/api/v1/floor/tables/${state.tables.T5}/clear`);
    state.s7 = o.id;
  });

  await scenario("S8 patio: hold and resume, move the table, join another, split by item", async () => {
    await setClock("2026-11-16 12:40");
    let o = await floor.open({ table: "P1", covers: 4 });
    let a, b, c, d;
    ({ order: o, line: a } = await floor.add(o, "Chicken Club Sandwich", 2, ["Fried egg"]));
    ({ order: o, line: b } = await floor.add(o, "Cold Brew", 2, ["Large"]));
    let r = await kabir.post(`/api/v1/orders/${o.id}/hold`); expectStatus(r, 200, null, "HOLD", "P1", "hold");
    r = await kabir.post(`/api/v1/orders/${o.id}/lines`, { item_id: item("Espresso").id, qty: 1, course: 1, modifiers: [] });
    expectStatus(r, 409, "order_held", "HOLD-ADD", "P1", "adding to a held order");
    r = await kabir.post(`/api/v1/orders/${o.id}/resume`); expectStatus(r, 200, null, "RESUME", "P1", "resume"); o = r.json.order;
    r = await kabir.post(`/api/v1/orders/${o.id}/table`, { from: state.tables.P1, to: state.tables.P2 }); expectStatus(r, 200, null, "MOVE", "P1", "moving P1 to P2"); o = r.json.order;
    r = await kabir.post(`/api/v1/orders/${o.id}/table`, { from: state.tables.P1, to: state.tables.P3 }); expectStatus(r, 409, "table_moved", "MOVE-STALE", "P2", "a stale table move");
    r = await kabir.post(`/api/v1/orders/${o.id}/tables/join`, { tables: [state.tables.P3] }); expectStatus(r, 200, null, "JOIN", "P1", "joining P3"); o = r.json.order;
    // another party cannot sit at the joined table, asked for on purpose or not (EC-10, ADR-578)
    for (const anotherParty of [false, true]) {
      r = await lakshmi.post("/api/v1/orders", { channel: "counter", covers: 2, table_id: state.tables.P3, ...(anotherParty ? { another_party: true } : {}) });
      expectStatus(r, 409, "table_taken", "JOIN-TAKEN", "P2", `a new order at a table joined to another party's bill${anotherParty ? ", as another party" : ""}`);
      if (r.status === 201) { const c = await lakshmi.post(`/api/v1/orders/${r.json.order.id}/close`); note(`  the stray order at P3 closed: ${c.status} ${c.json?.order?.status}`); }
    }
    ({ order: o, line: c } = await floor.add(o, "Gulab Jamun", 1));
    ({ order: o, line: d } = await floor.add(o, "Bottled Water 1L", 4));
    o = await floor.send(o);
    r = await kabir.post(`/api/v1/orders/${o.id}/courses/2/fire`); o = r.json?.order || o;
    await kds.makeAll(); await bar.makeAll({ start: false });
    audit(o, "S8");
    // by item: payer 0 takes the sandwiches and the jamun, payer 1 the drinks; water shared
    const sp = await kabir.post(`/api/v1/orders/${o.id}/split`, { kind: "item", ways: 2, items: [{ line_id: a, payers: [0] }, { line_id: c, payers: [0] }, { line_id: b, payers: [1] }, { line_id: d, payers: [0, 1] }] }, { key: false });
    expectStatus(sp, 200, null, "SPLIT-ITEM", "P1", "a split by item");
    const shares = sp.json.shares.map((s) => M(s.amount));
    eq(shares.reduce((x, y) => x + y, 0), M(o.totals.total), "SPLIT-SUM", "P0", "item shares add up to the bill");
    note(`S8 total ${M(o.totals.total)} item shares ${shares}`);
    // by guest too, before any payment
    const sg = await kabir.post(`/api/v1/orders/${o.id}/split`, { kind: "guest", ways: 4, seats: [{ line_id: a, guest: 1 }, { line_id: b, guest: 2 }, { line_id: c, guest: 3 }, { line_id: d, guest: 0 }] }, { key: false });
    expectStatus(sg, 200, null, "SPLIT-GUEST", "P1", "a split by guest");
    if (sg.status === 200) { const gs = sg.json.shares.map((s) => M(s.amount)); eq(gs.reduce((x, y) => x + y, 0), M(o.totals.total), "SPLIT-SUM", "P0", "guest shares add up to the bill"); note(`S8 guest shares ${gs}`); }
    o = await floor.pay(o, "card", shares[0], { tip: 0 });
    const after = await kabir.post(`/api/v1/orders/${o.id}/split`, { kind: "item", ways: 2, items: [{ line_id: a, payers: [0] }, { line_id: c, payers: [0] }, { line_id: b, payers: [1] }, { line_id: d, payers: [0, 1] }] }, { key: false });
    expectStatus(after, 409, "split_after_payment", "SPLIT-LATE", "P2", "an item split after a payment");
    o = await floor.pay(o, "cash", M(o.totals.cash_due), { tip: 3000 });
    audit(o, "S8 paid");
    o = await floor.close(o);
    const fl = (await kabir.get("/api/v1/floor/live")).json.tables.filter((t) => ["P1", "P2", "P3"].includes(t.name)).map((t) => t.name + ":" + t.status);
    note("S8 patio after close " + fl.join(" "));
    for (const n of ["P2", "P3"]) await kabir.post(`/api/v1/floor/tables/${state.tables[n]}/clear`);
    state.s8 = o.id;
  });

  await scenario("S9 line discount, removed again; amount discount", async () => {
    await advance(600);
    let o = await till.open(); let l1, l2;
    ({ order: o, line: l1 } = await till.add(o, "House Blend Beans 250g", 2));
    ({ order: o, line: l2 } = await till.add(o, "Cappuccino", 1, ["Almond milk", "Large", "Whipped cream"]));
    o = await till.discount(o, "arjun", { scope: "line", line_id: l1, kind: "pct", basis_points: 1500, reason: "staff" });
    audit(o, "S9 line pct");
    eq(M(o.totals.line_discounts), 13500, "CALC-S9", "P0", "15% of 900");
    const seq = o.discounts[0].seq;
    let r = await meera.post(`/api/v1/orders/${o.id}/discounts/${seq}/remove`, { ...override("arjun"), reason: "keyed wrong" });
    expectStatus(r, 200, null, "DISC-REMOVE", "P1", "removing a discount"); o = r.json.order;
    eq(M(o.totals.line_discounts), 0, "DISC-REMOVE", "P0", "nothing off after the removal");
    o = await till.discount(o, "arjun", { scope: "order", kind: "amount", amount: INR(5050), reason: "voucher" });
    audit(o, "S9 amount off");
    // 900 @18 + 290 @5 = 1190, 50.50 off spread across two rates
    note(`S9 lines ${JSON.stringify(o.lines.map((l) => [l.name, M(l.gross), M(l.discount), M(l.tax), M(l.due)]))} total ${M(o.totals.total)}`);
    eq(M(o.totals.order_discounts), 5050, "DISC-ALLOC", "P0", "the amount off, whole");
    o = await till.pay(o, "card", M(o.totals.total));
    audit(o, "S9 paid");
  });

  await scenario("S10 a tip over the ceiling needs a manager", async () => {
    await advance(300);
    let o = await till.open();
    ({ order: o } = await till.add(o, "Espresso", 1));
    const total = M(o.totals.total); // 126.00, ceiling 25% = 31.50
    let r = await meera.post(`/api/v1/orders/${o.id}/payments`, { method: "card", amount: INR(total), tip: INR(10000) });
    expectStatus(r, 403, "tip_needs_approval", "TIP-CEIL", "P1", "a tip of 100 on 126 with the ceiling at 25%");
    r = await meera.post(`/api/v1/orders/${o.id}/payments`, { method: "card", amount: INR(total), tip: INR(3150) });
    if (r.status === 200) { L.payment("card", total, 3150); L.invoice(r.json.order); } else { expectStatus(r, 200, null, "TIP-EDGE", "P2", "a tip exactly at the ceiling"); o = await till.pay(o, "card", total, { tip: 10000, by: "arjun" }); }
    // a second sale, tip approved
    o = await till.open(); ({ order: o } = await till.add(o, "Espresso", 1));
    o = await till.pay(o, "card", M(o.totals.total), { tip: 10000, by: "arjun" });
    audit(o, "S10");
    // a tip that is negative
    o = await till.open(); ({ order: o } = await till.add(o, "Espresso", 1));
    r = await meera.post(`/api/v1/orders/${o.id}/payments`, { method: "card", amount: INR(M(o.totals.total)), tip: INR(-500) });
    assert(r.status >= 400, "TIP-NEG", "P0", "a negative tip was accepted");
    r = await meera.post(`/api/v1/orders/${o.id}/payments`, { method: "card", amount: { minor: M(o.totals.total), currency: "USD" } });
    assert(r.status === 422, "CURRENCY", "P1", `paying in dollars: ${r.status}`);
    // What was wrong, in a sentence, and none of where it happened (EC-12, Task 51).
    if (/db: |in transaction|projecting \S+ at seq|payload/.test(r.json?.error?.message || "")) finding("ERR-WORDS", "P3", `an error meant for a person carries the server's insides: "${r.json.error.message}"`);
    note(`paying in dollars says: ${r.json?.error?.message}`);
    r = await meera.post(`/api/v1/orders/${o.id}/payments`, { method: "bitcoin", amount: INR(M(o.totals.total)) });
    assert(r.status >= 400, "METHOD", "P1", "an unknown payment method was accepted");
    r = await meera.post(`/api/v1/orders/${o.id}/payments`, { method: "cash", amount: INR(0) });
    assert(r.status >= 400, "PAY-ZERO", "P1", "a zero payment was accepted");
    // leave this one: remove its line, an empty order
    const line = o.lines[0].id; o = await till.remove(o, line);
    r = await meera.post(`/api/v1/orders/${o.id}/close`);
    note(`closing an empty order: ${r.status} ${r.code || ""} status=${r.json?.order?.status} invoices=${r.json?.order?.invoices?.length}`);
    if (r.json?.order?.invoices?.length) finding("EMPTY-INVOICE", "P0", "an empty order was given an invoice number");
  });

  await scenario("S11 a payment keyed to the wrong method: void it, take it again", async () => {
    await advance(300);
    let o = await till.open();
    ({ order: o } = await till.add(o, "Idli Sambar", 2));
    const total = M(o.totals.total);
    o = await till.pay(o, "card", total);
    eq(o.status, "closed", "CLOSE", "P0", "closed");
    const pid = o.tenders[0].id; const inv = o.invoices[0].invoice_no;
    let r = await meera.post(`/api/v1/orders/${o.id}/payments/${pid}/void`, { ...override("meera"), reason: "was UPI" });
    expectStatus(r, 403, "forbidden", "PVOID-SELF", "P0", "a cashier approving her own payment void");
    r = await meera.post(`/api/v1/orders/${o.id}/payments/${pid}/void`, { ...override("arjun"), reason: "was UPI, not card" });
    expectStatus(r, 200, null, "PVOID", "P1", "voiding a payment"); o = r.json.order; L.paymentVoid("card", total);
    note(`after the payment void: status ${o.status} invoiced ${o.invoiced} balance ${M(o.totals.balance_due)} invoices ${o.invoices.map((i) => i.invoice_no)}`);
    eq(M(o.totals.balance_due), total, "PVOID-BAL", "P0", "the balance comes back");
    r = await meera.post(`/api/v1/orders/${o.id}/payments`, { method: "upi", amount: INR(total), reference: "UPI 7788" });
    expectStatus(r, 200, null, "REPAY", "P1", "paying it again"); o = r.json.order; L.payment("upi", total);
    eq(o.invoices.length, 1, "REPAY-INVOICE", "P0", "no second invoice for the same bill"); eq(o.invoices[0].invoice_no, inv, "REPAY-INVOICE", "P0", "the same number");
    note(`after paying again: status ${o.status} (a counter sale closes itself, EC-5, ADR-571)`);
    if (o.status !== "closed") {
      finding("REPAY-OPEN", "P3", `a counter sale paid again after a payment void is left ${o.status}: the cashier must find and close it by hand (TILL-51 names the reopened bill; this is the counter's version)`);
      r = await meera.post(`/api/v1/orders/${o.id}/close`); expectStatus(r, 200, null, "REPAY-CLOSE", "P1", "closing it by hand");
    }
    audit((await till.get(o)), "S11");
    state.s11 = o.id;
  });

  await scenario("S12 credit notes: one brownie back in cash, then an amount", async () => {
    await advance(600);
    // against S6 (T3): it had two brownies. Paid card, UPI, cash.
    let o = await till.get(state.s6);
    const br = o.lines.find((l) => l.name === "Chocolate Brownie");
    let r = await meera.post(`/api/v1/orders/${o.id}/credit-notes/preview`, { lines: [{ line_id: br.id, qty: 1 }] }, { key: false });
    expectStatus(r, 200, null, "CN-PREVIEW", "P1", "credit note preview");
    note(`CN preview one brownie: ${JSON.stringify([M(r.json.taxable), M(r.json.tax), M(r.json.total)])}`);
    eq(M(r.json.taxable), 15000, "CN-CALC", "P0", "one brownie's taxable"); eq(M(r.json.total), 15750, "CN-CALC", "P0", "one brownie with its tax");
    // refunds that do not add up
    const cashT = o.tenders.find((t) => t.method === "cash");
    r = await meera.post(`/api/v1/orders/${o.id}/credit-notes`, { ...override("arjun"), credit: { lines: [{ line_id: br.id, qty: 1 }] }, refunds: [{ payment_id: cashT.id, amount: INR(10000) }], reason: "cold" });
    expectStatus(r, 422, "refunds_mismatch", "CN-MISMATCH", "P1", "refunds that do not equal the credit");
    note(`S6 was settled with cash rounding of ${M(o.totals.rounding)}`);
    let cn = await till.creditNote(o, "arjun", { lines: [{ line_id: br.id, qty: 1 }] }, ["cash"], "served cold");
    if (cn.failed) {
      finding("CN-ROUNDED", "P1", `a PART credit note (one brownie, 157.50, of a 1,251.08 bill) is refused on a bill whose cash was rounded down by ${-M(o.totals.rounding)} paise: ${cn.failed.status} ${cn.failed.code} "${cn.failed.json?.error?.message}". A credit refunds its own total since Phase 20 Task 2a (EC-1, ADR-544): with cash rounded to the rupee about half of all cash bills are rounded down, and this one cannot be credited at all`);
      const cn2 = await till.creditNote(o, "arjun", { lines: [{ line_id: br.id, qty: 1 }] }, ["card"], "served cold");
      note(`  the same credit refunded to the card tender instead: ${cn2.failed ? cn2.failed.status + " " + cn2.failed.code : "accepted"}`);
      if (!cn2.failed) o = cn2.order;
    } else { o = cn.order; }
    // a bill not rounded: S3, two lattes on a card. Credit one.
    let o3 = (await meera.get("/api/v1/orders/closed")).json.bills.find((b) => b.invoice_no === "SLC/26-27/000003");
    o3 = await till.get(o3.id);
    cn = await till.creditNote(o3, "arjun", { lines: [{ line_id: o3.lines[0].id, qty: 1 }] }, null, "one was cold");
    if (cn.failed) finding("CN", "P0", `credit note on an unrounded card bill refused: ${cn.failed.status} ${cn.failed.code} ${cn.failed.json?.error?.message}`);
    else { o3 = cn.order; audit(o3, "S12 credited"); note(`credit note ${o3.credits[0].credit_no} for ${M(o3.credits[0].total)} against ${o3.credits[0].against_invoice_no}`); eq(M(cn.preview.total), 31500, "CN-CALC", "P0", "one large oat latte with a shot, and its tax"); eq(o3.status, "closed", "CN-CLOSED", "P1", "a credit note leaves a closed bill closed"); eq(o3.lines[0].credited_qty, 1, "CN-QTY", "P1", "credited qty"); }
    // credit more of the same line than is left
    r = await meera.post(`/api/v1/orders/${o3.id}/credit-notes/preview`, { lines: [{ line_id: o3.lines[0].id, qty: 2 }] }, { key: false });
    expectStatus(r, 409, "over_credit", "CN-OVER", "P0", "crediting two lattes when one is left");
    // a bill rounded UP in cash (S1, +24 paise): credit it in full
    let o1 = await till.get(state.s1);
    cn = await till.creditNote(o1, "arjun", { amount: INR(M(o1.totals.total)) }, null, "refund in full");
    if (cn.failed) finding("CN-ROUNDED-UP", "P1", `a full credit note on a cash bill rounded up is refused: ${cn.failed.status} ${cn.failed.code} ${cn.failed.json?.error?.message}`);
    else { o1 = cn.order; audit(o1, "S12 full credit"); eq(M(o1.totals.refunded), M(o1.totals.paid), "CN-ROUNDED-UP", "P1", "the whole of a bill rounded up gives back all the guest paid, its round-off booked back (ADR-695)"); note(`full credit of a bill rounded up by 24: credited ${M(o1.totals.credited)} refunded ${M(o1.totals.refunded)} paid ${M(o1.totals.paid)} balance ${M(o1.totals.balance_due)} (the guest paid 289.00 and gets ${(M(o1.totals.refunded) / 100).toFixed(2)} back)`); }
    // an amount credit against S7 (paid UPI): 100.00
    let o7 = await till.get(state.s7);
    cn = await till.creditNote(o7, "arjun", { amount: INR(10000) }, null, "goodwill");
    if (cn.failed) finding("CN-AMOUNT", "P1", `amount credit refused: ${cn.failed.status} ${cn.failed.code} ${cn.failed.json?.error?.message}`);
    else { audit(cn.order, "S12 amount credit"); note(`CN amount 100: preview ${JSON.stringify([M(cn.preview.taxable), M(cn.preview.tax), M(cn.preview.total)])}`); eq(M(cn.preview.total), 10000, "CN-AMOUNT", "P0", "an amount credit totals the amount"); }
    // reprint an invoice: needs a manager
    r = await meera.post(`/api/v1/orders/${state.s6}/invoices/${o.invoices[0].seq}/reprint`, { ...override("arjun"), reason: "guest asked" });
    expectStatus(r, 200, null, "REPRINT", "P1", "reprinting an invoice"); if (r.status === 200) L.reprints++;
  });

  // ---- Guests' phones ------------------------------------------------------------------------
  await scenario("S13 a guest orders from the table's QR code", async () => {
    await setClock("2026-11-16 13:30");
    const p1 = new Phone("T7");
    let r = await p1.land();
    expectStatus(r, 200, null, "GUEST-LAND", "P0", "the landing page's data");
    assert(p1.session, "GUEST-SESSION", "P0", "a first phone at a free table is given a session");
    note(`landing: ${JSON.stringify({ ...r.json, session: r.json.session ? "(given)" : undefined })}`);
    const m = await p1.menu();
    expectStatus(m, 200, null, "GUEST-MENU", "P0", "the guest menu");
    eq(m.json.items.length, Object.keys(state.menu.items).length, "GUEST-MENU", "P1", "the guest sees the whole menu");
    if (JSON.stringify(m.json).match(/tax_rate|hsn|station/)) finding("GUEST-LEAK", "P3", "the guest menu carries kitchen or tax fields");
    // a required choice left out
    r = await p1.order([["Cappuccino", 1, []]]);
    expectStatus(r, 409, "choices_invalid", "GUEST-CHOICES", "P1", "a cappuccino with no milk chosen");
    r = await http("POST", `/order/api/t/${p1.code}/orders`, { headers: p1.h(), key: false, body: { lines: [{ item_id: item("Espresso").id, qty: 1, modifier_ids: [] }] } });
    expectStatus(r, 400, "invalid_request", "GUEST-KEY", "P2", "a guest order with no idempotency key");
    r = await p1.order([["Cappuccino", 2, ["Oat milk", "Regular"]], ["Paneer Tikka Sandwich", 1, ["Cheese slice"]]], "guest-key-0001");
    expectStatus(r, 201, null, "GUEST-ORDER", "P0", "the first round");
    eq(r.json.status, "waiting", "GUEST-WAIT", "P1", "a first round waits for staff");
    const round1 = r.json.id; const quoted = M(r.json.subtotal);
    eq(quoted, 2 * 22000 + 25000, "GUEST-CALC", "P0", "the round's subtotal");
    const rep = await p1.order([["Cappuccino", 2, ["Oat milk", "Regular"]], ["Paneer Tikka Sandwich", 1, ["Cheese slice"]]], "guest-key-0001");
    eq(rep.json?.id, round1, "GUEST-REPLAY", "P1", "a double tap is one round");
    // staff see the request
    let q = await meera.get("/api/v1/guest-requests");
    const req = q.json.requests.find((x) => x.id === round1);
    assert(req && req.table_name === "T7", "GUEST-REQ", "P0", "the request reaches the till");
    // a second phone, no session, at the same table while the first waits
    const p2 = new Phone("T7");
    const l2 = await p2.land();
    note(`second phone landing: ordering=${l2.json.ordering} session=${l2.json.session ? "given" : "none"} not_ordering=${l2.json.not_ordering || ""}`);
    // staff count the guests as they accept, as the till asks (EC-11, ADR-579)
    r = await kabir.post(`/api/v1/guest-requests/${round1}/accept`, { covers: -1 });
    expectStatus(r, 400, "invalid_request", "GUEST-COVERS", "P2", "accepting a guest's table with guests below nothing");
    r = await kabir.post(`/api/v1/guest-requests/${round1}/accept`, { covers: 2 });
    expectStatus(r, 200, null, "GUEST-ACCEPT", "P0", "accepting the round");
    const orderId = r.json.order_id;
    let o = await till.get(orderId);
    eq(o.channel, "qr_table", "GUEST-CHANNEL", "P1", "a guest's ticket is channel qr_table");
    assert(o.lines.every((l) => l.sent), "GUEST-SENT", "P0", "accepted lines go to the kitchen");
    note(`guest ticket covers=${o.covers} opened_by=${o.opened_by}`);
    eq(o.covers, 2, "GUEST-COVERS", "P2", "a table opened from a guest's phone has the guests staff counted as they accepted");
    let tr = await p1.track(round1);
    eq(tr.json.status, "sent", "GUEST-TRACK", "P1", "the phone sees its round sent");
    // second round from the same phone: straight to the kitchen
    r = await p1.order([["Chocolate Brownie", 1, []]], "guest-key-0002");
    expectStatus(r, 201, null, "GUEST-ROUND2", "P0", "the second round"); eq(r.json.status, "sent", "GUEST-ROUND2", "P1", "a second round from the party's phone goes straight in");
    // the stranger's phone orders: waits, as a join. It landed while the
    // first phone's order waited, so it holds a session from before the
    // ticket: taken as none, with no 401 to land again for (EC-13, ADR-701).
    r = await p2.order([["Masala Chai", 2, []]], "guest-key-0003");
    note(`second phone's order: ${r.status} ${r.code || r.json?.status}`);
    expectStatus(r, 201, null, "GUEST-SECOND-PHONE", "P3", "a second phone's first order, with the session it landed with before the ticket opened");
    if (r.status === 201) {
      q = await meera.get("/api/v1/guest-requests"); const j = q.json.requests.find((x) => x.id === r.json.id);
      assert(j && j.joins_open_ticket, "GUEST-JOIN", "P1", "a new phone's order at an open table is a join request");
      const d = await kabir.post(`/api/v1/guest-requests/${r.json.id}/decline`); expectStatus(d, 200, null, "GUEST-DECLINE", "P1", "declining it");
      const t2 = await p2.track(r.json.id); eq(t2.json.status, "declined", "GUEST-DECLINED", "P1", "the phone is told it was declined");
      const again = await kabir.post(`/api/v1/guest-requests/${r.json.id}/accept`); expectStatus(again, 409, "request_decided", "GUEST-DECIDED", "P2", "accepting a declined request");
    }
    await kds.makeAll(); await bar.makeAll({ start: false });
    tr = await p1.track(round1); note(`round 1 progress after the kitchen: ${tr.json.progress}`);
    // the bill on the phone
    const b = await p1.bill();
    expectStatus(b, 200, null, "GUEST-BILL", "P0", "the bill on the phone");
    o = await till.get(orderId); audit(o, "S13");
    eq(M(b.json.total), M(o.totals.total), "GUEST-BILL", "P0", "the phone's bill total equals the till's");
    assert(b.json.upi && b.json.upi.address === "saffronlane@okhdfcbank", "GUEST-UPI", "P1", "the bill offers UPI to the venue's address");
    if (b.json.upi) { note("UPI link " + b.json.upi.link); assert(b.json.upi.link.includes("am=" + (M(o.totals.total) / 100).toFixed(2)), "GUEST-UPI-AMT", "P0", "the UPI link carries the bill's amount"); }
    const nb = await p2.bill(); assert(nb.status === 401, "GUEST-BILL-PRIV", "P0", `a phone not of the party read the table's bill (${nb.status})`);
    const pd = await p1.paid(); expectStatus(pd, 201, null, "GUEST-PAID", "P1", "I have paid");
    q = await meera.get("/api/v1/guest-requests"); const pn = q.json.paid.find((x) => x.order_id === orderId);
    assert(pn && M(pn.amount) === M(o.totals.total), "GUEST-PAID-NOTICE", "P1", "the till is told the guest says they paid");
    o = await till.pay(o, "upi", M(o.totals.total), { reference: "guest UPI" });
    if (pn) expectStatus(await meera.post(`/api/v1/paid-notices/${pn.id}/seen`), 204, null, "GUEST-SEEN", "P2", "marking the notice seen");
    o = await till.close(o);
    const rc = await p1.receipt(orderId); expectStatus(rc, 200, null, "GUEST-RECEIPT", "P1", "the receipt on the phone");
    if (rc.status === 200) { eq(M(rc.json.total), M(o.totals.total), "GUEST-RECEIPT", "P0", "receipt total"); eq(rc.json.invoice_no, o.invoices[0].invoice_no, "GUEST-RECEIPT", "P0", "receipt invoice number"); }
    // after the close the old session is over
    r = await p1.order([["Espresso", 1, []]], "guest-key-0004");
    note(`ordering on the old session after the bill closed: ${r.status} ${r.code || r.json?.status}`);
    await kabir.post(`/api/v1/floor/tables/${state.tables.T7}/clear`);
    // a wrong code
    r = await http("GET", "/order/api/t/ZZZZZZZZ", { key: false }); expectStatus(r, 404, "table_code_unknown", "GUEST-CODE", "P2", "an unknown table code");
    state.s13 = orderId;
  });

  await scenario("S14 sold out, and back on sale", async () => {
    const id = item("Chocolate Brownie").id;
    let r = await arjun.post(`/api/v1/menu/items/${id}/sold-out`); expectStatus(r, 200, null, "SOLDOUT", "P1", "marking sold out");
    note("sold out until " + r.json?.sold_out_until);
    let o = await till.open();
    r = await meera.post(`/api/v1/orders/${o.id}/lines`, { item_id: id, qty: 1, course: 2, modifiers: [] });
    expectStatus(r, 409, "dish_unavailable", "SOLDOUT-RING", "P1", "ringing a sold out dish");
    const p = new Phone("T1"); await p.land(); const m = await p.menu();
    assert(m.json.items.find((i) => i.id === id)?.sold_out === true, "SOLDOUT-GUEST", "P1", "the guest menu marks it sold out");
    r = await arjun.post(`/api/v1/menu/items/${id}/on-sale`); expectStatus(r, 200, null, "ONSALE", "P1", "back on sale");
    await meera.post(`/api/v1/floor/tables/0/release`);
    // close the empty order: nothing on it
    r = await meera.post(`/api/v1/orders/${o.id}/close`); note(`empty order close ${r.status} ${r.json?.order?.status || r.code}`);
  });

  await scenario("S15 a price changes while a table is open", async () => {
    await setClock("2026-11-16 15:00");
    await signInAgain();
    let o = await floor.open({ table: "T1", covers: 1 });
    ({ order: o } = await floor.add(o, "Cappuccino", 1, ["Regular milk", "Regular"]));
    o = await floor.send(o);
    const ed = (await priya.get("/api/v1/menu/editor")).json; const it = ed.items.find((i) => i.name === "Cappuccino");
    let r = await priya.put(`/api/v1/menu/items/${it.id}`, { category_id: it.category_id, name: it.name, price: INR(20000), hsn: it.hsn, tax_class_id: it.tax_class_id, station_id: it.station_id, course_id: it.course_id, description: it.description, diet: it.diet, gluten_free: it.gluten_free, popular: it.popular, shortcode: it.shortcode });
    expectStatus(r, 200, null, "PRICE", "P1", "changing a price");
    state.menu.items["Cappuccino"].price = 20000; save();
    ({ order: o } = await floor.add(o, "Cappuccino", 1, ["Regular milk", "Regular"]));
    const prices = o.lines.map((l) => M(l.unit_price));
    assert(prices[0] === 18000 && prices[1] === 20000, "SNAPSHOT", "P0", `the first cappuccino keeps 180, the second is 200: ${prices}`);
    o = await floor.send(o); await bar.makeAll({ start: false });
    audit(o, "S15");
    // the tax rate changes too: Food 5% -> 12% for a moment; the open order keeps 5%.
    // Found by its name: setup's own class, GST 5%, is the venue's first (ADR-602).
    const food = ed.tax_classes.find((c) => c.name === "Food").id;
    r = await priya.put(`/api/v1/settings/tax-classes/${food}`, { name: "Food", rate: 12000, exempt: false }); expectStatus(r, 200, null, "TAXRATE", "P1", "changing a tax class's rate");
    ({ order: o } = await floor.add(o, "Espresso", 1));
    note(`after Food went to 12%: order components ${JSON.stringify(o.tax.components.map((c) => [c.name, c.rate, M(c.taxable), M(c.amount)]))}`);
    const espresso = o.lines.find((l) => l.name === "Espresso");
    note(`espresso rung after the change on an order opened before: tax ${M(espresso.tax)} on ${M(espresso.gross)} (5% = 600, 12% = 1440)`);
    r = await priya.put(`/api/v1/settings/tax-classes/${food}`, { name: "Food", rate: 5000, exempt: false });
    o = await floor.send(o); await bar.makeAll({ start: false });
    const rates = {}; for (const l of o.lines) rates[l.item_id] = { rate: l.name === "Espresso" && M(l.tax) === 1440 ? 12000 : 5000 };
    audit(o, "S15 after rate change", { rates });
    o = await floor.pay(o, "cash", M(o.totals.cash_due));
    o = await floor.close(o); await kabir.post(`/api/v1/floor/tables/${state.tables.T1}/clear`);
  });

  await scenario("S16 cash out for milk, cash in for change", async () => {
    let r = await meera.post(`/api/v1/shift/${shiftId}/cash`, { kind: "cash_out", amount: INR(50000), reason: "milk from the corner shop", override: override("meera") });
    expectStatus(r, 403, "forbidden", "CASH-SELF", "P0", "a cashier approving her own payout");
    r = await meera.post(`/api/v1/shift/${shiftId}/cash`, { kind: "cash_out", amount: INR(50000), reason: "milk from the corner shop", override: override("arjun") });
    expectStatus(r, 200, null, "CASH-OUT", "P1", "cash out"); if (r.status === 200) L.cashOut += 50000;
    r = await meera.post(`/api/v1/shift/${shiftId}/cash`, { kind: "cash_in", amount: INR(100000), reason: "change from the bank", override: override("arjun") });
    expectStatus(r, 200, null, "CASH-IN", "P1", "cash in"); if (r.status === 200) L.cashIn += 100000;
    // A cash-out over what the drawer should hold asks twice (EC-9, ADR-621): refused, naming no
    // figure (the close is counted blind, ADR-095), then taken when sent again as meant, and put back.
    const huge = { kind: "cash_out", amount: INR(99999900), reason: "more than the drawer holds", override: override("arjun") };
    r = await meera.post(`/api/v1/shift/${shiftId}/cash`, huge);
    note(`cash out of 9,99,999 with about 4,000 in the drawer: ${r.status} ${r.code || "accepted"} "${r.json?.error?.message || ""}"`);
    if (r.status === 200) { L.cashOut += 99999900; finding("CASH-OVERDRAW", "P2", "a cash-out far larger than the drawer can hold is accepted without a word: expected cash goes hugely negative");
      const back = await meera.post(`/api/v1/shift/${shiftId}/cash`, { kind: "cash_in", amount: INR(99999900), reason: "undo the test payout", override: override("arjun") }); if (back.status === 200) L.cashIn += 99999900; }
    else {
      expectStatus(r, 409, "over_drawer", "CASH-OVERDRAW", "P2", "a cash-out far over the drawer, asked once");
      if (/\d/.test(r.json?.error?.message || "")) finding("CASH-OVERDRAW", "P1", `the refusal names a figure before the blind count: "${r.json.error.message}"`);
      const meant = await meera.post(`/api/v1/shift/${shiftId}/cash`, { ...huge, over_drawer: true });
      expectStatus(meant, 200, null, "CASH-OVERDRAW", "P2", "the same cash-out sent again as meant");
      if (meant.status === 200) { L.cashOut += 99999900;
        const back = await meera.post(`/api/v1/shift/${shiftId}/cash`, { kind: "cash_in", amount: INR(99999900), reason: "undo the test payout", override: override("arjun") }); if (back.status === 200) L.cashIn += 99999900; }
    }
    r = await meera.post(`/api/v1/shift/${shiftId}/cash`, { kind: "cash_out", amount: INR(1000), reason: "", override: override("arjun") });
    expectStatus(r, 422, "invalid_cash_movement", "CASH-REASON", "P2", "a payout with no reason");
    // received stock while trading
    r = await arjun.post(`/api/v1/stock/items/${state.stock.Milk}/movements`, { kind: "received", qty: 4000000 }); expectStatus(r, 201, null, "STOCK-RECV", "P2", "milk received");
    r = await arjun.post(`/api/v1/stock/items/${state.stock.Croissant}/movements`, { kind: "wasted", qty: 2000, reason: "dropped" }); expectStatus(r, 201, null, "STOCK-WASTE", "P2", "two croissants dropped");
  });

  await scenario("S17 part paid, then a dish taken off: the venue owes the guest", async () => {
    await advance(900);
    let o = await floor.open({ table: "T2", covers: 2 }); let a, b;
    ({ order: o, line: a } = await floor.add(o, "Veg Biryani", 2, ["Medium"]));
    ({ order: o, line: b } = await floor.add(o, "Mango Lassi", 2));
    o = await floor.send(o);
    o = await floor.pay(o, "cash", 60000); // on account
    o = await floor.voidLine(o, a, "arjun", "kitchen_error"); // 480 + tax gone; 280 + 14 = 294 owed, 600 paid
    audit(o, "S17 after void");
    eq(M(o.totals.balance_due), 29400 - 60000, "REFUND-BAL", "P0", "the venue owes the difference");
    let r = await kabir.post(`/api/v1/orders/${o.id}/close`); expectStatus(r, 409, "balance_due", "CLOSE-OWED", "P0", "closing while the venue owes money");
    const pid = o.tenders[0].id;
    r = await kabir.post(`/api/v1/orders/${o.id}/refunds`, { ...override("arjun"), amount: INR(40000), against_payment_id: pid, reason: "too much" });
    expectStatus(r, 409, "over_refund", "REFUND-OVER", "P0", "refunding more than is owed");
    r = await kabir.post(`/api/v1/orders/${o.id}/refunds`, { ...override("arjun"), amount: INR(30600), against_payment_id: pid, reason: "dish taken off" });
    expectStatus(r, 200, null, "REFUND", "P0", "the refund"); if (r.status === 200) { L.refund("cash", 30600); o = r.json.order; }
    audit(o, "S17 refunded");
    eq(M(o.totals.balance_due), 0, "REFUND-ZERO", "P0", "square after the refund");
    note(`S17 after refund: status ${o.status} invoiced ${o.invoiced} invoices ${o.invoices.length}`);
    await kds.makeAll(); await bar.makeAll({ start: false });
    o = await floor.close(o);
    eq(o.invoices.length, 1, "REFUND-INVOICE", "P0", "the close issues the invoice for what was kept");
    audit(o, "S17 closed");
    await kabir.post(`/api/v1/floor/tables/${state.tables.T2}/clear`);
  });

  await scenario("S18 the bar's printer is switched off for a while", async () => {
    fs.writeFileSync(path.join(ROOT, "prints", "bar.down"), ""); await sleep(600);
    let o = await till.open(); ({ order: o } = await till.add(o, "Masala Chai", 2));
    o = await till.pay(o, "cash", M(o.totals.cash_due));
    await sleep(2500);
    let j = (await meera.get("/api/v1/print-jobs")).json;
    const failing = j.jobs.filter((x) => x.state !== "done" && x.state !== "cancelled");
    note(`with the bar printer off: ${failing.map((x) => [x.kind, x.station || x.printer, x.state, x.attempts, x.last_error?.slice(0, 60)].join("/")).join(" ; ")}`);
    assert(failing.some((x) => x.kind === "kitchen"), "PRINT-FAIL", "P1", "the failed bar ticket is listed for the till");
    const h = (await http("GET", "/api/v1/health", { key: false })).json; note("health while a printer is down: " + JSON.stringify(h.checks));
    // Off for minutes, the ticket's wait grows past a minute (EK-7): the clock moved on five times, each try failing.
    for (let i = 0; i < 5; i++) { await advance(70); await sleep(1300); }
    const job = failing.find((x) => x.kind === "kitchen");
    const waiting = job && (await meera.get("/api/v1/print-jobs")).json.jobs.find((x) => x.id === job.id);
    const owed = waiting?.next_attempt_at ? Math.round((Date.parse(waiting.next_attempt_at) - venueNow().getTime()) / 1000) : null;
    note(`after minutes off: the bar's ticket ${waiting?.state} after ${waiting?.attempts} tries, its next try ${owed} s away`);
    assert(!waiting || waiting.attempts >= 6, "PRINT-OUTAGE", "P3", `the outage did not grow the ticket's wait: ${waiting?.attempts} tries`);
    // Switched on, and no retry by hand: the queue asks the printer every few seconds and prints once it answers (ADR-590).
    fs.unlinkSync(path.join(ROOT, "prints", "bar.down"));
    const back = Date.now();
    let still;
    do {
      await sleep(500);
      j = (await meera.get("/api/v1/print-jobs")).json;
      still = j.jobs.filter((x) => x.kind === "kitchen" && x.state !== "done" && x.state !== "cancelled");
    } while (still.length > 0 && Date.now() - back < 12000);
    note(`the bar's ticket printed ${((Date.now() - back) / 1000).toFixed(1)} s after its printer came back, with no retry by hand`);
    assert(still.length === 0, "PRINT-BACK", "P2", `the printer back for 12 s, kitchen jobs still waiting out their backoff: ${still.map((x) => `${x.state} next ${x.next_attempt_at}`)}`);
    // Sent six minutes before it printed, the ticket says so under its head (ADR-591).
    const barDir = path.join(ROOT, "prints", "bar");
    const lastBar = fs.existsSync(barDir) ? fs.readdirSync(barDir).filter((f) => f.endsWith(".txt")).sort().pop() : null;
    const paper = lastBar ? fs.readFileSync(path.join(barDir, lastBar), "utf8").split("\n") : [];
    const late = paper.find((l) => l.trim().startsWith("LATE:"));
    note(`the bar's ticket on paper: ${late?.trim() ?? "no late line"}, under ${paper.slice(0, paper.indexOf(late)).filter((l) => l.trim()).slice(-1)[0]?.trim()}`);
    assert(late, "PRINT-LATE", "P3", "a ticket printed minutes after it was sent says nothing of it");
    await bar.makeAll({ start: false });
  });

  await scenario("S19 the same request twice, and a key reused", async () => {
    let o = await till.open();
    const body = { item_id: item("Espresso").id, qty: 1, course: 1, modifiers: [] };
    const a = await meera.post(`/api/v1/orders/${o.id}/lines`, body, { key: "idem-day1-0001" });
    const b = await meera.post(`/api/v1/orders/${o.id}/lines`, body, { key: "idem-day1-0001" });
    assert(b.json?.replayed === true && b.json.order.lines.length === 1, "IDEM", "P0", `a retried add made ${b.json?.order?.lines?.length} lines (replayed=${b.json?.replayed})`);
    const c = await meera.post(`/api/v1/orders/${o.id}/lines`, { ...body, qty: 2 }, { key: "idem-day1-0001" });
    expectStatus(c, 409, "idempotency_key_reused", "IDEM-REUSE", "P1", "a key reused with another body");
    o = a.json.order; const total = M(o.totals.total);
    const p1 = await meera.post(`/api/v1/orders/${o.id}/payments`, { method: "card", amount: INR(total) }, { key: "idem-day1-pay1" });
    const p2 = await meera.post(`/api/v1/orders/${o.id}/payments`, { method: "card", amount: INR(total) }, { key: "idem-day1-pay1" });
    assert(p2.json?.replayed === true && p2.json.order.tenders.length === 1, "IDEM-PAY", "P0", "a retried payment was taken twice");
    L.payment("card", total); L.invoice(p1.json.order);
    // without a key, a double tap on Pay: the second must be refused as over-tender, not taken
    o = await till.open(); ({ order: o } = await till.add(o, "Espresso", 1));
    const [x, y] = await Promise.all([meera.post(`/api/v1/orders/${o.id}/payments`, { method: "card", amount: INR(total) }), meera.post(`/api/v1/orders/${o.id}/payments`, { method: "card", amount: INR(total) })]);
    const okc = [x, y].filter((r) => r.status === 200).length;
    eq(okc, 1, "DOUBLE-PAY", "P0", "two payments at the same instant: exactly one is taken");
    const win = [x, y].find((r) => r.status === 200); if (win) { L.payment("card", total); L.invoice(win.json.order); }
  });

  await scenario("S20 who may do what", async () => {
    let r = await dev.post("/api/v1/orders", { channel: "counter", covers: 1 }); expectStatus(r, 403, "forbidden", "PERM-KITCHEN", "P0", "a cook opening an order");
    r = await kabir.get("/api/v1/reports/sales?from=2026-11-16&to=2026-11-16"); expectStatus(r, 403, "forbidden", "PERM-REPORTS", "P0", "a waiter reading the sales report");
    r = await meera.get("/api/v1/people"); expectStatus(r, 403, "forbidden", "PERM-PEOPLE", "P0", "a cashier reading the staff list with roles");
    r = await arjun.put("/api/v1/settings/venue", { name: "Hacked", legal_name: "", timezone: "Asia/Kolkata" }); expectStatus(r, 403, "forbidden", "PERM-SETTINGS", "P0", "a manager changing the venue's settings");
    r = await kabir.post(`/api/v1/shift/${shiftId}/close`); expectStatus(r, 403, "forbidden", "PERM-CLOSE", "P0", "a waiter closing the shift");
    r = await http("GET", "/api/v1/orders", { key: false }); expectStatus(r, 401, "unauthenticated", "AUTH", "P0", "no device token at all");
    r = await http("GET", "/api/v1/orders", { device: "till", key: false }); expectStatus(r, 401, "sign_in_required", "AUTH-STAFF", "P0", "a device with nobody signed in");
    r = await http("GET", "/api/v1/orders", { device: "tablet", session: meera.token, key: false }); expectStatus(r, 401, "sign_in_required", "AUTH-BOUND", "P0", "a session used from another device");
    r = await http("GET", `/api/v1/orders/${state.s1}`, { device: "kitchen", key: false }); assert(r.status === 401 || r.status === 403, "AUTH-KDS", "P0", "a kitchen screen reading a bill");
    // the anna-the-barista custom role: may take payment, may work the kitchen, may not void
    let o = await new Till(anna, L).open(); const t2 = new Till(anna, L); ({ order: o } = await t2.add(o, "Hot Chocolate", 1, ["Regular milk"]));
    o = await t2.pay(o, "cash", M(o.totals.cash_due)); audit(o, "S20 barista sale");
    r = await anna.post(`/api/v1/kitchen/orders/${o.id}/tickets/${o.tickets[0].seq}/bump`); expectStatus(r, 200, null, "PERM-CUSTOM", "P1", "a custom role with kitchen.work bumping from a till");
    // odd input
    o = await till.open();
    r = await meera.post(`/api/v1/orders/${o.id}/lines`, { item_id: item("Espresso").id, qty: 0, course: 1, modifiers: [] }); assert(r.status >= 400, "QTY-ZERO", "P1", "a line of qty 0 accepted");
    r = await meera.post(`/api/v1/orders/${o.id}/lines`, { item_id: item("Espresso").id, qty: 1000, course: 1, modifiers: [] }); assert(r.status >= 400, "QTY-HUGE", "P2", "a line of qty 1000 accepted");
    r = await meera.post(`/api/v1/orders/${o.id}/lines`, { item_id: item("Espresso").id, qty: 1, course: 1, modifiers: [], unit_price: INR(100) });
    if (r.status === 200) { const l = r.json.order.lines[0]; eq(M(l.unit_price), 12000, "PRICE-CLIENT", "P0", "a price sent by the client is ignored for the menu's"); await till.remove(r.json.order, l.id); }
    r = await meera.post(`/api/v1/orders/${o.id}/lines`, { item_id: 99999, qty: 1, course: 1, modifiers: [] }); expectStatus(r, 422, "dish_unavailable", "ITEM-UNKNOWN", "P2", "an item not on the menu");
    r = await meera.post(`/api/v1/orders/${o.id}/lines`, { item_id: item("Cappuccino").id, qty: 1, course: 1, modifiers: mods(["Regular milk", "Oat milk", "Regular"]) }); expectStatus(r, 422, "choices_invalid", "CHOICE-MAX", "P1", "two milks where one is allowed");
    r = await meera.post(`/api/v1/orders/${o.id}/lines`, { item_id: item("Espresso").id, qty: 1, course: 1, modifiers: mods(["Oat milk"]) }); expectStatus(r, 422, "choices_invalid", "CHOICE-FOREIGN", "P1", "a choice the dish does not offer");
    r = await meera.post(`/api/v1/orders`, { channel: "counter", covers: -3 }); assert(r.status >= 400, "COVERS-NEG", "P2", "negative covers accepted");
    r = await meera.post(`/api/v1/orders`, { channel: "counter", covers: 2, table_id: 99999 }); expectStatus(r, 422, "table_not_found", "TABLE-UNKNOWN", "P2", "an unknown table");
    r = await meera.get("/api/v1/orders/ord_NOPE0000"); expectStatus(r, 404, "order_not_found", "ORDER-UNKNOWN", "P2", "an unknown order");
    r = await meera.post(`/api/v1/orders/${o.id}/close`); note(`close of an empty counter order: ${r.status} ${r.json?.order?.status || r.code}`);
  });

  await scenario("S21 two orders at one table; reopening a closed bill", async () => {
    let o = await floor.open({ table: "T4", covers: 2 });
    // a second order where a party sits is refused, and opens when asked for on purpose (EC-10, ADR-578)
    const r0 = await lakshmi.post("/api/v1/orders", { channel: "counter", covers: 2, table_id: state.tables.T4 });
    expectStatus(r0, 409, "table_taken", "TABLE-TWICE", "P2", "a second order at an occupied table");
    if (r0.status === 201) await lakshmi.post(`/api/v1/orders/${r0.json.order.id}/close`);
    const r1 = await lakshmi.post("/api/v1/orders", { channel: "counter", covers: 2, table_id: state.tables.T4, another_party: true });
    expectStatus(r1, 201, null, "TABLE-SHARED", "P2", "a second party at an occupied table, asked for on purpose");
    if (r1.status === 201) await lakshmi.post(`/api/v1/orders/${r1.json.order.id}/close`);
    ({ order: o } = await floor.add(o, "Idli Sambar", 1)); o = await floor.send(o); await kds.makeAll();
    o = await floor.pay(o, "card", M(o.totals.total)); o = await floor.close(o);
    let r = await kabir.post(`/api/v1/orders/${o.id}/reopen`, { ...override("arjun"), reason: "guest disputes the card" });
    expectStatus(r, 200, null, "REOPEN", "P1", "reopening"); o = r.json.order;
    note(`reopened: status ${o.status} invoiced ${o.invoiced} reopens ${o.reopens}`);
    r = await kabir.post(`/api/v1/orders/${o.id}/lines`, { item_id: item("Espresso").id, qty: 1, course: 1, modifiers: [] });
    note(`adding a line to a reopened invoiced bill: ${r.status} ${r.code}`);
    r = await kabir.post(`/api/v1/orders/${o.id}/close`); expectStatus(r, 200, null, "RECLOSE", "P1", "closing it again");
    await kabir.post(`/api/v1/floor/tables/${state.tables.T4}/clear`);
  });

  await scenario("S22 the lunch rush: thirty counter sales at once", async () => {
    await setClock("2026-11-16 17:30");
    const names = ["Espresso", "Masala Chai", "Idli Sambar", "Fresh Lime Soda", "Banana", "Bottled Water 1L", "Gulab Jamun", "Cola Can 330ml"];
    const t0 = performance.now();
    const results = await Promise.all(Array.from({ length: 30 }, async (_, i) => {
      const who = i % 2 ? meera : arjun; const tl = new Till(who, { payment() {}, invoice() {}, addRounding() {}, addTipApproved() {} });
      let o = await tl.open(); ({ order: o } = await tl.add(o, names[i % names.length], 1 + (i % 3))); ({ order: o } = await tl.add(o, names[(i + 3) % names.length], 1));
      const method = ["cash", "card", "upi"][i % 3]; const amt = method === "cash" ? M(o.totals.cash_due) : M(o.totals.total);
      const r = await who.post(`/api/v1/orders/${o.id}/payments`, { method, amount: INR(amt) });
      return { r, method, amt };
    }));
    const ms = Math.round(performance.now() - t0);
    const okr = results.filter((x) => x.r.status === 200);
    eq(okr.length, 30, "RUSH", "P0", "all thirty sales went through");
    for (const x of results.filter((x) => x.r.status !== 200)) note(`rush failure: ${x.r.status} ${x.r.code} ${x.r.json?.error?.message}`);
    // record them in invoice order so first/last match
    okr.sort((a, b) => a.r.json.order.invoices[0].invoice_no.localeCompare(b.r.json.order.invoices[0].invoice_no));
    for (const x of okr) { L.payment(x.method, x.amt); L.invoice(x.r.json.order); if (x.method === "cash") L.rounding += M(x.r.json.order.totals.rounding); audit(x.r.json.order, "S22"); }
    const nos = okr.map((x) => Number(x.r.json.order.invoices[0].invoice_no.split("/").pop()));
    const gap = nos.some((n, i) => i > 0 && n !== nos[i - 1] + 1);
    assert(!gap, "INVOICE-GAP", "P0", `invoice numbers from the rush are not consecutive: ${nos}`);
    const onums = okr.map((x) => x.r.json.order.number); eq(new Set(onums).size, 30, "ORDER-NO-DUP", "P0", "thirty distinct order numbers");
    note(`rush: 30 sales (90 writes) in ${ms} ms; invoices ${nos[0]}..${nos[nos.length - 1]}`);
    await kds.makeAll(); await bar.makeAll({ start: false });
  });

  // Late among the day's sales, so no order or invoice number before them moves; S24 comes after, for the same reason.
  await scenario("S23 counter: a chai given 10 of packing, two to take away at 70, card", async () => {
    await advance(60);
    const chai = item("Masala Chai");
    // The owner sets it in the back office, and takes it off after: every other bill of the week is at the menu's price.
    await setPacking(priya, "Masala Chai", 1000);
    const known = { packing: { [chai.id]: 1000 } };
    let o = await till.open();
    ({ order: o } = await till.add(o, "Masala Chai", 2));
    audit(o, "S23", known);
    // 2 x (60.00 + 10.00) = 140.00 at 5%: 7.00. 147.00, of which 20.00 is packing.
    eq(M(o.totals.total), 14700, "PACKING", "P0", "two chai to take away come to 147.00");
    eq(M(o.totals.packing), 2000, "PACKING", "P1", "of which 20.00 is packing");
    eq(M(o.lines[0].unit_price), chai.price, "PACKING", "P1", "the line's unit price is the menu's, the packing beside it");
    o = await till.pay(o, "card", 14700);
    audit(o, "S23 paid", known);
    eq(o.status, "closed", "COUNTER-CLOSE", "P0", "closed");
    packedInvoice = o.invoices[0].invoice_no;
    const paper = await receiptFor(packedInvoice);
    const line = (paper ?? "").split("\n").map((l) => l.trim().replace(/\s+/g, " ")).find((l) => l.includes("Masala Chai"));
    note(`S23 on paper: ${line ?? "no line"}`);
    assert(line === "2 Masala Chai 70.00 140.00", "PACKING", "P1", "the receipt prints the price to take away, 70.00 for one and 140.00, and no line for packing");
    assert(!/acking/.test(paper ?? ""), "PACKING", "P1", "the receipt names no packing");
    await setPacking(priya, "Masala Chai", 0);
    // The same dish again, the packing gone: the menu's price.
    let after = await till.open();
    ({ order: after } = await till.add(after, "Masala Chai", 1));
    audit(after, "S23 after");
    eq(M(after.totals.total), 6300, "PACKING", "P1", "with its packing taken off, a chai to take away is 63.00");
    after = await till.pay(after, "card", 6300);
    audit(after, "S23 after paid");
  });

  await scenario("S24 counter: a bill to a registered buyer, on its paper; one chai credited", async () => {
    await advance(60);
    // A buyer registered in Maharashtra, at a venue in Karnataka (ADR-633): the tax is the venue's whoever it is.
    const number = gstin("27AAACB1234C1Z"), ours = gstin("29ABCDE1234F1Z");
    const acme = { name: "Acme Foods, Pune", registration: number, address: ["14 MG Road", "Pune 411001"] };
    let o = await till.open();
    ({ order: o } = await till.add(o, "Masala Chai", 2));
    audit(o, "S24");
    const before = M(o.totals.total);
    eq(o.buyer_registration_label, "GSTIN", "BUYER", "P1", "the order says what a buyer's number is called here");
    const buyer = `/api/v1/orders/${o.id}/buyer`;
    let r = await meera.post(buyer, { name: acme.name, registration: number.slice(0, -1) + (number.endsWith("X") ? "Y" : "X") });
    expectStatus(r, 422, "buyer_registration_invalid", "BUYER", "P1", "a buyer's GSTIN one character off");
    eq(r.json?.error?.field, "registration", "BUYER", "P2", "the refusal names the box it is about");
    r = await meera.post(buyer, { name: "Saffron Lane Hospitality LLP", registration: ours });
    expectStatus(r, 422, "buyer_is_seller", "BUYER", "P1", "the venue's own GSTIN as a buyer's");
    r = await meera.post(`${buyer}/remove`); expectStatus(r, 409, "no_buyer", "BUYER", "P2", "taking a buyer off a bill to nobody");
    // As a cashier keys it: spaces round the name, the number in small letters and groups.
    r = await meera.post(buyer, { name: `  ${acme.name} `, registration: ` ${number.slice(0, 2)} ${number.slice(2, 7).toLowerCase()} ${number.slice(7)} `, address: [acme.address.join("\n"), ""] });
    if (expectStatus(r, 200, null, "BUYER", "P0", "naming a registered buyer on an open bill")) {
      o = r.json.order;
      eq(JSON.stringify(o.buyer), JSON.stringify(acme), "BUYER", "P1", "the buyer is kept clean: the name trimmed, the number whole and in capitals, the address a line to a line");
      eq(M(o.totals.total), before, "BUYER", "P0", "naming a buyer moves no money");
      assert((o.tax?.components ?? []).every((c) => !/IGST/i.test(c.name)), "BUYER", "P0", "a buyer in another State is charged CGST and SGST at the venue, never IGST");
      audit(o, "S24 named");
    }
    // The bill before payment says who it is to, while it can still be put right.
    r = await meera.post(`/api/v1/orders/${o.id}/bill`); expectStatus(r, 200, null, "BUYER", "P1", "the bill before payment");
    const onPaper = (paper, what) => {
      const text = (paper ?? "").split("\n").map((l) => l.trim().replace(/\s+/g, " ")).join("\n");
      assert(text.includes(`Billed to ${acme.name}`), "BUYER", "P1", `${what} says who it is billed to`);
      assert(text.includes(`\nGSTIN ${number}\n`), "BUYER", "P1", `${what} has the buyer's GSTIN whole on a line of its own`);
      assert(acme.address.every((l) => text.includes(`\n${l}\n`)), "BUYER", "P2", `${what} has the buyer's address, a line to a line`);
      assert(text.includes(ours), "BUYER", "P1", `${what} still has the venue's own GSTIN`);
      return text;
    };
    const bill = await billFor(o.number);
    assert(bill !== null, "BUYER", "P1", "the bill before payment came out of the receipt printer");
    onPaper(bill, "the bill before payment");
    o = await till.pay(o, "card", before);
    audit(o, "S24 paid");
    eq(o.status, "closed", "COUNTER-CLOSE", "P0", "closed");
    buyerInvoice = o.invoices[0].invoice_no;
    eq(JSON.stringify(o.invoices[0].buyer), JSON.stringify(acme), "BUYER", "P0", "the invoice names the buyer the bill named");
    onPaper(await receiptFor(buyerInvoice), "the receipt");
    // The invoice says who it was issued to: nobody else goes on it, and nobody comes off. A counter sale
    // is closed by its payment, and that is the refusal; a table's bill, paid and still open, is refused
    // as invoiced (the server's own tests hold that).
    r = await meera.post(buyer, { name: "Someone Else" }); expectStatus(r, 409, "order_closed", "BUYER", "P0", "a buyer named after the bill is paid");
    r = await meera.post(`${buyer}/remove`); expectStatus(r, 409, "order_closed", "BUYER", "P0", "a buyer taken off after the bill is paid");
    // One chai was cold: the credit note is to who its invoice was to.
    const cn = await till.creditNote(o, "arjun", { lines: [{ line_id: o.lines[0].id, qty: 1 }] }, ["card"], "one was cold");
    if (cn.failed) finding("BUYER", "P0", `a credit note on a bill to a buyer: ${cn.failed.status} ${JSON.stringify(cn.failed.json)}`);
    else {
      const note1 = cn.order.credits.at(-1);
      buyerCredit = note1.credit_no;
      eq(JSON.stringify(note1.buyer), JSON.stringify(acme), "BUYER", "P0", "the credit note names who its invoice named");
      onPaper(await receiptFor(buyerCredit), "the credit note");
      audit(cn.order, "S24 credited");
    }
    note(`S24: invoice ${buyerInvoice}, credit note ${buyerCredit}, to ${acme.name} ${number}`);
  });

  // After S24, for the reason S23 gives: no order or invoice number before it moves.
  await scenario("S25 a table counted again; two tables become one bill, a void after, paid once", async () => {
    await advance(20);
    // T6: seated as two, and two more arrive before the bill (ADR-644, 1).
    let a = await floor.open({ table: "T6", covers: 2 });
    ({ order: a } = await floor.add(a, "Idli Sambar", 2));
    a = await floor.send(a);
    let r = await kabir.post(`/api/v1/orders/${a.id}/covers`, { from: 3, to: 4 });
    expectStatus(r, 409, "covers_mismatch", "COVERS-STALE", "P2", "guests counted again from a count the order does not have");
    r = await kabir.post(`/api/v1/orders/${a.id}/covers`, { from: 2, to: 4 });
    expectStatus(r, 200, null, "COVERS", "P1", "guests counted again");
    if (r.status === 200) a = r.json.order;
    eq(a.covers, 4, "COVERS", "P1", "the order's guests after the count");
    const tile = (name) => kabir.get("/api/v1/floor/live").then((f) => f.json.tables.find((t) => t.name === name));
    eq((await tile("T6"))?.covers, 4, "COVERS", "P2", "the floor reads the new count");

    // T7: friends of theirs, with food in the kitchen, a chai given away and a note.
    let b = await floor.open({ table: "T7", covers: 3 });
    let idli, chai;
    ({ order: b, line: idli } = await floor.add(b, "Idli Sambar", 2));
    ({ order: b, line: chai } = await floor.add(b, "Masala Chai", 3));
    b = await floor.send(b);
    b = await floor.comp(b, chai, "arjun", "long_wait");
    r = await kabir.post(`/api/v1/orders/${b.id}/notes`, { scope: "order", text: "nut allergy" });
    expectStatus(r, 200, null, "NOTE", "P1", "a note on T7's order");
    if (r.status === 200) b = r.json.order;
    audit(a, "S25 T6 before the join"); audit(b, "S25 T7 before the join");
    const apart = M(a.totals.total) + M(b.totals.total), wasNumber = b.number;

    // Refused, in a code that says whose order it is: T7's put aside; a bill onto itself.
    const join = (bill, goes, key) => kabir.post(`/api/v1/orders/${bill}/join`, { order: goes }, key ? { key } : undefined);
    await kabir.post(`/api/v1/orders/${b.id}/hold`);
    r = await join(a.id, b.id); expectStatus(r, 409, "join_order_held", "JOIN-REFUSED", "P1", "joining an order that is put aside");
    await kabir.post(`/api/v1/orders/${b.id}/resume`);
    r = await join(a.id, a.id); expectStatus(r, 400, "invalid_request", "JOIN-REFUSED", "P2", "joining a bill to itself");
    eq((await floor.get(b)).status, "open", "JOIN-REFUSED", "P0", "a refused join leaves the order that was to go as it was");

    // The join: T7's order onto T6's bill (ADR-644, 13).
    r = await join(a.id, b.id, "s25-join"); expectStatus(r, 200, null, "JOIN-ORDER", "P0", "joining T7's order to T6's bill");
    if (r.status !== 200) return;
    a = r.json.order;
    audit(a, "S25 joined");
    eq(a.covers, 7, "JOIN-ORDER", "P1", "the one bill has both parties' guests");
    eq(JSON.stringify(a.joined ?? []), JSON.stringify([state.tables.T7]), "JOIN-ORDER", "P1", "the bill sits at T7 too");
    eq(a.took_in?.[0]?.id, b.id, "JOIN-ORDER", "P1", "the bill names the order it took in");
    eq(a.lines.filter((l) => l.status !== "voided").length, 3, "JOIN-ORDER", "P0", "the bill has its own dish and the two that came");
    eq(M(a.totals.comped), 18000, "JOIN-ORDER", "P1", "the chai given away at T7 is given away on the bill, once");
    // One bill is taxed and rounded once: within two paise of the two apart (ADR-647, 11).
    assert(Math.abs(M(a.totals.total) - apart) <= 2, "JOIN-ORDER", "P0", `the one bill owes ${M(a.totals.total)}, the two apart owed ${apart}`);
    note(`S25 joined: one bill ${M(a.totals.total)}, the two apart ${apart}`);
    const again = await join(a.id, b.id, "s25-join");
    assert(again.status === 200 && again.json.replayed === true && again.json.order.last_seq === a.last_seq, "JOIN-ORDER", "P0", `the same join sent again is ${again.status}, replayed ${again.json?.replayed}`);

    // The order that went: over, no bill, saying where; anything sent to it says where too.
    const went = await floor.get(b);
    assert(went.status === "closed" && went.joined_into?.id === a.id && went.lines.length === 0 && went.moved?.length === 2 && M(went.totals.total) === 0 && went.invoices.length === 0,
      "JOIN-GONE", "P0", `the order that went is ${went.status}, joined into ${went.joined_into?.id}, ${went.lines.length} lines, ${went.moved?.length} moved, owing ${M(went.totals.total)}`);
    r = await kabir.post(`/api/v1/orders/${b.id}/lines`, { item_id: item("Espresso").id, qty: 1, course: 1, modifiers: [] });
    expectStatus(r, 409, "order_joined", "JOIN-GONE", "P0", "a dish rung up on the order that went");
    eq(r.json?.error?.joined_into?.id, a.id, "JOIN-GONE", "P1", "the refusal names the bill it went to");
    r = await kabir.post(`/api/v1/orders/${b.id}/notes`, { scope: "order", text: "one more allergy" });
    expectStatus(r, 409, "order_joined", "JOIN-GONE", "P0", "a note on the order that went");
    eq((await tile("T7"))?.joined_to, state.tables.T6, "JOIN-ORDER", "P1", "the floor shows T7 with T6");

    // The kitchen: T7's tickets are the bill's, each once; its printer is told where the dishes go.
    for (const [k, name] of [[kds, "kitchen"], [bar, "bar"]]) {
      const tickets = (await k.board()).tickets;
      assert(!tickets.some((t) => t.order_id === b.id), "JOIN-KDS", "P0", `the ${name}'s board still shows a ticket of the order that went`);
      assert(tickets.filter((t) => t.order_id === a.id).every((t) => t.table === "T6 + T7" && t.covers === 7), "JOIN-KDS", "P1", `the ${name}'s tickets for the bill name its tables and guests`);
    }
    eq((await kds.board()).tickets.filter((t) => t.order_id === a.id).length, 2, "JOIN-KDS", "P0", "the kitchen has the bill's own ticket and the one that came, and no third");
    const slips = async (is) => {
      const dir = path.join(ROOT, "prints", "kitchen");
      for (let i = 0; i < 25; i++) {
        const found = (fs.existsSync(dir) ? fs.readdirSync(dir).filter((f) => f.endsWith(".txt")) : []).map((f) => fs.readFileSync(path.join(dir, f), "utf8")).filter(is);
        if (found.length) return found;
        await sleep(200);
      }
      return [];
    };
    const moved = await slips((t) => t.includes("MOVED") && t.includes("FROM T7 TO T6 + T7"));
    eq(moved.length, 1, "JOIN-PAPER", "P1", "the kitchen's printer says MOVED, from T7 to T6 + T7, once");
    assert(moved.every((t) => !/IDLI|MAKE/i.test(t)), "JOIN-PAPER", "P1", "the MOVED slip asks for nothing to be made");
    eq((await slips((t) => t.includes("CHANGED") && /nut allergy/i.test(t) && t.includes("T6 + T7"))).length, 1, "JOIN-PAPER", "P2", "T7's note is told to the kitchen for the bill's own ticket, once");

    // A dish that came is taken off after: a void on the bill, the manager's, as any.
    const cameIdli = a.lines.find((l) => l.carried_from?.line === idli);
    assert(cameIdli && cameIdli.carried_from.order === b.id, "JOIN-ORDER", "P1", "a carried dish says where it came from");
    if (cameIdli) { a = await floor.voidLine(a, cameIdli.id, "arjun", "guest_changed_mind"); audit(a, "S25 voided after the join"); }
    await kds.makeAll(); await bar.makeAll({ start: false });
    a = await floor.pay(a, "upi", M(a.totals.total), { reference: "UPI 7781" });
    audit(a, "S25 paid");
    eq(a.invoices.length, 1, "JOIN-ORDER", "P0", "two tables, one invoice");
    a = await floor.close(a);
    // The day's list: the order that went is joined, not voided, and says where.
    const today = (await meera.get("/api/v1/orders/today")).json.orders;
    const row = today.find((o) => o.id === b.id);
    assert(row?.status === "joined" && row.joined_into?.id === a.id && row.number === wasNumber, "JOIN-DAY", "P1", `the day's list has the order that went as ${row?.status}, joined into ${row?.joined_into?.id}`);
    for (const n of ["T6", "T7"]) await kabir.post(`/api/v1/floor/tables/${state.tables[n]}/clear`);
    state.s25 = { bill: a.id, went: b.id };
  });

  await scenario("a session is twelve hours long", async () => {
    await setClock("2026-11-16 21:35");
    const r = await kabir.get("/api/v1/orders");
    note(`Kabir, signed in at 15:00, at 21:35: ${r.status} ${r.code || "still signed in"}`);
    const old = await http("GET", "/api/v1/orders", { device: "till", session: state.firstSession, key: false });
    note(`a session from 07:55 used at 21:35 (13h40m): ${old.status} ${old.code || "still good"}`);
    if (old.status === 200) finding("SESSION-TTL", "P1", "a staff session older than twelve hours still works");
  });

  await scenario("an order left open over the close: T8", async () => {
    await setClock("2026-11-16 21:40");
    let o = await floor.open({ table: "T8", covers: 6 });
    ({ order: o } = await floor.add(o, "Butter Chicken Bowl", 3, ["Medium"])); ({ order: o } = await floor.add(o, "Veg Biryani", 3, ["Hot"])); ({ order: o } = await floor.add(o, "Fresh Lime Soda", 6));
    o = await floor.send(o); await kds.makeAll(); await bar.makeAll({ start: false });
    o = await floor.pay(o, "card", 100000); // a deposit on the card
    audit(o, "T8 carried"); state.t8 = o.id; state.t8owed = M(o.totals.balance_due); save();
    note(`T8 left open owing ${rupees(M(o.totals.balance_due))}`);
  });

  // ---- The close ------------------------------------------------------------------------------
  let z;
  await scenario("close of day: stock count, blind count, a variance, the Z-report", async () => {
    await setClock("2026-11-16 22:30");
    // stock count of the items marked for it
    const sheet = await arjun.get(`/api/v1/shift/${shiftId}/stock-count`);
    expectStatus(sheet, 200, null, "STOCKCOUNT", "P1", "the closing stock sheet");
    const stock = (await arjun.get("/api/v1/stock")).json;
    note("stock on hand before the count: " + stock.items.map((s) => `${s.name} ${s.on_hand / 1000}${s.unit}${s.low ? " LOW" : ""}`).join(", "));
    if (JSON.stringify(sheet.json).includes("on_hand")) finding("STOCK-BLIND", "P2", "the closing stock sheet shows what the system expects (a blind count is promised)");
    const counts = sheet.json.items.map((i) => { const s = stock.items.find((x) => x.id === i.id); return { stock_item_id: i.id, qty: i.name === "Milk" ? s.on_hand - 500000 : s.on_hand }; });
    let r = await arjun.post(`/api/v1/shift/${shiftId}/stock-count`, { counts }); expectStatus(r, 201, null, "STOCKCOUNT", "P1", "posting the stock count");
    if (r.status === 201) note("stock count deltas: " + r.json.results.filter((x) => x.delta).map((x) => `${x.name} ${x.delta / 1000}`).join(", "));
    // the blind count: 30 rupees short
    const expected = L.expectedCash; const counted = expected - 3000;
    note(`the simulation expects ${rupees(expected)} in the drawer; counting ${rupees(counted)}`);
    r = await arjun.post(`/api/v1/shift/${shiftId}/close`); expectStatus(r, 409, "not_counted", "CLOSE-UNCOUNTED", "P0", "closing before the count");
    r = await meera.post(`/api/v1/shift/${shiftId}/count`, { total: INR(counted) }); expectStatus(r, 200, null, "COUNT", "P0", "the blind count");
    const rec = r.json.reconciliation;
    note(`reconciliation: ${JSON.stringify({ expected: M(rec.expected), counted: M(rec.counted), variance: M(rec.variance), reason_required: rec.reason_required })}`);
    eq(M(rec.expected), expected, "DRAWER", "P0", "expected cash in the drawer");
    eq(M(rec.variance), -3000, "DRAWER", "P0", "variance");
    eq(rec.reason_required, true, "VARIANCE", "P1", "30 short with a 20 threshold needs a reason");
    r = await meera.post(`/api/v1/shift/${shiftId}/count`, { total: INR(expected) }); expectStatus(r, 409, "already_counted", "COUNT-TWICE", "P0", "counting again once the expected figure is known");
    // selling after the count
    r = await meera.post("/api/v1/orders", { channel: "counter", covers: 1 });
    note(`an order after the count, before the close: ${r.status} ${r.code} "${r.json?.error?.message}"`);
    // Refused for the count, in the till's own words (EC-4, ADR-571), not as no shift open.
    expectStatus(r, 409, "drawer_counted", "COUNTED-WORDS", "P3", "a sale after the count, before the close");
    if (!String(r.json?.error?.message).startsWith("The drawer has been counted. A manager is closing the day")) finding("COUNTED-WORDS", "P3", `after the drawer is counted a sale is refused with "${r.json?.error?.message}", not the till's words`);
    r = await arjun.post(`/api/v1/shift/${shiftId}/close`); expectStatus(r, 409, "variance_unexplained", "CLOSE-UNEXPLAINED", "P0", "closing with the variance unexplained");
    r = await meera.post(`/api/v1/shift/${shiftId}/reason`, { reason: "a 30 rupee note given as change by mistake" }); expectStatus(r, 200, null, "REASON", "P1", "the reason");
    r = await meera.post(`/api/v1/shift/${shiftId}/close`); expectStatus(r, 403, "forbidden", "PERM-CLOSE", "P0", "a cashier closing the shift");
    r = await arjun.post(`/api/v1/shift/${shiftId}/close`); expectStatus(r, 200, null, "CLOSE", "P0", "the close");
    eq(r.json.status, "closed", "CLOSE", "P0", "closed"); eq(r.json.z_report, 1, "Z-NO", "P1", "Z-report number 1");
    z = (await arjun.get(`/api/v1/shift/${shiftId}/z-report`)).json;
    fs.writeFileSync(path.join(ROOT, "logs", "z1.json"), JSON.stringify(z, null, 1));
    checkZ(z, L, "Z-report 1");
    eq(z.carried.count, 1, "CARRIED", "P1", "one order carried over"); eq(M(z.carried.amount), state.t8owed, "CARRIED", "P1", "what is still owed on it");
    const bal = z.report.balance; note(`balance: payments ${M(bal.payments)} sales ${M(bal.sales)} difference ${M(bal.difference)}; the day's cash rounding ${L.rounding}; T8's deposit 100000`);
    // what should the difference be? payments - sales = deposit on the open table + rounding - (anything else)
    const explain = 100000 + L.rounding;
    if (M(bal.difference) !== explain) finding("Z-BALANCE", "P1", `the Z-report's difference is ${M(bal.difference)}; a deposit of 100000 on an open table and rounding of ${L.rounding} explain ${explain}`);
    // Each named (EC-6, ADR-549): the deposit is money taken on a bill still
    // open, the rounding is cash rounding, and nothing is left over.
    const parts = bal.parts;
    if (!parts) finding("Z-ROUNDING", "P2", `the Z-report has no line for cash rounding (${rupees(L.rounding)} today) nor for money taken on bills still open (${rupees(100000)}): both are folded into one unexplained "difference" of ${rupees(M(bal.difference))}, so a day that balances to the paisa reads as out`);
    else if (M(parts.taken_on_open) !== 100000 || M(parts.rounding) !== L.rounding || M(parts.other) !== 0 || M(parts.taken_earlier) !== 0) {
      finding("Z-PARTS", "P1", `Monday's difference of ${rupees(M(bal.difference))} is not a deposit of 1000.00 on an open table and ${rupees(L.rounding)} of rounding: the report says rounding ${M(parts.rounding)}, taken on open bills ${M(parts.taken_on_open)}, taken earlier ${M(parts.taken_earlier)}, other ${M(parts.other)}`);
    }
    note(`tips ${M(z.report.tips)} by ${JSON.stringify(z.report.tips_by.map((t) => [t.staff_id, M(t.amount)]))}`);
  });

  await scenario("after the close: tips, exports, the printed Z", async () => {
    let r = await meera.post("/api/v1/orders", { channel: "counter", covers: 1 }); expectStatus(r, 409, "no_open_shift", "SHIFT-GATE", "P0", "an order after the close");
    const tp = await arjun.get(`/api/v1/shift/${shiftId}/tips`); expectStatus(tp, 200, null, "TIPS", "P1", "the tip pool preview");
    note(`tip pool: rule ${tp.json.rule} total ${M(tp.json.total)} members ${JSON.stringify(tp.json.members.map((m) => [m.name, m.in_pool, M(m.taken), M(m.share)]))} problem=${tp.json.problem || ""}`);
    const members = ["meera", "kabir", "lakshmi", "anna", "dev"].map((n) => ({ staff_id: state.staff[n].id, minutes: n === "dev" ? 300 : 480 }));
    r = await arjun.post(`/api/v1/shift/${shiftId}/tips`, { members }); expectStatus(r, 200, null, "TIPS-POOL", "P1", "pooling the tips");
    if (r.json?.members) { const sum = r.json.members.reduce((s, m) => s + M(m.share), 0); eq(sum, M(r.json.total), "TIPS-SUM", "P0", "the shares add up to the pool"); eq(M(r.json.total), L.tips, "TIPS-TOTAL", "P0", "the pool is the day's tips"); note("shares " + JSON.stringify(r.json.members.map((m) => [m.name, M(m.share)]))); }
    r = await arjun.post(`/api/v1/shift/${shiftId}/tips`, { members: members.slice(0, 2) }); expectStatus(r, 409, "already_pooled", "TIPS-TWICE", "P1", "pooling a second time, with other people");
    const ex = await arjun.get(`/api/v1/shift/${shiftId}/exports`); expectStatus(ex, 200, null, "EXPORTS", "P1", "the export list");
    const zr = (await arjun.get("/api/v1/z-reports/1")).json;
    for (const f of ex.json.files || []) {
      const file = (await arjun.get(`/api/v1/exports/${f.id}`)).json; fs.writeFileSync(path.join(ROOT, "logs", `day1-${f.kind}.csv`), file.text); note(`export ${f.kind}: ${f.filename} ${f.size} bytes`);
      // The day's sales say S23's packing in its column, and no other invoice's (ADR-632). Read by
      // heading: the buyer's columns come after Packing since ADR-640, and Round off stays before it;
      // the invoice's date, last of all, since Phase 20 Task 64 (ADR-716).
      if (f.kind === "sales") {
        const rows = csvRows(file.text);
        const head = rows[0], at = head.indexOf("Packing");
        assert(at > 0 && head[at - 1] === "Round off", "PACKING", "P1", "the sales file has Round off, then Packing");
        assert(head.at(-1) === "Against date" && head.slice(at + 1, -1).every((h) => h.startsWith("Buyer")), "PACKING", "P1", "after Packing the sales file has the buyer's columns, then Against date");
        // A credit note gives its invoice's date (CGST Rule 53 (1A)(g)): every row that names an invoice
        // says the day that invoice's own row is dated, where the invoice is in the file.
        const num = head.indexOf("Number"), against = head.indexOf("Against"), date = head.indexOf("Date"), againstDate = head.indexOf("Against date");
        const dated = new Map(rows.slice(1).filter((r) => r[head.indexOf("Type")] === "Invoice").map((r) => [r[num], r[date]]));
        const naming = rows.slice(1).filter((r) => r[against] !== "" && dated.has(r[against]));
        note(`sales file rows naming an invoice of the day: ${naming.length}`);
        assert(naming.length > 0 && naming.every((r) => r[againstDate] === dated.get(r[against])), "CN-INVOICE-DATE", "P2", "every row of the sales file that names an invoice gives that invoice's date");
        assert(rows.slice(1).every((r) => (r[against] === "") === (r[againstDate] === "")), "CN-INVOICE-DATE", "P2", "the sales file gives an invoice's date where it names an invoice, and only there");
        const packed = rows.slice(1).filter((r) => r[at] !== "");
        note(`sales file rows with packing: ${packed.length}`);
        assert(packed.length === 1 && packed[0][head.indexOf("Number")] === packedInvoice && packed[0][at] === "20.00", "PACKING", "P1", "the sales file says 20.00 of packing on S23's invoice alone");
      }
      if (f.kind === "tally") assert(!/acking/.test(file.text), "PACKING", "P1", "the Tally file books packing with its dish, under no ledger of its own");
      // Its ledgers come to Z-report 1 (RC-5, Phase 20 Task 65b): T8's deposit is a Receipt into
      // Customer advances, and S11's card voided and taken by UPI a Contra, each a voucher of its own.
      if (f.kind === "tally" && zr?.report) note(`ledger entries: moves ${checkLedgers(file.text, zr.report, "Z 1").join(", ") || "none"}`);
      // S24's buyer is in the register and the day's sales, on its invoice's rows and its credit note's and on
      // no other document's, under the venue's word for the number, last (ADR-640). The Tally file names no party.
      if ((f.kind === "sales" || f.kind === "tax_register") && buyerInvoice && buyerCredit) {
        const rows = csvRows(file.text), head = rows[0];
        const no = head.indexOf(f.kind === "sales" ? "Number" : "Invoice No."), who = head.indexOf(f.kind === "sales" ? "Buyer" : "Buyer name"), reg = head.indexOf("Buyer GSTIN");
        // Last in the register; in the day's sales, before the invoice's date (ADR-716).
        const buyerAt = head.length - (f.kind === "sales" ? 3 : 2);
        assert(no >= 0 && who >= 0 && reg >= 0 && Math.min(who, reg) === buyerAt, "BUYER-FILES", "P1", `the ${f.kind} file's buyer columns are where they belong (${head.slice(-3).join(", ")})`);
        const named = rows.slice(1).filter((r) => r[who] !== "" || r[reg] !== "");
        const ofS24 = rows.slice(1).filter((r) => r[no] === buyerInvoice || r[no] === buyerCredit);
        note(`${f.kind}: ${named.length} rows name a buyer, ${ofS24.length} are S24's`);
        assert(ofS24.some((r) => r[no] === buyerInvoice) && ofS24.some((r) => r[no] === buyerCredit), "BUYER-FILES", "P1", `the ${f.kind} file has S24's invoice and its credit note`);
        assert(named.length === ofS24.length && ofS24.every((r) => r[who] === "Acme Foods, Pune" && r[reg] === gstin("27AAACB1234C1Z")), "BUYER-FILES", "P0", `the ${f.kind} file names the buyer on every row of S24's invoice and credit note, and on no other`);
        assert(rows.every((r) => r.length === head.length), "BUYER-FILES", "P1", `every row of the ${f.kind} file is as long as its heading`);
      }
      if (f.kind === "tally") assert(!/Acme|27AAACB/.test(file.text), "BUYER-FILES", "P1", "the Tally file names no buyer");
    }
    // Each file was there to be read: a kind gone missing would otherwise pass every check on it.
    const kinds = (ex.json.files || []).map((f) => f.kind);
    assert(["tax_register", "tally", "sales"].every((k) => kinds.includes(k)), "EXPORTS", "P1", `the shift has its three files (${kinds.join(", ")})`);
    assert(buyerInvoice !== "" && buyerCredit !== "", "BUYER-FILES", "P1", "S24 left an invoice and a credit note for the files to be held to");
    // Each cash in and out is on the report (RT-19, Phase 20 Task 66): S16's four, adding up to the drawer's
    // two sums, each with what it was for, Meera who moved it and Arjun who allowed it, both named.
    const moves = zr?.drawer?.moves || [];
    const sum = (kind) => moves.filter((m) => m.kind === kind).reduce((s, m) => s + M(m.amount), 0);
    eq(moves.length, 4, "Z-MOVES", "P2", "the Z-report lists each of the day's four cash movements");
    eq(sum("cash_in"), M(zr?.drawer?.cash_in), "Z-MOVES", "P2", "the cash in listed adds up to the drawer's Cash in");
    eq(sum("cash_out"), M(zr?.drawer?.cash_out), "Z-MOVES", "P2", "the cash out listed adds up to the drawer's Cash out");
    // The report names staff by their number, its names beside it; the simulation knows them by name.
    const named = (id) => (zr?.names || []).find((n) => n.id === id)?.name;
    assert(moves.every((m) => m.reason !== "" && named(m.by) === state.staff.meera.name && named(m.authorised_by) === state.staff.arjun.name),
      "Z-MOVES", "P2", "each cash movement on the Z-report says what it was for, that Meera moved it and that Arjun allowed it, by name");
    note(`Z-report 1's cash movements: ${moves.map((m) => `${m.kind} ${M(m.amount)} "${m.reason}"`).join("; ")}`);
    eq(zr?.report?.packing?.count, 1, "PACKING", "P1", "the Z-report says one bill had packing");
    eq(M(zr?.report?.packing?.amount), 2000, "PACKING", "P1", "and 20.00 of it in the gross");
    r = await arjun.post(`/api/v1/z-reports/1/print`); expectStatus(r, 204, null, "Z-PRINT", "P2", "a copy of the Z-report");
    // kitchen moves still work with the shift closed
    const kb = await kds.board(); note(`kitchen board after close: ${kb.tickets.length} tickets`);
  });

  await scenario("the day's paper", async () => {
    await sleep(4000);
    const j = (await arjun.get("/api/v1/print-jobs")).json;
    const by = {}; for (const x of j.jobs) by[x.kind + ":" + x.state] = (by[x.kind + ":" + x.state] || 0) + 1;
    note("print jobs the till lists: " + JSON.stringify(by));
  });
  save();
  const mine = findings.slice(seenBefore);
  fs.writeFileSync(path.join(ROOT, "logs", "day1-findings.json"), JSON.stringify({ findings: mine, notes, ledger: { sales: L.sales, pay: L.pay, tips: L.tips, expectedCash: L.expectedCash, voids: L.voids, comps: L.comps, removed: L.removed, credits: L.credits, refunds: L.refunds, discounts: L.discounts, rounding: L.rounding, invoices: L.invoices.length } }, null, 1));
  const asked = log.slice(askedBefore), slow = asked.filter((x) => x.ms > 500).sort((a, b) => b.ms - a.ms).slice(0, 8);
  if (options.echo) console.log(`\n${asked.length} requests; slowest: ${slow.map((x) => `${x.method} ${x.path.replace(/ord_\w+/, "ord")} ${x.ms}ms`).join("; ") || "none over 500 ms"}`);
  return { findings: mine, notes };
}

if (import.meta.url === pathToFileURL(process.argv[1] || "").href) await alone("monday", monday);
