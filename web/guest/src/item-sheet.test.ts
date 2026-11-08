import { describe, expect, it } from "vitest";
import { deltaText, holdsChoices } from "./ItemSheet";

describe("deltaText", () => {
  it.each([
    [0, ""],
    [4000, "+₹40.00"],
    [50, "+₹0.50"],
    [-1000, "−₹10.00"],
  ])("writes a choice costing %d as %s", (minor, want) => {
    expect(deltaText({ minor, currency: "INR" })).toBe(want);
  });
});

describe("holdsChoices (GST-31)", () => {
  const start = new Map([
    [1, [10]],
    [2, []],
  ]);
  it("lets a dish only looked at close on a tap above it", () => {
    expect(holdsChoices(start, new Map(start), 1)).toBe(false);
  });
  it("holds a choice made, one taken away, one added, and a count", () => {
    expect(holdsChoices(start, new Map([...start, [1, [11]]]), 1)).toBe(true);
    expect(holdsChoices(start, new Map([...start, [1, []]]), 1)).toBe(true);
    expect(holdsChoices(start, new Map([...start, [2, [20]]]), 1)).toBe(true);
    expect(holdsChoices(start, new Map(start), 2)).toBe(true);
  });
  it("does not hold a choice put back as it was", () => {
    expect(holdsChoices(start, new Map([...start, [2, []]]), 1)).toBe(false);
  });
});
