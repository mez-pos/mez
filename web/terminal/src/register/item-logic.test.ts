import { describe, expect, it } from "vitest";
import type { ModifierGroupResponse } from "../../../shared/api-types";
import type { Selection } from "../../../shared/modifier-selection";
import { fitTyped, groupChip, livePicks, noteLength, noteText, togglePick, typingRoom } from "./item-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });
const mod = (id: number, name: string) => ({ id, name, price: inr(0), is_default: false, kind: "choice" as const });
const group = (id: number, min: number, max: number, count: number): ModifierGroupResponse => ({
  id,
  name: `Group ${id}`,
  min_select: min,
  max_select: max,
  modifiers: Array.from({ length: count }, (_, i) => mod(id * 10 + i, `Option ${i}`)),
});
const picked = (id: number, ...mods: number[]): Selection => new Map([[id, mods]]);

describe("groupChip", () => {
  const cases: [string, ModifierGroupResponse, Selection, string, string][] = [
    ["required, one, nothing picked", group(1, 1, 1, 3), new Map(), "Required · pick 1", "warning"],
    ["required, one, picked", group(1, 1, 1, 3), picked(1, 10), "Required · pick 1", "success"],
    ["required, exactly two, one picked", group(1, 2, 2, 4), picked(1, 10), "Required · pick 2", "warning"],
    ["required, a range", group(1, 1, 3, 5), picked(1, 10, 11), "Required · pick 1 to 3", "success"],
    ["optional with a cap, nothing picked: quiet", group(2, 0, 2, 3), new Map(), "Optional · up to 2", "neutral"],
    ["optional with a cap, one picked", group(2, 0, 2, 3), picked(2, 20), "Optional · up to 2", "success"],
    ["optional, one at most", group(2, 0, 1, 1), new Map(), "Optional · any", "neutral"],
    ["optional, as many as there are", group(2, 0, 3, 3), new Map(), "Optional · any", "neutral"],
    ["optional, one of several", group(2, 0, 1, 3), new Map(), "Optional · up to 1", "neutral"],
  ];
  it.each(cases)("%s", (_name, g, selection, text, tone) => {
    expect(groupChip(g, selection)).toEqual({ text, tone });
  });
});

describe("quick notes", () => {
  const order = ["Extra chilli", "Less spicy", "No onion", "Pack to go"];

  it("toggles a chip on and off, keeping the venue's order", () => {
    const one = togglePick([], "Pack to go", order);
    const two = togglePick(one, "No onion", order);
    expect(two).toEqual(["No onion", "Pack to go"]);
    expect(togglePick(two, "Pack to go", order)).toEqual(["No onion"]);
  });

  it("leaves the array it was given alone", () => {
    const before = ["No onion"];
    togglePick(before, "Pack to go", order);
    expect(before).toEqual(["No onion"]);
  });

  it("drops a picked chip the venue no longer has", () => {
    expect(togglePick(["Gone"], "No onion", order)).toEqual(["No onion"]);
  });

  it("writes the chips, then what was typed", () => {
    expect(noteText(["No onion", "Pack to go"], "  well done ")).toBe("No onion, Pack to go, well done");
    expect(noteText(["No onion"], "   ")).toBe("No onion");
    expect(noteText([], "well done")).toBe("well done");
    expect(noteText([], "  ")).toBe("");
  });

  it("forgets a picked chip the venue renamed while the dialog was open", () => {
    const renamed = ["Extra chilli", "Less spicy", "No onions", "Pack to go"];
    expect(livePicks(["No onion", "Pack to go"], renamed)).toEqual(["Pack to go"]);
    expect(livePicks(["No onion"], order)).toEqual(["No onion"]);
  });

  it("cuts what was typed to fit, never through an emoji", () => {
    expect(fitTyped("well done", 4)).toBe("well");
    expect(fitTyped("ab\u{1F336}", 3)).toBe("ab");
    expect(fitTyped("ab\u{1F336}", 4)).toBe("ab\u{1F336}");
    expect(fitTyped("short", 200)).toBe("short");
  });

  it("leaves room to type so the whole note fits", () => {
    expect(typingRoom([])).toBe(noteLength);
    const chips = ["No onion", "Pack to go"];
    const room = typingRoom(chips);
    expect(noteText(chips, "x".repeat(room)).length).toBe(noteLength);
    expect(typingRoom(["y".repeat(noteLength)])).toBe(0);
  });
});
