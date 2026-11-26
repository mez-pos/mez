import { describe, expect, it } from "vitest";
import type { BackupCause } from "./api-types";
import { atRisk, atRiskShort, causeAdvice, causeAtClose, causeShort, invoiceCount, reasonText, salesDays, writtenInFull } from "./backup-words";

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

describe("a failing backup's cause, in words (ADR-660)", () => {
  // Every cause the server can name: a new one fails here until it has words, or is left out on purpose.
  const causes: readonly BackupCause[] = ["gone", "denied", "full", "unreached", "key_refused", "bucket_gone", "lost", "photos", "quiet", "other"];

  it("has advice and a short sentence for every cause mez can name, and neither for one it cannot", () => {
    for (const cause of causes) {
      if (cause === "other") {
        expect(causeAdvice(cause)).toBeNull();
        expect(causeShort(cause)).toBeNull();
        continue;
      }
      expect(causeAdvice(cause), cause).toMatch(/\.$/);
      expect(causeShort(cause), cause).toMatch(/[.?]$/);
    }
    expect(causeAdvice(undefined)).toBeNull();
    expect(causeShort(undefined)).toBeNull();
    // A cause from a newer server than this screen is not guessed at.
    expect(causeAdvice("a later mez's" as BackupCause)).toBeNull();
  });

  it("asks after the drive where the folder is gone, in the words the task asked for", () => {
    expect(causeAdvice("gone")).toBe(
      "The backup's folder is not there. Is its drive plugged in, or the computer sharing it switched on? Then mez carries on by itself within a few minutes, or at once with Back up now.",
    );
    expect(causeShort("gone")).toBe("Its folder is not there: is its drive plugged in?");
  });

  it("never shows the system's own words: no path, no error number, no capital-M mkdir", () => {
    for (const cause of causes) {
      for (const words of [causeAdvice(cause), causeShort(cause), causeAtClose(cause)]) {
        if (words) expect(words).not.toMatch(/mkdir|errno|[A-Z]:\\|The system cannot/);
      }
    }
  });

  it("tells whoever closes the day what they can do themselves, and always to tell the owner", () => {
    expect(causeAtClose("gone")).toMatch(/plug it back in/);
    for (const cause of [...causes, undefined]) {
      expect(causeAtClose(cause)).toMatch(/Tell the owner/);
      // A cashier may not read the backup's settings: only the fallback names the back office, as where the owner looks.
      expect(causeAtClose(cause)).not.toMatch(/Settings|below/);
    }
  });
});
