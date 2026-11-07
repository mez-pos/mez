import { describe, expect, it } from "vitest";
import css from "../tokens.css?raw";
import { barSteps, fitBar, folded, spare, stepsTaken, type Fittable } from "./bar-fit";

/** A bar `width` wide whose contents take `needs[n]` with n steps taken. */
function bar(width: number, needs: readonly number[]): Fittable & { width: number; needs: number[] } {
  const self = {
    dataset: {} as DOMStringMap,
    width,
    needs: [...needs],
    need: () => self.needs[stepsTaken(self)] ?? 0,
  };
  return self;
}

// The contents at each step, fullest first: one width per step and one more for none taken.
const steps = (...widths: number[]) => {
  expect(widths).toHaveLength(barSteps.length + 1);
  return widths;
};
const needs = steps(1200, 1130, 1100, 1060, 1010, 965, 830, 760, 620, 530);

describe("fitBar", () => {
  it.each([
    ["everything fits", 1366, 0],
    ["the wordmark gives way first", 1150, 1],
    ["a width a step fits exactly", 965, 5],
    ["a tablet held upright", 800, 7],
    ["the last step taken", 530, 9],
    ["nothing fits: every step is taken", 400, 9],
  ])("%s", (_, width, taken) => {
    const b = bar(width, needs);
    expect(fitBar(b)).toBe(taken);
    expect(b.dataset.fit).toBe(barSteps.slice(0, taken).join(" "));
  });

  it("names the steps taken, in order", () => {
    const b = bar(1100, needs);
    fitBar(b);
    expect(b.dataset.fit).toBe("logo icons");
    expect(stepsTaken(b)).toBe(2);
  });

  it("takes a step back only with room to spare", () => {
    const b = bar(830, needs);
    expect(fitBar(b)).toBe(6);
    // Step 5 would just fit: kept at 6, so a word a few pixels wider never flips it back.
    b.width = 965 + spare - 1;
    expect(fitBar(b)).toBe(6);
    b.width = 965 + spare;
    expect(fitBar(b)).toBe(5);
  });

  it("gives back every step once the room is there", () => {
    const b = bar(530, needs);
    expect(fitBar(b)).toBe(9);
    b.width = 1366;
    expect(fitBar(b)).toBe(0);
    expect(b.dataset.fit).toBe("");
  });

  it("steps down at once when its words grow", () => {
    const b = bar(1024, steps(990, 920, 920, 880, 850, 820, 700, 640, 600, 560));
    expect(fitBar(b)).toBe(0);
    // A guest asks, and a print fails: two pills.
    b.needs = [1300, 1230, 1230, 1150, 1090, 1050, 1010, 940, 900, 850];
    expect(fitBar(b)).toBe(6);
  });

  it("never flickers on a countdown at the edge", () => {
    // With the detail shown the bar is 797 or 805 as its digits change; 800 wide.
    const b = bar(800, steps(870, 805, 805, 760, 730, 700, 650, 600, 560, 520));
    expect(fitBar(b)).toBe(3);
    for (const shown of [797, 805, 797, 805]) {
      b.needs[2] = shown;
      expect(fitBar(b)).toBe(3);
    }
  });

  it("reads a fit it does not know as every step", () => {
    const b = bar(1366, needs);
    b.dataset.fit = "a b c d e f g h i j";
    expect(fitBar(b)).toBe(0);
  });
});

describe("the steps", () => {
  it("give way least needed first, the way to reconnect last", () => {
    expect(barSteps[0]).toBe("logo");
    expect(barSteps.at(-1)).toBe("retry");
    expect(new Set(barSteps).size).toBe(barSteps.length);
  });

  it.each(barSteps)("%s answers to its own step", (step) => {
    for (const cls of folded[step].split(" ")) expect(cls).toMatch(new RegExp(`^fit-${step}:`));
  });

  it("each has its variant in tokens.css, and no variant is left over", () => {
    const variants = [...css.matchAll(/@custom-variant fit-([a-z]+) \(&:where\(\[data-fit~="([a-z]+)"\] \*\)\);/g)];
    expect(variants.map((m) => m[1])).toEqual([...barSteps]);
    for (const [, name, step] of variants) expect(step).toBe(name);
  });
});
