import { describe, expect, it } from "vitest";
import { atRisk, atRiskShort, invoiceCount, reasonText, salesDays, writtenInFull } from "./backup-words";

describe("atRisk", () => {
  it("takes the server's counts while the backup is not well", () => {
    expect(atRisk({ state: "off", days_at_risk: 4, invoices_at_risk: 212 })).toEqual({ days: 4, invoices: 212, since: null });
    expect(atRisk({ state: "failing", days_at_risk: 1, invoices_at_risk: 0 })).toEqual({ days: 1, invoices: 0, since: null });
  });
  it.each([
    ["a backup that is well", { state: "ok" as const, days_at_risk: 0, invoices_at_risk: 0 }],
    ["a well one, whatever else came", { state: "ok" as const, days_at_risk: 3, invoices_at_risk: 9 }],
    ["a venue that has not traded", { state: "off" as const, days_at_risk: 0, invoices_at_risk: 0 }],
    ["an answer not yet read", undefined],
  ])("has nothing to say of %s", (_, risk) => {
    expect(atRisk(risk)).toBeNull();
  });
  it("keeps when a backup last had everything, where the server still counts one", () => {
    expect(atRisk({ state: "failing", days_at_risk: 1, invoices_at_risk: 3, last_whole_at: "2026-11-05T09:05:00Z" })).toEqual({
      days: 1,
      invoices: 3,
      since: "2026-11-05T09:05:00Z",
    });
  });
  it("counts what the server counted for a backup starting, which the warnings do not ask for", () => {
    expect(atRisk({ state: "starting", days_at_risk: 1, invoices_at_risk: 2 })).toEqual({ days: 1, invoices: 2, since: null });
  });
  it("takes a count that is not a number as no count", () => {
    expect(atRisk({ state: "off", days_at_risk: Number.NaN, invoices_at_risk: 3 })).toBeNull();
    expect(atRisk({ state: "off", days_at_risk: undefined as unknown as number, invoices_at_risk: 3 })).toBeNull();
    expect(atRisk({ state: "off", days_at_risk: 2, invoices_at_risk: undefined as unknown as number })).toEqual({ days: 2, invoices: 0, since: null });
  });
  it("never says fewer than no invoices", () => {
    expect(atRisk({ state: "off", days_at_risk: 2, invoices_at_risk: -1 })).toEqual({ days: 2, invoices: 0, since: null });
  });
});

describe("the counts in words", () => {
  it.each([
    [1, "1 day of sales", "1 invoice"],
    [2, "2 days of sales", "2 invoices"],
    [212, "212 days of sales", "212 invoices"],
    [1212, "1,212 days of sales", "1,212 invoices"],
  ])("says %d", (n, days, invoices) => {
    expect(salesDays(n)).toBe(days);
    expect(invoiceCount(n)).toBe(invoices);
  });
  it.each([
    [{ days: 4, invoices: 212, since: null }, "4 days at risk"],
    [{ days: 1, invoices: 1, since: null }, "1 day at risk"],
    [{ days: 3, invoices: 0, since: null }, "3 days at risk"],
  ])("says %j short, the days alone, for the sidebar's one line", (risk, want) => {
    expect(atRiskShort(risk)).toBe(want);
  });
});

describe("what was shared from Settings", () => {
  it("knows a folder written in full", () => {
    expect(writtenInFull("E:\\mez-backup")).toBe(true);
    expect(writtenInFull("mez-backup")).toBe(false);
  });
  it("quotes a reason with the server's prefix taken off", () => {
    expect(reasonText("backup: backing up now: disk full")).toBe("disk full.");
    expect(reasonText("  ")).toBe("none.");
  });
});
