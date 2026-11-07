import { describe, expect, it } from "vitest";
import { landingSteps, tableLabel } from "./Landing";

describe("landingSteps", () => {
  // Only what holds at every venue: a phone's first order waits for staff, and
  // the landing does not know whether the venue takes payment online.
  it("tells a table what happens, promising no way to pay", () => {
    expect(landingSteps(false)).toEqual([
      "Pick what you'd like from the menu.",
      "The staff check your first order, then the kitchen makes it.",
      "See the bill here any time, and pay when you're ready.",
    ]);
  });

  it("tells a guest ordering to collect that they pay first and are called", () => {
    expect(landingSteps(true)).toEqual([
      "Pick what you'd like from the menu.",
      "Pay for it here, on this phone.",
      "We call your code at the counter when it's ready.",
    ]);
  });
});

describe("tableLabel", () => {
  it.each([
    ["T4", "Table T4"],
    ["12", "Table 12"],
    ["Window", "Table Window"],
    ["Table 7", "Table 7"],
    ["table 7", "table 7"],
    ["Window table", "Window table"],
    ["Tablet corner", "Table Tablet corner"],
    ["", "To collect"],
  ])("calls a table named %s %s", (name, want) => {
    expect(tableLabel(name)).toBe(want);
  });
});
