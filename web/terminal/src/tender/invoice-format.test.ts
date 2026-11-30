import { describe, expect, it } from "vitest";
import { issuedAtText, issuedOnText, paymentRows, rateText, registrationText, roundedTotal } from "./invoice-format";

describe("roundedTotal", () => {
  const inr = (minor: number) => ({ minor, currency: "INR" });
  it("is the total where nothing was rounded", () => {
    expect(roundedTotal({ total: inr(10125) })).toEqual(inr(10125));
    expect(roundedTotal({ total: inr(10125), rounding: { minor: 0, currency: "" } })).toEqual(inr(10125));
  });
  it("is the total with its cash rounding, down or up (ADR-377)", () => {
    expect(roundedTotal({ total: inr(10125), rounding: inr(-25) })).toEqual(inr(10100));
    expect(roundedTotal({ total: inr(10130), rounding: inr(20) })).toEqual(inr(10150));
  });
});

describe("rateText", () => {
  const cases: [number, string][] = [
    [5000, "5%"],
    [2500, "2.5%"],
    [18000, "18%"],
    [8875, "8.875%"],
    [250, "0.25%"],
    [0, "0%"],
  ];
  it.each(cases)("%i is %s", (rate, want) => {
    expect(rateText(rate)).toBe(want);
  });
});

describe("registrationText", () => {
  it("calls the number what the printed receipt does", () => {
    expect(registrationText("gst_in")).toBe("GSTIN");
    expect(registrationText("gst_in_composition")).toBe("GSTIN");
    expect(registrationText("vat_uk")).toBe("VAT No.");
  });
});

describe("issuedAtText", () => {
  // The slip is a picture of the receipt, so it says what the paper prints
  // (escpos dateLayout, "02/01/2006 15:04"), whatever the browser's locale
  // (ES-4, ADR-617): the 24-hour clock, as every printed slip has it.
  it("renders in the venue's time zone, as the receipt prints it", () => {
    expect(issuedAtText("2026-09-18T04:30:00Z", "Asia/Kolkata")).toBe("18/09/2026 10:00");
    expect(issuedAtText("2026-09-18T18:40:00Z", "Asia/Kolkata")).toBe("19/09/2026 00:10");
  });
  it("falls back to the device's zone for a zone it does not know", () => {
    expect(issuedAtText("2026-09-18T04:30:00Z", "Mars/Olympus")).toMatch(/^1[78]\/09\/2026 \d\d:\d\d$/);
  });
});

describe("issuedOnText", () => {
  // A credit note gives its invoice's date, as its paper does (Phase 20
  // Task 64, CGST Rule 53 (1A)(g)): the day in the venue's zone.
  it("is the day it was issued, on the venue's clock, as paper dates it", () => {
    expect(issuedOnText("2026-11-16T10:00:00Z", "Asia/Kolkata")).toBe("16/11/2026");
    expect(issuedOnText("2026-11-16T19:00:00Z", "Asia/Kolkata")).toBe("17/11/2026");
  });
  it("is nothing with no time to read", () => {
    expect(issuedOnText(undefined, "Asia/Kolkata")).toBe("");
    expect(issuedOnText("not a time", "Asia/Kolkata")).toBe("");
  });
});

describe("paymentRows", () => {
  const inr = (minor: number) => ({ minor, currency: "INR" });
  const rows = (t: Parameters<typeof paymentRows>[0]) => paymentRows(t).map((r) => [r.label, r.amount.minor]);
  const cash = { method: "cash" as const, amount: inr(8500), tip: inr(0) };
  it("is the payment alone for exact cash and for a payment that does not say what was handed over", () => {
    expect(rows(cash)).toEqual([["Paid · Cash", 8500]]);
    expect(rows({ ...cash, received: inr(8500) })).toEqual([["Paid · Cash", 8500]]);
  });
  it("adds the notes and the change where cash gave change, after the tip, as the paper does (ADR-624)", () => {
    expect(rows({ ...cash, tip: inr(1000), received: inr(10000), change: inr(500) })).toEqual([
      ["Paid · Cash", 8500],
      ["Tip, apart from the bill", 1000],
      ["Cash received", 10000],
      ["Change", 500],
    ]);
  });
  it("names a card's reference, and a card has no notes", () => {
    expect(rows({ method: "card", reference: "4417", amount: inr(8500), tip: inr(500) })).toEqual([
      ["Paid · Card · 4417", 8500],
      ["Tip, apart from the bill", 500],
    ]);
  });
});
