import { describe, expect, it } from "vitest";
import type { ModifierGroupResponse } from "../../../shared/api-types";
import type { Selection } from "../../../shared/modifier-selection";
import { choicesForLine, fitTyped, groupChip, livePicks, noteLength, noteText, togglePick, typingRoom } from "./item-logic";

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
    // One choice is taken or not: "any" would say more could be (ET-15, Task 53).
    ["optional, a single choice", group(2, 0, 1, 1), new Map(), "Optional", "neutral"],
    ["optional, a single choice, picked", group(2, 0, 1, 1), picked(2, 20), "Optional", "success"],
    ["optional, a single choice left under a cap of more", group(2, 0, 2, 1), new Map(), "Optional", "neutral"],
    ["optional, as many as there are", group(2, 0, 3, 3), new Map(), "Optional · any", "neutral"],
    ["optional, one of several", group(2, 0, 1, 3), new Map(), "Optional · up to 1", "neutral"],
    ["optional, one of two: Swap the side", group(2, 0, 1, 2), new Map(), "Optional · up to 1", "neutral"],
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

// ADR-618, as the server's menu.ForLine: a line keeps the choices it has, whatever their stock.
describe("choicesForLine", () => {
  const inr = (minor: number) => ({ minor, currency: "INR" });
  const milk: ModifierGroupResponse = {
    id: 1,
    name: "Milk",
    min_select: 1,
    max_select: 1,
    modifiers: [
      { id: 10, name: "Dairy", price: inr(0), is_default: true, kind: "choice" },
      { id: 11, name: "Almond", price: inr(5000), is_default: false, kind: "choice", run_out: ["Almond milk"], sold_out_by_stock: true },
      { id: 12, name: "Oat", price: inr(5000), is_default: false, kind: "choice", run_out: ["Oat milk"], sold_out_by_stock: true },
    ],
  };
  const line = (...ids: number[]) => ids.map((id) => ({ modifier_id: id, name: "", price: inr(0) }));
  const soldOut = (groups: readonly ModifierGroupResponse[]) => groups.flatMap((g) => g.modifiers.filter((m) => m.sold_out_by_stock).map((m) => m.id));

  const cases: [string, ReturnType<typeof line> | undefined, number[]][] = [
    ["a new line: as the menu has them", undefined, [11, 12]],
    ["a line with none of them", line(10), [11, 12]],
    ["a line with almond: almond on sale for it, oat not", line(11), [12]],
  ];
  it.each(cases)("%s", (_name, has, want) => {
    expect(soldOut(choicesForLine([milk], has))).toEqual(want);
  });

  it("still says what has run out, and leaves the menu it was given as it was", () => {
    const out = choicesForLine([milk], line(11));
    expect(out[0]!.modifiers[1]!.run_out).toEqual(["Almond milk"]);
    expect(milk.modifiers[1]!.sold_out_by_stock).toBe(true);
  });

  it("hands back a group with nothing held as it was", () => {
    expect(choicesForLine([milk], line(10))[0]).toBe(milk);
  });
});
