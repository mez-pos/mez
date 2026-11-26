import { describe, expect, it } from "vitest";
import { ApiError } from "../../../shared/api";
import type { LineResponse, LiveTableResponse, OrderResponse } from "../../../shared/api-types";
import { joinQuestion, joinRefusal, joinUnread, type JoinAsk } from "./join-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });
const tile = (extra: Partial<LiveTableResponse>): LiveTableResponse =>
  ({ id: 1, area_id: 1, name: "T1", seats: 4, shape: "square", x: 0, y: 0, status: "ordered", covers: 2, orders: [], ...extra }) as LiveTableResponse;
const order = (extra: Partial<OrderResponse>, lines: Partial<LineResponse>[] = []): OrderResponse =>
  ({ number: 0, covers: 0, lines, totals: { total: inr(0) }, ...extra }) as OrderResponse;

const ask: JoinAsk = { bill: tile({ id: 4, name: "T4", orders: ["ord_STAYS"] }), goes: tile({ id: 7, name: "T7", orders: ["ord_GOES"] }) };
const bill = order({ number: 142 });

describe("joinQuestion", () => {
  it("says what goes, onto which bill, that the order ends and that it cannot be undone", () => {
    const goes = order({ number: 143, covers: 2, totals: { total: inr(54000) } } as Partial<OrderResponse>, [
      { qty: 2, status: "active" },
      { qty: 1, status: "comped" },
      { qty: 4, status: "voided" },
    ]);
    const q = joinQuestion(ask, bill, goes);
    expect(q.title).toBe("Join T7's order to T4's bill?");
    expect(q.goes).toMatch(/^3 dishes, .*540\.00 and 2 guests go onto #0142\.$/);
    expect(q.ends).toBe("T7's order #0143 ends.");
    expect(q.undone).toBe("This cannot be undone: to pay apart, split the bill when it is paid.");
    expect(q.printed).toBeNull();
    expect(q.confirm).toBe("Join to T4's bill");
  });

  it("counts one dish as one, and leaves out guests nobody counted", () => {
    const goes = order({ number: 143, totals: { total: inr(18000) } } as Partial<OrderResponse>, [{ qty: 1, status: "active" }]);
    expect(joinQuestion(ask, bill, goes).goes).toMatch(/^1 dish, .*180\.00 in all, goes onto #0142\.$/);
    const two = order({ number: 143, totals: { total: inr(36000) } } as Partial<OrderResponse>, [{ qty: 2, status: "active" }]);
    expect(joinQuestion(ask, bill, two).goes).toMatch(/^2 dishes, .*360\.00 in all, go onto #0142\.$/);
  });

  it("says a table with nothing ordered brings its guests and its table", () => {
    expect(joinQuestion(ask, bill, order({ covers: 3 })).goes).toBe("Nothing is ordered at T7 yet. Its 3 guests and its table go onto #0142.");
    expect(joinQuestion(ask, bill, order({ covers: 1 })).goes).toBe("Nothing is ordered at T7 yet. Its 1 guest and its table go onto #0142.");
    expect(joinQuestion(ask, bill, order({}, [{ qty: 2, status: "voided" }])).goes).toBe("Nothing is ordered at T7 yet. Its table goes onto #0142.");
  });

  it("says to take back a bill that was printed for the table that goes", () => {
    expect(joinQuestion(ask, bill, order({ bills_printed: 1 })).printed).toBe("A bill was printed for T7. Take it back.");
    expect(joinQuestion(ask, order({ number: 142, bills_printed: 2 }), order({})).printed).toBeNull();
  });

  it("names the tables where an order has no number, and never an ord_ id", () => {
    const q = joinQuestion(ask, order({}), order({ covers: 2 }));
    expect(q.goes).toBe("Nothing is ordered at T7 yet. Its 2 guests and its table go onto T4's bill.");
    expect(q.ends).toBe("T7's order ends.");
    expect(JSON.stringify(q)).not.toMatch(/ord_/);
  });

  it("names every table of the party that goes, which all go with it", () => {
    const names = new Map([
      [7, "T7"],
      [8, "T8"],
    ]);
    const q = joinQuestion(ask, bill, order({ number: 143, covers: 2, joined: [8, 12], bills_printed: 1 }), names);
    expect(q.title).toBe("Join T7 + T8 + table 12's order to T4's bill?");
    expect(q.ends).toBe("T7 + T8 + table 12's order #0143 ends.");
    expect(q.goes).toBe("Nothing is ordered at T7 + T8 + table 12 yet. Its 2 guests and its table go onto #0142.");
    expect(q.printed).toBe("A bill was printed for T7 + T8 + table 12. Take it back.");
    // A party that moved since the floor's row was read is named from its order.
    const moved = order({ number: 143, covers: 2, table_id: 8 });
    expect(joinQuestion(ask, bill, moved, names).title).toBe("Join T8's order to T4's bill?");
    // Until the order is read, only the table tapped is known.
    expect(joinQuestion(ask, bill, undefined, names).title).toBe("Join T7's order to T4's bill?");
  });

  it("asks nothing it has not read: no sentence, and no way to agree, until the order that goes is read", () => {
    const q = joinQuestion(ask, undefined, undefined);
    expect(q.goes).toBeNull();
    expect(q.title).toBe("Join T7's order to T4's bill?");
  });
});

describe("joinRefusal", () => {
  const refused = (code: string, status = 409) =>
    new ApiError(code as never, "the order that was to join: projecting order.joined_into at seq 9", status, null);
  const cases: [string, string, boolean][] = [
    ["join_paid", "Something is paid on T7's bill. Finish it on its own, or take the payment back first.", false],
    ["join_discount", "T7's order has a discount. Take it off, join, and give it again on the one bill.", false],
    ["join_buyer", "T7's bill is to a named buyer. Take the buyer off first, or bill it on its own.", false],
    ["join_taxes", "These two orders were opened under different tax settings. Bill each on its own.", false],
    ["join_paying", "A guest at T7 is paying online. Wait for it to finish, or ask them to choose another way to pay.", false],
    ["join_said_paid", "A guest at T7 says they have paid. Answer that first.", false],
    ["join_order_held", "T7's order is put aside. Bring it back first.", false],
    ["join_order_invoiced", "T7's bill is invoiced. Finish it on its own.", false],
    ["join_order_closed", "T7's order is not there to join any more. Look at the floor again.", true],
    ["join_order_joined", "T7's order is not there to join any more. Look at the floor again.", true],
    ["join_order_not_found", "T7's order is not there to join any more. Look at the floor again.", true],
    ["join_order_no_table", "T7's order is not there to join any more. Look at the floor again.", true],
    ["order_held", "T4's order is put aside. Bring it back first.", false],
    ["order_invoiced", "T4's bill is invoiced: nothing more goes onto it.", false],
    ["order_closed", "T4's bill is not there any more. Look at the floor again.", true],
    ["order_joined", "T4's bill is not there any more. Look at the floor again.", true],
    ["order_not_found", "T4's bill is not there any more. Look at the floor again.", true],
  ];
  it.each(cases)("%s names the table it is about", (code, text, stale) => {
    expect(joinRefusal(refused(code), "T7", "T4")).toEqual({ text, stale });
  });

  it("says anything else as the till says every refusal, never in the server's words", () => {
    expect(joinRefusal(refused("no_open_shift"), "T7", "T4")).toEqual({
      text: "The shift isn't open. Someone who can open it needs to count the drawer first.",
      stale: false,
    });
    expect(joinRefusal(new ApiError("network", "Failed to fetch"), "T7", "T4").text).toBe("Not sent: the server can't be reached.");
    expect(joinRefusal(refused("some_new_code"), "T7", "T4").text).not.toMatch(/projecting|seq 9/);
  });
});

describe("joinUnread", () => {
  it("says the order could not be read, by its table, and what to do", () => {
    expect(joinUnread("T7")).toBe("T7's order could not be read. Try again, or look at the floor again.");
  });
});
