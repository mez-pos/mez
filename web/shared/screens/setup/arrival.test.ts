import { describe, expect, it } from "vitest";
import { arrivalHeading, arrives, firstShown } from "./use-step-arrival";

/** The keys a frame is drawn with in turn, and which drawings are arrivals: the hook's own decision, step by step. */
function arrivals(onMount: boolean, keys: readonly (string | null)[]): boolean[] {
  let shown = firstShown(keys[0] ?? null, onMount);
  return keys.map((key) => {
    const now = arrives(shown, key);
    shown = key;
    return now;
  });
}

describe("an arrival (SET-3, SET-40, SET-43)", () => {
  it("in a step frame, is each change of step and never its first drawing, as before", () => {
    // The wizard opened at step one, Continue to two, the same drawn again, back to one.
    expect(arrivals(false, ["s#0", "s#1", "s#1", "s#0"])).toEqual([false, true, false, true]);
  });

  it("in a step frame, is Create's notice beginning and where it stops, drawn on the same frame", () => {
    expect(arrivals(false, ["s#2", "create", "create:retry", "create:retry"])).toEqual([false, true, true, false]);
  });

  it("in a frame that is an arrival of its own, is its first drawing, once (React's second run included)", () => {
    expect(arrivals(true, ["taken", "taken", "taken"])).toEqual([true, false, false]);
    expect(arrivals(true, ["taken:lost"])).toEqual([true]);
  });

  it("is never a frame with no key: a notice with no arrival is not one", () => {
    expect(arrivals(false, [null, null])).toEqual([false, false]);
    expect(arrivals(true, [null])).toEqual([false]);
  });

  it("focuses the card's first h1 or h2", () => {
    expect(arrivalHeading).toBe("h1, h2");
  });
});

// How it is wired, from the sources: the tests have no page to draw on, and what it does on one is walked (Task 73).
const sources = import.meta.glob(["./SetupFrame.tsx", "./SetupWizard.tsx"], { query: "?raw", import: "default", eager: true }) as Record<string, string>;
const source = (name: string): string => {
  const hit = Object.entries(sources).find(([file]) => file.endsWith(`/${name}`));
  if (!hit) throw new Error(`arrival.test: no source ${name}`);
  return hit[1];
};

describe("an arrival's wiring", () => {
  it("is a frame's first drawing where the frame is given an arrival", () => {
    expect(source("SetupFrame.tsx")).toContain("arrival !== undefined");
  });

  it("finds the card's own heading: the welcome's h1 is above the card, not in it", () => {
    const frame = source("SetupFrame.tsx");
    expect(frame.indexOf("<h1")).toBeGreaterThan(-1);
    expect(frame.indexOf("<h1")).toBeLessThan(frame.indexOf("ref={card}"));
  });

  it("is Already set up's, an arrival of its own whose words are said", () => {
    const wizard = source("SetupWizard.tsx");
    const already = wizard.slice(wizard.indexOf("function AlreadySetUp("), wizard.indexOf("interface NoticeProps"));
    expect(already).toContain('arrival={lost ? "taken:lost" : "taken"}');
    expect(already).toMatch(/<Notice top alert /);
  });
});
