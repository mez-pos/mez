import { describe, expect, it } from "vitest";
import type { Group } from "../../../shared/api-types";
import { axisTicks, axisTop, change, changeText, hourLabel, topItems } from "./dashboard-logic";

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
