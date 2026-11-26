import { describe, expect, it } from "vitest";
import { changedBy, noteFromOtherTab } from "./tabs-logic";

const local = { name: "local" };
const session = { name: "session" };

describe("changedBy (EG-6)", () => {
  it("is the new text another tab left under the key", () => {
    expect(changedBy({ key: "mez.cart.k7", newValue: "[1]", storageArea: local }, "mez.cart.k7", local)).toBe("[1]");
  });
  it("is null when the other tab removed the key, or cleared the storage", () => {
    expect(changedBy({ key: "mez.cart.k7", newValue: null, storageArea: local }, "mez.cart.k7", local)).toBeNull();
    expect(changedBy({ key: null, newValue: null, storageArea: local }, "mez.cart.k7", local)).toBeNull();
  });
  it("is nothing for another key, or for the tab's own session storage", () => {
    expect(changedBy({ key: "mez.cart.other", newValue: "[1]", storageArea: local }, "mez.cart.k7", local)).toBeUndefined();
    expect(changedBy({ key: "mez.cart.k7", newValue: "[1]", storageArea: session }, "mez.cart.k7", local)).toBeUndefined();
    expect(changedBy({ key: null, newValue: null, storageArea: session }, "mez.cart.k7", local)).toBeUndefined();
  });
});

describe("noteFromOtherTab (EG-6)", () => {
  it("keeps the text being typed where it says the same note, the space just typed with it", () => {
    expect(noteFromOtherTab("no onion ", "no onion")).toBe("no onion ");
    expect(noteFromOtherTab("no onion ", "no onion ")).toBe("no onion ");
  });
  it("takes the other tab's note where it says another", () => {
    expect(noteFromOtherTab("no onion", "no onion, less spice")).toBe("no onion, less spice");
    expect(noteFromOtherTab("no onion", null)).toBe("");
  });
  it("takes nothing the kitchen could not print from the other tab", () => {
    expect(noteFromOtherTab("", "x".repeat(500))).toBe("");
  });
});
