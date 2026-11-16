// What the audit's owner set by hand, before configure.mjs: the wizard's
// answers `mez setup` has no flag for (the invoice prefix, the receipt
// printer), and the back office's settings, tax classes, stations, courses
// and its four spreadsheet imports, with the two bad spreadsheets the audit
// fed it to see them refused. The spreadsheets are in data/.
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { Actor, finding } from "./lib.mjs";

const DATA = path.join(path.dirname(fileURLToPath(import.meta.url)), "data");
const sheet = (name) => fs.readFileSync(path.join(DATA, name), "utf8");

// The venue's own words and numbers, as the audit's Saffron Lane Cafe had them.
export const VENUE = {
  fssai: "11223344556677",
  upi: "saffronlane@okhdfcbank",
  invoicePrefix: "SLC",
  taxClasses: [["Food", 5000, false], ["Packaged goods", 18000, false], ["Aerated drinks", 40000, false], ["Exempt items", 0, true]],
};

// backOffice does it all as the owner on the office device. printers.receipt
// is the receipt printer's address.
export async function backOffice({ printers }) {
  const priya = await new Actor("priya", "office").signIn();
  const must = (what, r, want = [200, 201]) => {
    if (!want.includes(r.status)) throw new Error(`${what}: ${r.status} ${r.code || ""} ${JSON.stringify(r.json || r.text).slice(0, 300)}`);
    return r.json;
  };

  // ---- Settings the wizard and the Settings page took -----------------------
  const venue = must("the venue", await priya.get("/api/v1/settings")).venue;
  must("the FSSAI number", await priya.put("/api/v1/settings/venue", { name: venue.name, legal_name: venue.legal_name, timezone: venue.timezone, fssai: VENUE.fssai }));
  must("the UPI address", await priya.put("/api/v1/settings/payments", { upi_address: VENUE.upi, upi_payee: "", mode: "pay_at_table" }));
  const num = must("numbering", await priya.get("/api/v1/settings/numbering"));
  must("the invoice prefix", await priya.put("/api/v1/settings/numbering", {
    invoice_series: num.invoice_series, credit_series: num.credit_series, invoice_prefix: VENUE.invoicePrefix, credit_prefix: num.credit_prefix,
    template: num.template, financial_year_start_month: num.financial_year_start_month, cash_rounding_step: num.cash_rounding_step,
  }));

  // ---- Tax classes, stations, courses ----------------------------------------
  for (const [name, rate, exempt] of VENUE.taxClasses) {
    must(`tax class ${name}`, await priya.post("/api/v1/settings/tax-classes", { name, rate, exempt }));
  }
  // Both switches said, as the station's page sends them: left out, a new
  // station's own defaults apply, and the audit's Bar was made on the page.
  const switches = { skip_preparing: false, ready_when_done: false };
  must("station Bar", await priya.post("/api/v1/menu/stations", { code: "bar", name: "Bar", warn_minutes: 3, late_minutes: 6, ...switches }));
  must("station Pass", await priya.post("/api/v1/menu/stations", { code: "pass", name: "Pass", kind: "expo", ...switches }));
  must("course Dessert", await priya.post("/api/v1/menu/courses", { name: "Dessert" }));

  // ---- The spreadsheets: choices first (dishes name their groups), stock
  // before recipes, and each bad one refused whole -----------------------------
  for (const [what, url, file] of [
    ["choices", "/api/v1/menu/choices/import", "choices.csv"],
    ["stock", "/api/v1/stock/import", "stock.csv"],
    ["dishes", "/api/v1/menu/import", "items.csv"],
    ["recipes", "/api/v1/stock/recipes/import", "recipes.csv"],
  ]) {
    const r = await priya.csv(url, sheet(file));
    const got = must(`the ${what} import`, r);
    if (got.problems?.length) throw new Error(`the ${what} import: ${JSON.stringify(got.problems).slice(0, 300)}`);
  }
  for (const [what, url, file, code] of [
    ["dishes", "/api/v1/menu/import", "items-bad.csv", "menu_import_refused"],
    ["recipes", "/api/v1/stock/recipes/import", "recipes-bad.csv", "stock_import_refused"],
  ]) {
    const r = await priya.csv(url, sheet(file));
    if (r.status !== 422 || r.code !== code) finding("IMPORT-BAD", "P1", `a ${what} spreadsheet with a problem in every row was not refused: ${r.status} ${r.code || ""}`);
    else if (!(r.json?.error?.message || r.json?.problems)) finding("IMPORT-BAD", "P3", `a refused ${what} spreadsheet says nothing of why`);
  }

  // ---- A dish made in the menu editor, not the spreadsheet ------------------
  const ed = must("the menu editor", await priya.get("/api/v1/menu/editor"));
  const id = (list, name) => {
    const x = list.find((e) => e.name === name);
    if (!x) throw new Error(`the menu editor has no ${name}`);
    return x.id;
  };
  const made = must("Hot Chocolate", await priya.post("/api/v1/menu/items", {
    category_id: id(ed.categories, "Coffee"), name: "Hot Chocolate", price: { minor: 17000, currency: "INR" }, hsn: "996331",
    tax_class_id: id(ed.tax_classes, "Food"), station_id: id(ed.stations, "Bar"), course_id: id(ed.courses, "Main"),
    description: "Dark cocoa with steamed milk", diet: "veg", gluten_free: false, popular: false, shortcode: "hc",
  }));
  const item = made.items?.find((i) => i.name === "Hot Chocolate") || made;
  must("Hot Chocolate's milk", await priya.put(`/api/v1/menu/items/${item.id}/groups`, { ids: [id(ed.modifier_groups, "Milk")] }));

  // ---- The receipt printer, as the wizard's printer step confirms it --------
  const pr = must("the receipt printer", await priya.post("/api/v1/printers", { name: "Receipt printer", transport: "tcp", address: printers.receipt, paper_mm: 80 }));
  const receipt = pr.printers.find((p) => p.name === "Receipt printer");
  must("the receipt printer chosen", await priya.put("/api/v1/printers/receipt", { printer_id: receipt.id }));
}
