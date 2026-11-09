import { describe, expect, it } from "vitest";
import { SEEN_SLACK_PX, firstUnseen, seenAfterTaking, shownKeys, type FieldAt } from "./read-on";

/** Fields named a, b, c... with these feet. */
const at = (...feet: number[]): FieldAt[] => feet.map((foot, i) => ({ key: String.fromCharCode(97 + i), foot }));

describe("firstUnseen (SET-18)", () => {
  it.each<[string, number[], number, number | null]>([
    ["every field shown", [120, 240, 360], 400, null],
    ["the taxes step at 1366x768: Menu prices under the row", [180, 300, 520, 610], 480, 2],
    ["a field whose foot is just shown", [120, 240], 240, null],
    ["a field within the slack of shown", [120, 240 + SEEN_SLACK_PX], 240, null],
    ["a field just past the slack", [120, 240 + SEEN_SLACK_PX + 1], 240, 1],
    ["the first unseen in page order, not the lowest", [120, 500, 420], 300, 1],
    ["no fields", [], 0, null],
  ])("%s", (_name, feet, seenTo, first) => {
    expect(firstUnseen(at(...feet), seenTo)).toBe(first);
  });

  it("never holds Continue for a field it cannot measure", () => {
    expect(firstUnseen(at(120, Number.NaN, 200), 300)).toBeNull();
    expect(firstUnseen(at(120, 900), Number.NaN)).toBeNull();
    expect(firstUnseen(at(120, Number.POSITIVE_INFINITY), 300)).toBeNull();
  });

  // A step gone back to is not read again: its fields are known by name (SET-28).
  it("passes over a field known from an earlier visit, and not a new one", () => {
    const fields = at(180, 300, 520, 610);
    expect(firstUnseen(fields, 240, new Set(["b", "c", "d"]))).toBeNull();
    expect(firstUnseen(fields, 240, new Set(["b", "c"]))).toBe(3);
    // The VAT number, where the GSTIN was: a name of its own, so it is read on to.
    const vat: FieldAt[] = [
      { key: "Tax", foot: 300 },
      { key: "VAT number", foot: 520 },
    ];
    expect(firstUnseen(vat, 400, new Set(["Tax", "GSTIN"]))).toBe(1);
  });

  it("knows a field with no name by where it is alone", () => {
    const unnamed: FieldAt[] = [{ key: "", foot: 520 }];
    expect(firstUnseen(unnamed, 400, new Set([""]))).toBe(0);
  });
});

describe("shownKeys", () => {
  it("names the fields shown by now, and none without a name", () => {
    const fields: FieldAt[] = [
      { key: "Venue name", foot: 200 },
      { key: "", foot: 220 },
      { key: "Currency", foot: 600 },
      { key: "Time zone", foot: Number.NaN },
    ];
    expect(shownKeys(fields, 400)).toEqual(["Venue name", "Time zone"]);
  });
});

describe("seenAfterTaking", () => {
  it("counts the field taken to as shown, so the next Continue moves on", () => {
    const fields = at(180, 300, 520, 610);
    let seenTo = 480;
    const taken: number[] = [];
    for (let i = firstUnseen(fields, seenTo); i !== null; i = firstUnseen(fields, seenTo)) {
      taken.push(i);
      seenTo = seenAfterTaking(seenTo, fields[i]?.foot ?? Number.NaN);
    }
    expect(taken).toEqual([2, 3]);
  });

  it("never goes back up the page, and ignores a foot it cannot measure", () => {
    expect(seenAfterTaking(500, 300)).toBe(500);
    expect(seenAfterTaking(500, Number.NaN)).toBe(500);
    expect(seenAfterTaking(500, Number.POSITIVE_INFINITY)).toBe(500);
  });
});
