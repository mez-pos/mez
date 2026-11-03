import { describe, expect, it } from "vitest";
import { photosWords, tillChanged, tillFormFrom, toTillInput } from "./till-logic";

describe("the till's settings as a form", () => {
  it("reads and writes the photo switch", () => {
    expect(tillFormFrom({ show_photos: true })).toEqual({ photos: true });
    expect(toTillInput({ photos: false })).toEqual({ show_photos: false });
  });
  it("is changed when the switch differs from what is saved", () => {
    expect(tillChanged({ photos: true }, { photos: false })).toBe(true);
    expect(tillChanged({ photos: false }, { photos: false })).toBe(false);
  });
});

describe("photosWords", () => {
  it("says what the till does each way, and that the guest's phone is not changed", () => {
    expect(photosWords(true)).toMatch(/photo .* band/);
    expect(photosWords(false)).toMatch(/name and its price/);
    expect(photosWords(false)).toMatch(/guests' phones/);
  });
});
