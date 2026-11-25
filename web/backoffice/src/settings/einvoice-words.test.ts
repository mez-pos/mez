import { describe, expect, it } from "vitest";
import { eInvoiceWords } from "./einvoice-words";

describe("eInvoiceWords", () => {
  it("says under GST that mez issues no e-invoices, and what a business under e-invoicing must not do", () => {
    const words = eInvoiceWords("gst_in");
    expect(words?.lead).toBe("mez does not issue e-invoices.");
    expect(words?.rest).toMatch(/do not put a buyer's GSTIN on a mez bill/);
    expect(words?.rest).toMatch(/Invoice Reference Number/);
    // What still goes on a bill, so an owner does not read it as "no buyers at all".
    expect(words?.rest).toMatch(/name alone/);
    expect(words?.rest).toMatch(/accountant/);
  });

  it("says when its figure was read, since the limit can be lowered and the screen cannot ask", () => {
    expect(eInvoiceWords("gst_in")?.rest).toMatch(/5 crore rupees in any year since 2017-18, as of November 2026/);
  });

  it("says nothing under a profile whose bills are not tax invoices to a registered buyer", () => {
    for (const profile of ["gst_in_composition", "vat_uk", "sales_tax_us", "none", ""]) expect(eInvoiceWords(profile)).toBeNull();
  });
});
