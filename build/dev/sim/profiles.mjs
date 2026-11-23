// The other ways a venue can be taxed (the audit's profiles.mjs, ADR-537):
// GST with prices that include tax, the composition scheme, UK VAT, US sales
// tax, and no tax. For each, a venue of its own from `mez setup` (the demo
// menu where mez has one, a small menu with awkward prices where it does not),
// forty counter sales drawn from a seeded generator with discounts, comps and
// credit notes, every order through audit() with the profile's own split of a
// rate into components, and the close through checkZ. sim.mjs runs it last,
// since it points the client at each profile's venue in turn; alone:
//
//   node build/dev/sim/profiles.mjs --dir <new folder> [--bin <mez-sim>] [--only gst-incl,vat-uk]
import fs from "node:fs";
import path from "node:path";
import { parseArgs } from "node:util";
import { pathToFileURL } from "node:url";
import { state, save, setBase, useVenue, http, Actor, money, finding, findings, scenario, writeClock, offsetForIST, gstin, options } from "./lib.mjs";
import { Till, Ledger, audit, checkZ, loadMenu, M, SPLITS, usSalesTax, gstIn } from "./pos.mjs";
import { start, freePort, mez } from "./server.mjs";

const PIN = "246810";
const GSTIN = gstin("29ABCDE1234F1Z");

// seed: the audit's, so a run draws the same sales it did.
export const PROFILES = [
  { key: "gst-incl", code: "gst_in", seed: 7809, currency: "INR", pricing: "inclusive",
    args: ["-tax-profile", "gst_in", "-tax-registration", GSTIN, "-tax-pricing", "inclusive", "-timezone", "Asia/Kolkata"] },
  { key: "gst-comp", code: "gst_in_composition", seed: 7810, currency: "INR", pricing: "none",
    args: ["-tax-profile", "gst_in_composition", "-tax-registration", GSTIN, "-timezone", "Asia/Kolkata"] },
  { key: "vat-uk", code: "vat_uk", seed: 7811, currency: "GBP", pricing: "inclusive",
    args: ["-tax-profile", "vat_uk", "-tax-registration", "GB123456789", "-currency", "GBP", "-timezone", "Europe/London"] },
  { key: "tax-us", code: "sales_tax_us", seed: 7812, currency: "USD", pricing: "exclusive",
    args: ["-tax-profile", "sales_tax_us", "-currency", "USD", "-timezone", "America/New_York"] },
  { key: "no-tax", code: "none", seed: 7813, currency: "INR", pricing: "none",
    args: ["-tax-profile", "none", "-timezone", "Asia/Kolkata"] },
];
const TAXED = ["gst_in", "vat_uk", "sales_tax_us"];
// The jurisdiction the audit gave its US venue (New York City's).
const NYC = [{ name: "State", rate: 4000 }, { name: "City", rate: 4500 }, { name: "MCTD", rate: 375 }];

// Where mez has no demo menu (any currency but INR), the audit's own: prices
// that do not divide evenly, a choice, and one dish of each tax class.
const HAND_CLASSES = {
  "vat-uk": [["Standard", 20000, false], ["Reduced", 5000, false], ["Zero rated", 0, true]],
  "tax-us": [["Prepared food", 8875, false], ["Groceries", 0, true]],
};
const HAND_ITEMS = [["Flat white", 395, 0], ["Bacon roll", 649, 0], ["Soup of the day", 725, 1], ["Brownie", 299, 0], ["Loaf of bread", 450, -1], ["Water", 99, 0], ["Lunch deal", 1249, 0]];

async function handMenu(p, priya) {
  for (const [name, rate, exempt] of HAND_CLASSES[p.key]) await priya.must("POST", "/api/v1/settings/tax-classes", { name, rate, exempt });
  const cat = (await priya.must("POST", "/api/v1/menu/categories", { name: "All day" })).id;
  const ed = await priya.must("GET", "/api/v1/menu/editor");
  const g = (await priya.must("POST", "/api/v1/menu/groups", { name: "Extras", min_select: 0, max_select: 2,
    modifiers: [{ name: "Oat milk", price: money(45), is_default: false }, { name: "Extra shot", price: money(60), is_default: false }] })).id;
  // Its own classes, by name: since Task 28b (ADR-602) setup makes the
  // profile's starter class too, and the audit's sales are drawn over these.
  const classes = ed.tax_classes.filter((c) => HAND_CLASSES[p.key].some(([n]) => n === c.name));
  for (const [name, price, ci] of HAND_ITEMS) {
    const tc = classes[ci < 0 ? classes.length - 1 : ci % classes.length];
    const it = await priya.must("POST", "/api/v1/menu/items", { category_id: cat, name, price: money(price), hsn: "", tax_class_id: tc.id,
      station_id: ed.stations[0].id, course_id: ed.courses[0].id, description: "", diet: "", gluten_free: false, popular: false, shortcode: "" });
    if (name === "Flat white") await priya.must("PUT", `/api/v1/menu/items/${it.id}/groups`, { ids: [g] });
  }
}

// What an order shows that the tax check reads a branch of.
const traits = (o) => [
  M(o.totals.order_discounts) > 0 && "order discount", M(o.totals.comped) > 0 && "comp", (o.credits || []).length > 0 && "credit note",
  M(o.totals.rounding) !== 0 && "cash rounding", new Set((o.tax?.components || []).map((c) => c.rate)).size > 1 && "two rates",
  o.lines.some((l) => l.status === "active" && M(l.tax) === 0) && "an untaxed dish", "a bill",
].filter(Boolean);

// One profile's venue, made in dir, traded and closed; its server stopped.
async function runProfile(p, { dir, bin, at, notes }) {
  const note = (s) => { notes.push(`${p.key}: ${s}`); if (options.echo && options.notes) console.log(`   ${p.key}: ${s}`); };
  for (const d of ["logs", "prints"]) fs.mkdirSync(path.join(dir, d), { recursive: true });
  writeClock(offsetForIST(at), path.join(dir, "clock.txt"));
  const out = mez(bin, dir, ["setup", "-data-dir", path.join(dir, "venue"), ...(p.currency === "INR" ? ["-demo-menu"] : []),
    "-name", `${p.key} cafe`, "-owner", "Priya", "-owner-pin", PIN, "-device-name", "Till", "-device-kind", "terminal", ...p.args]);
  const owner = (/Owner\s+(stf_\w+)/.exec(out) || [])[1], code = (/Pairing code\s+([A-Z0-9]{4}-[A-Z0-9]{4})/.exec(out) || [])[1];
  if (!owner || !code) throw new Error(`no owner or pairing code in what mez setup printed:\n${out}`);

  useVenue(dir, { fresh: true });
  Object.assign(state, { profile: p.key, currency: p.currency, staff: { priya: { id: owner, pin: PIN, role: "owner", name: "Priya" } }, devices: {} });
  const server = await start({ bin, dir, port: await freePort() });
  try {
    setBase(server.base);
    const pr = await http("POST", "/api/v1/devices/pair", { body: { code }, key: false });
    if (pr.status !== 201) throw new Error(`pairing the till: ${pr.status} ${pr.code || ""}`);
    state.devices.till = { token: pr.json.token, id: pr.json.device.id, kind: "terminal", name: "Till" };
    save();
    const priya = await new Actor("priya", "till").signIn();

    let tax = await priya.must("GET", "/api/v1/settings/tax");
    note(`profile ${tax.profile}, pricing "${tax.pricing}", classes ${JSON.stringify(tax.classes.map((c) => [c.name, c.rate, c.exempt]))}`);
    if (TAXED.includes(p.code) && tax.pricing !== p.pricing) finding("PRICING", "P1", `${p.key}: a venue set up with ${p.args.join(" ")} prices ${tax.pricing}, not ${p.pricing}`);
    if (p.code === "sales_tax_us" && !tax.jurisdiction?.length) {
      await priya.must("PUT", "/api/v1/settings/tax", { profile: "sales_tax_us", registration_id: "", pricing: "exclusive", state_code: "", jurisdiction: NYC });
      tax = await priya.must("GET", "/api/v1/settings/tax");
    }
    if ((await priya.must("GET", "/api/v1/menu")).items.length === 0) {
      if (TAXED.includes(p.code) && !tax.classes.length) finding("NO-TAX-CLASS", "P2", `${p.key}: a new ${tax.profile} venue has no tax class, and a dish cannot be saved without one`);
      await handMenu(p, priya);
    }
    const menu = await loadMenu("till");
    if (menu.currency !== p.currency) finding("CURRENCY", "P1", `${p.key}: the menu is in ${menu.currency}, the venue was set up in ${p.currency}`);
    const split = p.code === "sales_tax_us" ? usSalesTax(tax.jurisdiction) : p.code === "gst_in" ? gstIn({ state: tax.state_code, supply: tax.place_of_supply }) : SPLITS[p.code];
    const check = (o, where) => audit(o, `${p.key} ${where}`, { pricing: p.pricing, split });
    note(`menu ${menu.items.length} dishes in ${menu.currency}, rates ${[...new Set(menu.items.map((i) => (i.tax_exempt ? "exempt" : i.tax_rate)))].join(", ")}`);

    const L = new Ledger(p.key); L.float = 10000;
    const shift = await priya.must("POST", "/api/v1/shift/open", { total: money(10000) });
    const till = new Till(priya, L);
    let seed = p.seed;
    const rnd = () => { seed = (seed * 1103515245 + 12345) & 0x7fffffff; return seed / 0x7fffffff; };
    const pick = (a) => a[Math.floor(rnd() * a.length)];
    const groups = Object.fromEntries(menu.modifier_groups.map((g) => [g.id, g]));
    const kept = [], shown = new Set();
    // An order is kept for the checks' tests when it shows something no kept
    // one does yet (testdata/capture-profiles.mjs).
    const keep = (o) => { const has = traits(o).filter((x) => !shown.has(x)); if (has.length) { kept.push(o); for (const x of has) shown.add(x); } };
    for (let i = 0; i < 40; i++) {
      let o = await till.open(); const lines = [];
      const n = 1 + Math.floor(rnd() * 4);
      for (let k = 0; k < n; k++) {
        const it = pick(menu.items); const ms = [];
        for (const gid of it.modifier_groups || []) {
          const g = groups[gid]; const opts = g.modifiers.filter((m) => M(m.price) >= 0);
          if (g.min_select >= 1) for (let x = 0; x < g.min_select; x++) ms.push({ modifier_id: opts[x % opts.length].id });
          else if (rnd() < 0.3 && opts.length) ms.push({ modifier_id: pick(opts).id });
        }
        const qty = 1 + Math.floor(rnd() * 3);
        try { const r = await till.add(o, it.name, qty, ms); o = r.order; lines.push(r.line); } catch (e) { finding("RING", "P1", `${p.key}: ${it.name}: ${e.message}`); }
      }
      if (!lines.length) continue;
      const roll = rnd();
      if (roll < 0.25) {
        try { o = await till.discount(o, "priya", { scope: "order", kind: "pct", basis_points: pick([500, 750, 1000, 1500, 3333]), reason: "test" }); } catch (e) { finding("DISC", "P1", `${p.key}: ${e.message}`); }
      } else if (roll < 0.4) {
        const r = await priya.post(`/api/v1/orders/${o.id}/discounts`, { authorised_by: owner, pin: PIN, scope: "order", kind: "amount", amount: money(Math.min(137, M(o.totals.total) - 1)), reason: "test" });
        if (r.status === 200) o = r.json.order;
      } else if (roll < 0.5 && lines.length > 1) {
        o = await till.comp(o, lines[0], "priya", "regular");
      }
      check(o, "rung");
      if (M(o.totals.total) === 0) { await till.close(o); continue; }
      const method = pick(["cash", "card", "upi"]);
      try { o = await till.pay(o, method, method === "cash" ? M(o.totals.cash_due) : M(o.totals.total)); } catch (e) { finding("PAY", "P1", `${p.key}: ${e.message}`); continue; }
      check(o, "paid");
      keep(o);
      // Now and then a credit note for a third of it, refunded to its tender.
      if (rnd() < 0.2 && M(o.totals.rounding) >= 0) {
        const amount = money(Math.max(1, Math.floor(M(o.totals.total) / 3)));
        const pv = await priya.post(`/api/v1/orders/${o.id}/credit-notes/preview`, { amount });
        if (pv.status !== 200) { finding("CN", "P1", `${p.key}: a credit note's preview refused: ${pv.status} ${pv.code} ${pv.json?.error?.message}`); continue; }
        if (M(pv.json.total) !== amount.minor) finding("CN", "P0", `${p.key}: a credit note for ${amount.minor} previews at ${M(pv.json.total)}`);
        if (M(pv.json.taxable) + M(pv.json.tax) !== M(pv.json.total)) finding("CN", "P0", `${p.key}: a credit note's taxable ${M(pv.json.taxable)} + tax ${M(pv.json.tax)} is not its total ${M(pv.json.total)}`);
        const cnComps = (pv.json.components || []).reduce((s, c) => s + M(c.amount), 0);
        if (cnComps !== M(pv.json.tax)) finding("CN", "P0", `${p.key}: a credit note's components come to ${cnComps}, its tax is ${M(pv.json.tax)}`);
        for (const c of (pv.json.components || []).filter((x) => x.name === "CGST")) {
          const sg = (pv.json.components || []).find((x) => x.name === "SGST" && x.rate === c.rate);
          if (sg && M(sg.amount) !== M(c.amount)) finding("CN-CGST-SGST", "P1", `${p.key}: a credit note for ${amount.minor} has CGST ${M(c.amount)} and SGST ${M(sg.amount)} on taxable ${M(c.taxable)} at ${c.rate} each (half the rate on the same value must be equal)`);
        }
        const cn = await till.creditNote(o, "priya", { amount }, null, "test");
        if (cn.failed) finding("CN", "P1", `${p.key}: a credit note refused: ${cn.failed.status} ${cn.failed.code} ${cn.failed.json?.error?.message}`);
        else { check(cn.order, "credited"); keep(cn.order); }
      }
    }
    for (const o of kept.slice(0, 3)) note(`#${o.number}: gross ${M(o.totals.gross)} taxable ${M(o.totals.taxable)} tax ${M(o.totals.tax)} total ${M(o.totals.total)} ${JSON.stringify((o.tax?.components || []).map((c) => [c.name, c.rate, M(c.taxable), M(c.amount)]))} ${o.invoices[0]?.invoice_no}`);
    fs.writeFileSync(path.join(dir, "logs", "orders-kept.json"), JSON.stringify({ profile: p.key, code: p.code, pricing: p.pricing, jurisdiction: tax.jurisdiction || [], rates: Object.fromEntries(menu.items.map((i) => [i.id, { rate: i.tax_exempt ? 0 : i.tax_rate, exempt: !!i.tax_exempt }])), orders: kept }, null, 1));

    // The close: the drawer as the books have it, and the Z-report to them.
    const cnt = await priya.must("POST", `/api/v1/shift/${shift.id}/count`, { total: money(L.expectedCash) });
    if (M(cnt.reconciliation.variance) !== 0) finding("DRAWER", "P0", `${p.key}: the drawer expected ${M(cnt.reconciliation.expected)}, the books ${L.expectedCash}`);
    await priya.must("POST", `/api/v1/shift/${shift.id}/close`);
    const z = await priya.must("GET", `/api/v1/shift/${shift.id}/z-report`);
    checkZ(z, L, `${p.key} Z-report`);
    if (M(z.report.balance.difference) !== L.rounding) finding("Z-BALANCE", "P1", `${p.key}: the Z-report's difference is ${M(z.report.balance.difference)}; the day's cash rounding was ${L.rounding} and no bill is open`);
    note(`Z: bills ${z.report.sales.bills} taxable ${M(z.report.sales.taxable)} tax ${M(z.report.sales.tax)} total ${M(z.report.sales.total)} taxes ${JSON.stringify((z.report.taxes || []).map((t) => [t.name, t.rate, M(t.amount)]))}`);
    const ex = await priya.must("GET", `/api/v1/shift/${shift.id}/exports`);
    for (const f of ex.files) fs.writeFileSync(path.join(dir, "logs", `${f.kind}.csv`), (await priya.must("GET", `/api/v1/exports/${f.id}`)).text);
    note(`exports: ${ex.files.map((f) => f.kind).join(", ")}`);
  } finally {
    await server.stop();
  }
}

// profiles makes each profile's venue under root/profiles/<key>.
export async function profiles({ root, bin, only, at = "2026-11-20 10:00" }) {
  const seenBefore = findings.length, notes = [];
  for (const p of PROFILES.filter((x) => !only || only.includes(x.key))) {
    await scenario(`the ${p.key} venue`, () => runProfile(p, { dir: path.join(root, "profiles", p.key), bin, at, notes }));
  }
  const mine = findings.slice(seenBefore);
  fs.mkdirSync(path.join(root, "logs"), { recursive: true });
  fs.writeFileSync(path.join(root, "logs", "profiles-findings.json"), JSON.stringify({ findings: mine, notes }, null, 1));
  return { findings: mine, notes };
}

if (import.meta.url === pathToFileURL(process.argv[1] || "").href) {
  const { readKnown, compare, report } = await import("./known.mjs");
  const { DEFAULT_BIN } = await import("./venue.mjs");
  let opt;
  try {
    ({ values: opt } = parseArgs({ options: { dir: { type: "string" }, bin: { type: "string" }, only: { type: "string" }, quiet: { type: "boolean" } } }));
  } catch (e) { console.error(`${e.message}. Options: --dir <new folder> --bin <mez-sim> --only gst-incl,vat-uk --quiet`); process.exit(2); }
  if (!opt.dir) { console.error("where? --dir <a new folder> (each profile's venue is made under it)"); process.exit(2); }
  if (opt.quiet) options.notes = false;
  const only = opt.only?.split(",");
  for (const k of only || []) if (!PROFILES.some((p) => p.key === k)) { console.error(`no profile ${k}: ${PROFILES.map((p) => p.key).join(", ")}`); process.exit(2); }
  const out = await profiles({ root: path.resolve(opt.dir), bin: path.resolve(opt.bin || DEFAULT_BIN), only });
  // Held to the profiles' lines. A run of some of them is held only to
  // finding nothing new: a line of a profile not run is not "gone".
  const verdict = compare({ found: out.findings.map((f) => ({ ...f, stage: "profiles" })), known: readKnown(), ran: only ? [] : ["profiles"] });
  console.log("");
  report(verdict);
  console.log(verdict.clean ? (only ? "\nprofiles (some): nothing new." : "\nprofiles: as known.") : "\nprofiles: not as known.");
  process.exitCode = verdict.clean ? 0 : 1;
}
