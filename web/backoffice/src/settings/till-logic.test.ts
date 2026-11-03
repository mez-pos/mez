import { describe, expect, it } from "vitest";
import { photosWords, quickNoteProblem, quickNotesOf, tillChanged, tillFormFrom, tillProblem, toTillInput, type TillForm } from "./till-logic";

const form = (photos: boolean, notes: string[]): TillForm => ({ photos, notes });

describe("the till's settings as a form", () => {
  it("reads the photo switch and puts each note in its own box, the rest empty", () => {
    expect(tillFormFrom({ show_photos: true, quick_notes: ["No onion", "Jain"] })).toEqual(form(true, ["No onion", "Jain", "", ""]));
    expect(tillFormFrom({ show_photos: false, quick_notes: [] })).toEqual(form(false, ["", "", "", ""]));
    expect(tillFormFrom({ show_photos: false, quick_notes: ["a", "b", "c", "d", "e"] }).notes).toEqual(["a", "b", "c", "d"]);
  });
  it("sends the notes trimmed, in order, without the empty boxes", () => {
    expect(toTillInput(form(false, [" Jain ", "", "  ", "Less oil"]))).toEqual({ show_photos: false, quick_notes: ["Jain", "Less oil"] });
    expect(quickNotesOf(["", " ", "\t", ""])).toEqual([]);
  });
  it("sends an empty list, not nothing, when every box is empty, so the till shows no chips", () => {
    expect(toTillInput(form(true, ["", "", "", ""]))).toEqual({ show_photos: true, quick_notes: [] });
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

describe("photosWords", () => {
  it("says what the till does each way, and that the guest's phone is not changed", () => {
    expect(photosWords(true)).toMatch(/photo .* band/);
    expect(photosWords(false)).toMatch(/name and its price/);
    expect(photosWords(false)).toMatch(/guests' phones/);
  });
});
