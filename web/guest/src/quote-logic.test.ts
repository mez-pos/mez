import { describe, expect, it } from "vitest";
import { ApiError } from "../../shared/api";
import type { GuestOrderRequest, GuestQuoteResponse, Money } from "../../shared/api-types";
import { agrees, cartSum, placeLabel, pricedNote, quoteId, quoteStateOf, rereadsFor, sumSpoken, type QuoteState } from "./quote-logic";

const inr = (minor: number): Money => ({ minor, currency: "INR" });

const quote = (dishes: number, tax: number, total: number, discount = 0): GuestQuoteResponse => ({
  dishes: inr(dishes),
  discount: inr(discount),
  tax: inr(tax),
  total: inr(total),
});

const done = (q: GuestQuoteResponse): QuoteState => ({ status: "done", quote: q });

describe("cartSum", () => {
  it("asks nothing where the prices hold the tax or the venue charges none", () => {
    expect(cartSum(inr(89500), false, { status: "pending" }, "bill")).toEqual({
      kind: "dishes",
      total: inr(89500),
      note: "Prices include any taxes.",
    });
  });

  it("shows the venue's tax and what will be owed where the bill adds it (EG-3)", () => {
    expect(cartSum(inr(89500), true, done(quote(89500, 4475, 93975)), "bill")).toEqual({
      kind: "priced",
      dishes: inr(89500),
      discount: null,
      tax: inr(4475),
      total: inr(93975),
      note: "What this order adds to the table's bill, with tax.",
    });
  });

  it("says where the money goes for an order to collect", () => {
    const sum = cartSum(inr(44000), true, done(quote(44000, 2200, 46200)), "pay");
    expect(sum.kind === "priced" && sum.note).toBe("What you pay for this order, with tax.");
  });

  it("shows a discount already on the table's bill, so the rows add up", () => {
    const sum = cartSum(inr(56000), true, done(quote(56000, 2520, 52920, 5600)), "bill");
    expect(sum).toMatchObject({ kind: "priced", discount: inr(5600), tax: inr(2520), total: inr(52920) });
    if (sum.kind !== "priced" || sum.discount === null) throw new Error("not priced with a discount");
    expect(sum.dishes.minor - sum.discount.minor + sum.tax.minor).toBe(sum.total.minor);
  });

  it("waits for the venue's figures rather than showing a total without its tax", () => {
    expect(cartSum(inr(89500), true, { status: "pending" }, "bill")).toEqual({ kind: "pricing", dishes: inr(89500) });
  });

  it("falls back to before tax where the venue could not price it, which never promises less than the bill", () => {
    expect(cartSum(inr(89500), true, { status: "failed" }, "bill")).toEqual({
      kind: "dishes",
      total: inr(89500),
      note: "Before tax, which is added on the bill.",
    });
    expect(cartSum(inr(89500), true, { status: "failed" }, "pay")).toMatchObject({ note: "Before tax, which is added before you pay." });
  });

  it("ignores a price where the bill adds no tax", () => {
    expect(cartSum(inr(89500), false, done(quote(89500, 4475, 93975)), "bill")).toMatchObject({ kind: "dishes", total: inr(89500) });
  });

  it("shows no discount row for a discount of nothing, or one below it", () => {
    expect(cartSum(inr(1000), true, done(quote(1000, 50, 1050, 0)), "bill")).toMatchObject({ discount: null });
    expect(cartSum(inr(1000), true, done({ ...quote(1000, 50, 1050), discount: inr(-100), total: inr(1150) }), "bill")).toMatchObject({
      discount: null,
    });
  });

  it("does not stand a price worked out from another menu beside the phone's lines", () => {
    // A dish's price changed and the phone has not read the menu since.
    expect(cartSum(inr(89500), true, done(quote(90000, 4500, 94500)), "bill")).toMatchObject({ kind: "dishes", total: inr(89500) });
  });
});

describe("agrees", () => {
  it.each([
    ["the same dishes at the same prices", quote(89500, 4475, 93975), inr(89500), true],
    ["another figure", quote(89600, 4480, 94080), inr(89500), false],
    ["another currency", { ...quote(89500, 0, 89500), dishes: { minor: 89500, currency: "USD" } }, inr(89500), false],
    ["a total in another currency", { ...quote(89500, 0, 89500), total: { minor: 89500, currency: "USD" } }, inr(89500), false],
    ["rows that do not add up", quote(89500, 4475, 93976), inr(89500), false],
    ["a discount that is not taken off", quote(56000, 2520, 58520, 5600), inr(56000), false],
    ["a discount taken off", quote(56000, 2520, 52920, 5600), inr(56000), true],
  ] as const)("%s", (_, q, dishes, want) => {
    expect(agrees(q, dishes)).toBe(want);
  });
});

describe("placeLabel", () => {
  it("commits to the figure the card shows, and to none while it is being worked out", () => {
    expect(placeLabel({ kind: "priced", dishes: inr(89500), discount: null, tax: inr(4475), total: inr(93975), note: pricedNote("bill") })).toBe(
      "Place order · ₹939.75",
    );
    expect(placeLabel({ kind: "pricing", dishes: inr(89500) })).toBe("Place order");
    expect(placeLabel({ kind: "dishes", total: inr(89500), note: "Before tax, which is added on the bill." })).toBe("Place order · ₹895.00");
  });
});

describe("quoteId", () => {
  const request: GuestOrderRequest = { lines: [{ item_id: 3, modifier_ids: [7], qty: 2 }] };
  it("is the same for the same cart at the same prices", () => {
    expect(quoteId(request, inr(22000))).toBe(quoteId({ lines: [{ item_id: 3, modifier_ids: [7], qty: 2 }] }, inr(22000)));
  });
  it("is another question for another count, or the same cart re-priced by a menu read again", () => {
    expect(quoteId(request, inr(22000))).not.toBe(quoteId({ lines: [{ item_id: 3, modifier_ids: [7], qty: 3 }] }, inr(33000)));
    expect(quoteId(request, inr(22000))).not.toBe(quoteId(request, inr(24000)));
  });
});

describe("quoteStateOf", () => {
  const q = quote(28000, 1400, 29400);
  it.each([
    ["a cart still changing, even with an earlier answer", { settled: false, data: q, failed: false }, { status: "pending" }],
    ["a still cart being asked about", { settled: true, data: undefined, failed: false }, { status: "pending" }],
    ["a still cart answered", { settled: true, data: q, failed: false }, { status: "done", quote: q }],
    ["an answer kept through a failed refresh", { settled: true, data: q, failed: true }, { status: "done", quote: q }],
    ["a still cart that could not be priced", { settled: true, data: undefined, failed: true }, { status: "failed" }],
  ] as const)("%s", (_, asked, want) => {
    expect(quoteStateOf(asked)).toEqual(want);
  });
});

describe("rereadsFor", () => {
  it("reads nothing again for an answer that agrees", () => {
    expect(rereadsFor(quote(28000, 1400, 29400), inr(28000), null)).toEqual({ menu: false, table: false });
  });
  it("reads the menu again for dishes priced otherwise, or a dish that has gone", () => {
    expect(rereadsFor(quote(30000, 1500, 31500), inr(28000), null).menu).toBe(true);
    expect(rereadsFor(undefined, inr(28000), new ApiError("dish_unavailable", "Idli is no longer available.", 409)).menu).toBe(true);
    expect(rereadsFor(undefined, inr(28000), new ApiError("choices_invalid", "x", 409)).menu).toBe(true);
  });
  it("reads the table again where it takes no orders now, so its note says why", () => {
    expect(rereadsFor(undefined, inr(28000), new ApiError("table_not_ordering", "x", 409))).toEqual({ menu: false, table: true });
    expect(rereadsFor(undefined, inr(28000), new ApiError("no_open_shift", "x", 409)).table).toBe(true);
  });
  it("reads nothing again for a venue it could not reach", () => {
    expect(rereadsFor(undefined, inr(28000), new ApiError("network", "x"))).toEqual({ menu: false, table: false });
  });
});

describe("sumSpoken", () => {
  it("says each figure with its label", () => {
    expect(sumSpoken({ kind: "pricing", dishes: inr(28000) })).toBe("Working out the tax.");
    expect(sumSpoken({ kind: "priced", dishes: inr(28000), discount: null, tax: inr(1400), total: inr(29400), note: pricedNote("bill") })).toBe(
      "Tax ₹14.00. Total ₹294.00, with tax.",
    );
    expect(sumSpoken({ kind: "dishes", total: inr(28000), note: "Prices include any taxes." })).toBe("Total ₹280.00. Prices include any taxes.");
  });
});
