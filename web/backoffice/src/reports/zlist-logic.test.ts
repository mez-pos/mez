import { describe, expect, it } from "vitest";
import { canCorrect, correctionNote, correctionProblem, maxCorrectionReason, monthFiles, recentMonths, tipsAction, tipsLine } from "./zlist-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });
const at = (iso: string) => `at ${iso}`;

describe("the tips line beside a Z-report", () => {
  it("says there were none, pooled or not", () => {
    expect(tipsLine({ rule: "even", pooled: false, total: inr(0) }, at)).toBe("No tips were taken in this shift.");
    expect(tipsLine({ rule: "even", pooled: true, total: inr(0), pooled_at: "x" }, at)).toBe("No tips were taken in this shift.");
  });

  it("says they wait to be pooled", () => {
    expect(tipsLine({ rule: "even", pooled: false, total: inr(7000) }, at)).toBe("₹70.00 in tips, not pooled yet.");
  });

  it("says when they were pooled, where it is known", () => {
    expect(tipsLine({ rule: "even", pooled: true, total: inr(7000), pooled_at: "2026-11-05T20:22:00Z" }, at)).toBe(
      "₹70.00 in tips, pooled at 2026-11-05T20:22:00Z.",
    );
    expect(tipsLine({ rule: "even", pooled: true, total: inr(7000) }, at)).toBe("₹70.00 in tips, pooled.");
  });
});

describe("the tips line, kept by whoever took them", () => {
  it("says recorded, not pooled: nothing was shared", () => {
    expect(tipsLine({ rule: "kept", pooled: false, total: inr(7000) }, at)).toBe("₹70.00 in tips, each keeping their own, not recorded yet.");
    expect(tipsLine({ rule: "kept", pooled: true, total: inr(7000), pooled_at: "x" }, at)).toBe("₹70.00 in tips, each keeping their own, recorded at x.");
  });
});

describe("the way to a shift's tips", () => {
  it("pools or records them, and sees them once done or from away", () => {
    expect(tipsAction({ rule: "even", pooled: false }, false)).toBe("Pool the tips");
    expect(tipsAction({ rule: "kept", pooled: false }, false)).toBe("Record the tips");
    expect(tipsAction({ rule: "even", pooled: true }, false)).toBe("See the pool");
    expect(tipsAction({ rule: "kept", pooled: true }, false)).toBe("See the tips");
    expect(tipsAction({ rule: "hours", pooled: false }, true)).toBe("See the tips");
  });
});

describe("corrections (EB-12, ADR-670)", () => {
  it("asks for a reason, within the server's length", () => {
    expect(correctionProblem("  ")).toMatch(/^Say why/);
    expect(correctionProblem("The cakes were filed under coffee")).toBeNull();
    expect(correctionProblem("x".repeat(maxCorrectionReason))).toBeNull();
    expect(correctionProblem("x".repeat(maxCorrectionReason + 1))).toMatch(/500 characters/);
  });
  it("offers a correction to those who close shifts, of the shift's newest report only", () => {
    expect(canCorrect(["shift.manage"], {})).toBe(true);
    expect(canCorrect(["shift.manage"], { replaced_by: 12 })).toBe(false);
    expect(canCorrect(["reports.view"], {})).toBe(false);
    // From away the server takes no correction: a correction prints (ADR-672).
    expect(canCorrect(["shift.manage"], {}, true)).toBe(false);
  });
  it("says on a row what replaced it, or what it corrects", () => {
    expect(correctionNote({ replaced_by: 12 })).toBe("Replaced by 12");
    expect(correctionNote({ corrects: 11 })).toBe("Corrects 11");
    expect(correctionNote({ corrects: 11, replaced_by: 13 })).toBe("Replaced by 13");
    expect(correctionNote({})).toBeNull();
  });
});

describe("recentMonths (EB-16, ADR-672)", () => {
  it("is this month and those before it, newest first, across a year's turn", () => {
    expect(recentMonths("2026-02-10", 4)).toEqual([
      { value: "2026-02", label: "February 2026" },
      { value: "2026-01", label: "January 2026" },
      { value: "2025-12", label: "December 2025" },
      { value: "2025-11", label: "November 2025" },
    ]);
    expect(recentMonths("2026-11-26")).toHaveLength(13);
    expect(recentMonths("2026-11-26").at(-1)).toEqual({ value: "2025-11", label: "November 2025" });
  });
  it("is none for a day that is not one", () => {
    expect(recentMonths("")).toEqual([]);
  });
});

describe("monthFiles (ADR-672, ADR-680)", () => {
  it("offers the tax register to every venue, and the HSN summary to one that files GSTR-1", () => {
    expect(monthFiles(false).map((f) => f.path)).toEqual(["tax-register"]);
    expect(monthFiles(true).map((f) => f.path)).toEqual(["tax-register", "hsn-summary", "b2c-summary"]);
    expect(monthFiles(true)[1]).toMatchObject({ label: "HSN summary", inSentence: "HSN summary" });
    expect(monthFiles(false)[0]).toMatchObject({ inSentence: "tax register" });
  });
});
