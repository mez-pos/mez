import { describe, expect, it } from "vitest";
import type { LineStatus, MenuItemResponse, ModifierGroupResponse } from "../../../shared/api-types";
import {
  addLineFor,
  cardLabel,
  defaultModifiers,
  dietBeyondVeg,
  dietFilterActive,
  dietSummary,
  filterItems,
  fold,
  holdsChoices,
  inOrderCounts,
  itemsForView,
  noDietFilter,
  packingOf,
  packsFood,
  pickText,
  priceToRing,
  popularItems,
  ringsUpWith,
  runOutText,
  searchItems,
  sidebarEntries,
  tileRunOut,
} from "./register-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });

const item = (id: number, name: string, extra: Partial<MenuItemResponse> = {}): MenuItemResponse => ({
  id,
  category_id: 1,
  name,
  price: inr(18000),
  station: "bar",
  course: 1,
  tax_rate: 5000,
  modifier_groups: [],
  shortcode: "",
  ...extra,
});

const group = (min: number, max: number, defaults: boolean[]): ModifierGroupResponse => ({
  id: 1,
  name: "G",
  min_select: min,
  max_select: max,
  modifiers: defaults.map((d, i) => ({ id: 10 + i, name: `m${i}`, price: inr(i * 1000), is_default: d, kind: "choice" })),
});

describe("fold", () => {
  it("drops case and accents", () => {
    expect(fold("Café CRÈME")).toBe("cafe creme");
  });
});

describe("searchItems", () => {
  const items = [item(1, "Flat white"), item(2, "Filter coffee", { shortcode: "fc" }), item(3, "Café latte"), item(4, "Iced tea", { shortcode: "it" })];
  const cases: [string, string, number[]][] = [
    ["a word prefix", "fla", [1]],
    ["a later word", "white", [1]],
    ["every word must match", "fl wh", [1]],
    ["shared prefix, menu order", "f", [1, 2]],
    ["accents ignored", "cafe", [3]],
    ["case ignored", "ICED", [4]],
    ["not mid-word", "ite", []],
    ["nothing typed", "   ", []],
    ["no match", "burger", []],
    ["a shortcode, by its start", "f", [1, 2]],
    ["a shortcode alone", "it", [4]],
    ["a shortcode in any case", "FC", [2]],
    ["a shortcode only as the one word", "fc white", []],
  ];
  it.each(cases)("%s", (_, query, ids) => {
    expect(searchItems(items, query).map((i) => i.id)).toEqual(ids);
  });
});

describe("defaultModifiers", () => {
  it("rings up with no modifiers when the item has no groups", () => {
    expect(defaultModifiers([])).toEqual([]);
  });

  it("takes each group's defaults", () => {
    expect(defaultModifiers([group(1, 1, [true, false]), group(0, 3, [false, false])])).toEqual([{ modifier_id: 10, name: "m0", price: inr(0) }]);
  });

  it("carries a default removal's kind, as the server rings it (ET-13)", () => {
    const g = group(1, 1, [true]);
    const removal = { ...g, modifiers: g.modifiers.map((m) => ({ ...m, kind: "removal" as const })) };
    expect(defaultModifiers([removal])).toEqual([{ modifier_id: 10, name: "m0", price: inr(0), kind: "removal" }]);
  });

  const refused: [string, ModifierGroupResponse][] = [
    ["a required group with no default", group(1, 1, [false, false])],
    ["too few defaults", group(2, 3, [true, false, false])],
    ["too many defaults", group(0, 1, [true, true])],
  ];
  it.each(refused)("needs a choice for %s", (_, g) => {
    expect(defaultModifiers([g])).toBeNull();
  });
});

describe("ringsUpWith", () => {
  const withDefault = group(1, 1, [true, false]);
  const optional = group(0, 3, [false, false]);
  const mustChoose = group(1, 1, [false, false]);
  const milk = [{ modifier_id: 10, name: "m0", price: inr(0) }];

  const price = inr(18000);

  it("rings up an item with no choices from a tap, and opens the dialog from a hold", () => {
    expect(ringsUpWith([], "tap", price)).toEqual([]);
    expect(ringsUpWith([], "hold", price)).toBeNull();
  });

  it("adds the defaults from a tap, and opens the dialog from a hold (ADR-430)", () => {
    expect(ringsUpWith([withDefault, optional], "tap", price)).toEqual(milk);
    expect(ringsUpWith([withDefault, optional], "hold", price)).toBeNull();
    expect(ringsUpWith([optional], "tap", price)).toEqual([]);
  });

  it("opens the dialog from a tap too when somebody has to choose", () => {
    expect(ringsUpWith([mustChoose], "tap", price)).toBeNull();
    expect(ringsUpWith([mustChoose], "hold", price)).toBeNull();
  });

  it("opens the dialog from a tap when the defaults take the dish below nothing (ADR-546)", () => {
    const off = (minor: number): ModifierGroupResponse => {
      const g = group(0, 1, [true]);
      return { ...g, modifiers: g.modifiers.map((m) => ({ ...m, price: inr(minor) })) };
    };
    expect(ringsUpWith([off(-2000)], "tap", inr(22000))).toEqual([{ modifier_id: 10, name: "m0", price: inr(-2000) }]);
    expect(ringsUpWith([off(-22000)], "tap", inr(22000))).toHaveLength(1);
    expect(ringsUpWith([off(-50000)], "tap", inr(22000))).toBeNull();
  });
});

describe("pickText", () => {
  const named = (name: string, min: number, max: number, defaults: boolean[]) => ({ ...group(min, max, defaults), name });
  const cases: [string, ModifierGroupResponse[], string | null][] = [
    ["no groups", [], null],
    ["a default that satisfies its group", [named("Size", 1, 1, [true, false])], null],
    ["only optional groups", [named("Extras", 0, 3, [false, false])], null],
    ["a required group with no default", [named("Bread", 1, 1, [false, false])], "Pick bread"],
    ["a name that starts with capitals keeps them", [named("GF bread", 1, 1, [false])], "Pick GF bread"],
    ["two open", [named("Bread", 1, 1, [false]), named("Milk", 1, 1, [false])], "Pick 2 choices"],
    ["defaults past the group's limit", [named("Sauce", 0, 1, [true, true])], "Pick sauce"],
    ["a group with no name", [named("  ", 1, 1, [false])], "Pick a choice"],
  ];
  it.each(cases)("%s", (_name, groups, want) => {
    expect(pickText(groups)).toBe(want);
    // The tile says "Pick" exactly when a tap opens the dialog instead of ringing up.
    expect(pickText(groups) !== null).toBe(defaultModifiers(groups) === null);
  });
});

// A tile whose choices a tap does not ask for shows they are there (ET-10, ADR-575).
describe("holdsChoices", () => {
  const cases: [string, ModifierGroupResponse[], boolean][] = [
    ["no groups", [], false],
    ["a default that satisfies its group", [group(1, 1, [true, false])], true],
    ["only optional groups", [group(0, 3, [false, false])], true],
    ["a required group with no default: a tap asks", [group(1, 1, [false, false])], false],
    ["a group with nothing in it", [group(0, 1, [])], false],
  ];
  it.each(cases)("%s", (_name, groups, want) => {
    expect(holdsChoices(groups)).toBe(want);
    // Never both: "Pick bread" already says a tap opens the choices.
    if (want) expect(pickText(groups)).toBeNull();
  });

  it("names the hold to a screen reader, and not beside a pick", () => {
    const flat = item(1, "Flat white");
    expect(cardLabel(flat, "₹180.00", { pick: null, holds: true, inOrder: 0, soldOut: false })).toBe("Flat white, ₹180.00, hold for choices");
    expect(cardLabel(flat, "₹180.00", { pick: "Pick milk", holds: true, inOrder: 0, soldOut: false })).toBe("Flat white, ₹180.00, pick milk");
  });
});

describe("inOrderCounts", () => {
  const line = (item_id: number, qty: number, status: LineStatus = "active") => ({ item_id, qty, status });
  const pending = (item_id: number, qty: number, status: "adding" | "failed") => ({ status, command: { item_id, qty } });

  it("adds up what is on the order and what is on its way, by dish", () => {
    const got = inOrderCounts([line(1, 2), line(2, 1), line(1, 1, "comped")], [pending(2, 1, "adding")]);
    expect([...got]).toEqual([
      [1, 3],
      [2, 2],
    ]);
  });
  it("leaves out a voided line and one the server refused", () => {
    const got = inOrderCounts([line(1, 2, "voided")], [pending(1, 1, "failed")]);
    expect(got.size).toBe(0);
  });
  it("has nothing for no order", () => {
    expect(inOrderCounts(undefined, []).size).toBe(0);
  });
});

describe("addLineFor", () => {
  it("copies the snapshot facts, one of it", () => {
    const line = addLineFor(item(1, "Flat white", { hsn: "996331", course: 2, station: "kitchen" }), [{ modifier_id: 3, name: "Oat", price: inr(5000) }]);
    expect(line).toEqual({
      item_id: 1,
      name: "Flat white",
      qty: 1,
      unit_price: inr(18000),
      modifiers: [{ modifier_id: 3, name: "Oat", price: inr(5000) }],
      course: 2,
      station: "kitchen",
      tax_rate: 5000,
      hsn: "996331",
    });
  });

  it("takes how many and which course when the item modal says", () => {
    const line = addLineFor(item(1, "Flat white", { course: 2 }), [], { qty: 3, course: 1 });
    expect(line.qty).toBe(3);
    expect(line.course).toBe(1);
  });

  it("marks an exempt item, and leaves out what is not there", () => {
    const line = addLineFor(item(2, "Water", { tax_exempt: true, tax_rate: 0 }), []);
    expect(line.tax_exempt).toBe(true);
    expect("hsn" in line).toBe(false);
    expect("price_includes_tax" in line).toBe(false);
  });

  it("sends a price that includes its tax as the menu has it (ADR-684)", () => {
    const line = addLineFor(item(3, "Water 1l", { tax_rate: 18000, hsn: "2201", price_includes_tax: true }), []);
    expect(line.price_includes_tax).toBe(true);
    expect(line.tax_rate).toBe(18000);
  });
});

describe("filterItems", () => {
  const menu = [
    item(1, "Paneer", { diet: "veg" }),
    item(2, "Chicken", { diet: "non_veg" }),
    item(3, "Tofu bowl", { diet: "vegan", gluten_free: true }),
    item(4, "Plain toast"),
    item(5, "Veg rice", { diet: "veg", gluten_free: true }),
    item(6, "Egg bhurji", { diet: "egg" }),
  ];
  const names = (f: Partial<typeof noDietFilter>) => filterItems(menu, { ...noDietFilter, ...f }).map((i) => i.name);

  it("shows everything with nothing on", () => {
    expect(names({})).toHaveLength(6);
    expect(dietFilterActive(noDietFilter)).toBe(false);
  });
  it("counts a vegan dish as veg, as its green mark does (Veg only, ADR-430)", () => {
    expect(names({ veg: true })).toEqual(["Paneer", "Tofu bowl", "Veg rice"]);
    expect(names({ vegan: true })).toEqual(["Tofu bowl"]);
  });
  it("adds the diets up", () => {
    expect(names({ veg: true, vegan: true })).toEqual(["Paneer", "Tofu bowl", "Veg rice"]);
    expect(names({ vegan: true, nonVeg: true })).toEqual(["Chicken", "Tofu bowl"]);
    expect(names({ nonVeg: true })).toEqual(["Chicken"]);
  });
  it("keeps egg a diet of its own: never Veg, never Non-veg, added up like them (ADR-623)", () => {
    expect(names({ egg: true })).toEqual(["Egg bhurji"]);
    expect(names({ veg: true })).not.toContain("Egg bhurji");
    expect(names({ vegan: true })).not.toContain("Egg bhurji");
    expect(names({ veg: true, egg: true })).toEqual(["Paneer", "Tofu bowl", "Veg rice", "Egg bhurji"]);
    expect(names({ egg: true, glutenFree: true })).toEqual([]);
    expect(dietFilterActive({ ...noDietFilter, egg: true })).toBe(true);
  });
  it("narrows by gluten free", () => {
    expect(names({ glutenFree: true })).toEqual(["Tofu bowl", "Veg rice"]);
    expect(names({ glutenFree: true, veg: true })).toEqual(["Tofu bowl", "Veg rice"]);
    expect(names({ glutenFree: true, nonVeg: true })).toEqual([]);
  });
  it("leaves an item with no diet out of any diet filter, but not out of none", () => {
    expect(names({ veg: true, nonVeg: true, egg: true, vegan: true })).not.toContain("Plain toast");
    expect(dietFilterActive({ ...noDietFilter, glutenFree: true })).toBe(true);
  });
});

describe("dietSummary", () => {
  // Veg only says its own state beside the Diet button, which speaks for the other four.
  const cases: [string, Partial<typeof noDietFilter>, string, boolean][] = [
    ["nothing on", {}, "Diet", false],
    ["Veg alone, which its toggle shows", { veg: true }, "Diet", false],
    ["one of the others", { vegan: true }, "Diet: Vegan", true],
    ["gluten free beside Veg", { veg: true, glutenFree: true }, "Diet: Gluten free", true],
    ["egg", { egg: true }, "Diet: Egg", true],
    ["two of the others", { nonVeg: true, vegan: true }, "Diet: 2 on", true],
    ["all five", { veg: true, nonVeg: true, egg: true, vegan: true, glutenFree: true }, "Diet: 4 on", true],
  ];
  it.each(cases)("%s", (_name, f, want, on) => {
    const filter = { ...noDietFilter, ...f };
    expect(dietSummary(filter)).toBe(want);
    expect(dietBeyondVeg(filter)).toBe(on);
  });
});

describe("popularItems", () => {
  it("keeps the popular ones in menu order", () => {
    const menu = [item(1, "A", { popular: true }), item(2, "B"), item(3, "C", { popular: true })];
    expect(popularItems(menu).map((i) => i.name)).toEqual(["A", "C"]);
    expect(popularItems([item(1, "A")])).toEqual([]);
  });
});

describe("sidebarEntries and itemsForView", () => {
  const categories = [
    { id: 1, name: "Starters" },
    { id: 2, name: "Beverages" },
  ];
  const menu = [item(1, "Fries", { category_id: 1, popular: true }), item(2, "Chai", { category_id: 2 }), item(3, "Soup", { category_id: 1 })];

  it("lists All items, Popular and the categories with their counts", () => {
    expect(sidebarEntries(categories, menu).map((e) => [e.view, e.label, e.count])).toEqual([
      ["all", "All items", 3],
      ["popular", "Popular", 1],
      [1, "Starters", 2],
      [2, "Beverages", 1],
    ]);
  });
  it("leaves Popular out when nothing is popular", () => {
    const plain = menu.map((i) => ({ ...i, popular: false }));
    expect(sidebarEntries(categories, plain).map((e) => e.view)).toEqual(["all", 1, 2]);
  });
  it("shows each view's items in menu order", () => {
    expect(itemsForView("all", menu).map((i) => i.id)).toEqual([1, 2, 3]);
    expect(itemsForView("popular", menu).map((i) => i.id)).toEqual([1]);
    expect(itemsForView(1, menu).map((i) => i.id)).toEqual([1, 3]);
    expect(itemsForView(9, menu)).toEqual([]);
  });
});

describe("the words on a dish tile", () => {
  const coffee = { name: "Filter coffee", diet: "veg" as const, gluten_free: true };
  const cases: [string, Parameters<typeof cardLabel>, string][] = [
    [
      "its name first, then its price and marks (TILL-14)",
      [coffee, "₹60.00", { pick: null, inOrder: 0, soldOut: false }],
      "Filter coffee, ₹60.00, vegetarian, gluten free",
    ],
    ["nothing to mark", [{ name: "Upma", diet: "", gluten_free: false }, "₹90.00", { pick: null, inOrder: 0, soldOut: false }], "Upma, ₹90.00"],
    [
      "what the tile says beside the price, and how many are on the order",
      [{ name: "Club sandwich", diet: "non_veg", gluten_free: false }, "₹320.00", { pick: "Pick bread", inOrder: 2, soldOut: false }],
      "Club sandwich, ₹320.00, non-vegetarian, pick bread, 2 on the order",
    ],
    [
      "egg, in the words its mark says (ADR-623)",
      [{ name: "Lemon tart", diet: "egg", gluten_free: false }, "₹190.00", { pick: null, inOrder: 0, soldOut: false }],
      "Lemon tart, ₹190.00, contains egg",
    ],
    ["sold out says so and nothing else", [coffee, "₹60.00", { pick: null, inOrder: 1, soldOut: true }], "Filter coffee, sold out"],
    [
      "what has run out, after the marks and before the count (ADR-618)",
      [
        { name: "Club sandwich", diet: "non_veg", gluten_free: false },
        "₹320.00",
        { pick: null, runOut: "None left: Bread slices", inOrder: 1, soldOut: false },
      ],
      "Club sandwich, ₹320.00, non-vegetarian, none left: Bread slices, 1 on the order",
    ],
    [
      "sold out by its stock says sold out and nothing else",
      [coffee, "₹60.00", { pick: null, runOut: "None left: Beans", inOrder: 0, soldOut: true }],
      "Filter coffee, sold out",
    ],
  ];
  it.each(cases)("%s", (_name, args, want) => {
    expect(cardLabel(...args)).toBe(want);
  });
});

// ADR-618: what the ledger says has none left is said, and the dish still rings.
describe("runOutText", () => {
  const cases: [string, string[] | undefined, string | null][] = [
    ["nothing said", undefined, null],
    ["nothing run out", [], null],
    ["one", ["Milk"], "None left: Milk"],
    ["one whose name is many: no verb to agree with it", ["Bread slices"], "None left: Bread slices"],
    ["two", ["Bread slices", "Eggs"], "None left: Bread slices and Eggs"],
    ["three", ["Beans", "Cocoa", "Milk"], "None left: Beans, Cocoa and Milk"],
  ];
  it.each(cases)("%s", (_name, names, want) => {
    expect(runOutText(names)).toBe(want);
  });
});

describe("tileRunOut", () => {
  const short = (g: ModifierGroupResponse, runOut: Record<number, string[]>, soldOut: number[] = []): ModifierGroupResponse => ({
    ...g,
    modifiers: g.modifiers.map((m) => ({
      ...m,
      ...(runOut[m.id] ? { run_out: runOut[m.id] } : {}),
      ...(soldOut.includes(m.id) ? { sold_out_by_stock: true } : {}),
    })),
  });
  const cases: [string, Partial<MenuItemResponse>, ModifierGroupResponse[], string[]][] = [
    ["nothing", {}, [], []],
    ["the dish's own", { run_out: ["Bread"] }, [], ["Bread"]],
    ["a default choice's, which a tap rings", {}, [short(group(1, 1, [true, false]), { 10: ["Milk"] })], ["Milk"]],
    ["not a choice a tap leaves out", {}, [short(group(1, 1, [true, false]), { 11: ["Oat milk"] })], []],
    [
      "the dish's and its defaults', in name order, each once",
      { run_out: ["Milk", "Beans"] },
      [short(group(0, 3, [true, true, false]), { 10: ["Milk"], 11: ["cocoa", "Beans"] })],
      ["Beans", "cocoa", "Milk"],
    ],
    ["a default sold out by its stock: why the tile asks", {}, [short(group(1, 1, [true, false]), { 10: ["Almond milk"] }, [10])], ["Almond milk"]],
  ];
  it.each(cases)("%s", (_name, extra, groups, want) => {
    expect(tileRunOut(item(1, "Latte", extra), groups)).toEqual(want);
  });
});

// ADR-618: the server refuses a choice sold out by its stock by its name, so a tap never rings one.
describe("a default sold out by its stock", () => {
  const soldOut = (g: ModifierGroupResponse, ids: number[]): ModifierGroupResponse => ({
    ...g,
    name: "Milk",
    modifiers: g.modifiers.map((m) => (ids.includes(m.id) ? { ...m, sold_out_by_stock: true } : m)),
  });
  const cases: [string, ModifierGroupResponse][] = [
    ["a required group's: somebody has to choose another", soldOut(group(1, 1, [true, false]), [10])],
    ["an optional group's: ringing the rest would leave it out unsaid", soldOut(group(0, 2, [true, false]), [10])],
  ];
  it.each(cases)("%s", (_name, g) => {
    expect(defaultModifiers([g])).toBeNull();
    expect(ringsUpWith([g], "tap", inr(18000))).toBeNull();
    expect(pickText([g])).toBe("Pick milk");
    expect(holdsChoices([g])).toBe(false);
  });

  it("is no matter when it is not a default", () => {
    const g = soldOut(group(1, 1, [true, false]), [11]);
    expect(defaultModifiers([g])).toEqual([{ modifier_id: 10, name: "m0", price: inr(0) }]);
    expect(pickText([g])).toBeNull();
  });
});

describe("the price to take away (ADR-627)", () => {
  const coffee = item(1, "Cold coffee", { price: inr(12000), packing: inr(1000) });
  const tea = item(2, "Tea", { price: inr(4000) });

  it("is rung on food that leaves, never eating in", () => {
    expect(packsFood("takeaway")).toBe(true);
    expect(packsFood("delivery")).toBe(true);
    expect(packsFood("dine_in")).toBe(false);
  });

  it("is the dish's price with its packing, on a tile and in the sheet", () => {
    expect(priceToRing(coffee, true)).toEqual(inr(13000));
    expect(priceToRing(coffee, false)).toEqual(inr(12000));
    // A dish with none is its price either way.
    expect(priceToRing(tea, true)).toEqual(inr(4000));
    expect(packingOf(coffee, true)).toBe(1000);
    expect(packingOf(coffee, false)).toBe(0);
    expect(packingOf(tea, true)).toBe(0);
    expect(packingOf({ ...tea, packing: inr(0) }, true)).toBe(0);
  });

  it("goes on the command only where the order prices it, the unit price the menu's", () => {
    const away = addLineFor(coffee, [], { packs: true });
    expect(away.unit_price).toEqual(inr(12000));
    expect(away.packing).toEqual(inr(1000));
    expect("packing" in addLineFor(coffee, [], { packs: false })).toBe(false);
    expect("packing" in addLineFor(coffee, [])).toBe(false);
    expect("packing" in addLineFor(tea, [], { packs: true })).toBe(false);
  });
});
