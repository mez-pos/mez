import { describe, expect, it } from "vitest";
import {
  fastCashWords,
  nextOrderChoices,
  nextOrderLabel,
  nextOrderWords,
  photosWords,
  quickNoteProblem,
  quickNotesOf,
  receiptWords,
  tillChanged,
  tillFormFrom,
  tillProblem,
  toTillInput,
  type TillForm,
} from "./till-logic";

const after = { fastCash: false, receipt: "print" as const, nextOrder: 8 };
const form = (photos: boolean, notes: string[], more: Partial<TillForm> = {}): TillForm => ({ photos, notes, ...after, ...more });
const sent = { fast_cash: false, receipt: "print" as const, next_order_seconds: 8 };

describe("the till's settings as a form", () => {
  it("reads the photo switch and puts each note in its own box, the rest empty", () => {
    expect(tillFormFrom({ show_photos: true, quick_notes: ["No onion", "Jain"], ...sent })).toEqual(form(true, ["No onion", "Jain", "", ""]));
    expect(tillFormFrom({ show_photos: false, quick_notes: [], ...sent })).toEqual(form(false, ["", "", "", ""]));
    expect(tillFormFrom({ show_photos: false, quick_notes: ["a", "b", "c", "d", "e"], ...sent }).notes).toEqual(["a", "b", "c", "d"]);
  });
  it("sends the notes trimmed, in order, without the empty boxes", () => {
    expect(toTillInput(form(false, [" Jain ", "", "  ", "Less oil"]))).toEqual({ show_photos: false, quick_notes: ["Jain", "Less oil"], ...sent });
    expect(quickNotesOf(["", " ", "\t", ""])).toEqual([]);
  });
  it("sends an empty list, not nothing, when every box is empty, so the till shows no chips", () => {
    expect(toTillInput(form(true, ["", "", "", ""]))).toEqual({ show_photos: true, quick_notes: [], ...sent });
  });
  it("is changed when the switch or the notes as sent differ from what is saved", () => {
    const saved = form(false, ["No onion", "Jain", "", ""]);
    expect(tillChanged(form(true, ["No onion", "Jain", "", ""]), saved)).toBe(true);
    expect(tillChanged(form(false, ["No onion", "Jain", "Less oil", ""]), saved)).toBe(true);
    expect(tillChanged(form(false, ["Jain", "No onion", "", ""]), saved)).toBe(true);
    expect(tillChanged(form(false, ["No onion", "", "", ""]), saved)).toBe(true);
  });
  it("is not changed by spaces or by which box a note sits in", () => {
    const saved = form(false, ["No onion", "Jain", "", ""]);
    expect(tillChanged(form(false, [" No onion ", "Jain", "", ""]), saved)).toBe(false);
    expect(tillChanged(form(false, ["No onion", "", "Jain", ""]), saved)).toBe(false);
  });
});

describe("quickNoteProblem", () => {
  it("passes notes of up to 30 characters, counted as characters", () => {
    expect(quickNoteProblem(["x".repeat(30), "é".repeat(30), "", ""])).toBeNull();
    expect(quickNoteProblem(["", "", "", ""])).toBeNull();
  });
  it("names the box of a note over 30 characters", () => {
    expect(quickNoteProblem(["No onion", "", "x".repeat(31), ""])).toEqual({ box: 2, message: "Keep quick note 3 to 30 characters." });
  });
  it("does not count the spaces around a note", () => {
    expect(quickNoteProblem([` ${"x".repeat(30)} `, "", "", ""])).toBeNull();
  });
  it("names a note that repeats an earlier box, ignoring case", () => {
    expect(quickNoteProblem(["No onion", "Jain", " no ONION", ""])).toEqual({ box: 2, message: "Quick note 3 is the same as quick note 1." });
  });
  it("is said under the notes", () => {
    expect(tillProblem(form(false, ["x".repeat(31), "", "", ""]))).toEqual({ field: "quick_notes", message: "Keep quick note 1 to 30 characters." });
    expect(tillProblem(form(false, ["No onion", "", "", ""]))).toBeNull();
  });
});

describe("after a payment (ADR-438)", () => {
  it("reads and sends Fast Cash, the receipt and Next order", () => {
    const f = tillFormFrom({ show_photos: false, quick_notes: [], fast_cash: true, receipt: "none", next_order_seconds: 0 });
    expect(f).toMatchObject({ fastCash: true, receipt: "none", nextOrder: 0 });
    expect(toTillInput(f)).toMatchObject({ fast_cash: true, receipt: "none", next_order_seconds: 0 });
  });
  it("is changed by any of the three", () => {
    const saved = form(false, ["", "", "", ""]);
    expect(tillChanged(form(false, ["", "", "", ""], { fastCash: true }), saved)).toBe(true);
    expect(tillChanged(form(false, ["", "", "", ""], { receipt: "none" }), saved)).toBe(true);
    expect(tillChanged(form(false, ["", "", "", ""], { nextOrder: 0 }), saved)).toBe(true);
    expect(tillChanged(form(false, ["", "", "", ""]), saved)).toBe(false);
  });
  it("offers Off and the common seconds, keeping a saved value that is none of them", () => {
    expect(nextOrderChoices(8)).toEqual([0, 3, 5, 8, 10, 15, 20, 30]);
    expect(nextOrderChoices(12)).toEqual([0, 3, 5, 8, 10, 12, 15, 20, 30]);
    expect(nextOrderLabel(0)).toBe("Off");
    expect(nextOrderLabel(8)).toBe("8 seconds");
  });
  it("says what each does", () => {
    expect(fastCashWords(true)).toMatch(/one tap/);
    expect(receiptWords("none")).toMatch(/drawer still opens/);
    expect(nextOrderWords(0)).toMatch(/waits/);
    expect(nextOrderWords(8)).toMatch(/8 seconds/);
  });
});

describe("photosWords", () => {
  it("says what the till does each way, and that the guest's phone is not changed", () => {
    expect(photosWords(true)).toMatch(/photo .* band/);
    expect(photosWords(false)).toMatch(/name and its price/);
    expect(photosWords(false)).toMatch(/guests' phones/);
  });
});
