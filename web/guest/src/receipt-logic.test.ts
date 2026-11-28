import { describe, expect, it } from "vitest";
import { ApiError } from "../../shared/api";
import type { GuestReceiptResponse } from "../../shared/api-types";
import {
  BILL_REMEMBER_MS,
  KEEP_BILLS,
  billIdOf,
  billStorageKey,
  inSentence,
  issuedText,
  lineNotes,
  mergeKept,
  paidRows,
  parseKeptBills,
  problemWords,
  receiptLabel,
  receiptsOffered,
  receiptProblem,
  receiptRows,
  registrationName,
  shownReceiptKey,
  withKept,
} from "./receipt-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });
const now = 1_800_000_000_000;

const receipt: GuestReceiptResponse = {
  bill: "ord_7K3M9QX2",
  invoice_no: "INV/26-27/000041",
  issued_at: "2026-10-06T07:30:00Z",
  time_zone: "Asia/Kolkata",
  seller: { name: "Demo Cafe", legal_name: "Demo Foods LLP", registration: "29ABCDE1234F1ZW" },
  lines: [
    { name: "Flat white", qty: 2, choices: ["Oat"], amount: inr(44000) },
    { name: "Brownie", qty: 1, choices: [], amount: inr(12000) },
  ],
  items: inr(56000),
  discounts: inr(0),
  taxable: inr(56000),
  taxes: [
    { name: "CGST", rate: 2500, amount: inr(1400) },
    { name: "SGST", rate: 2500, amount: inr(1400) },
  ],
  tax_included: false,
  rounding: inr(0),
  total: inr(58800),
  payments: [
    { method: "cash", amount: inr(20000) },
    { method: "upi", amount: inr(38800) },
  ],
  credited: inr(0),
  refunded: inr(0),
};

describe("the bills the phone remembers", () => {
  const bill = (change: object = {}) => ({ id: "ord_7K3M9QX2", at: now - 1000, ...change });
  const stored = (...bills: object[]) => JSON.stringify(bills);
  it("are kept apart for each table, as is the receipt asked for", () => {
    expect(billStorageKey("abc")).not.toBe(billStorageKey("abd"));
    expect(shownReceiptKey("abc")).not.toBe(shownReceiptKey("abd"));
    expect(shownReceiptKey("abc")).not.toBe(billStorageKey("abc"));
  });
  it("are read back, newest first", () => {
    const text = stored(bill({ id: "ord_SECOND01" }), bill());
    expect(parseKeptBills(text, now)).toEqual([
      { id: "ord_SECOND01", at: now - 1000 },
      { id: "ord_7K3M9QX2", at: now - 1000 },
    ]);
  });
  it("read the one bill an older page kept as a list of one (GST-35)", () => {
    expect(parseKeptBills(JSON.stringify(bill()), now)).toEqual([{ id: "ord_7K3M9QX2", at: now - 1000 }]);
  });
  it("forget a bill when the venue would no longer give its receipt", () => {
    expect(parseKeptBills(stored(bill({ at: now - BILL_REMEMBER_MS - 1 })), now)).toEqual([]);
    expect(parseKeptBills(stored(bill({ at: now + BILL_REMEMBER_MS + 1 })), now)).toEqual([]);
    expect(parseKeptBills(stored(bill({ at: now - BILL_REMEMBER_MS })), now)).toHaveLength(1);
  });
  it.each([
    ["nothing", null],
    ["not JSON", "bill"],
    ["not an object", "7"],
    ["an id that is not a bill's", stored(bill({ id: "../../api/v1/orders" }))],
    ["a charge's id", stored(bill({ id: "chg_7K3M9QX2" }))],
    ["no time", stored(bill({ at: "now" }))],
  ])("are none for %s", (_name, text) => {
    expect(parseKeptBills(text, now)).toEqual([]);
  });
  it("leave out what is not a bill, and keep the rest", () => {
    const text = JSON.stringify([bill({ id: "chg_7K3M9QX2" }), 7, bill(), bill({ id: "ord_7K3M9QX2", at: now })]);
    expect(parseKeptBills(text, now)).toEqual([{ id: "ord_7K3M9QX2", at: now - 1000 }]);
  });
  it(`keep at most ${KEEP_BILLS}`, () => {
    const many = Array.from({ length: KEEP_BILLS + 3 }, (_, i) => bill({ id: `ord_BILL${String(i).padStart(4, "0")}` }));
    expect(parseKeptBills(stored(...many), now)).toHaveLength(KEEP_BILLS);
  });
  it("take an id only if it is a bill's", () => {
    expect(billIdOf("ord_7K3M9QX2")).toBe("ord_7K3M9QX2");
    expect(billIdOf(undefined)).toBeNull();
    expect(billIdOf(null)).toBeNull();
    expect(billIdOf("")).toBeNull();
    expect(billIdOf("ord_7k3m")).toBeNull();
  });
});

describe("withKept", () => {
  const first = { id: "ord_FIRST001", at: now - 60_000 };
  it("puts a new bill first, seen now", () => {
    expect(withKept([first], "ord_NEXT0001", now)).toEqual([{ id: "ord_NEXT0001", at: now }, first]);
  });
  it("leaves a bill already kept where it is, with its time: the same list, so nothing is written", () => {
    const kept = [{ id: "ord_NEXT0001", at: now - 1000 }, first];
    expect(withKept(kept, "ord_FIRST001", now)).toBe(kept);
  });
  it(`lets the oldest go past ${KEEP_BILLS}`, () => {
    const full = Array.from({ length: KEEP_BILLS }, (_, i) => ({ id: `ord_BILL${String(i).padStart(4, "0")}`, at: now - i }));
    const next = withKept(full, "ord_NEWEST01", now);
    expect(next).toHaveLength(KEEP_BILLS);
    expect(next[0]?.id).toBe("ord_NEWEST01");
    expect(next.some((b) => b.id === full[KEEP_BILLS - 1]?.id)).toBe(false);
  });
});

describe("mergeKept", () => {
  const a = { id: "ord_AAAA0001", at: now - 3000 };
  const b = { id: "ord_BBBB0001", at: now - 2000 };
  const c = { id: "ord_CCCC0001", at: now - 1000 };
  it("keeps a bill the page learned where storage refused to write it", () => {
    expect(mergeKept([b, a], [c, b, a])).toEqual([c, b, a]);
  });
  it("lists each once, newest first by when it was first seen", () => {
    expect(mergeKept([a, c], [b])).toEqual([c, b, a]);
    expect(mergeKept([], [])).toEqual([]);
  });
  it(`keeps at most ${KEEP_BILLS}`, () => {
    const many = Array.from({ length: KEEP_BILLS + 2 }, (_, i) => ({ id: `ord_BILL${String(i).padStart(4, "0")}`, at: now - i }));
    expect(mergeKept(many.slice(0, 7), many.slice(7))).toHaveLength(KEEP_BILLS);
  });
});

describe("receiptsOffered", () => {
  const paid = { id: "ord_PAID0001", at: now - 3_600_000 };
  const open = { id: "ord_OPEN0001", at: now - 600_000 };
  it("offers a paid bill's receipt after the table opened another, which is owed (GST-35)", () => {
    expect(receiptsOffered([open, paid], open.id, "due", now)).toEqual([paid]);
    expect(receiptsOffered([open, paid], open.id, "part_paid", now)).toEqual([paid]);
  });
  it("offers the open bill's first once it is paid, and the earlier ones after it", () => {
    expect(receiptsOffered([open, paid], open.id, "paid", now)).toEqual([open, paid]);
  });
  it("offers a paid open bill the phone had not kept yet", () => {
    expect(receiptsOffered([paid], open.id, "paid", now)).toEqual([{ id: open.id, at: now }, paid]);
  });
  it("offers every kept bill once the table has none open", () => {
    expect(receiptsOffered([open, paid], null, "none", now)).toEqual([open, paid]);
  });
  it("offers none with nothing kept, or only the bill still owed", () => {
    expect(receiptsOffered([], null, "none", now)).toEqual([]);
    expect(receiptsOffered([open], open.id, "due", now)).toEqual([]);
  });
});

describe("receiptLabel", () => {
  const today = new Date(2026, 9, 6, 20, 15).getTime();
  const at = (date: Date) => ({ id: "ord_7K3M9QX2", at: date.getTime() });
  it("calls one alone the guest's receipt, or the earlier bill's while a new one is owed", () => {
    expect(receiptLabel(at(new Date(2026, 9, 6, 19, 12)), 1, false, today)).toBe("See your receipt");
    expect(receiptLabel(at(new Date(2026, 9, 6, 19, 12)), 1, true, today)).toBe("See the receipt of your earlier bill");
  });
  it("tells several apart by when each bill was first seen, with the day where it was not today", () => {
    expect(receiptLabel(at(new Date(2026, 9, 6, 19, 12)), 2, false, today)).toBe("Receipt from 7:12 PM");
    expect(receiptLabel(at(new Date(2026, 9, 2, 13, 5)), 2, false, today)).toBe("Receipt from 2 Oct 2026, 1:05 PM");
  });
});

describe("the receipt in words", () => {
  it("calls the seller's number what the invoice's profile calls it (GST-15)", () => {
    expect(registrationName({ tax_profile: "gst_in" })).toBe("GSTIN");
    expect(registrationName({ tax_profile: "gst_in_composition" })).toBe("GSTIN");
    expect(registrationName({ tax_profile: "vat_uk" })).toBe("VAT number");
    expect(registrationName({})).toBe("Tax registration");
    expect(registrationName({ tax_profile: "sales_tax_us" })).toBe("Tax registration");
  });

  it("says when it was issued in the venue's time, whatever the phone's", () => {
    expect(issuedText(receipt)).toBe("Tue, 6 Oct 2026 · 1:00 PM");
    expect(issuedText({ issued_at: "not a time", time_zone: "Asia/Kolkata" })).toBe("");
  });
  it("says under a line at its printed MRP that its price includes tax (ADR-685)", () => {
    expect(lineNotes({ choices: [], price_includes_tax: true })).toEqual(["Price includes tax"]);
    expect(lineNotes({ choices: ["Chilled"], price_includes_tax: true })).toEqual(["Chilled", "Price includes tax"]);
    expect(lineNotes({ choices: ["Oat milk", "Extra hot"] })).toEqual(["Oat milk, Extra hot"]);
    expect(lineNotes({ choices: [] })).toEqual([]);
  });
  it("adds a bill with an MRP line up from its taxable value, as the paper does", () => {
    // A coffee at 60.00 plus 5%, water at its MRP of 20.00 with 18% inside: 83.00.
    const mixed: GuestReceiptResponse = {
      ...receipt,
      lines: [
        { name: "Cappuccino", qty: 1, choices: [], amount: inr(6000) },
        { name: "Water 1l", qty: 1, choices: [], amount: inr(2000), price_includes_tax: true },
      ],
      items: inr(8000),
      taxable: inr(7694),
      taxes: [
        { name: "CGST", rate: 2500, amount: inr(150) },
        { name: "SGST", rate: 2500, amount: inr(150) },
        { name: "CGST", rate: 9000, amount: inr(153) },
        { name: "SGST", rate: 9000, amount: inr(153) },
      ],
      tax_included: false,
      total: inr(8300),
    };
    const rows = receiptRows(mixed);
    const taxable = rows.find((r) => r.label === "Taxable value");
    const taxes = rows.filter((r) => /GST/.test(r.label));
    expect(taxable?.amount).toEqual(inr(7694));
    expect(taxes.every((r) => !r.within)).toBe(true);
    expect(taxable!.amount.minor + taxes.reduce((sum, r) => sum + r.amount.minor, 0)).toBe(mixed.total.minor);
  });
  it("lists what the dishes come to and each tax, as the bill does", () => {
    expect(receiptRows(receipt)).toEqual([
      { label: "Items (3)", amount: inr(56000) },
      { label: "Taxable value", amount: inr(56000) },
      { label: "CGST (2.5%)", amount: inr(1400) },
      { label: "SGST (2.5%)", amount: inr(1400) },
    ]);
  });
  it("says tax already in the prices as included, and shows a discount", () => {
    // 560.00 of dishes holding 5% GST, 50.00 off: 510.00, of which 485.72 is what the tax is on.
    const taxes = [
      { name: "CGST", rate: 2500, amount: inr(1214) },
      { name: "SGST", rate: 2500, amount: inr(1214) },
    ];
    const rows = receiptRows({ ...receipt, tax_included: true, discounts: inr(5000), taxable: inr(48572), taxes, total: inr(51000) });
    expect(rows[1]).toEqual({ label: "Discount", amount: inr(5000), minus: true });
    // Inside the prices, the taxable value explains the total as the taxes do.
    expect(rows[2]).toEqual({ label: "Taxable value", amount: inr(48572), within: true });
    expect(rows[3]).toEqual({ label: "Includes CGST (2.5%)", amount: inr(1214), within: true });
  });
  it("names the document in a sentence as words, keeping a name's capitals", () => {
    expect(inSentence("Tax invoice")).toBe("tax invoice");
    expect(inSentence("Bill of supply")).toBe("bill of supply");
    expect(inSentence("Invoice")).toBe("invoice");
    expect(inSentence("VAT receipt")).toBe("VAT receipt");
  });
  it("says an exempt line's value apart, above the taxable value, as the paper does (ADR-696)", () => {
    // 560.00 of dishes and a 15.00 banana, exempt: the taxable value is the dishes' alone.
    const rows = receiptRows({ ...receipt, items: inr(57500), exempt: inr(1500), total: inr(60300) });
    expect(rows.slice(1, 3)).toEqual([
      { label: "Exempt value", amount: inr(1500) },
      { label: "Taxable value", amount: inr(56000) },
    ]);
    const within = receiptRows({ ...receipt, tax_included: true, exempt: inr(1500) });
    expect(within[1]).toEqual({ label: "Exempt value", amount: inr(1500), within: true });
    // Nothing exempt, or an older server: no such row.
    expect(receiptRows(receipt).some((r) => r.label === "Exempt value")).toBe(false);
  });
  it("says the taxable value only where there is tax, as the paper does (GST-27)", () => {
    expect(receiptRows({ ...receipt, taxes: [] }).map((r) => r.label)).toEqual(["Items (3)"]);
  });
  it("reads a receipt from a server that sends no taxable value", () => {
    const { taxable: _t, ...older } = receipt;
    expect(receiptRows(older as GuestReceiptResponse).map((r) => r.label)).toEqual(["Items (3)", "CGST (2.5%)", "SGST (2.5%)"]);
  });
  it("shows the cash rounding the bill was settled with, as the receipt does (ADR-459)", () => {
    expect(receiptRows({ ...receipt, rounding: inr(-25) }).at(-1)).toEqual({ label: "Round off", amount: inr(25), minus: true });
    expect(receiptRows({ ...receipt, rounding: inr(20) }).at(-1)).toEqual({ label: "Round off", amount: inr(20) });
    expect(receiptRows(receipt).some((r) => r.label === "Round off")).toBe(false);
  });
  it("reads a receipt from a server that sends no rounding", () => {
    const { rounding: _r, ...older } = receipt;
    expect(receiptRows(older as GuestReceiptResponse)).toHaveLength(4);
  });
  it("says how it was paid, by method", () => {
    expect(paidRows(receipt)).toEqual([
      { label: "Paid by cash", amount: inr(20000) },
      { label: "Paid by UPI", amount: inr(38800) },
    ]);
  });
  it("says what has come back since, only when something has", () => {
    const rows = paidRows({ ...receipt, credited: inr(12000), refunded: inr(12000) });
    expect(rows.slice(2)).toEqual([
      { label: "Taken off since, by credit note", amount: inr(12000), minus: true },
      { label: "Refunded", amount: inr(12000), minus: true },
    ]);
  });
});

describe("a receipt that could not be read", () => {
  it("is none yet when the venue has none to give", () => {
    expect(receiptProblem(new ApiError("receipt_not_found", "x", 404))).toBe("none_yet");
    // Asked by its e-bill link, it is gone: unknown, or past its 45 days (ADR-460).
    expect(receiptProblem(new ApiError("receipt_not_found", "x", 404), true)).toBe("gone");
    expect(receiptProblem(new ApiError("network", "offline"), true)).toBe("unreachable");
    expect(problemWords("none_yet")).toContain("once it is paid in full");
  });
  it("is unreachable when the venue cannot be reached", () => {
    expect(receiptProblem(new ApiError("network", "offline"))).toBe("unreachable");
    expect(receiptProblem(new ApiError("internal", "x", 503))).toBe("unreachable");
  });
  it("is failed for anything else, and never shows the server's insides", () => {
    expect(receiptProblem(new ApiError("internal", "pq: seq 4", 500))).toBe("failed");
    expect(receiptProblem(new Error("boom"))).toBe("failed");
    expect(problemWords("failed")).not.toMatch(/seq|boom/);
  });
});
