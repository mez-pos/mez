import { describe, expect, it } from "vitest";
import { ApiError } from "../../../shared/api";
import { approvalFailure, failureOf, firedWords } from "./order-messages";

const wrapped = (e: ApiError) => new Error(failureOf(e), { cause: e });

describe("approvalFailure", () => {
  const cases: [string, ApiError, string][] = [
    ["a wrong PIN", new ApiError("invalid_pin", "that staff member or PIN is not right", 401), "That PIN isn't right. Try again."],
    ["someone without the permission", new ApiError("forbidden", "that staff member cannot authorise this", 403), "Asha can't approve this. Choose a manager."],
    ["a lockout", new ApiError("locked_out", "too many failed attempts", 429), "Too many wrong PINs. Try again in a few minutes."],
    ["an order refusal", new ApiError("line_not_active", "db: line is voided", 409), "That line has been voided or comped."],
    ["no server", new ApiError("network", "Failed to fetch"), "Not sent: the server can't be reached."],
  ];
  it.each(cases)("words %s, never the server's text", (_, e, want) => {
    expect(approvalFailure(wrapped(e), "Asha")).toBe(want);
    expect(approvalFailure(e, "Asha")).toBe(want);
  });

  it("passes the queue's own words through", () => {
    expect(approvalFailure(new Error("There is no ticket to change."), "Asha")).toBe("There is no ticket to change.");
  });
});

describe("failureOf", () => {
  // ET-17: a credit refused on a bill rounded down in cash says what the
  // cashier can do, not only what is wrong (ADR-544).
  it("tells the cashier to choose again when the choices take a dish below nothing", () => {
    const e = new ApiError("line_below_zero", "These choices take Paneer Tikka Sandwich below nothing. Choose others.", 422);
    expect(failureOf(e)).toBe("These choices take the dish below nothing. Choose others.");
  });

  it("tells the cashier how to refund a bill rounded down in cash", () => {
    const e = new ApiError("credit_over_paid", "credit is more than was paid for the bill: the bill was rounded by -20 in cash", 409);
    expect(failureOf(e)).toBe("The guest paid less than the bill: its cash was rounded down. Choose An amount, and refund what the payment has left.");
  });
});

describe("firedWords", () => {
  it("names the course as its button does, or by its number", () => {
    expect(firedWords("Dessert", 3)).toBe("Dessert fired: the kitchen has it.");
    expect(firedWords(null, 2)).toBe("Course 2 fired: the kitchen has it.");
    expect(firedWords("  ", 2)).toBe("Course 2 fired: the kitchen has it.");
  });
});
