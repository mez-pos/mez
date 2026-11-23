import { describe, expect, it } from "vitest";
import { lineKey, linesOfRequest, parse, serialize, addLine, emptyCart, takeOut } from "./cart-logic";
import { maxGuestNote, noteOf, noteProblem, unprintable } from "./note-logic";
import { toPricing, toRequest } from "./order-logic";

describe("unprintable", () => {
  it("lets through what the kitchen's printer prints, and spells", () => {
    for (const ok of ["No onions, less oil (2/5)!", "café au lait", "₹20 more is fine", "chef’s “special” – yes…", ""]) {
      expect(unprintable(ok)).toBeNull();
    }
  });
  it("finds the first character it would print as ?", () => {
    expect(unprintable("no 🥜 please")).toBe("🥜");
    expect(unprintable("kam मसाला")).toBe("म");
    expect(unprintable("one\ntwo")).toBe("\n");
    expect(unprintable("no​onions")).toBe("​");
    expect(unprintable("\u001b@")).toBe("\u001b");
  });
});

describe("noteProblem", () => {
  it("is null for a note the kitchen can take, and for none", () => {
    expect(noteProblem("")).toBeNull();
    expect(noteProblem("  less spicy  ")).toBeNull();
    expect(noteProblem("x".repeat(maxGuestNote))).toBeNull();
    // Counted once trimmed, as the venue counts it.
    expect(noteProblem(` ${"x".repeat(maxGuestNote)} `)).toBeNull();
  });
  it("says how long a note may be", () => {
    expect(noteProblem("x".repeat(maxGuestNote + 1))).toBe("Keep the note to 140 characters.");
  });
  it("shows a character it cannot print, and names one that does not show", () => {
    expect(noteProblem("no 🥜")).toBe("The kitchen's printer cannot print “🥜”. Use letters, numbers and punctuation.");
    expect(noteProblem("कम")).toBe("The kitchen's printer cannot print “क”. Use letters, numbers and punctuation.");
    expect(noteProblem("a​b")).toBe("The kitchen's printer cannot print a character. Use letters, numbers and punctuation.");
  });
});

describe("noteOf", () => {
  it("is the note trimmed, and nothing for none or one the kitchen could not take", () => {
    expect(noteOf("  no onions ")).toBe("no onions");
    expect(noteOf("   ")).toBe("");
    expect(noteOf("no 🥜")).toBe("");
    expect(noteOf(42)).toBe("");
    expect(noteOf(undefined)).toBe("");
  });
});

describe("a line with a note", () => {
  const dosa = { item_id: 5, modifier_ids: [51], qty: 1 };
  it("is another line from the same dish with another note, or none", () => {
    let cart = addLine(emptyCart, dosa);
    cart = addLine(cart, { ...dosa, note: "no onions" });
    cart = addLine(cart, { ...dosa, note: " no onions " });
    cart = addLine(cart, { ...dosa, note: "extra crispy" });
    expect(cart).toEqual([dosa, { ...dosa, qty: 2, note: "no onions" }, { ...dosa, note: "extra crispy" }]);
    // A line with none keeps the key it had before notes.
    expect(lineKey(dosa)).toBe("5:51");
    expect(lineKey({ ...dosa, note: "no onions" })).toBe("5:51|no onions");
  });
  it("keeps no note the kitchen could not take, nor one of spaces", () => {
    expect(addLine(emptyCart, { ...dosa, note: "no 🥜" })).toEqual([dosa]);
    expect(addLine(emptyCart, { ...dosa, note: "  " })).toEqual([dosa]);
  });
  it("is kept on the phone with its note, and one tampered with comes back without it", () => {
    const cart = addLine(addLine(emptyCart, dosa), { ...dosa, note: "no onions" });
    expect(parse(serialize(cart))).toEqual(cart);
    expect(JSON.parse(serialize(cart))).toEqual([
      { i: 5, m: [51], q: 1 },
      { i: 5, m: [51], q: 1, n: "no onions" },
    ]);
    expect(parse(JSON.stringify([{ i: 5, m: [51], q: 1, n: "no 🥜" }]))).toEqual([dosa]);
    expect(parse(JSON.stringify([{ i: 5, m: [51], q: 1, n: 7 }]))).toEqual([dosa]);
  });
  it("comes back from an order with its note, to order again", () => {
    expect(
      linesOfRequest({
        lines: [
          { ...dosa, note: "no onions" },
          { ...dosa, note: "no 🥜" },
        ],
        note: "a birthday",
      }),
    ).toEqual([{ ...dosa, note: "no onions" }, dosa]);
  });
  it("is taken out of the cart by what the order took, its note and all", () => {
    const cart = addLine(addLine(emptyCart, { ...dosa, qty: 2 }), { ...dosa, note: "no onions" });
    expect(takeOut(cart, [{ ...dosa, note: "no onions" }])).toEqual([{ ...dosa, qty: 2 }]);
  });
});

describe("the order with its notes", () => {
  const priced = (note?: string) => ({
    item: { id: 5, category_id: 1, name: "Masala dosa", price: { minor: 12000, currency: "INR" }, modifier_groups: [] },
    modifiers: [{ modifier_id: 51, name: "Ghee", price: { minor: 2000, currency: "INR" } }],
    qty: 1,
    ...(note === undefined ? {} : { note }),
  });
  it("sends each dish's note and the order's, trimmed", () => {
    expect(toRequest([priced("no onions"), priced("")], "  a birthday ")).toEqual({
      lines: [
        { item_id: 5, modifier_ids: [51], qty: 1, note: "no onions" },
        { item_id: 5, modifier_ids: [51], qty: 1 },
      ],
      note: "a birthday",
    });
  });
  it("sends no note at all for a cart with none, as before notes", () => {
    expect(toRequest([priced()], "   ")).toEqual({ lines: [{ item_id: 5, modifier_ids: [51], qty: 1 }] });
  });
  it("is priced without them: a note costs nothing", () => {
    expect(toPricing([priced("no onions")])).toEqual({ lines: [{ item_id: 5, modifier_ids: [51], qty: 1 }] });
  });
});
