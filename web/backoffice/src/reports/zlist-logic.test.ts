import { describe, expect, it } from "vitest";
import { tipsLine } from "./zlist-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });
const at = (iso: string) => `at ${iso}`;

describe("the tips line beside a Z-report", () => {
  it("says there were none, pooled or not", () => {
    expect(tipsLine({ pooled: false, total: inr(0) }, at)).toBe("No tips were taken in this shift.");
    expect(tipsLine({ pooled: true, total: inr(0), pooled_at: "x" }, at)).toBe("No tips were taken in this shift.");
  });

  it("says they wait to be pooled", () => {
    expect(tipsLine({ pooled: false, total: inr(7000) }, at)).toBe("₹70.00 in tips, not pooled yet.");
  });

  it("says when they were pooled, where it is known", () => {
    expect(tipsLine({ pooled: true, total: inr(7000), pooled_at: "2026-11-05T20:22:00Z" }, at)).toBe("₹70.00 in tips, pooled at 2026-11-05T20:22:00Z.");
    expect(tipsLine({ pooled: true, total: inr(7000) }, at)).toBe("₹70.00 in tips, pooled.");
  });
});
