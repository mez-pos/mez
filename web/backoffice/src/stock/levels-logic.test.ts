import { describe, expect, it } from "vitest";
import type { StockItem } from "../../../shared/api-types";
import { isShort, levelOf, levelPercent, lowAtText, reorderRows, retiredCount, summary, summaryText, tableRows } from "./levels-logic";

const item = (name: string, on_hand: number, low_level: number, over: Partial<StockItem> = {}): StockItem => ({
  id: name.length,
  name,
  unit: "g",
  low_level,
  active: true,
  on_hand,
  // As the server says it: at or under a level that is set.
  low: low_level > 0 && on_hand <= low_level,
  count_at_close: false,
  cost: { minor: 0, currency: "INR" },
  sold_out_at_zero: false,
  none_left: on_hand <= 0,
  ...over,
});

describe("lowAtText", () => {
  it("says the low level in the ingredient's unit", () => {
    expect(lowAtText(item("Milk", 0, 2_000_000, { unit: "ml" }))).toBe("Low at 2,000 ml");
    expect(lowAtText(item("Eggs", 0, 12_000, { unit: "each" }))).toBe("Low at 12 each");
  });
  it("says when none is set", () => {
    expect(lowAtText(item("Salt", 500, 0))).toBe("No low level set");
  });
});

describe("levelOf", () => {
  const tests: { name: string; item: StockItem; want: string }[] = [
    { name: "well above its level", item: item("Beans", 5000, 1000), want: "ok" },
    { name: "at its level", item: item("Milk", 1000, 1000), want: "low" },
    { name: "under its level with some left", item: item("Milk", 200, 1000), want: "low" },
    { name: "none left", item: item("Fries", 0, 500), want: "out" },
    { name: "none left and no level set", item: item("Napkins", 0, 0), want: "out" },
    // More sold than the ledger was told came in: not an empty shelf, a ledger to count (EB-17).
    { name: "sold below nothing", item: item("Syrup", -50, 0), want: "below" },
    { name: "below nothing with a level", item: item("Milk", -1, 1000), want: "below" },
    { name: "some left and no level set", item: item("Salt", 10, 0), want: "ok" },
  ];
  for (const tt of tests) {
    it(tt.name, () => expect(levelOf(tt.item)).toBe(tt.want));
  }
});

describe("levelPercent", () => {
  const tests: { name: string; on_hand: number; low_level: number; want: number | null }[] = [
    { name: "three times its level is full", on_hand: 3000, low_level: 1000, want: 100 },
    { name: "more than that is still full", on_hand: 9000, low_level: 1000, want: 100 },
    { name: "at its level is a third", on_hand: 1000, low_level: 1000, want: 33 },
    { name: "half its level", on_hand: 500, low_level: 1000, want: 17 },
    { name: "a little left can still be seen", on_hand: 1, low_level: 1000, want: 2 },
    { name: "none left", on_hand: 0, low_level: 1000, want: 0 },
    { name: "below nothing", on_hand: -5, low_level: 1000, want: 0 },
    { name: "no level set", on_hand: 500, low_level: 0, want: null },
  ];
  for (const tt of tests) {
    it(tt.name, () => expect(levelPercent({ on_hand: tt.on_hand, low_level: tt.low_level })).toBe(tt.want));
  }
});

describe("the line under the title", () => {
  const items = [item("Beans", 5000, 1000), item("Milk", 500, 1000), item("Fries", 0, 500), item("Old syrup", 0, 100, { active: false })];

  it("counts the active ingredients, the low and the out", () => {
    expect(summary(items)).toEqual({ tracked: 3, low: 1, out: 1, below: 0 });
    expect(summaryText(summary(items))).toBe("3 tracked ingredients · 1 low · 1 out of stock");
  });
  it("counts what is below zero as out, and says how many of those are", () => {
    const short = [...items, item("Syrup", -50, 0), item("Cream", -1, 500)];
    expect(summary(short)).toEqual({ tracked: 5, low: 1, out: 3, below: 2 });
    expect(summaryText(summary(short))).toBe("5 tracked ingredients · 1 low · 3 out of stock, 2 below zero");
  });
  it("counts a retired ingredient nowhere, however little it has", () => {
    const retired = [item("Old syrup", -900, 100, { active: false }), item("Old milk", 50, 100, { active: false })];
    expect(summary(retired)).toEqual({ tracked: 0, low: 0, out: 0, below: 0 });
  });
  it("words one ingredient and none", () => {
    expect(summaryText({ tracked: 1, low: 0, out: 0, below: 0 })).toBe("1 tracked ingredient · 0 low · 0 out of stock");
    // With none it says so; what to add, and the button, are in the empty card under it (BO-15).
    expect(summaryText({ tracked: 0, low: 0, out: 0, below: 0 })).toBe("No ingredients yet.");
    expect(summaryText(summary([]))).toBe("No ingredients yet.");
  });
});

describe("isShort", () => {
  it("is what the line counts as low or out: active, and at or under its level or with none left", () => {
    expect([item("Milk", 500, 1000), item("Fries", 0, 0), item("Syrup", -50, 0)].every(isShort)).toBe(true);
    expect([item("Beans", 5000, 1000), item("Salt", 10, 0), item("Old", 0, 100, { active: false })].some(isShort)).toBe(false);
  });
});

describe("reorderRows", () => {
  it("lists what has none left first, then what is low, each in the server's order, and nothing retired or well stocked", () => {
    const items = [
      item("Beans", 5000, 1000),
      item("Cream", 200, 500),
      item("Fries", 0, 500),
      item("Milk", 500, 1000),
      item("Old syrup", 0, 100, { active: false }),
      item("Syrup", -50, 0),
    ];
    expect(reorderRows(items).map((i) => i.name)).toEqual(["Fries", "Syrup", "Cream", "Milk"]);
    expect(reorderRows([item("Beans", 5000, 1000)])).toEqual([]);
  });
});

describe("tableRows", () => {
  const items = [item("Beans", 5000, 1000), item("Old syrup", 0, 100, { active: false }), item("Milk", 500, 1000)];

  it("leaves the retired out unless asked, and puts them last when it is", () => {
    expect(tableRows(items, false).map((i) => i.name)).toEqual(["Beans", "Milk"]);
    expect(tableRows(items, true).map((i) => i.name)).toEqual(["Beans", "Milk", "Old syrup"]);
    expect(retiredCount(items)).toBe(1);
  });
});
