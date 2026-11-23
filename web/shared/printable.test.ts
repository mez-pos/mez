import { describe, expect, it } from "vitest";
import { printerSpells } from "./api-types";
import { shownCharacter, unprintable } from "./printable";

describe("unprintable", () => {
  it("passes printable ASCII and every character the printer spells, a tab among them", () => {
    expect(unprintable(" ~Plain text, 12/4 (no. 7) & more!")).toBeNull();
    expect(unprintable(printerSpells)).toBeNull();
    expect(printerSpells).toContain(String.fromCodePoint(0x09));
    expect(unprintable("Café – ₹60")).toBeNull();
  });

  it("names the first character the printer cannot print", () => {
    expect(unprintable("12 MG रोड")).toBe("र");
    expect(unprintable("line one\nline two")).toBe("\n");
    expect(unprintable(String.fromCodePoint(0x1b) + "@")).toBe(String.fromCodePoint(0x1b));
    expect(unprintable("no " + String.fromCodePoint(0x1f95c))).toBe(String.fromCodePoint(0x1f95c));
  });
});

describe("shownCharacter", () => {
  it("quotes a character that shows, and names one that does not", () => {
    expect(shownCharacter("र")).toBe("“र”");
    expect(shownCharacter("#")).toBe("“#”");
    expect(shownCharacter("\n")).toBe("a character");
    expect(shownCharacter(String.fromCodePoint(0x200b))).toBe("a character");
    expect(shownCharacter(String.fromCodePoint(0xfeff))).toBe("a character");
  });
});
