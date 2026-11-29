// What an owner does after the wizard and the back office's first hour
// (backoffice.mjs): staff and roles, the floor, the kitchen and bar printers,
// rules, numbering, the receipt, the till, choices that leave things out,
// choices' recipes, a first delivery of stock, table codes, the other
// devices, and the menu as the till sees it, kept in state.json. Probes on
// the way (a weak PIN, a taken table cell, a pairing code used twice) are
// findings when the venue lets them through.
import { state, save, http, Actor, INR, assert, finding } from "./lib.mjs";
import { loadMenu } from "./pos.mjs";

// The tip a payment may carry with no manager's approval, as a percent of
// it (ADR-261): what the owner sets in the rules below, and what a sale
// the simulation makes keeps to or has approved (trade.mjs).
export const TIPS_MAX_PERCENT = 25;

// configure runs it all as the owner on the office device. printers names
// the stand-ins' addresses: {receipt, kitchen, bar}.
export async function configure({ printers, quiet = false }) {
  const log = quiet ? () => {} : console.log;
  const priya = await new Actor("priya", "office").signIn();
  const out = (label, r) => log(label.padEnd(34), r.status, r.code || "", r.json?.error?.message || "");

  // ---- People ---------------------------------------------------------------
  let people = (await priya.get("/api/v1/people")).json;
  const roleId = (n) => people.roles.find((r) => r.name === n)?.id;
  if (!roleId("barista")) out("role barista", await priya.post("/api/v1/people/roles", { name: "barista", permissions: ["order.open", "order.edit", "payment.take", "kitchen.view", "kitchen.work"] }));
  people = (await priya.get("/api/v1/people")).json;

  // PIN rules, probed before the real people are made.
  out("manager with a 4 digit PIN", await priya.post("/api/v1/people/staff", { name: "Probe Manager", role_id: roleId("manager"), pin: "1234" }));
  const weak = await priya.post("/api/v1/people/staff", { name: "Probe Weak", role_id: roleId("cashier"), pin: "0000" });
  out("cashier with PIN 0000", weak);
  if (weak.status === 201) { finding("PIN-WEAK", "P2", "a PIN of 0000 is accepted for a cashier (no weak-PIN check)"); await priya.post(`/api/v1/people/staff/${weak.json.id}/deactivate`); }
  out("empty name", await priya.post("/api/v1/people/staff", { name: "  ", role_id: roleId("cashier"), pin: "4455" }));
  out("letters in PIN", await priya.post("/api/v1/people/staff", { name: "Probe", role_id: roleId("cashier"), pin: "12ab" }));

  const want = [
    ["arjun", "Arjun Mehta", "manager", "271828"],
    // The audit's venue gave Meera 4321, a run, refused since EB-10 (ADR-608).
    ["meera", "Meera Iyer", "cashier", "4231"],
    ["kabir", "Kabir Khan", "waiter", "2580"],
    ["lakshmi", "Lakshmi Rao", "waiter", "1357"],
    ["dev", "Dev Anand", "kitchen", "8642"],
    ["anna", "Anna Thomas", "barista", "7531"],
  ];
  for (const [key, name, role, pin] of want) {
    if (state.staff[key]) continue;
    const r = await priya.post("/api/v1/people/staff", { name, role_id: roleId(role), pin });
    out("staff " + name, r);
    if (r.status === 201) state.staff[key] = { id: r.json.id, pin, role, name };
  }
  // Two people with the same PIN: allowed? (PINs are per person, chosen at the lock screen.)
  const dup = await priya.post("/api/v1/people/staff", { name: "Probe Twin", role_id: roleId("waiter"), pin: "2580" });
  out("second person, same PIN as Kabir", dup);
  if (dup.status === 201) await priya.post(`/api/v1/people/staff/${dup.json.id}/deactivate`);
  const dupName = await priya.post("/api/v1/people/staff", { name: "Kabir Khan", role_id: roleId("waiter"), pin: "9911" });
  out("second person, same name as Kabir", dupName);
  if (dupName.status === 201) { finding("STAFF-DUPNAME", "P3", "two active staff may share one name (Kabir Khan twice): the lock screen then shows two identical tiles"); await priya.post(`/api/v1/people/staff/${dupName.json.id}/deactivate`); }
  save();

  // ---- Floor ----------------------------------------------------------------
  let floor = (await priya.get("/api/v1/floor")).json;
  if (!floor.areas.length) {
    floor = (await priya.must("POST", "/api/v1/floor/areas", { name: "Indoor" }));
    floor = (await priya.must("POST", "/api/v1/floor/areas", { name: "Patio" }));
  }
  const area = (n) => floor.areas.find((a) => a.name === n).id;
  const tables = [
    ["T1", "Indoor", 2, "square", 0, 0], ["T2", "Indoor", 2, "square", 2, 0], ["T3", "Indoor", 4, "square", 4, 0], ["T4", "Indoor", 4, "square", 6, 0],
    ["T5", "Indoor", 4, "round", 0, 2], ["T6", "Indoor", 6, "long", 2, 2], ["T7", "Indoor", 6, "long", 5, 2], ["T8", "Indoor", 8, "long", 8, 2],
    ["P1", "Patio", 2, "round", 0, 0], ["P2", "Patio", 2, "round", 2, 0], ["P3", "Patio", 4, "square", 4, 0], ["P4", "Patio", 4, "square", 6, 0],
  ];
  for (const [name, a, seats, shape, x, y] of tables) {
    if (floor.tables.find((t) => t.name === name)) continue;
    const r = await priya.post("/api/v1/floor/tables", { area_id: area(a), name, seats, shape, x, y });
    if (r.status !== 201) out("table " + name, r); else floor = r.json;
  }
  out("table in a taken cell", await priya.post("/api/v1/floor/tables", { area_id: area("Indoor"), name: "T9", seats: 2, shape: "square", x: 0, y: 0 }));
  out("table with a taken name", await priya.post("/api/v1/floor/tables", { area_id: area("Indoor"), name: "T1", seats: 2, shape: "square", x: 11, y: 7 }));
  out("table with 0 seats", await priya.post("/api/v1/floor/tables", { area_id: area("Indoor"), name: "T0", seats: 0, shape: "square", x: 11, y: 7 }));
  state.tables = Object.fromEntries(floor.tables.filter((t) => t.active).map((t) => [t.name, t.id]));
  log("tables", Object.keys(state.tables).join(" "));

  // ---- Printers ---------------------------------------------------------------
  let pr = (await priya.get("/api/v1/printers")).json;
  log("printers after the wizard:", JSON.stringify(pr.printers.map((p) => [p.name, p.address, p.is_receipt, p.paper_mm, p.columns])));
  // A printer on this computer is shown as host:9100.
  const at = (p, address) => p.address === address || p.address === `${address}:9100`;
  async function printer(name, address) {
    let p = pr.printers.find((x) => at(x, address));
    if (!p) { const r = await priya.post("/api/v1/printers", { name, transport: "tcp", address, paper_mm: 80 }); out("printer " + name, r); pr = r.json; p = pr.printers.find((x) => at(x, address)); }
    return p.id;
  }
  out("printer at a public address", await priya.post("/api/v1/printers", { name: "Internet", transport: "tcp", address: "8.8.8.8:9100", paper_mm: 80 }));
  out("printer at a host name", await priya.post("/api/v1/printers", { name: "Named", transport: "tcp", address: "printer.local", paper_mm: 80 }));
  const kitchenPrinter = await printer("Kitchen printer", printers.kitchen);
  const barPrinter = await printer("Bar printer", printers.bar);
  out("kitchen station -> printer", await priya.put("/api/v1/stations/kitchen/printer", { printer_id: kitchenPrinter }));
  out("bar station -> printer", await priya.put("/api/v1/stations/bar/printer", { printer_id: barPrinter }));
  pr = (await priya.get("/api/v1/printers")).json;
  assert(pr.printers.some((p) => p.is_receipt), "WIZ-RECEIPT", "P1", "the printer chosen for receipts was not kept as the receipt printer");
  state.printers = Object.fromEntries(pr.printers.map((p) => [p.name, p.id]));

  // ---- Rules, numbering, receipt, till ----------------------------------------
  const rules = (await priya.get("/api/v1/settings/rules")).json;
  log("rules as installed:", JSON.stringify(rules).slice(0, 500));
  out("rules", await priya.put("/api/v1/settings/rules", {
    day_start: "04:00", variance_threshold: 2000, tip_rule: "even", ticket_late_minutes: 20, tips_max_percent: TIPS_MAX_PERCENT,
    opening_hours: Object.fromEntries(["mon", "tue", "wed", "thu", "fri", "sat", "sun"].map((d) => [d, { open: "08:00", close: "23:00" }])),
  }));
  const num = (await priya.get("/api/v1/settings/numbering")).json;
  log("numbering as installed:", JSON.stringify(num));
  out("numbering: cash to the rupee", await priya.put("/api/v1/settings/numbering", {
    invoice_series: num.invoice_series, credit_series: num.credit_series, invoice_prefix: num.invoice_prefix, credit_prefix: num.credit_prefix,
    template: num.template, financial_year_start_month: num.financial_year_start_month, cash_rounding_step: 100,
  }));
  const rc = (await priya.get("/api/v1/settings/receipt")).json;
  log("receipt as installed:", JSON.stringify(rc));
  out("receipt words", await priya.put("/api/v1/settings/receipt", {
    header: ["14 Saffron Lane, Indiranagar", "Bengaluru 560038", "Tel 080 5550 0142"], footer: ["Thank you. Come back soon.", "Wi-Fi: saffron-guest"],
    hide_barcode: false, hide_order_ref: false, hide_modifiers: false,
  }));
  out("till: fast cash on", await priya.put("/api/v1/settings/till", { show_photos: false, fast_cash: true, receipt: "print", next_order_seconds: 8 }));

  // ---- Choices that leave things out, by hand in the editor's shape -------------
  let ed = (await priya.get("/api/v1/menu/editor")).json;
  if (!ed.modifier_groups.find((g) => g.name === "Leave out")) {
    const r = await priya.post("/api/v1/menu/groups", { name: "Leave out", min_select: 0, max_select: 3, modifiers: [
      { name: "No onion", price: INR(0), is_default: false, kind: "removal" },
      { name: "No coriander", price: INR(0), is_default: false, kind: "removal" },
      { name: "Nut allergy", price: INR(0), is_default: false, kind: "allergy" },
    ] });
    out("group Leave out", r);
    ed = (await priya.get("/api/v1/menu/editor")).json;
    const lo = ed.modifier_groups.find((g) => g.name === "Leave out").id;
    for (const it of ed.items.filter((i) => ["Mains", "Breakfast"].includes(ed.categories.find((c) => c.id === i.category_id).name))) {
      const r2 = await priya.put(`/api/v1/menu/items/${it.id}/groups`, { ids: [...it.modifier_groups, lo] });
      if (r2.status !== 200) out("offer Leave out on " + it.name, r2);
    }
  }

  // ---- EB-5: a choice that would take a dish below nothing is refused -------------
  // A removal at -500 picked to start, on the 220 sandwich: the back office
  // compares a choice with the dishes that offer it (ADR-546, Task 4b).
  {
    const eb5 = (await priya.get("/api/v1/menu/editor")).json;
    const side = eb5.modifier_groups.find((g) => g.name === "Swap the side");
    const keep = side.modifiers.map((m) => ({ id: m.id, name: m.name, price: m.price, is_default: m.is_default, kind: m.kind }));
    const r = await priya.put(`/api/v1/menu/groups/${side.id}`, {
      // One more allowed, so picking it to start is within the bounds whatever the group starts with.
      name: side.name, min_select: side.min_select, max_select: side.max_select + 1,
      modifiers: [...keep, { name: "No paneer", price: INR(-50000), is_default: true, kind: "removal" }],
    });
    const says = r.json?.error?.message ?? "";
    if (r.status !== 422 || r.json?.error?.field !== "modifiers" || !says.includes("less than nothing")) {
      finding("NEG-FLOOR", "P2", `a removal at -500 picked to start, on a 220 sandwich, is not refused for taking it below nothing: ${r.status} ${r.code ?? ""} "${says}" (EB-5)`);
    }
  }

  // ---- Recipes on choices, and the first delivery ------------------------------
  const stock = (await priya.get("/api/v1/stock")).json;
  const sid = (n) => stock.items.find((s) => s.name === n).id;
  ed = (await priya.get("/api/v1/menu/editor")).json;
  const mod = (g, n) => ed.modifier_groups.find((x) => x.name === g).modifiers.find((m) => m.name === n).id;
  const modRecipes = [
    ["Milk", "Regular milk", "Milk", 180000], ["Milk", "Oat milk", "Oat milk", 180000], ["Milk", "Almond milk", "Almond milk", 180000],
    ["Coffee extras", "Extra shot", "Coffee beans", 9000], ["Sandwich add-ons", "Fried egg", "Eggs", 1000],
  ];
  for (const [g, m, s, qty] of modRecipes) {
    const r = await priya.put(`/api/v1/stock/recipes/modifiers/${mod(g, m)}`, { parts: [{ stock_item_id: sid(s), qty }] });
    if (r.status !== 200) out(`recipe ${m}`, r);
  }
  const delivery = { "Coffee beans": 5000, Milk: 20000, "Oat milk": 4000, "Almond milk": 3000, "Tea leaves": 1000, "Dosa batter": 8000, Eggs: 60, "Bread slices": 80, Paneer: 3000, Chicken: 4000, Croissant: 12, Brownie: 10, "Bottled water": 24, "Cola can": 24, "Bean bags 250g": 8, Banana: 12 };
  if (stock.items.every((s) => s.on_hand === 0)) {
    for (const [n, q] of Object.entries(delivery)) {
      const r = await priya.post(`/api/v1/stock/items/${sid(n)}/movements`, { kind: "received", qty: q * 1000 });
      if (r.status !== 201) out("received " + n, r);
    }
  }
  out("receive a negative amount", await priya.post(`/api/v1/stock/items/${sid("Milk")}/movements`, { kind: "received", qty: -5000 }));
  out("waste with no reason", await priya.post(`/api/v1/stock/items/${sid("Milk")}/movements`, { kind: "wasted", qty: 1000 }));
  state.stock = Object.fromEntries(stock.items.map((s) => [s.name, s.id]));

  // ---- Table codes ---------------------------------------------------------------
  const tc = await priya.post("/api/v1/table-codes");
  out("table codes", tc);
  if (tc.json?.tables) state.tableCodes = Object.fromEntries(tc.json.tables.map((t) => [t.table_name, t.code]));

  // ---- Devices: a tablet, two kitchen screens -------------------------------------
  for (const [key, name, kind] of [["tablet", "Floor tablet", "terminal"], ["kitchen", "Kitchen screen", "kitchen"], ["bar", "Bar screen", "kitchen"]]) {
    if (state.devices[key]) continue;
    const c = await priya.post("/api/v1/devices/codes", { name, kind });
    if (c.status !== 201) { out("code for " + name, c); continue; }
    const p = await http("POST", "/api/v1/devices/pair", { body: { code: c.json.code }, key: false });
    out("pair " + name, p);
    if (p.status === 201) state.devices[key] = { token: p.json.token, id: p.json.device.id, kind, name };
    const again = await http("POST", "/api/v1/devices/pair", { body: { code: c.json.code }, key: false });
    if (again.status === 201) finding("PAIR-REUSE", "P0", "a pairing code paired a second device");
  }
  save();

  // ---- The menu as the till will see it ---------------------------------------------
  const menu = await loadMenu("till");
  save();
  log("menu items", menu.items.length, "groups", menu.modifier_groups.length, "version", menu.version);
  log("staff", Object.keys(state.staff).join(" "), "| devices", Object.keys(state.devices).join(" "));
}
