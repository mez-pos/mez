import { describe, expect, it } from "vitest";
import type { MenuItemResponse } from "../../../shared/api-types";
import { byShortcode, menuTakesKey, nextTypedQty, quickHint, quickMatch, quickReadings } from "./find-logic";

const dish = (id: number, name: string, shortcode: string) => ({ id, name, shortcode }) as MenuItemResponse;
const items = [dish(1, "Filter coffee", "fc"), dish(2, "Cappuccino", "cap"), dish(3, "Upma", ""), dish(4, "Twelve B", "12b")];

describe("quickReadings", () => {
  const cases: [string, string, [number, string][]][] = [
    ["a code alone is one", "fc", [[1, "fc"]]],
    ["a quantity and a code", "2 fc", [[2, "fc"]]],
    [
      "no space: the whole as a code first",
      "2fc",
      [
        [1, "2fc"],
        [2, "fc"],
      ],
    ],
    ["with an x", "2 x fc", [[2, "fc"]]],
    ["with a times sign", "3×cap", [[3, "cap"]]],
    ["with a star", "3*cap", [[3, "cap"]]],
    ["any case, any spaces", "  2 FC ", [[2, "fc"]]],
    ["two digits", "12 fc", [[12, "fc"]]],
    [
      "a code that starts with digits",
      "12b",
      [
        [1, "12b"],
        [12, "b"],
        [1, "2b"],
      ],
    ],
    [
      "an x that may be the code's",
      "2xl",
      [
        [1, "2xl"],
        [2, "xl"],
        [2, "l"],
      ],
    ],
    ["digits alone are a quantity, never a code", "12", []],
    ["no zero", "0 fc", []],
    ["three digits is too many", "100 fc", []],
    ["a code too long", "abcdefghi", []],
    ["two words of a name", "filter coffee", []],
    ["nothing", "", []],
  ];
  it.each(cases)("%s", (_name, query, want) => {
    expect(quickReadings(query).map((r) => [r.qty, r.code])).toEqual(want);
  });
});

describe("byShortcode and quickMatch", () => {
  it("finds a dish by its code in any case, never by an empty one", () => {
    expect(byShortcode(items, "FC")?.name).toBe("Filter coffee");
    expect(byShortcode(items, "")).toBeUndefined();
    expect(byShortcode(items, "zz")).toBeUndefined();
  });

  it("matches a typed quantity and code to a dish", () => {
    expect(quickMatch(items, "2 fc")).toEqual({ qty: 2, item: items[0] });
    expect(quickMatch(items, "2fc")).toEqual({ qty: 2, item: items[0] });
    expect(quickMatch(items, "2 12b")).toEqual({ qty: 2, item: items[3] });
    expect(quickMatch(items, "2 zz")).toBeNull();
    expect(quickMatch(items, "upma")).toBeNull();
  });

  it("reaches a code that starts with digits or an x, and still reads a quantity before it", () => {
    const codes = [dish(5, "Seven up", "7up"), dish(6, "Extra large", "2xl"), dish(7, "Large", "xl"), dish(4, "Twelve B", "12b")];
    expect(quickMatch(codes, "12b")).toEqual({ qty: 1, item: codes[3] });
    expect(quickMatch(codes, "7up")).toEqual({ qty: 1, item: codes[0] });
    expect(quickMatch(codes, "3 7up")).toEqual({ qty: 3, item: codes[0] });
    expect(quickMatch(codes, "2xl")).toEqual({ qty: 1, item: codes[1] });
    expect(quickMatch(codes, "3xl")).toEqual({ qty: 3, item: codes[2] });
    expect(quickMatch(codes, "3 x xl")).toEqual({ qty: 3, item: codes[2] });
  });

  it("says what Enter will do", () => {
    expect(quickHint({ qty: 2, item: items[0]! })).toBe("Enter adds 2 × Filter coffee");
  });

  // ADR-618: a dish whose stock has run out still rings; one sold out does not, and the hint does not offer it.
  const states: [string, { soldOut: boolean; runOut: string | null }, string][] = [
    ["nothing to say", { soldOut: false, runOut: null }, "Enter adds 2 × Filter coffee"],
    ["what has run out, after what Enter does", { soldOut: false, runOut: "None left: Beans" }, "Enter adds 2 × Filter coffee · None left: Beans"],
    ["sold out, whatever has run out", { soldOut: true, runOut: "None left: Beans" }, "Filter coffee is sold out"],
  ];
  it.each(states)("%s", (_name, state, want) => {
    expect(quickHint({ qty: 2, item: items[0]! }, state)).toBe(want);
  });
});

describe("nextTypedQty", () => {
  const cases: [string, string | null, string, string | null][] = [
    ["a first digit", null, "3", "3"],
    ["a second digit", "1", "2", "12"],
    ["no third: 99 at most", "12", "5", "12"],
    ["a leading zero is nothing", null, "0", null],
    ["a zero after a digit", "1", "0", "10"],
    ["Backspace takes one off", "12", "Backspace", "1"],
    ["Backspace on the last clears it", "3", "Backspace", null],
    ["Backspace on nothing", null, "Backspace", null],
    ["another key leaves it", "3", "a", "3"],
  ];
  it.each(cases)("%s", (_name, current, key, want) => {
    expect(nextTypedQty(current, key)).toBe(want);
  });
});

describe("menuTakesKey", () => {
  const at = (inField: boolean) => ({ closest: () => (inField ? {} : null) }) as unknown as EventTarget;
  it("takes a key on the page, not in a field or under a dialog", () => {
    expect(menuTakesKey(at(false), false)).toBe(true);
    expect(menuTakesKey(at(true), false)).toBe(false);
    expect(menuTakesKey(at(false), true)).toBe(false);
    expect(menuTakesKey(null, false)).toBe(true);
  });
});
