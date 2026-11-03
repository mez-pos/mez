import { describe, expect, it } from "vitest";
import { countdownRuns, fastCash, receiptChoice, secondsLeft, type CountdownInputs } from "./paid-logic";

describe("secondsLeft", () => {
  it("counts whole seconds down to nothing", () => {
    expect(secondsLeft(0, 0, 8)).toBe(8);
    expect(secondsLeft(0, 100, 8)).toBe(8);
    expect(secondsLeft(0, 1000, 8)).toBe(7);
    expect(secondsLeft(0, 7_999, 8)).toBe(1);
    expect(secondsLeft(0, 8_000, 8)).toBe(0);
    expect(secondsLeft(0, 60_000, 8)).toBe(0);
  });
});

describe("countdownRuns", () => {
  const base: CountdownInputs = { seconds: 8, invoiced: true, busy: false, failed: false, unsent: false, stopped: false };
  const cases: [string, Partial<CountdownInputs>, boolean][] = [
    ["a paid, invoiced bill counts down", {}, true],
    ["off in the venue's settings", { seconds: 0 }, false],
    ["not invoiced yet", { invoiced: false }, false],
    ["while closing", { busy: true }, false],
    ["after a failure, which needs reading", { failed: true }, false],
    ["with a table's lines unsent, whose warning needs reading", { unsent: true }, false],
    ["once anything was tapped", { stopped: true }, false],
  ];
  it.each(cases)("%s", (_name, change, want) => {
    expect(countdownRuns({ ...base, ...change })).toBe(want);
  });
});

describe("receiptChoice", () => {
  it("says printed, ask, or nothing yet", () => {
    expect(receiptChoice({ receipt_printed: true })).toBe("printed");
    expect(receiptChoice({ receipt_printed: false })).toBe("ask");
    expect(receiptChoice(undefined)).toBeNull();
  });
});

describe("fastCash", () => {
  const on = { on: true, cash: true, tip: 0, blocked: false };
  it("pays exact cash in one tap only when it is on, cash, with no tip and nothing in the way", () => {
    expect(fastCash(on)).toBe(true);
    expect(fastCash({ ...on, on: false })).toBe(false);
    expect(fastCash({ ...on, cash: false })).toBe(false);
    expect(fastCash({ ...on, tip: 5_000 })).toBe(false);
    expect(fastCash({ ...on, blocked: true })).toBe(false);
  });
});
