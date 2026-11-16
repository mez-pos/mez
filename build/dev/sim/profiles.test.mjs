// The tax check, checked for every profile (Phase 20 Task 1d1): `make test`
// runs these. testdata/profiles.json holds real orders from four profiles'
// venues (testdata/capture-profiles.mjs): GST with tax inside the price, the
// composition scheme, UK VAT with two rates on one bill, and US sales tax in
// three jurisdictions. Each passes audit() as it came from the server; each
// spoiled one must be found, by the words that name what was spoiled.
import { test } from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { findings, options } from "./lib.mjs";
import { audit, allocate, gstIn, SPLITS, usSalesTax } from "./pos.mjs";

options.echo = false;
const FIXTURE = JSON.parse(fs.readFileSync(path.join(path.dirname(fileURLToPath(import.meta.url)), "testdata", "profiles.json"), "utf8"));
const P = FIXTURE.profiles;
const splitOf = (p) => (p.code === "sales_tax_us" ? usSalesTax(p.jurisdiction) : SPLITS[p.code]);
const run = (k, o) => audit(o, k, { pricing: P[k].pricing, rates: P[k].rates, split: splitOf(P[k]) });
const orders = (k) => structuredClone(P[k].orders);
// The first order of a profile that has what the spoil needs.
const first = (k, has) => { const o = orders(k).find(has); assert.ok(o, `${k}: no order in the fixture has what the test needs`); return o; };
const comp = (o, name) => o.tax.components.find((c) => c.name === name);
const taxedLine = (o) => o.lines.find((l) => l.status === "active" && l.tax.minor > 0);

function newFindings(fn) {
  const before = findings.length;
  fn();
  return findings.splice(before);
}
function found(got, says, label) {
  assert.ok(got.length > 0, `${label}: no finding at all`);
  assert.ok(got.some((f) => f.text.includes(says)), `${label}: nothing saying "${says}" in ${JSON.stringify(got.map((f) => f.text))}`);
}

test("the fixture has what the profiles' checks read", () => {
  assert.deepEqual(Object.keys(P).sort(), ["gst-comp", "gst-incl", "tax-us", "vat-uk"]);
  assert.ok(P["vat-uk"].orders.some((o) => new Set(o.tax.components.map((c) => c.rate)).size > 1), "two VAT rates on one bill");
  assert.ok(P["tax-us"].jurisdiction.length === 3, "three US jurisdictions");
  assert.ok(P["gst-incl"].orders.some((o) => o.totals.order_discounts.minor > 0), "a discount with tax inside");
  assert.ok(P["gst-comp"].orders.every((o) => o.totals.tax.minor === 0), "composition charges no tax");
});

test("every recorded order passes as the server answered it", () => {
  for (const k of Object.keys(P)) for (const o of orders(k)) {
    const got = newFindings(() => assert.equal(run(k, o), true, `${k} #${o.number}`));
    assert.deepEqual(got, [], `${k} #${o.number}`);
  }
});

test("a component that is not its lines' base x rate, rounded once, is found", () => {
  for (const [k, name] of [["gst-incl", "CGST"], ["vat-uk", "VAT"], ["tax-us", "City"]]) {
    const o = first(k, (x) => comp(x, name));
    comp(o, name).amount.minor += 1;
    found(newFindings(() => run(k, o)), "rounded once", `${k} ${name} off by a paisa`);
  }
});

test("a component's taxable value that is not its lines' is found", () => {
  const o = first("vat-uk", (x) => x.tax.components.length > 1);
  o.tax.components[0].taxable.minor += 1;
  found(newFindings(() => run("vat-uk", o)), "taxable = its lines' taxable value", "a VAT rate's taxable");
});

test("a line's tax far from its base x rate is found, with tax inside or on top", () => {
  for (const k of ["gst-incl", "vat-uk", "tax-us"]) {
    const o = first(k, taxedLine);
    const l = taxedLine(o);
    l.tax.minor += 5; // the line still comes to what it did: its taxable value is what moved
    found(newFindings(() => run(k, o)), "which comes to", `${k} a line's tax`);
  }
});

test("a component the dishes do not have, or one missing, is found", () => {
  let o = first("tax-us", (x) => comp(x, "City"));
  o.tax.components = o.tax.components.filter((c) => c.name !== "City");
  found(newFindings(() => run("tax-us", o)), "no City@4500 component", "a jurisdiction dropped");
  o = first("vat-uk", (x) => comp(x, "VAT"));
  o.tax.components.push({ name: "VAT", rate: 12500, taxable: { minor: 100, currency: "GBP" }, amount: { minor: 13, currency: "GBP" } });
  found(newFindings(() => run("vat-uk", o)), "a component of no dish", "a rate no dish has");
});

test("tax where the profile charges none is found", () => {
  const o = first("gst-comp", (x) => x.lines.some((l) => l.status === "active"));
  o.lines.find((l) => l.status === "active").tax.minor = 100;
  found(newFindings(() => run("gst-comp", o)), "charges none", "tax under composition");
});

test("with tax inside, a total that is not the menu's price is found", () => {
  const o = first("gst-incl", () => true);
  o.totals.total.minor += 1;
  found(newFindings(() => run("gst-incl", o)), "tax inside", "the guest charged over the menu price");
});

// Two active taxed lines of one order, for the spoils that move a unit
// between them and leave every total as it was.
const twoTaxed = (o) => o.lines.filter((l) => l.status === "active" && l.tax.minor > 0).slice(0, 2);

test("one paisa of tax moved from one line to another is found, though every total holds", () => {
  for (const k of ["gst-incl", "vat-uk", "tax-us"]) {
    const o = first(k, (x) => twoTaxed(x).length === 2);
    const [a, b] = twoTaxed(o);
    a.tax.minor += 1; b.tax.minor -= 1;
    if (P[k].pricing === "exclusive") { a.due.minor += 1; b.due.minor -= 1; }
    found(newFindings(() => run(k, o)), "which comes to", `${k}: a paisa of tax on the wrong line`);
  }
});

test("one paisa of an order discount on the wrong line is found, though every total holds", () => {
  for (const k of ["gst-incl", "tax-us"]) {
    const o = first(k, (x) => x.totals.order_discounts.minor > 0 && x.lines.filter((l) => l.status === "active").length > 1);
    const [a, b] = o.lines.filter((l) => l.status === "active");
    a.due.minor -= 1; b.due.minor += 1;
    found(newFindings(() => run(k, o)), "fair share", `${k}: a paisa of the discount on the wrong line`);
  }
});

test("discounts are held to the values the order lists", () => {
  const o = first("gst-incl", (x) => x.discounts.some((d) => d.scope === "order"));
  o.discounts.find((d) => d.scope === "order").value.minor += 1;
  found(newFindings(() => run("gst-incl", o)), "order discounts listed", "a listed discount that is not what was taken off");
});

test("US sales tax charges every dish not exempt, whatever its class's rate", () => {
  const o = first("tax-us", (x) => taxedLine(x));
  const id = taxedLine(o).item_id;
  const atZero = { ...P["tax-us"].rates, [id]: { rate: 0, exempt: false } };
  assert.deepEqual(newFindings(() => assert.equal(audit(o, "us at 0", { pricing: "exclusive", rates: atZero, split: splitOf(P["tax-us"]) }), true)), []);
  const exempt = { ...P["tax-us"].rates, [id]: { rate: 0, exempt: true } };
  found(newFindings(() => audit(structuredClone(o), "us exempt", { pricing: "exclusive", rates: exempt, split: splitOf(P["tax-us"]) })), "untaxed (rate 0)", "an exempt dish with tax");
});

test("GST splits by the venue's state: SGST, UTGST in a union territory, IGST to another state", () => {
  assert.deepEqual(gstIn({ state: "29" })(5000, false), [{ name: "CGST", rate: 2500 }, { name: "SGST", rate: 2500 }]);
  assert.deepEqual(gstIn({ state: "04" })(18000, false), [{ name: "CGST", rate: 9000 }, { name: "UTGST", rate: 9000 }]);
  assert.deepEqual(gstIn({ state: "29", supply: "27" })(5000, false), [{ name: "IGST", rate: 5000 }]);
  assert.deepEqual(gstIn()(5000, true), []);
  assert.throws(() => gstIn()(5001, false), /cannot be split/);
});

test("allocate shares as money.Allocate does: largest remainder, earliest first on a tie", () => {
  assert.deepEqual(allocate(5000, [30000, 10000]), [3750, 1250]);
  assert.deepEqual(allocate(1, [1, 1]), [1, 0]);
  assert.deepEqual(allocate(2, [1, 1, 1]), [1, 1, 0]);
  assert.deepEqual(allocate(100, [1, 2]), [33, 67]);
  assert.deepEqual(allocate(0, [0, 0]), [0, 0]);
  assert.equal(allocate(5, [0, 0]), null);
  const big = allocate(999999999, [123456789, 987654321, 1]);
  assert.equal(big.reduce((s, x) => s + x, 0), 999999999);
});

test("audit refuses a pricing it does not know rather than reading it as one it does", () => {
  assert.throws(() => audit(orders("gst-incl")[0], "a typo", { pricing: "inclusve", rates: P["gst-incl"].rates }), /pricing is one of/);
});

test("the check is the profile's: the same VAT bill read as GST is not passed", () => {
  const o = first("vat-uk", (x) => comp(x, "VAT"));
  const got = newFindings(() => audit(o, "vat as gst", { pricing: "inclusive", rates: P["vat-uk"].rates, split: SPLITS.gst_in }));
  found(got, "component of no dish", "VAT read as GST");
});
