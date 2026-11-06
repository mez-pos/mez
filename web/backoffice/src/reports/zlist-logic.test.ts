import { describe, expect, it } from "vitest";
import { tipsAction, tipsLine } from "./zlist-logic";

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
