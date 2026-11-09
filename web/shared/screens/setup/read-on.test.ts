import { describe, expect, it } from "vitest";
import { SEEN_SLACK_PX, firstUnseen, seenAfterTaking } from "./read-on";

describe("firstUnseen (SET-18)", () => {
  it.each([
    ["every field shown", [120, 240, 360], 400, null],
    ["the taxes step at 1366x768: Menu prices under the row", [180, 300, 520, 610], 480, 2],
    ["a field whose foot is just shown", [120, 240], 240, null],
    ["a field within the slack of shown", [120, 240 + SEEN_SLACK_PX], 240, null],
    ["a field just past the slack", [120, 240 + SEEN_SLACK_PX + 1], 240, 1],
    ["the first unseen in page order, not the lowest", [120, 500, 420], 300, 1],
    ["no fields", [], 0, null],
  ])("%s", (_name, feet, seenTo, at) => {
    expect(firstUnseen(feet, seenTo)).toBe(at);
  });

  it("never holds Continue for a field it cannot measure", () => {
    expect(firstUnseen([120, Number.NaN, 200], 300)).toBeNull();
    expect(firstUnseen([120, 900], Number.NaN)).toBeNull();
    expect(firstUnseen([120, Number.POSITIVE_INFINITY], 300)).toBeNull();
  });
});

describe("seenAfterTaking", () => {
  it("counts the field taken to as shown, so the next Continue moves on", () => {
    const feet = [180, 300, 520, 610];
    let seenTo = 480;
    const taken: number[] = [];
    for (let at = firstUnseen(feet, seenTo); at !== null; at = firstUnseen(feet, seenTo)) {
      taken.push(at);
      seenTo = seenAfterTaking(seenTo, feet[at] ?? Number.NaN);
    }
    expect(taken).toEqual([2, 3]);
  });

  it("never goes back up the page, and ignores a foot it cannot measure", () => {
    expect(seenAfterTaking(500, 300)).toBe(500);
    expect(seenAfterTaking(500, Number.NaN)).toBe(500);
    expect(seenAfterTaking(500, Number.POSITIVE_INFINITY)).toBe(500);
  });
});
