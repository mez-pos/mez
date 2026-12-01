import { describe, expect, it } from "vitest";
import { startingCovers } from "../floor/floor-logic";
import {
  ARMED_MS,
  arrived,
  choicesOf,
  acceptBody,
  billOptions,
  coversToAsk,
  dishCount,
  dishesText,
  gatewayName,
  methodWord,
  owesOtherwise,
  pillLabel,
  placeAtTable,
  joinableBillText,
  requestHeading,
  saidAgo,
  touchesPaidNotice,
  waited,
  wantingTables,
} from "./request-logic";

const ids = (...list: string[]) => list.map((id) => ({ id }));

describe("arrived", () => {
  it("tells a terminal that has not looked yet of everything waiting", () => {
    expect(arrived(null, ids("a", "b"))).toEqual(["a", "b"]);
  });
  it("names only what was not there at the last look", () => {
    expect(arrived(new Set(["a"]), ids("a", "b", "c"))).toEqual(["b", "c"]);
  });
  it("says nothing when nothing is new, or one was answered", () => {
    expect(arrived(new Set(["a", "b"]), ids("a", "b"))).toEqual([]);
    expect(arrived(new Set(["a", "b"]), ids("b"))).toEqual([]);
    expect(arrived(new Set(), [])).toEqual([]);
  });
});

describe("wantingTables", () => {
  it("is each table once, however many phones asked", () => {
    const tables = wantingTables([{ table_id: 4 }, { table_id: 4 }, { table_id: 7 }]);
    expect([...tables].sort()).toEqual([4, 7]);
    expect(wantingTables([]).size).toBe(0);
  });
});

describe("pillLabel", () => {
  it("agrees with the count", () => {
    expect(pillLabel(1)).toBe("table request");
    expect(pillLabel(2)).toBe("table requests");
    expect(pillLabel(0, 1)).toBe("table says paid");
    expect(pillLabel(0, 3)).toBe("tables say paid");
    expect(pillLabel(2, 1)).toBe("from tables");
    expect(pillLabel(0, 0, 1)).toBe("payment to sort out");
    expect(pillLabel(0, 0, 2)).toBe("payments to sort out");
    expect(pillLabel(1, 0, 1)).toBe("from tables");
    expect(pillLabel(0, 2, 1)).toBe("from tables");
  });
});

describe("waited", () => {
  const at = "2026-10-06T10:00:00Z";
  const after = (minutes: number, seconds = 0) => Date.parse(at) + minutes * 60_000 + seconds * 1000;
  const cases: [string, number, string][] = [
    ["under a minute", after(0, 59), "just now"],
    ["a minute", after(1), "1 min"],
    ["most of an hour", after(59, 59), "59 min"],
    ["an hour", after(60), "1 h"],
    ["an hour and some", after(65), "1 h 5 min"],
    ["a clock set behind the server's", after(-3), "just now"],
  ];
  it.each(cases)("%s", (_name, now, want) => {
    expect(waited(at, now)).toBe(want);
  });
  it("does not print a time it cannot read", () => {
    expect(waited("not a time", after(5))).toBe("just now");
  });
});

describe("choicesOf and dishCount", () => {
  it("joins the choices, and is empty with none", () => {
    expect(choicesOf({ choices: ["Oat", "Extra shot"] })).toBe("Oat, Extra shot");
    expect(choicesOf({ choices: [] })).toBe("");
  });
  it("counts every dish, not every line", () => {
    const line = { item_id: 1, name: "x", choices: [], total: { minor: 0, currency: "INR" } };
    expect(
      dishCount({
        lines: [
          { ...line, qty: 2 },
          { ...line, qty: 1 },
        ],
      }),
    ).toBe(3);
  });
  it("says before tax only where the venue adds it (TILL-18)", () => {
    expect(dishesText(3, true)).toBe("3 dishes, before tax");
    expect(dishesText(1, true)).toBe("1 dish, before tax");
    expect(dishesText(3, false)).toBe("3 dishes");
    expect(dishesText(1, false)).toBe("1 dish");
  });
});

describe("owesOtherwise", () => {
  const inr = (minor: number) => ({ minor, currency: "INR" });
  it("is false while the table owes what the guest said they paid", () => {
    expect(owesOtherwise({ amount: inr(54000), due: inr(54000) })).toBe(false);
  });
  it("is true once a round was added or part was recorded", () => {
    expect(owesOtherwise({ amount: inr(54000), due: inr(84000) })).toBe(true);
    expect(owesOtherwise({ amount: inr(54000), due: inr(20000) })).toBe(true);
  });
});

describe("saidAgo", () => {
  const at = "2026-10-06T10:00:00Z";
  it("reads as a sentence at any age", () => {
    expect(saidAgo(at, Date.parse(at) + 20_000)).toBe("Said just now");
    expect(saidAgo(at, Date.parse(at) + 4 * 60_000)).toBe("Said 4 min ago");
    expect(saidAgo(at, Date.parse(at) + 65 * 60_000)).toBe("Said 1 h 5 min ago");
  });
});

describe("methodWord and gatewayName", () => {
  it("words a method for staff", () => {
    expect(methodWord("upi")).toBe("UPI");
    expect(methodWord("card")).toBe("card");
    expect(methodWord("other")).toBe("online");
    expect(methodWord("")).toBe("online");
  });
  it("names a gateway as staff know it, and leaves one it does not know as it is", () => {
    expect(gatewayName("razorpay")).toBe("Razorpay");
    expect(gatewayName("test")).toBe("test");
  });
});

describe("requestHeading", () => {
  it("names the table for a table's first order", () => {
    expect(requestHeading({ table_name: "5" })).toEqual({ title: "Table 5", note: null, caution: false });
    expect(requestHeading({ table_name: "5", joins_open_ticket: false })).toEqual({ title: "Table 5", note: null, caution: false });
  });
  it("says a new phone asks to join a table that has a bill open", () => {
    const heading = requestHeading({ table_name: "5", joins_open_ticket: true });
    expect(heading.title).toBe("New phone at Table 5");
    expect(heading.note).toContain("join the table's open bill");
    expect(heading.caution).toBe(false);
  });
  // ADR-727 (RG-1): staff are told which bill, and an earlier day's plainly.
  const inr = (minor: number) => ({ minor, currency: "INR" });
  const monday = { order_id: "ord_MON", number: 60, trading_day: "2026-11-16", earlier_day: true, total: inr(239400), balance_due: inr(139400) };
  const today = { order_id: "ord_TUE", number: 3, trading_day: "2026-11-18", total: inr(84000), balance_due: inr(84000) };
  it("names today's bill it would join, by what is on it", () => {
    const heading = requestHeading({ table_name: "T4", joins_open_ticket: true, joins: [today] });
    expect(heading.note).toBe("Asks to join #0003, ₹840.00 so far. Join it if it is with that party.");
    expect(heading.caution).toBe(false);
    expect(requestHeading({ table_name: "T4", joins_open_ticket: true, joins: [{ ...today, total: inr(0), balance_due: inr(0) }] }).note).toBe(
      "Asks to join #0003, nothing on it yet. Join it if it is with that party.",
    );
  });
  it("says a bill left open on an earlier day, its day and what is owed, as a caution", () => {
    const heading = requestHeading({ table_name: "T8", joins_open_ticket: true, joins: [monday] });
    expect(heading.note).toBe(
      "Asks to join #0060, left open since 16 Nov: ₹2,394.00, ₹1,394.00 still owed. It is not today's bill: give a new bill unless it is that party's.",
    );
    expect(heading.caution).toBe(true);
  });
  it("names every bill open at the table, the oldest first, for staff to choose", () => {
    const heading = requestHeading({ table_name: "T8", joins_open_ticket: true, joins: [monday, today] });
    expect(heading.note).toBe(
      "Bills open here: #0060, left open since 16 Nov: ₹2,394.00, ₹1,394.00 still owed; #0003, ₹840.00 so far. Choose the party's bill, or a new one.",
    );
    expect(heading.caution).toBe(true);
  });
  // ADR-727, 2: staff answer which bill.
  const tables = [
    { id: 8, seats: 4 },
    { id: 9, seats: 2, joined_to: 5 },
  ];
  it("offers joining each bill and a new bill, a new bill first where every bill is an earlier day's", () => {
    const offered = billOptions({ table_id: 8, joins: [monday] }, tables);
    expect(offered?.options.map((o) => o.label)).toEqual(["Join #0060 (16 Nov)", "New bill"]);
    expect(offered?.initial).toBe("new");
  });
  it("chooses today's bill first where there is one", () => {
    const offered = billOptions({ table_id: 8, joins: [monday, today] }, tables);
    expect(offered?.options.map((o) => o.label)).toEqual(["Join #0060 (16 Nov)", "Join #0003", "New bill"]);
    expect(offered?.initial).toBe("join:ord_TUE");
  });
  it("offers no new bill at a table joined to a party's bill (ADR-578)", () => {
    const offered = billOptions({ table_id: 9, joins: [monday] }, tables);
    expect(offered?.options.map((o) => o.label)).toEqual(["Join #0060 (16 Nov)"]);
    expect(offered?.initial).toBe("join:ord_MON");
  });
  it("offers nothing where no bill is named: Accept answers as it always has", () => {
    expect(billOptions({ table_id: 8 }, tables)).toBeNull();
    expect(billOptions({ table_id: 8, joins: [] }, tables)).toBeNull();
  });
  it("sends the bill chosen, and the guests where the answer opens a bill", () => {
    expect(acceptBody({ kind: "join", order: "ord_MON" }, null)).toEqual({ order: "ord_MON" });
    expect(acceptBody({ kind: "new" }, 3)).toEqual({ new_bill: true, covers: 3 });
    expect(acceptBody(null, 2)).toEqual({ covers: 2 });
    expect(acceptBody(null, null)).toBeUndefined();
    // A join takes the party's own count: no guests sent; a new bill with none counted sends none.
    expect(acceptBody({ kind: "join", order: "ord_MON" }, 5)).toEqual({ order: "ord_MON" });
    expect(acceptBody({ kind: "new" }, null)).toEqual({ new_bill: true });
  });
  it("asks how many are sitting down for a new bill, not for a join", () => {
    expect(coversToAsk({ table_id: 8, joins_open_ticket: true }, tables)).toBeNull();
    expect(coversToAsk({ table_id: 8, joins_open_ticket: true }, tables, true)).toBe(startingCovers(4));
  });
  it("tells two bills of one number apart by an earlier one's day", () => {
    const monday3 = { ...monday, order_id: "ord_MON3", number: 3 };
    expect(billOptions({ table_id: 8, joins: [monday3, today] }, tables)?.options.map((o) => o.label)).toEqual([
      "Join #0003 (16 Nov)",
      "Join #0003",
      "New bill",
    ]);
    expect(billOptions({ table_id: 8, joins: [{ ...monday, number: 0, trading_day: "" }] }, tables)?.options[0]?.label).toBe(
      "Join the table's bill (an earlier day)",
    );
  });
  it("offers a new bill at a table the floor does not list", () => {
    expect(billOptions({ table_id: 99, joins: [today] }, tables)?.options.map((o) => o.label)).toEqual(["Join #0003", "New bill"]);
  });
  it("words a joined table's request without the new bill it cannot have", () => {
    expect(requestHeading({ table_name: "T9", joins_open_ticket: true, joins: [monday] }, undefined, false).note).toBe(
      "Asks to join #0060, left open since 16 Nov: ₹2,394.00, ₹1,394.00 still owed. It is not today's bill: join it only if it is that party's.",
    );
    expect(requestHeading({ table_name: "T9", joins_open_ticket: true, joins: [monday, today] }, undefined, false).note).toMatch(/Choose the party's bill\.$/);
  });
  it("names a bill from before numbers and trading days as the table's, from an earlier day", () => {
    const old = { ...monday, number: 0, trading_day: "" };
    expect(joinableBillText(old)).toBe("the table's bill, left open since an earlier day: ₹2,394.00, ₹1,394.00 still owed");
  });
  it("says an earlier day's bill paid and never closed is paid in full, not ₹0.00 owed", () => {
    expect(joinableBillText({ ...monday, balance_due: inr(0) })).toBe("#0060, left open since 16 Nov: ₹2,394.00, paid in full");
  });
  it("tells two phones' requests at one table apart by their place (ET-23)", () => {
    const requests = [
      { id: "rnd_A", table_id: 5 },
      { id: "rnd_B", table_id: 7 },
      { id: "rnd_C", table_id: 5 },
    ];
    expect(placeAtTable(requests, requests[0]!)).toEqual({ at: 1, count: 2 });
    expect(placeAtTable(requests, requests[2]!)).toEqual({ at: 2, count: 2 });
    expect(placeAtTable(requests, requests[1]!)).toEqual({ at: 1, count: 1 });
    expect(requestHeading({ table_name: "5" }, { at: 2, count: 2 }).title).toBe("Table 5, 2 of 2");
    expect(requestHeading({ table_name: "5", joins_open_ticket: true }, { at: 1, count: 2 }).title).toBe("New phone at Table 5, 1 of 2");
    expect(requestHeading({ table_name: "7" }, { at: 1, count: 1 }).title).toBe("Table 7");
  });
});

describe("touchesPaidNotice (ET-21)", () => {
  it("is whether an order that changed has a says-paid notice", () => {
    const paid = [{ order_id: "ord_A" }, { order_id: "ord_B" }];
    expect(touchesPaidNotice(paid, "ord_B")).toBe(true);
    expect(touchesPaidNotice(paid, "ord_C")).toBe(false);
    expect(touchesPaidNotice(undefined, "ord_A")).toBe(false);
  });
  it("leaves Decline armed long enough to read and press", () => {
    expect(ARMED_MS).toBeGreaterThanOrEqual(8_000);
  });
});

describe("coversToAsk", () => {
  const tables = [
    { id: 4, seats: 4 },
    { id: 9, seats: 20 },
  ];
  it("asks how many when the request opens the table, from its seats as Seat does (EC-11)", () => {
    expect(coversToAsk({ table_id: 4 }, tables)).toBe(4);
    expect(coversToAsk({ table_id: 9 }, tables)).toBe(12);
    expect(coversToAsk({ table_id: 7 }, tables)).toBe(2);
  });
  it("does not ask of a phone joining a ticket already open: its party is counted", () => {
    expect(coversToAsk({ table_id: 4, joins_open_ticket: true }, tables)).toBeNull();
  });
});
