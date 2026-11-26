import { describe, expect, it } from "vitest";
import { ApiError } from "../../../shared/api";
import type { StockItem, StockMovement } from "../../../shared/api-types";
import {
  costMeasures,
  countDelta,
  emptyItemForm,
  emptyMovementForm,
  itemFormFrom,
  movementFormFor,
  movementText,
  newRecipeRow,
  receivedText,
  problemOf,
  recipeRowsFrom,
  recipeLine,
  recipeText,
  toItemInput,
  toMovementInput,
  toParts,
} from "./stock-logic";

const beans: StockItem = {
  id: 1,
  name: "Beans",
  unit: "g",
  low_level: 2_000_000,
  active: true,
  on_hand: 4_750_000,
  low: false,
  count_at_close: true,
  cost: { minor: 125000, currency: "INR" },
  sold_out_at_zero: true,
  none_left: false,
};
const milk: StockItem = {
  id: 2,
  name: "Milk",
  unit: "ml",
  low_level: 0,
  active: true,
  on_hand: 0,
  low: false,
  count_at_close: false,
  cost: { minor: 0, currency: "INR" },
  sold_out_at_zero: false,
  none_left: true,
};

describe("toMovementInput", () => {
  it("sends a delivery in thousandths, with no reason", () => {
    expect(toMovementInput("received", { qty: "5000", reason: "spilled", note: " ", cost: "" })).toEqual({ input: { kind: "received", qty: 5_000_000 } });
  });
  it("sends waste with its reason and note", () => {
    expect(toMovementInput("wasted", { qty: "1.5", reason: "other", note: " Dropped the tray ", cost: "" })).toEqual({
      input: { kind: "wasted", qty: 1_500, reason: "other", note: "Dropped the tray" },
    });
  });
  it("lets a correction be negative, and nothing else", () => {
    expect(toMovementInput("adjusted", { qty: "-500", reason: "", note: "Miscount", cost: "" })).toMatchObject({ input: { qty: -500_000 } });
    expect(toMovementInput("received", { ...emptyMovementForm(), qty: "-5" })).toMatchObject({ problem: { field: "qty" } });
    expect(toMovementInput("adjusted", emptyMovementForm())).toMatchObject({ problem: { message: /-500/ } });
  });
  it("refuses an amount it cannot read before sending", () => {
    expect(toMovementInput("counted", { ...emptyMovementForm(), qty: "lots" })).toMatchObject({ problem: { field: "qty" } });
  });
});

describe("a delivery's cost (EB-17, Task 49b)", () => {
  it("opens Receive on the ingredient's cost, and every other form on none", () => {
    expect(movementFormFor("received", beans).cost).toBe("1250.00");
    expect(movementFormFor("received", milk).cost).toBe("");
    expect(movementFormFor("counted", beans)).toEqual(emptyMovementForm());
  });
  it("sends a cost only where it is new, in the ingredient's currency", () => {
    const at = (cost: string) => toMovementInput("received", { ...movementFormFor("received", beans), qty: "1000", cost }, beans.cost);
    expect(at("1300")).toEqual({ input: { kind: "received", qty: 1_000_000, cost: { minor: 130000, currency: "INR" } } });
    // The same as it was, left empty, or nothing: its cost stands, and none is sent.
    expect(at("1250.00")).toEqual({ input: { kind: "received", qty: 1_000_000 } });
    expect(at(" ")).toEqual({ input: { kind: "received", qty: 1_000_000 } });
    expect(at("0")).toEqual({ input: { kind: "received", qty: 1_000_000 } });
    expect(at("a lot")).toMatchObject({ problem: { field: "cost", message: "Type a cost like 60 or 1250.50." } });
  });
  it("sends a first cost for an ingredient with none", () => {
    expect(toMovementInput("received", { qty: "2000", reason: "", note: "", cost: "58.50" }, milk.cost)).toMatchObject({
      input: { cost: { minor: 5850, currency: "INR" } },
    });
  });
  it("ignores a cost on any other form", () => {
    expect(toMovementInput("counted", { qty: "10", reason: "", note: "", cost: "99" }, beans.cost)).toEqual({ input: { kind: "counted", qty: 10_000 } });
  });
  it("says what was received, and the cost when it is new", () => {
    const recorded = (minor: number) => ({ id: 9, delta: 1_000_000, on_hand: 5_750_000, unit_cost: { minor, currency: "INR" } });
    const sent = (minor: number) => ({ cost: { minor, currency: "INR" } });
    expect(receivedText(beans, recorded(125000), {})).toBe("Received 1,000 g of Beans.");
    expect(receivedText(beans, recorded(130000), sent(130000))).toBe("Received 1,000 g of Beans at ₹1,300.00 / kg, its cost from now on.");
    expect(receivedText(milk, { ...recorded(0), delta: 2_000_000 }, {})).toBe("Received 2,000 ml of Milk.");
    // Someone else set 1,300.00 since the page was read, and this delivery sent none: not its doing.
    expect(receivedText(beans, recorded(130000), {})).toBe("Received 1,000 g of Beans.");
  });
});

describe("countDelta", () => {
  it("is what was counted less what the ledger says", () => {
    expect(countDelta("4700", 4_750_000)).toBe(-50_000);
    expect(countDelta("4750", 4_750_000)).toBe(0);
    expect(countDelta("", 4_750_000)).toBeNull();
  });
});

describe("movementText", () => {
  const m = (over: Partial<StockMovement>): StockMovement => ({
    id: 1,
    kind: "received",
    delta: 0,
    staff_id: "s",
    staff_name: "Asha",
    at: "x",
    unit_cost: { minor: 0, currency: "INR" },
    ...over,
  });
  it("words each kind", () => {
    expect(movementText(m({ kind: "received" }), "g")).toBe("Received");
    expect(movementText(m({ kind: "received", unit_cost: { minor: 6400, currency: "INR" } }), "ml")).toBe("Received, costed at ₹64.00 / l");
    expect(movementText(m({ kind: "counted", counted: 4_700_000, unit_cost: { minor: 6400, currency: "INR" } }), "g")).toBe("Counted 4,700 g");
    expect(movementText(m({ kind: "wasted", reason: "spilled" }), "g")).toBe("Wasted: spilled");
    expect(movementText(m({ kind: "counted", counted: 4_700_000 }), "g")).toBe("Counted 4,700 g");
    expect(movementText(m({ kind: "adjusted" }), "g")).toBe("Corrected");
    expect(movementText(m({ kind: "sold" }), "g")).toBe("Sold");
  });
});

describe("the item form", () => {
  it("reads an item in and back out", () => {
    const form = itemFormFrom(beans);
    expect(form).toEqual({ name: "Beans", unit: "g", low: "2000", countAtClose: true, cost: "1250.00", soldOutAtZero: true });
    expect(toItemInput(form, "INR")).toEqual({
      input: {
        name: "Beans",
        unit: "g",
        low_level: 2_000_000,
        count_at_close: true,
        cost: { minor: 125000, currency: "INR" },
        sold_out_at_zero: true,
      },
    });
  });
  it("keeps the owner's sold out at zero through an edit, and a new item starts with it off", () => {
    expect(toItemInput({ ...itemFormFrom(beans), name: "Coffee beans" }, "INR")).toMatchObject({ input: { sold_out_at_zero: true } });
    expect(toItemInput({ ...emptyItemForm(), name: "Ice" }, "INR")).toMatchObject({ input: { sold_out_at_zero: false } });
  });
  it("treats an empty low level as none, and trims the name", () => {
    expect(itemFormFrom(milk).low).toBe("");
    expect(toItemInput({ ...emptyItemForm(), name: " Ice " }, "INR")).toEqual({
      input: { name: "Ice", unit: "g", low_level: 0, count_at_close: false, cost: { minor: 0, currency: "INR" }, sold_out_at_zero: false },
    });
  });
  it("refuses a low level it cannot read", () => {
    expect(toItemInput({ ...emptyItemForm(), low: "some" }, "INR")).toMatchObject({ problem: { field: "low_level" } });
  });
  it("treats an empty cost as not known, and reads one in the venue currency", () => {
    expect(itemFormFrom(milk).cost).toBe("");
    expect(toItemInput({ ...emptyItemForm(), name: "Milk", unit: "ml", cost: " 60 " }, "INR")).toMatchObject({
      input: { cost: { minor: 6000, currency: "INR" } },
    });
    expect(toItemInput({ ...emptyItemForm(), name: "Yen", cost: "60" }, "JPY")).toMatchObject({ input: { cost: { minor: 60, currency: "JPY" } } });
  });
  it("refuses a cost it cannot read", () => {
    for (const cost of ["cheap", "-5", "12.345"]) {
      expect(toItemInput({ ...emptyItemForm(), cost }, "INR")).toMatchObject({ problem: { field: "cost" } });
    }
  });
  it("names what a cost is for", () => {
    expect(costMeasures.g).toEqual({ full: "a kilogram", short: "kg" });
    expect(costMeasures.ml.short).toBe("l");
    expect(costMeasures.each.full).toBe("one");
  });
});

describe("recipes", () => {
  const stock = new Map([
    [1, beans],
    [2, milk],
  ]);
  it("words what a recipe takes", () => {
    expect(
      recipeText(
        [
          { stock_item_id: 1, qty: 18_000 },
          { stock_item_id: 2, qty: 200_000 },
        ],
        stock,
      ),
    ).toBe("Beans 18 g, Milk 200 ml");
    expect(recipeText([], stock)).toBe("");
  });
  it('says a recipe with nothing in it tracks no ingredients, never "Nothing" (BO-9)', () => {
    expect(recipeLine([], stock)).toBe("No ingredients tracked");
    expect(recipeLine([{ stock_item_id: 1, qty: 18_000 }], stock)).toBe(recipeText([{ stock_item_id: 1, qty: 18_000 }], stock));
  });
  it("reads a recipe into rows and back", () => {
    const rows = recipeRowsFrom([{ stock_item_id: 1, qty: 18_500 }]);
    expect(rows[0]).toMatchObject({ stockItemId: 1, qty: "18.5" });
    expect(toParts(rows)).toEqual({ parts: [{ stock_item_id: 1, qty: 18_500 }] });
  });
  it("names the row whose amount cannot be read", () => {
    const rows = [...recipeRowsFrom([{ stock_item_id: 1, qty: 18_000 }]), { ...newRecipeRow(2), qty: "a bit" }];
    expect(toParts(rows)).toMatchObject({ problem: { row: { index: 1, field: "qty" } } });
  });
  it("gives new rows their own keys", () => {
    expect(newRecipeRow().key).not.toBe(newRecipeRow().key);
  });
});

describe("problemOf", () => {
  const refusal = (code: string, field: string | null) => new ApiError(code as ConstructorParameters<typeof ApiError>[0], "The server's words.", 422, field);
  it("puts a field's refusal on it, and a recipe row's on its row", () => {
    expect(problemOf(refusal("invalid_stock", "unit"))).toEqual({ field: "unit", message: "The server's words." });
    expect(problemOf(refusal("invalid_stock", "parts.2.stock_item_id")).row).toEqual({ index: 2, field: "stock_item_id" });
  });
  it("words a refusal of permission, a lost server and anything else", () => {
    expect(problemOf(refusal("forbidden", "stock.manage")).message).toMatch(/manage stock/);
    expect(problemOf(new ApiError("network", "x")).message).toMatch(/Can't reach/);
    expect(problemOf(new Error("boom")).message).toBe("Something went wrong. Try again.");
  });
});
