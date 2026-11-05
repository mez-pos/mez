import { describe, expect, it } from "vitest";
import type { Group, StockItem } from "../../../shared/api-types";
import { axisTicks, axisTop, change, changeText, hourLabel, lowRows, lowStockEmpty, topItems } from "./dashboard-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });

function group(key: string, name: string, qty: number, total: number): Group {
  const z = inr(0);
  return { key, name, qty, gross: z, discounts: z, net: z, tax: z, total: inr(total) };
}

describe("change", () => {
  const tests: { name: string; today: number; yesterday: number; want: ReturnType<typeof change>; text: string }[] = [
    { name: "more than yesterday", today: 112, yesterday: 100, want: { direction: "up", percent: 12 }, text: "Up 12% on all of yesterday" },
    { name: "less than yesterday", today: 75, yesterday: 100, want: { direction: "down", percent: 25 }, text: "Down 25% on all of yesterday" },
    { name: "the same", today: 100, yesterday: 100, want: { direction: "same", percent: 0 }, text: "Same as all of yesterday" },
    { name: "a change too small to show", today: 1001, yesterday: 1000, want: { direction: "same", percent: 0 }, text: "Same as all of yesterday" },
    { name: "nothing yet today", today: 0, yesterday: 100, want: { direction: "down", percent: 100 }, text: "Down 100% on all of yesterday" },
    { name: "nothing yesterday", today: 100, yesterday: 0, want: null, text: "Nothing before to compare" },
    { name: "more than double", today: 350, yesterday: 100, want: { direction: "up", percent: 250 }, text: "Up 250% on all of yesterday" },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      const got = change(tt.today, tt.yesterday);
      expect(got).toEqual(tt.want);
      expect(changeText(got)).toBe(tt.text);
    });
  }
  it("names what a range is compared with", () => {
    expect(changeText({ direction: "down", percent: 4 }, "the 7 days before")).toBe("Down 4% on the 7 days before");
    expect(changeText({ direction: "same", percent: 0 }, "the day before")).toBe("Same as the day before");
  });
});

describe("topItems", () => {
  const items = [
    group("1", "Masala chai", 12, 36000),
    group("2", "Butter chicken", 12, 420000),
    group("3", "Naan", 30, 150000),
    group("4", "Comped water", 0, 0),
  ];

  it("orders by how many sold, then by what they took", () => {
    expect(topItems(items, 5).map((g) => g.name)).toEqual(["Naan", "Butter chicken", "Masala chai"]);
  });
  it("keeps to its limit and leaves the server's rows alone", () => {
    expect(topItems(items, 2).map((g) => g.name)).toEqual(["Naan", "Butter chicken"]);
    expect(items[0]?.name).toBe("Masala chai");
  });
});

describe("axisTop", () => {
  const tests: { name: string; max: number; currency: string; want: number }[] = [
    { name: "nothing sold", max: 0, currency: "INR", want: 400 },
    { name: "3,400 rupees reaches 4,000", max: 340_000, currency: "INR", want: 400_000 },
    { name: "exactly on a step", max: 400_000, currency: "INR", want: 400_000 },
    { name: "just over a step", max: 400_001, currency: "INR", want: 800_000 },
    { name: "8,100 rupees reaches 10,000", max: 810_000, currency: "INR", want: 1_000_000 },
    { name: "a small sale", max: 550, currency: "INR", want: 800 },
    { name: "a currency with no minor unit", max: 3400, currency: "JPY", want: 4000 },
  ];
  for (const tt of tests) {
    it(tt.name, () => expect(axisTop(tt.max, tt.currency)).toBe(tt.want));
  }
  it("gives five ticks down to nothing", () => {
    expect(axisTicks(400_000)).toEqual([400_000, 300_000, 200_000, 100_000, 0]);
  });
});

describe("hourLabel", () => {
  const tests: [number, string][] = [
    [0, "12 AM"],
    [8, "8 AM"],
    [12, "12 PM"],
    [13, "1 PM"],
    [23, "11 PM"],
  ];
  for (const [hour, want] of tests) {
    it(`${hour} is ${want}`, () => expect(hourLabel(hour)).toBe(want));
  }
});

describe("lowRows", () => {
  const item = (id: number, on_hand: number, over: Partial<StockItem> = {}): StockItem => ({
    id,
    name: `Item ${id}`,
    unit: "g",
    low_level: 1000,
    active: true,
    on_hand,
    count_at_close: false,
    low: true,
    cost: inr(0),
    ...over,
  });

  it("puts what has run out first and keeps the rest in the server's order", () => {
    const got = lowRows([item(1, 500), item(2, 0), item(3, 200), item(4, -50)], 5);
    expect(got.rows.map((r) => [r.item.id, r.level])).toEqual([
      [2, "out"],
      [4, "out"],
      [1, "low"],
      [3, "low"],
    ]);
  });
  it("lists what has run out even with no low level set", () => {
    expect(lowRows([item(1, 0, { low: false, low_level: 0 })], 5).rows.map((r) => r.level)).toEqual(["out"]);
  });
  it("leaves out what is not low and what is retired", () => {
    expect(lowRows([item(1, 5000, { low: false }), item(2, 0, { active: false })], 5).rows).toEqual([]);
  });
  it("says how many it had no room for", () => {
    const got = lowRows([item(1, 1), item(2, 1), item(3, 1)], 2);
    expect(got.rows).toHaveLength(2);
    expect(got.more).toBe(1);
  });
});

describe("lowStockEmpty", () => {
  const item = (active: boolean): StockItem => ({
    id: 1,
    name: "Beans",
    unit: "g",
    low_level: 1000,
    active,
    on_hand: 5000,
    count_at_close: false,
    low: false,
    cost: inr(0),
  });

  it("says nothing is tracked where nothing is, never that nothing is low (BO-10)", () => {
    expect(lowStockEmpty([])).toBe("No ingredients tracked.");
    expect(lowStockEmpty([item(false)])).toBe("No ingredients tracked.");
  });
  it("says nothing is low where something is tracked and nothing is", () => {
    expect(lowStockEmpty([item(true)])).toBe("Nothing is low.");
  });
});
