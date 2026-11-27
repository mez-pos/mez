import { describe, expect, it } from "vitest";
import { ApiError } from "../../../shared/api";
import type { EditorItem, MenuEditor } from "../../../shared/api-types";
import {
  choices,
  madeAt,
  cleanShortcode,
  dietOptions,
  formChanged,
  itemFormFrom,
  itemFromSearch,
  itemsOf,
  moved,
  newItemForm,
  chooseCategoryWords,
  chooseStationWords,
  chooseTaxClassWords,
  itemPlaceText,
  priceChange,
  problemOf,
  savedWithout,
  rateText,
  shortcodeRule,
  takeawayPrice,
  unreadablePacking,
  taxClassText,
  toItemInput,
  unreadablePrice,
  viewFromSearch,
  viewWords,
  hsnNeededWords,
  hsnProblem,
  hsnShapeWords,
  categoryNameInUse,
  itemInUseWords,
  itemNameInUse,
} from "./menu-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });

const item = (id: number, category: number, name: string, price: number, extra: Partial<EditorItem> = {}): EditorItem => ({
  id,
  category_id: category,
  name,
  price: inr(price),
  hsn: "",
  tax_class_id: 1,
  station_id: 2,
  course_id: 1,
  active: true,
  modifier_groups: [],
  description: "",
  diet: "",
  gluten_free: false,
  popular: false,
  shortcode: "",
  ...extra,
});

const menu: MenuEditor = {
  version: 7,
  currency: "INR",
  needs_hsn: false,
  rates_by_place: false,
  tax_added_on_top: false,
  till_photos: false,
  stations: [
    { id: 1, code: "bar", name: "Bar", active: false, warn_minutes: 3, late_minutes: 6, skip_preparing: false, ready_when_done: false, kind: "prep" },
    { id: 2, code: "kitchen", name: "Kitchen", active: true, warn_minutes: 8, late_minutes: 15, skip_preparing: false, ready_when_done: false, kind: "prep" },
  ],
  courses: [{ id: 1, number: 1, name: "Mains", active: true }],
  tax_classes: [
    { id: 1, name: "Food", rate: 5000, exempt: false, includes_tax: false, active: true },
    { id: 2, name: "Water", rate: 0, exempt: true, includes_tax: false, active: true },
    { id: 3, name: "Old rate", rate: 12000, exempt: false, includes_tax: false, active: false },
  ],
  categories: [
    { id: 10, name: "Coffee", active: true },
    { id: 11, name: "Breakfast", active: false },
  ],
  items: [item(100, 10, "Latte", 18000), item(101, 10, "Mocha", 20000), item(102, 11, "Dosa", 12000, { station_id: 1 })],
  modifier_groups: [],
};

describe("itemsOf", () => {
  it("lists a category's items in order", () => {
    expect(itemsOf(menu, 10).map((i) => i.name)).toEqual(["Latte", "Mocha"]);
    expect(itemsOf(menu, 99)).toEqual([]);
  });
});

describe("moved", () => {
  const tests: { name: string; index: number; delta: -1 | 1; want: number[] | null }[] = [
    { name: "up", index: 1, delta: -1, want: [2, 1, 3] },
    { name: "down", index: 1, delta: 1, want: [1, 3, 2] },
    { name: "the first cannot go up", index: 0, delta: -1, want: null },
    { name: "the last cannot go down", index: 2, delta: 1, want: null },
    { name: "an index past the end", index: 5, delta: -1, want: null },
  ];
  for (const tt of tests) {
    it(tt.name, () => {
      const ids = [1, 2, 3];
      expect(moved(ids, tt.index, tt.delta)).toEqual(tt.want);
      expect(ids).toEqual([1, 2, 3]);
    });
  }
});

describe("rateText and taxClassText", () => {
  const tests: [number, string][] = [
    [5000, "5%"],
    [18000, "18%"],
    [2500, "2.5%"],
    [12375, "12.375%"],
    [50, "0.05%"],
    [0, "0%"],
  ];
  for (const [rate, want] of tests) {
    it(`words ${rate} as ${want}`, () => expect(rateText(rate)).toBe(want));
  }
  it("names a class with its rate, or as exempt", () => {
    expect(taxClassText(menu.tax_classes[0]!)).toBe("Food, 5%");
    expect(taxClassText(menu.tax_classes[1]!)).toBe("Water, exempt");
    expect(taxClassText({ id: 3, name: "Restaurant 5%", rate: 5000, exempt: false, includes_tax: false, active: true })).toBe("Restaurant 5%");
    expect(taxClassText({ id: 4, name: "Exempt", rate: 0, exempt: true, includes_tax: false, active: true })).toBe("Exempt");
    expect(taxClassText({ id: 5, name: "Food 5%", rate: 18000, exempt: false, includes_tax: false, active: true })).toBe("Food 5%, 18%");
    // Under US sales tax a class's own rate is not charged (ADR-602).
    expect(taxClassText({ id: 6, name: "Sales tax", rate: 0, exempt: false, includes_tax: false, active: true }, true)).toBe("Sales tax, at the venue's rates");
    expect(taxClassText({ id: 7, name: "Groceries", rate: 0, exempt: true, includes_tax: false, active: true }, true)).toBe("Groceries, exempt");
  });
  it("says where a class's prices include its tax, on a bill that adds it to the rest (ADR-684)", () => {
    const mrp = { id: 8, name: "Packaged goods", rate: 18000, exempt: false, includes_tax: true, active: true };
    expect(taxClassText(mrp, false, true)).toBe("Packaged goods, 18%, in the price");
    expect(taxClassText({ ...mrp, name: "MRP 18%" }, false, true)).toBe("MRP 18%, in the price");
    // Where every price holds its tax, one class is not singled out.
    expect(taxClassText(mrp, false, false)).toBe("Packaged goods, 18%");
    // US sales tax is always added at the till: the word means nothing there.
    expect(taxClassText(mrp, true, true)).toBe("Packaged goods, at the venue's rates");
  });
  it("says so on an item's row where the bill adds tax on top", () => {
    const withMRP = { ...menu, tax_classes: [{ ...menu.tax_classes[0]!, rate: 18000, includes_tax: true }] };
    expect(itemPlaceText({ ...withMRP, tax_added_on_top: true }, { station_id: 1, tax_class_id: 1 })).toContain("Food, 18%, in the price");
    expect(itemPlaceText({ ...withMRP, tax_added_on_top: false }, { station_id: 1, tax_class_id: 1 })).not.toContain("in the price");
  });
});

describe("madeAt", () => {
  it("offers every station but an expo, which makes nothing (ADR-453)", () => {
    const stations = [...menu.stations, { ...menu.stations[0]!, id: 9, name: "Pass", kind: "expo" as const }];
    expect(madeAt(stations).map((s) => s.name)).toEqual(menu.stations.map((s) => s.name));
  });
});

describe("choices", () => {
  it("offers the active rows and keeps a retired one already chosen", () => {
    expect(choices(menu.stations, 2).map((s) => s.name)).toEqual(["Kitchen"]);
    expect(choices(menu.stations, 1).map((s) => s.name)).toEqual(["Bar", "Kitchen"]);
  });
});

describe("the item form", () => {
  it("starts a new item in the category in view, its tax class unchosen where there are two, the one station taken (EB-7)", () => {
    expect(newItemForm(menu, 11)).toEqual({
      name: "",
      categoryId: 11,
      price: "",
      packing: "",
      hsn: "",
      taxClassId: 0,
      stationId: 2,
      courseId: 1,
      description: "",
      diet: "",
      glutenFree: false,
      popular: false,
      shortcode: "",
    });
  });
  it("offers the courses in service, and a retired one only to an item that has it", () => {
    const withRetired = {
      ...menu,
      courses: [
        { id: 1, number: 1, name: "Mains", active: false },
        { id: 2, number: 2, name: "Desserts", active: true },
      ],
    };
    expect(newItemForm(withRetired, 10).courseId).toBe(2);
    expect(choices(withRetired.courses, 2).map((c) => c.name)).toEqual(["Desserts"]);
    expect(choices(withRetired.courses, 1).map((c) => c.name)).toEqual(["Mains", "Desserts"]);
  });
  it("starts with nothing chosen on an empty menu, for the server to refuse", () => {
    const empty = { ...menu, stations: [], courses: [], tax_classes: [] };
    expect(newItemForm(empty, 10)).toMatchObject({ taxClassId: 0, stationId: 0, courseId: 0 });
  });
  it("takes the one in service, where only one is: there is nothing to ask", () => {
    const firstRetired = { ...menu, tax_classes: [{ ...menu.tax_classes[0]!, active: false }, menu.tax_classes[1]!] };
    expect(newItemForm(firstRetired, 10).taxClassId).toBe(2);
    // From All items: the one category in service; with two, none, for the owner to choose.
    expect(newItemForm(menu, null).categoryId).toBe(10);
    const two = { ...menu, categories: [...menu.categories, { id: 12, name: "Tea", active: true }] };
    expect(newItemForm(two, null).categoryId).toBe(0);
    const twoStations = { ...menu, stations: menu.stations.map((st) => ({ ...st, active: true })) };
    expect(newItemForm(twoStations, 10).stationId).toBe(0);
    // The pass makes nothing: beside it, the one prep station is the one taken.
    const withPass = { ...menu, stations: [...menu.stations, { ...menu.stations[1]!, id: 3, code: "pass", name: "Pass", kind: "expo" as const }] };
    expect(newItemForm(withPass, 10).stationId).toBe(2);
    // A category in view is kept, a retired one too: the server says what it says of that.
    expect(newItemForm(menu, 11).categoryId).toBe(11);
  });
  it("refuses a new item until its category, tax class and station are chosen, field by field (EB-7)", () => {
    const named = { ...newItemForm(menu, null), name: "Hot chocolate", price: "170" };
    const unchosen = { ...named, categoryId: 0, taxClassId: 0, stationId: 0 };
    expect(toItemInput(unchosen, "INR")).toEqual({ problem: { field: "category_id", message: chooseCategoryWords } });
    expect(toItemInput({ ...unchosen, categoryId: 10 }, "INR")).toEqual({ problem: { field: "tax_class_id", message: chooseTaxClassWords } });
    expect(toItemInput({ ...unchosen, categoryId: 10, taxClassId: 1 }, "INR")).toEqual({ problem: { field: "station_id", message: chooseStationWords } });
    expect(toItemInput({ ...unchosen, categoryId: 10, taxClassId: 1, stationId: 2 }, "INR")).toMatchObject({
      input: { category_id: 10, tax_class_id: 1, station_id: 2 },
    });
  });
  it("finds an item's name in use anywhere on the menu, and says where (EB-4)", () => {
    const latte = itemInUseWords("Coffee", "Latte");
    expect(latte).toBe("Coffee already has an item called Latte. Tickets and bills print the name alone, so the two would read the same.");
    expect(itemNameInUse(menu, null, " LATTE ")).toBe(latte);
    // Renamed to another's name; kept as its own; free; a retired one's is free.
    expect(itemNameInUse(menu, 101, "latte")).toBe(latte);
    expect(itemNameInUse(menu, 100, "Latte")).toBeNull();
    expect(itemNameInUse(menu, null, "Cortado")).toBeNull();
    const retired = { ...menu, items: [item(100, 10, "Latte", 18000, { active: false })] };
    expect(itemNameInUse(retired, null, "Latte")).toBeNull();
    // An item in a retired category is in use still: bringing the category back would make two.
    expect(itemNameInUse(menu, null, "Dosa")).toBe(itemInUseWords("Breakfast", "Dosa"));
  });
  it("finds a category's name in use (EB-4)", () => {
    const coffee = "There is already a category called Coffee. On the till the two would read the same.";
    expect(categoryNameInUse(menu.categories, null, "coffee")).toBe(coffee);
    expect(categoryNameInUse(menu.categories, 10, "COFFEE")).toBeNull();
    expect(categoryNameInUse(menu.categories, 11, "Coffee")).toBe(coffee);
    // Breakfast is retired: its name is free.
    expect(categoryNameInUse(menu.categories, null, "Breakfast")).toBeNull();
  });
  it("refuses a name in use until the owner keeps both, and then says so (EB-4)", () => {
    const form = { ...itemFormFrom(menu.items[1]!), name: "Latte" };
    const inUse = itemNameInUse(menu, 101, form.name);
    expect(toItemInput(form, "INR", false, { inUse, kept: false })).toEqual({ problem: { field: "name", message: inUse } });
    // Asked right after the name, before the fields below it.
    expect(toItemInput({ ...form, categoryId: 0 }, "INR", false, { inUse, kept: false })).toEqual({ problem: { field: "name", message: inUse } });
    expect(toItemInput(form, "INR", false, { inUse, kept: true })).toMatchObject({ input: { name: "Latte", same_name: true } });
    // Nothing asked, nothing sent: not even a yes left over from a clash that has gone.
    const free = toItemInput({ ...form, name: "Cortado" }, "INR");
    expect("input" in free && "same_name" in free.input).toBe(false);
    const gone = toItemInput({ ...form, name: "Cortado" }, "INR", false, { inUse: null, kept: true });
    expect("input" in gone && "same_name" in gone.input).toBe(false);
  });
  it("names where an item is made and how it is taxed, for its row (EB-9)", () => {
    expect(itemPlaceText(menu, { station_id: 2, tax_class_id: 1 })).toBe("Kitchen · Food, 5%");
    // Bar is retired in this menu, and Old rate is: each said so, as the editor says it.
    expect(itemPlaceText(menu, { station_id: 1, tax_class_id: 2 })).toBe("Bar (retired) · Water, exempt");
    expect(itemPlaceText(menu, { station_id: 2, tax_class_id: 3 })).toBe("Kitchen · Old rate, 12% (retired)");
    expect(itemPlaceText({ ...menu, rates_by_place: true }, { station_id: 2, tax_class_id: 1 })).toBe("Kitchen · Food, at the venue's rates");
    expect(itemPlaceText(menu, { station_id: 99, tax_class_id: 1 })).toBe("Food, 5%");
  });
  it("reads an item into the form and back unchanged", () => {
    const latte = menu.items[0]!;
    const form = itemFormFrom(latte);
    expect(form.price).toBe("180.00");
    expect(toItemInput(form, "INR")).toEqual({
      input: {
        category_id: 10,
        name: "Latte",
        price: inr(18000),
        hsn: "",
        tax_class_id: 1,
        station_id: 2,
        course_id: 1,
        description: "",
        diet: "",
        gluten_free: false,
        popular: false,
        shortcode: "",
      },
    });
  });
  it("carries what the card shows, in and out", () => {
    const dosa = item(5, 10, "Masala dosa", 14000, { description: "A crisp rice crepe.", diet: "veg", gluten_free: true, popular: true });
    const form = itemFormFrom(dosa);
    expect(form).toMatchObject({ description: "A crisp rice crepe.", diet: "veg", glutenFree: true, popular: true });
    expect(toItemInput(form, "INR")).toMatchObject({
      input: { description: "A crisp rice crepe.", diet: "veg", gluten_free: true, popular: true },
    });
  });
  it("trims the description and sends a blank one as none", () => {
    const base = { ...newItemForm(menu, 10), taxClassId: 1, name: "Chai", price: "60" };
    expect(toItemInput({ ...base, description: "  Spiced, in milk.  " }, "INR")).toMatchObject({ input: { description: "Spiced, in milk." } });
    expect(toItemInput({ ...base, description: "   " }, "INR")).toMatchObject({ input: { description: "" } });
  });
  it("words the marks, with no mark first", () => {
    expect(dietOptions.map((o) => [o.value, o.label])).toEqual([
      ["", "No mark"],
      ["veg", "Veg"],
      ["non_veg", "Non-veg"],
      ["egg", "Egg"],
      ["vegan", "Vegan"],
    ]);
  });
  it("shows the server's refusal of a mark or a description under its field", () => {
    expect(problemOf(new ApiError("invalid_menu", "Choose veg, non-veg, egg, vegan, or no mark.", 422, "diet"))).toEqual({
      field: "diet",
      message: "Choose veg, non-veg, egg, vegan, or no mark.",
    });
    expect(problemOf(new ApiError("invalid_menu", "Too long.", 422, "description"))).toMatchObject({ field: "description" });
  });
  it("trims the name and the HSN", () => {
    const form = { ...newItemForm(menu, 10), taxClassId: 1, name: "  Chai ", price: "60", hsn: " 996331 " };
    expect(toItemInput(form, "INR")).toMatchObject({ input: { name: "Chai", hsn: "996331", price: inr(6000) } });
  });
  it("refuses an item with no name in the server's words, not the browser's (BO-25)", () => {
    for (const name of ["", "   "]) {
      expect(toItemInput({ ...newItemForm(menu, 10), name, price: "abc" }, "INR")).toEqual({ problem: { field: "name", message: "Give it a name." } });
    }
  });
  it("refuses a price it cannot read before sending anything", () => {
    for (const price of ["", "abc", "12.345", "-5"]) {
      expect(toItemInput({ ...newItemForm(menu, 10), name: "Chai", price }, "INR")).toEqual({ problem: { field: "price", message: unreadablePrice } });
    }
  });
  it("carries the shortcode in and out, lowercase and trimmed", () => {
    const coffee = item(6, 10, "Filter coffee", 6000, { shortcode: "fc" });
    expect(itemFormFrom(coffee).shortcode).toBe("fc");
    const base = { ...newItemForm(menu, 10), taxClassId: 1, name: "Filter coffee", price: "60" };
    expect(toItemInput({ ...base, shortcode: " FC " }, "INR")).toMatchObject({ input: { shortcode: "fc" } });
    expect(toItemInput({ ...base, shortcode: "  " }, "INR")).toMatchObject({ input: { shortcode: "" } });
  });
  it("refuses an HSN typed too long, whole, in the server's words, and never cuts it (EB-8)", () => {
    const base = { ...newItemForm(menu, 10), taxClassId: 1, name: "Filter coffee", price: "60" };
    // Nine digits: cut to eight it was another code that looked right.
    expect(toItemInput({ ...base, hsn: "996331012" }, "INR", true)).toEqual({ problem: { field: "hsn", message: hsnNeededWords } });
    expect(toItemInput({ ...base, hsn: "996331012" }, "INR")).toEqual({ problem: { field: "hsn", message: hsnShapeWords } });
    expect(toItemInput({ ...base, hsn: "" }, "INR", true)).toEqual({ problem: { field: "hsn", message: hsnNeededWords } });
    expect(toItemInput({ ...base, hsn: "" }, "INR")).toMatchObject({ input: { hsn: "" } });
    for (const hsn of ["0901", "996331", "21011120", " 996331 "]) {
      expect(toItemInput({ ...base, hsn }, "INR", true)).toMatchObject({ input: { hsn: hsn.trim() } });
    }
    for (const hsn of ["99633", "9963311", "99633A", "9963 31"]) expect(hsnProblem(hsn, false)).toBe(hsnShapeWords);
  });
  it("refuses a shortcode the server would, before sending anything", () => {
    const base = { ...newItemForm(menu, 10), taxClassId: 1, name: "Filter coffee", price: "60" };
    for (const shortcode of ["12", "f-c", "abcdefghi"]) {
      expect(toItemInput({ ...base, shortcode }, "INR")).toEqual({ problem: { field: "shortcode", message: shortcodeRule } });
    }
  });
  it("shows the server's refusal of a shortcode under its field, a taken one too", () => {
    expect(problemOf(new ApiError("shortcode_taken", "fc is Filter coffee's shortcode.", 409, "shortcode"))).toEqual({
      field: "shortcode",
      message: "fc is Filter coffee's shortcode.",
    });
    expect(problemOf(new ApiError("invalid_menu", shortcodeRule, 422, "shortcode"))).toMatchObject({ field: "shortcode" });
  });
});

describe("cleanShortcode", () => {
  it.each([
    ["", ""],
    ["   ", ""],
    ["fc", "fc"],
    ["FC", "fc"],
    [" Cap ", "cap"],
    ["c2", "c2"],
    ["2x", "2x"],
    ["abcdefgh", "abcdefgh"],
  ])("keeps %j as %j", (raw, want) => {
    expect(cleanShortcode(raw)).toBe(want);
  });
  it.each([["abcdefghi"], ["12"], ["7"], ["f c"], ["f-c"], ["fc."], ["café"], ["चाय"]])("refuses %j", (raw) => {
    expect(cleanShortcode(raw)).toBeNull();
  });
});

describe("priceChange", () => {
  const latte = menu.items[0]!;
  it("says what open tickets keep and what new lines cost", () => {
    expect(priceChange(latte, "200")).toEqual({ was: inr(18000), now: inr(20000) });
  });
  it("says nothing for a new item, the same price, or one it cannot read", () => {
    expect(priceChange(null, "200")).toBeNull();
    expect(priceChange(latte, "180.00")).toBeNull();
    expect(priceChange(latte, "180")).toBeNull();
    expect(priceChange(latte, "18o")).toBeNull();
  });
  it("counts going down to free as a change", () => {
    expect(priceChange(latte, "0")).toEqual({ was: inr(18000), now: inr(0) });
  });
});

describe("formChanged", () => {
  const saved = itemFormFrom(item(5, 10, "Masala dosa", 14000, { hsn: "996331", description: "A crisp rice crepe.", diet: "veg", shortcode: "md" }));
  const blank = newItemForm(menu, 10);

  it.each([
    ["nothing typed", {}],
    ["the same price written another way", { price: "140" }],
    ["the price with spaces round it", { price: " 140.00 " }],
    ["spaces round the name, the HSN and the description", { name: " Masala dosa ", hsn: "996331 ", description: " A crisp rice crepe." }],
    ["the shortcode in capitals", { shortcode: "MD" }],
  ])("is no change for %s", (_, patch) => {
    expect(formChanged(saved, { ...saved, ...patch }, "INR")).toBe(false);
  });

  it.each([
    ["a new name", { name: "Plain dosa" }],
    ["a new price", { price: "150" }],
    ["a price that cannot be read yet", { price: "14o" }],
    ["an emptied price", { price: "" }],
    ["another category", { categoryId: 11 }],
    ["another tax class", { taxClassId: 2 }],
    ["another station", { stationId: 1 }],
    ["an emptied HSN", { hsn: "" }],
    ["a new description", { description: "Crisp." }],
    ["another mark", { diet: "vegan" as const }],
    ["gluten free ticked", { glutenFree: true }],
    ["popular ticked", { popular: true }],
    ["another shortcode", { shortcode: "dosa" }],
    ["an emptied shortcode", { shortcode: "" }],
  ])("is a change for %s", (_, patch) => {
    expect(formChanged(saved, { ...saved, ...patch }, "INR")).toBe(true);
  });

  it("holds a new item's blank form as saved until something is typed", () => {
    expect(formChanged(blank, blank, "INR")).toBe(false);
    expect(formChanged(blank, { ...blank, name: "   " }, "INR")).toBe(false);
    expect(formChanged(blank, { ...blank, name: "Chai" }, "INR")).toBe(true);
    expect(formChanged(blank, { ...blank, price: "60" }, "INR")).toBe(true);
  });
});

describe("savedWithout", () => {
  it("says what did not save, and to set it again", () => {
    expect(savedWithout("Kids sandwich", ["its choices", "its photo"], null)).toBe(
      "Kids sandwich is saved, but its choices and its photo did not. Set them again and save.",
    );
  });
  it("says why, where the server said (ADR-546)", () => {
    const why = "Kids sandwich with No fries would come to -5.00, less than nothing, and could not be sold. Price the choice nearer zero, or the dish higher.";
    expect(savedWithout("Kids sandwich", ["its choices"], why)).toBe(`Kids sandwich is saved, but its choices did not. ${why}`);
  });
});

describe("problemOf", () => {
  const refusal = (code: string, field: string | null = null) =>
    new ApiError(code as ConstructorParameters<typeof ApiError>[0], "The server's words.", 422, field);

  it("puts a field's refusal under that field", () => {
    expect(problemOf(refusal("invalid_menu", "hsn"))).toEqual({ field: "hsn", message: "The server's words." });
  });
  it("puts a refusal of the item's groups under them", () => {
    expect(problemOf(refusal("invalid_menu", "ids")).field).toBe("ids");
  });
  it("puts a refusal about no field over the form", () => {
    expect(problemOf(refusal("item_not_found"))).toEqual({ field: null, message: "The server's words." });
  });
  it("words a stale order, a refusal of permission and anything else", () => {
    expect(problemOf(refusal("menu_order_stale")).message).toMatch(/changed on another screen/);
    expect(problemOf(refusal("forbidden", "menu.edit"))).toEqual({ field: null, message: "Only someone who can edit the menu can do this." });
    expect(problemOf(new Error("boom")).message).toBe("Something went wrong. Try again.");
  });
});

describe("a link to an item", () => {
  const item = (id: number, category: number) => ({ ...menu.items[0]!, id, category_id: category });
  const withItems = { ...menu, items: [item(7, 10), item(12, 11)] };
  it("names it by id", () => {
    expect(itemFromSearch("?item=12", withItems)?.id).toBe(12);
    expect(itemFromSearch("item=7", withItems)?.category_id).toBe(10);
    expect(itemFromSearch("?x=1&item=7", withItems)?.id).toBe(7);
  });
  it("is no item when it names none, or one the menu lacks", () => {
    for (const bad of ["", "?item=", "?item=99", "?item=0", "?item=-1", "?item=1.5", "?item=abc", "?item=7x", "?other=7", "?item=12345678901234567890"]) {
      expect(itemFromSearch(bad, withItems), bad).toBeNull();
    }
  });
});

describe("the view a link asks for", () => {
  it("is items unless it names another", () => {
    expect(viewFromSearch("")).toBe("items");
    expect(viewFromSearch("?view=items")).toBe("items");
    expect(viewFromSearch("?view=choices")).toBe("choices");
    expect(viewFromSearch("?view=setup")).toBe("setup");
    expect(viewFromSearch("view=setup&item=3")).toBe("setup");
  });
  it("ignores a view that is none of them", () => {
    for (const bad of ["?view=", "?view=stations", "?view=SETUP", "?view=setup%00", "?other=setup"]) {
      expect(viewFromSearch(bad), bad).toBe("items");
    }
  });
  it("has words for each view", () => {
    expect(viewWords).toEqual({ items: "Items", choices: "Choices", setup: "Stations and courses" });
  });
});

describe("a dish's packing (ADR-627)", () => {
  const dish = item(5, 10, "Cold coffee", 12000);
  const form = itemFormFrom(dish);

  it("starts empty, and shows what a dish has", () => {
    expect(newItemForm(menu, 10).packing).toBe("");
    expect(form.packing).toBe("");
    expect(itemFormFrom({ ...dish, packing: inr(1000) }).packing).toBe("10.00");
    // None, as the server may say it: an amount of nothing is an empty box, not "0.00".
    expect(itemFormFrom({ ...dish, packing: inr(0) }).packing).toBe("");
  });

  it.each([
    ["10", 1000],
    [" 10.50 ", 1050],
    ["0.5", 50],
  ])("sends %j as the dish's packing", (typed, minor) => {
    expect(toItemInput({ ...form, packing: typed }, "INR")).toMatchObject({ input: { packing: { minor, currency: "INR" } } });
  });

  it.each([[""], ["  "], ["0"], ["0.00"]])("sends none for %j: a save without it clears it", (typed) => {
    const built = toItemInput({ ...form, packing: typed }, "INR");
    expect("input" in built && !("packing" in built.input)).toBe(true);
  });

  it.each([["1o"], ["-10"], ["10.555"], ["ten"]])("refuses %j on its own field, before it is sent", (typed) => {
    expect(toItemInput({ ...form, packing: typed }, "INR")).toEqual({ problem: { field: "packing", message: unreadablePacking } });
  });

  it("is a change only where the server would keep something else", () => {
    const packed = { ...form, packing: "10.00" };
    expect(formChanged(form, { ...form, packing: "0" }, "INR")).toBe(false);
    expect(formChanged(form, { ...form, packing: " " }, "INR")).toBe(false);
    expect(formChanged(packed, { ...packed, packing: "10" }, "INR")).toBe(false);
    expect(formChanged(form, packed, "INR")).toBe(true);
    expect(formChanged(packed, { ...packed, packing: "" }, "INR")).toBe(true);
    expect(formChanged(packed, { ...packed, packing: "1o" }, "INR")).toBe(true);
  });

  it("says the price to take away, where there is one to say", () => {
    expect(takeawayPrice({ ...form, price: "120", packing: "10" }, "INR")).toEqual({ eatIn: inr(12000), packing: inr(1000), takeaway: inr(13000) });
    expect(takeawayPrice({ ...form, price: "120", packing: "" }, "INR")).toBeNull();
    expect(takeawayPrice({ ...form, price: "120", packing: "0" }, "INR")).toBeNull();
    expect(takeawayPrice({ ...form, price: "120", packing: "1o" }, "INR")).toBeNull();
    expect(takeawayPrice({ ...form, price: "", packing: "10" }, "INR")).toBeNull();
  });

  it("puts the server's refusal under the packing box", () => {
    const words = "Give a packing price of zero or more, or leave it empty.";
    expect(problemOf(new ApiError("invalid_menu", words, 422, "packing"))).toEqual({ field: "packing", message: words });
  });
});
