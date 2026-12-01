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

  // RS-9 (ADR-722): a venue whose tax settings cannot price a sale says
  // where they are put right, and whose they are, not "Ask a manager".
  it("names the back office's Settings, and the owner, when the venue cannot price a sale", () => {
    const e = new ApiError("venue_not_configured", 'projecting order.opened at seq 1: computing tax: invalid venue tax context: state code "99"', 409);
    expect(failureOf(e)).toBe("This venue's settings can't price a sale yet. The owner puts them right in the back office, under Settings.");
  });

  it("tells the cashier how to refund a part of a bill rounded down in cash", () => {
    const e = new ApiError("credit_over_paid", "credit is more than was paid for the bill: the bill was rounded by -20 in cash", 409);
    expect(failureOf(e)).toBe("That is more than the guest paid: the bill's cash was rounded down. Refund less, or choose Full refund.");
  });
});

describe("firedWords", () => {
  it("names the course as its button does, or by its number", () => {
    expect(firedWords("Dessert", 3)).toBe("Dessert fired: the kitchen has it.");
    expect(firedWords(null, 2)).toBe("Course 2 fired: the kitchen has it.");
    expect(firedWords("  ", 2)).toBe("Course 2 fired: the kitchen has it.");
  });
});

describe("the words for a join that is refused (ADR-644, 9 and 13)", () => {
  const codes = [
    "order_joined",
    "join_paid",
    "join_discount",
    "join_buyer",
    "join_taxes",
    "join_paying",
    "join_said_paid",
    "join_order_not_found",
    "join_order_joined",
    "join_order_closed",
    "join_order_held",
    "join_order_invoiced",
    "join_order_no_table",
  ] as const;
  it.each(codes)("%s has words of its own, not the till's shrug", (code) => {
    const said = failureOf(new ApiError(code, "the order that was to join: projecting order.joined_into at seq 9", 409));
    expect(said).not.toBe("The server refused this. Check the order and try again.");
    expect(said).not.toMatch(/projecting|seq \d|ord_/);
  });
  it("says a refusal of the other table's order of that table, never of this one", () => {
    const held = failureOf(new ApiError("join_order_held", "x", 409));
    expect(held).toMatch(/^That table's order/);
    expect(held).not.toBe(failureOf(new ApiError("order_held", "x", 409)));
  });
});
