import { describe, expect, it } from "vitest";
import { orderNumberText } from "./order-number";

describe("orderNumberText", () => {
  const cases: [string, number, string][] = [
    ["the day's first", 1, "#0001"],
    ["four figures", 142, "#0142"],
    ["past four figures it grows", 10_042, "#10042"],
    ["an order from before numbers", 0, ""],
    ["nonsense says nothing", -3, ""],
    ["nor a fraction", 1.5, ""],
  ];
  it.each(cases)("%s", (_name, n, want) => {
    expect(orderNumberText(n)).toBe(want);
  });
});
