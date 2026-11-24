import { describe, expect, it } from "vitest";
import type { ModifierGroupResponse } from "./api-types";
import {
  belowZero,
  belowZeroText,
  canPick,
  firstUnmet,
  groupHint,
  groupState,
  initialSelection,
  lineTotal,
  sameModifiers,
  toggle,
  toModifiers,
  unitPrice,
  type Selection,
} from "./modifier-selection";

const inr = (minor: number) => ({ minor, currency: "INR" });

const milk: ModifierGroupResponse = {
  id: 1,
  name: "Milk",
  min_select: 1,
  max_select: 1,
  modifiers: [
    { id: 10, name: "Dairy", price: inr(0), is_default: true, kind: "choice" },
    { id: 11, name: "Oat", price: inr(5000), is_default: false, kind: "choice" },
    { id: 12, name: "Almond", price: inr(5000), is_default: false, kind: "choice" },
  ],
};
const extras: ModifierGroupResponse = {
  id: 2,
  name: "Extras",
  min_select: 0,
  max_select: 2,
  modifiers: [
    { id: 20, name: "Shot", price: inr(3000), is_default: false, kind: "choice" },
    { id: 21, name: "Vanilla", price: inr(2500), is_default: false, kind: "choice" },
    { id: 22, name: "Hazelnut", price: inr(2500), is_default: false, kind: "choice" },
  ],
};
const ice: ModifierGroupResponse = {
  id: 3,
  name: "Ice cream",
  min_select: 0,
  max_select: 1,
  modifiers: [{ id: 30, name: "Scoop", price: inr(6000), is_default: false, kind: "choice" }],
};
const syrup: ModifierGroupResponse = {
  id: 4,
  name: "Syrup",
  min_select: 1,
  max_select: 1,
  modifiers: [{ id: 40, name: "Maple", price: inr(0), is_default: false, kind: "choice" }],
};
const groups = [milk, extras];
const pick = (s: Selection, g: ModifierGroupResponse) => s.get(g.id);

describe("initialSelection", () => {
  it("preselects each group's defaults for a new line", () => {
    const s = initialSelection(groups);
    expect(pick(s, milk)).toEqual([10]);
    expect(pick(s, extras)).toEqual([]);
  });

  it("reopens an existing line with what it has, dropping what the menu lost", () => {
    const s = initialSelection(groups, [
      { modifier_id: 11, name: "Oat", price: inr(5000) },
      { modifier_id: 22, name: "Hazelnut", price: inr(2500) },
      { modifier_id: 99, name: "Retired", price: inr(0) },
    ]);
    expect(pick(s, milk)).toEqual([11]);
    expect(pick(s, extras)).toEqual([22]);
  });

  it("reopens a line with no modifiers as empty, not as the defaults", () => {
    expect(pick(initialSelection(groups, []), milk)).toEqual([]);
  });
});

describe("toggle", () => {
  const start = initialSelection(groups);

  it("swaps a pick-one group", () => {
    expect(pick(toggle(start, milk, 11), milk)).toEqual([11]);
  });

  it("keeps a required pick-one choice when tapped again", () => {
    const s = toggle(start, milk, 10);
    expect(s).toBe(start);
  });

  it("clears an optional pick-one choice when tapped again", () => {
    const on = toggle(initialSelection([ice]), ice, 30);
    expect(pick(on, ice)).toEqual([30]);
    expect(pick(toggle(on, ice, 30), ice)).toEqual([]);
  });

  it("adds and removes in a pick-several group, in menu order", () => {
    let s = toggle(start, extras, 22);
    s = toggle(s, extras, 20);
    expect(pick(s, extras)).toEqual([20, 22]);
    expect(pick(toggle(s, extras, 20), extras)).toEqual([22]);
  });

  it("refuses a new pick when the group is full, keeping what was chosen", () => {
    const full = toggle(toggle(start, extras, 20), extras, 21);
    expect(toggle(full, extras, 22)).toBe(full);
  });

  it("never changes the selection it was given", () => {
    toggle(start, milk, 12);
    expect(pick(start, milk)).toEqual([10]);
  });
});

// ADR-618: a choice sold out by its stock is refused by the server by its name; a sheet never builds one.
describe("a choice sold out by its stock", () => {
  const out = (g: ModifierGroupResponse, ids: number[]): ModifierGroupResponse => ({
    ...g,
    modifiers: g.modifiers.map((m) => (ids.includes(m.id) ? { ...m, sold_out_by_stock: true } : m)),
  });
  const noDairy = out(milk, [10]);
  const noShot = out(extras, [20]);

  it("is not taken as a default for a new line, so the group asks", () => {
    const s = initialSelection([noDairy, extras]);
    expect(pick(s, noDairy)).toEqual([]);
    expect(firstUnmet([noDairy, extras], s)).toBe(noDairy);
  });

  it("stays on a line being changed that has it", () => {
    const s = initialSelection([noDairy], [{ modifier_id: 10, name: "Dairy", price: inr(0) }]);
    expect(pick(s, noDairy)).toEqual([10]);
  });

  const tests: { name: string; group: ModifierGroupResponse; from: Selection; tap: number; want: number[] }[] = [
    { name: "a pick-one group keeps what it has", group: noDairy, from: new Map([[1, [11]]]), tap: 10, want: [11] },
    { name: "a pick-one group with nothing yet stays empty", group: noDairy, from: new Map([[1, []]]), tap: 10, want: [] },
    { name: "a pick-several group does not add it", group: noShot, from: new Map([[2, [21]]]), tap: 20, want: [21] },
    { name: "one chosen can be let go", group: noShot, from: new Map([[2, [20, 21]]]), tap: 20, want: [21] },
    { name: "another in its group is taken as before", group: noDairy, from: new Map([[1, [11]]]), tap: 12, want: [12] },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      expect(pick(toggle(tt.from, tt.group, tt.tap), tt.group)).toEqual(tt.want);
    });
  }

  it("can be picked when the menu says nothing of its stock", () => {
    expect(canPick(milk.modifiers[0]!)).toBe(true);
    expect(canPick(noDairy.modifiers[0]!)).toBe(false);
  });
});

describe("groupState and firstUnmet", () => {
  const cases: [string, ModifierGroupResponse, string][] = [
    ["exactly one", milk, "Choose 1"],
    ["optional", extras, "Up to 2"],
    ["a range", { ...extras, min_select: 2, max_select: 3 }, "Choose 2 to 3"],
  ];
  it.each(cases)("words %s", (_, g, rule) => {
    expect(groupState(g, new Map()).rule).toBe(rule);
  });

  it("knows when a group is met and when it is full", () => {
    const s = toggle(toggle(initialSelection(groups), extras, 20), extras, 21);
    expect(groupState(milk, s)).toMatchObject({ count: 1, satisfied: true, full: true });
    expect(groupState(extras, s)).toMatchObject({ count: 2, satisfied: true, full: true });
  });

  it("names the first required group with no choice", () => {
    expect(firstUnmet([milk, syrup], initialSelection([milk, syrup]))).toBe(syrup);
    expect(firstUnmet(groups, initialSelection(groups))).toBeNull();
  });
});

describe("toModifiers and unitPrice", () => {
  it("lists choices in group then menu order, and prices one of the item", () => {
    let s = initialSelection(groups);
    s = toggle(s, extras, 21);
    s = toggle(s, milk, 11);
    s = toggle(s, extras, 20);
    const mods = toModifiers(groups, s);
    expect(mods.map((m) => m.name)).toEqual(["Oat", "Shot", "Vanilla"]);
    expect(unitPrice(inr(21000), mods)).toEqual(inr(31500));
  });

  it("carries a removal's and an allergy's kind, as the server rings it, and no kind for a plain choice (ET-13)", () => {
    const leaveOut: ModifierGroupResponse = {
      id: 3,
      name: "Leave out",
      min_select: 0,
      max_select: 3,
      modifiers: [
        { id: 30, name: "No onion", price: inr(0), is_default: false, kind: "removal" },
        { id: 31, name: "Nut allergy", price: inr(0), is_default: false, kind: "allergy" },
      ],
    };
    let s = initialSelection([milk, leaveOut]);
    s = toggle(s, leaveOut, 30);
    s = toggle(s, leaveOut, 31);
    expect(toModifiers([milk, leaveOut], s)).toEqual([
      { modifier_id: 10, name: "Dairy", price: inr(0) },
      { modifier_id: 30, name: "No onion", price: inr(0), kind: "removal" },
      { modifier_id: 31, name: "Nut allergy", price: inr(0), kind: "allergy" },
    ]);
  });
});

describe("sameModifiers", () => {
  const oat = { modifier_id: 11, name: "Oat", price: inr(5000) };
  const shot = { modifier_id: 20, name: "Shot", price: inr(3000) };
  it("compares the choice, in order", () => {
    expect(sameModifiers([oat, shot], [oat, shot])).toBe(true);
    expect(sameModifiers([oat], [oat, shot])).toBe(false);
    expect(sameModifiers([shot, oat], [oat, shot])).toBe(false);
    expect(sameModifiers(undefined, [])).toBe(true);
  });
});

describe("groupHint", () => {
  it.each([
    ["a group one must be chosen from", milk, "Required"],
    ["a group several may be chosen from", extras, "Up to 2"],
    ["an optional pick-one", ice, "Optional"],
    ["a group every choice of which may be taken", { ...extras, max_select: 3 }, "Select multiple"],
    ["a group that needs more than one", { ...extras, min_select: 2, max_select: 3 }, "Required · Choose 2 to 3"],
  ])("words %s", (_, group, want) => {
    expect(groupHint(group)).toBe(want);
  });
});

describe("lineTotal", () => {
  it("is the item with its choices, times how many, in whole minor units", () => {
    const chosen = [
      { modifier_id: 11, name: "Oat", price: inr(5000) },
      { modifier_id: 20, name: "Shot", price: inr(3000) },
    ];
    expect(lineTotal(inr(18000), chosen, 3)).toEqual(inr(78000));
    expect(lineTotal(inr(18000), [], 1)).toEqual(inr(18000));
  });

  it("takes off what a choice below zero takes off (ADR-546)", () => {
    const noFries = { modifier_id: 31, name: "No fries", price: inr(-2000) };
    expect(lineTotal(inr(22000), [noFries], 2)).toEqual(inr(40000));
  });
});

describe("belowZero", () => {
  const off = (minor: number) => ({ modifier_id: 31, name: "Less", price: inr(minor) });
  const cases: [string, number, number[], boolean][] = [
    ["no choices", 2000, [], false],
    ["a choice that takes off less than the dish", 2000, [-1999], false],
    ["exactly the dish", 2000, [-2000], false],
    ["a paisa more than the dish", 2000, [-2001], true],
    ["two that take off more between them", 22000, [-2000, -20001], true],
    ["one that adds makes room for one that takes off", 2000, [4000, -5000], false],
  ];
  it.each(cases)("%s", (_, base, prices, want) => {
    expect(belowZero(inr(base), prices.map(off))).toBe(want);
  });

  it("says so in the server's words", () => {
    expect(belowZeroText("Paneer Tikka Sandwich")).toBe("These choices take Paneer Tikka Sandwich below nothing. Choose others.");
  });
});
