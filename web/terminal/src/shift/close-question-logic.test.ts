import { describe, expect, it } from "vitest";
import { closeQuestion, partLines, placeOf, placesText } from "./close-question-logic";

const names = new Map([
  [3, "T3"],
  [4, "T4"],
  [5, "T5"],
  [7, "T7"],
  [8, "T8"],
  [9, "T9"],
  [10, "T10"],
]);
// T3 is joined to T4's party; T9 to T8's.
const floor = [{ id: 3, joined_to: 4 }, { id: 4 }, { id: 5 }, { id: 7 }, { id: 8 }, { id: 9, joined_to: 8 }];

describe("the close's last question (ADR-662, ET-18)", () => {
  it("names a party by its table and the tables joined to it", () => {
    expect(placeOf({ table_id: 4 }, floor, names)).toBe("T4 + T3");
    expect(placeOf({ table_id: 7 }, floor, names)).toBe("T7");
    expect(placeOf({ pickup_code: "K7" }, floor, names)).toBe("K7");
    expect(placeOf({}, floor, names)).toBeNull();
    // A table the floor does not know still has a name.
    expect(placeOf({ table_id: 12 }, floor, names)).toBe("Table 12");
  });

  it("names the places, then counts the rest and the counter", () => {
    expect(placesText([{ table_id: 4 }, { table_id: 7 }, {}], floor, names)).toBe("T4 + T3, T7 and 1 at the counter");
    const many = [4, 5, 7, 8, 10].map((table_id) => ({ table_id }));
    expect(placesText(many, floor, names)).toBe("T4 + T3, T5, T7, T8 + T9 and 1 more");
  });

  it("asks about what is open, and what is paid and not closed, apart", () => {
    const q = closeQuestion(
      [
        { status: "open", table_id: 4 },
        { status: "open" },
        { status: "paid", table_id: 5 },
        { status: "paid", table_id: 7, closed_at: "2026-11-18T10:00:00Z" },
        { status: "joined", table_id: 8 },
        { status: "voided", table_id: 10 },
      ],
      floor,
      names,
    );
    expect(q.open).toBe("Still open: T4 + T3 and 1 at the counter. They carry into the next shift.");
    expect(q.paid).toBe("Paid and not yet closed: T5. It carries over too: close it on Tables when the guests leave.");
    expect(q.then).toMatch(/^The Z-report is issued now/);
  });

  it("says one carries, and asks still where nothing is open", () => {
    expect(closeQuestion([{ status: "open", table_id: 7 }], floor, names).open).toBe("Still open: T7. It carries into the next shift.");
    const none = closeQuestion([{ status: "paid", table_id: 7, closed_at: "2026-11-18T10:00:00Z" }], floor, names);
    expect(none.open).toBeNull();
    expect(none.paid).toBeNull();
    expect(none.then).toBe("The Z-report is issued now, and nothing more goes through the till until a shift is opened.");
  });
});

describe("how the expected figure was reached (ADR-662)", () => {
  const m = (minor: number) => ({ minor, currency: "INR" });
  it("lists the float, then each part that moved the drawer, with its sign", () => {
    const lines = partLines({ float: m(200000), cash_in: m(0), cash_out: m(12050), taken: m(80000), handed_back: m(15000) });
    expect(lines.map((l) => `${l.sign}${l.label} ${l.amount.minor}`)).toEqual([
      "Opening float 200000",
      "−Cash out 12050",
      "+Cash taken for bills and tips 80000",
      "−Handed back: voids and refunds 15000",
    ]);
  });
  it("lists nothing where the server gave no parts", () => {
    expect(partLines(undefined)).toEqual([]);
  });
});
