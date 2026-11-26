import { describe, expect, it } from "vitest";
import { ApiError } from "../../../shared/api";
import { cashMoveAction, cashMoveBody, cashMoveDone, cashMoveProblem, maxCashReason, overDrawerRefused } from "./cash-move-logic";

const approval = { authorised_by: "stf_ARJUN001", pin: "271828" };

describe("cash in or out (ADR-663)", () => {
  it("asks for an amount and a reason before the approval", () => {
    expect(cashMoveProblem(0, "milk")).toBe("Key the amount.");
    expect(cashMoveProblem(12050, "  ")).toBe("Say what it is for: it goes on the Z-report.");
    expect(cashMoveProblem(12050, "x".repeat(maxCashReason + 1))).toBe(`Keep the reason to ${maxCashReason} characters.`);
    expect(cashMoveProblem(12050, " milk ")).toBeNull();
  });

  it("sends the approval nested, the reason trimmed, and over_drawer only on the second ask", () => {
    expect(cashMoveBody("cash_out", 12050, "INR", " milk ", approval, false)).toEqual({
      kind: "cash_out",
      amount: { minor: 12050, currency: "INR" },
      reason: "milk",
      override: approval,
    });
    expect(cashMoveBody("cash_out", 12050, "INR", "milk", approval, true).over_drawer).toBe(true);
  });

  it("knows the drawer's refusal from any other, wrapped or not", () => {
    const refused = new ApiError("over_drawer", "That is more than the drawer should hold.", 409);
    expect(overDrawerRefused(refused)).toBe(true);
    expect(overDrawerRefused(new Error("words", { cause: refused }))).toBe(true);
    expect(overDrawerRefused(new ApiError("invalid_pin", "no", 403))).toBe(false);
    expect(overDrawerRefused(new Error("boom"))).toBe(false);
  });

  it("names the last button by what it does now", () => {
    expect(cashMoveAction("cash_in", false)).toBe("Put it in");
    expect(cashMoveAction("cash_in", true)).toBe("Put it in");
    expect(cashMoveAction("cash_out", false)).toBe("Take it out");
    expect(cashMoveAction("cash_out", true)).toBe("Confirm and take it out");
  });

  it("says what was done", () => {
    expect(cashMoveDone("cash_in", "₹500.00")).toBe("₹500.00 put in the drawer.");
    expect(cashMoveDone("cash_out", "₹120.50")).toBe("₹120.50 taken out of the drawer.");
  });
});
