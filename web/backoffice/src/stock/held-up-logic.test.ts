import { describe, expect, it } from "vitest";
import type { MenuItemResponse, MenuResponse, ModifierResponse, RecipeBook } from "../../../shared/api-types";
import { heldUpLines, listText, madeWith, switchLines, type MadeWith } from "./held-up-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });
const dish = (id: number, name: string, extra: Partial<MenuItemResponse> = {}): MenuItemResponse => ({
  id,
  category_id: 1,
  name,
  price: inr(10000),
  station: "kitchen",
  course: 1,
  tax_rate: 500,
  modifier_groups: [],
  shortcode: "",
  ...extra,
});
const choice = (id: number, name: string, extra: Partial<ModifierResponse> = {}): ModifierResponse => ({
  id,
  name,
  price: inr(0),
  is_default: false,
  kind: "choice",
  ...extra,
});

const menu: MenuResponse = {
  version: 3,
  currency: "INR",
  till_photos: false,
  till_quick_notes: [],
  till_fast_cash: false,
  till_receipt: "print",
  till_next_order_seconds: 8,
  stations: [],
  courses: [],
  categories: [],
  items: [
    dish(1, "Masala Chai", { sold_out_by_stock: true }),
    dish(2, "Club Sandwich"),
    dish(3, "Brownie", { sold_out_until: "2026-11-25T00:00:00Z" }),
    dish(4, "Omelette"),
  ],
  modifier_groups: [
    { id: 10, name: "Milk", min_select: 1, max_select: 1, modifiers: [choice(100, "Regular milk", { sold_out_by_stock: true }), choice(101, "Oat milk")] },
    { id: 11, name: "Milk again", min_select: 0, max_select: 1, modifiers: [choice(100, "Regular milk", { sold_out_by_stock: true })] },
  ],
};

// Milk is 2, bread is 8, eggs are 7, cocoa is 9 and on nothing.
const recipes: RecipeBook = {
  items: [
    { id: 1, parts: [{ stock_item_id: 2, qty: 100000 }] },
    { id: 2, parts: [{ stock_item_id: 8, qty: 2000 }] },
    {
      id: 4,
      parts: [
        { stock_item_id: 7, qty: 2000 },
        { stock_item_id: 8, qty: 1000 },
      ],
    },
    { id: 99, parts: [{ stock_item_id: 8, qty: 1000 }] },
  ],
  modifiers: [
    { id: 100, parts: [{ stock_item_id: 2, qty: 180000 }] },
    { id: 101, parts: [{ stock_item_id: 3, qty: 180000 }] },
  ],
};

const now = new Date("2026-11-24T18:00:00Z");

describe("madeWith", () => {
  const cases: [string, number, MadeWith[]][] = [
    [
      "dishes in the menu's order, then choices, each once, and whether each sells",
      2,
      [
        { name: "Masala Chai", sells: false },
        { name: "Regular milk", sells: false },
      ],
    ],
    [
      "a dish the menu no longer has is left out",
      8,
      [
        { name: "Club Sandwich", sells: true },
        { name: "Omelette", sells: true },
      ],
    ],
    ["a choice that sells", 3, [{ name: "Oat milk", sells: true }]],
    ["nothing made with it", 9, []],
  ];
  it.each(cases)("%s", (_name, id, want) => {
    expect(madeWith(id, recipes, menu, now)).toEqual(want);
  });

  it("knows a dish sold out by hand, until its time", () => {
    const withBrownie = { ...recipes, items: [...recipes.items, { id: 3, parts: [{ stock_item_id: 12, qty: 1000 }] }] };
    expect(madeWith(12, withBrownie, menu, now)).toEqual([{ name: "Brownie", sells: false }]);
    expect(madeWith(12, withBrownie, menu, new Date("2026-11-25T01:00:00Z"))).toEqual([{ name: "Brownie", sells: true }]);
  });
});

describe("listText", () => {
  const cases: [string, string[], number | undefined, string][] = [
    ["none", [], undefined, ""],
    ["one", ["Brownie"], undefined, "Brownie"],
    ["two", ["Brownie", "Latte"], undefined, "Brownie and Latte"],
    ["three", ["Brownie", "Latte", "Chai"], undefined, "Brownie, Latte and Chai"],
    ["one past the room is named, not counted", ["Brownie", "Latte", "Chai", "Toast"], undefined, "Brownie, Latte, Chai and Toast"],
    ["more than there is room for", ["Brownie", "Latte", "Chai", "Toast", "Dosa"], undefined, "Brownie, Latte, Chai and 2 more"],
    ["a wider room", ["Brownie", "Latte", "Chai", "Toast"], 4, "Brownie, Latte, Chai and Toast"],
  ];
  it.each(cases)("%s", (_name, names, room, want) => {
    expect(listText(names, room)).toBe(want);
  });
});

describe("heldUpLines", () => {
  const sold = { name: "Masala Chai", sells: false };
  const sandwich = { name: "Club Sandwich", sells: true };
  const omelette = { name: "Omelette", sells: true };
  // [name, none left, set to sell out, what it is made into, the lines]
  const cases: [string, boolean, boolean, MadeWith[], string[]][] = [
    ["some left: nothing held up", false, true, [sold, sandwich], []],
    ["none left, made into nothing", true, true, [], []],
    ["none left, set to sell out, all sold out", true, true, [sold], ["Sold out: Masala Chai"]],
    ["none left, all still selling", true, false, [sandwich, omelette], ["Still selling: Club Sandwich and Omelette"]],
    [
      "none left, set to sell out, some of each: sold out first",
      true,
      true,
      [sandwich, sold, omelette],
      ["Sold out: Masala Chai", "Still selling: Club Sandwich and Omelette"],
    ],
    // A dish sold out by hand, or by another ingredient, is not laid at the door of one that holds nothing up.
    [
      "none left, not set to sell out: what is sold out is not its doing",
      true,
      false,
      [sandwich, sold, omelette],
      ["Still selling: Club Sandwich and Omelette"],
    ],
    ["none left, not set, and all sold out otherwise: nothing", true, false, [sold], []],
  ];
  it.each(cases)("%s", (_name, noneLeft, setToSellOut, made, want) => {
    expect(heldUpLines({ none_left: noneLeft, sold_out_at_zero: setToSellOut }, made)).toEqual(want);
  });
});

describe("switchLines", () => {
  it("says nothing of the menu while the menu or the recipes are read: no guess", () => {
    expect(switchLines({ none_left: true, sold_out_at_zero: false }, null, true)).toEqual([]);
  });

  const made = [
    { name: "Masala Chai", sells: true },
    { name: "Regular milk", sells: true },
  ];
  const cases: [string, { none_left: boolean; sold_out_at_zero: boolean } | null, MadeWith[], boolean, string[]][] = [
    ["an ingredient being added: nothing of the menu", null, [], true, []],
    [
      "made into nothing yet",
      { none_left: false, sold_out_at_zero: false },
      [],
      false,
      ["Nothing on the menu is made with it yet: give a dish a recipe with it, under Recipes."],
    ],
    ["what it is used in", { none_left: false, sold_out_at_zero: false }, made, true, ["Used in Masala Chai and Regular milk."]],
    [
      "turned on with none left: at once",
      { none_left: true, sold_out_at_zero: false },
      made,
      true,
      ["Used in Masala Chai and Regular milk.", "None is left now, so saving sells them out at once."],
    ],
    [
      "turned off with none left: back on sale",
      { none_left: true, sold_out_at_zero: true },
      made,
      false,
      ["Used in Masala Chai and Regular milk.", "None is left now, so saving puts back on sale what it held up."],
    ],
    ["left on with none left: nothing changes", { none_left: true, sold_out_at_zero: true }, made, true, ["Used in Masala Chai and Regular milk."]],
  ];
  it.each(cases)("%s", (_name, item, m, on, want) => {
    expect(switchLines(item, m, on)).toEqual(want);
  });
});
