import { describe, expect, it } from "vitest";
import type { PendingLine } from "./ticket-queue";
import { carryOver, followedWords, followJoined } from "./follow-logic";

describe("followJoined", () => {
  it("goes to the bill an order joined, and says which by their numbers", () => {
    expect(followJoined({ number: 2, joined_into: { id: "ord_STAYS", number: 1 } })).toEqual({
      to: "ord_STAYS",
      words: "Order #0002 is on bill #0001 now. This is that bill.",
    });
  });

  it("goes nowhere from an order that joined nothing, closed or not, or one not read", () => {
    expect(followJoined({ number: 2 })).toBeNull();
    expect(followJoined(undefined)).toBeNull();
  });

  it("names neither by an ord_ id where one has no number", () => {
    const old = followJoined({ number: 0, joined_into: { id: "ord_STAYS" } });
    expect(old).toEqual({ to: "ord_STAYS", words: "This order is on another table's bill now. This is that bill." });
    expect(followJoined({ number: 7, joined_into: { id: "ord_STAYS" } })?.words).toBe("Order #0007 is on another table's bill now. This is that bill.");
    expect(old?.words).not.toMatch(/ord_/);
  });
});

describe("carryOver", () => {
  const line = (key: string, extra: Partial<PendingLine> = {}): PendingLine => ({
    key,
    command: { item_id: 1, qty: 1 } as PendingLine["command"],
    status: "failed",
    ...extra,
  });

  it("rings up again what the order that went refused, and leaves what may have landed", () => {
    const refused = line("a");
    const noted = line("b", { note: { text: "no sugar", key: "n" } });
    const lost = line("c", { uncertain: true });
    expect(carryOver([refused, noted, lost])).toEqual({ again: [refused, noted], unsure: 1 });
  });

  it("has nothing to carry from an order with nothing waiting", () => {
    expect(carryOver([])).toEqual({ again: [], unsure: 0 });
  });

  it("does not ring up again a line still on its way: only a settled queue is carried", () => {
    expect(carryOver([line("a", { status: "adding" })])).toEqual({ again: [], unsure: 1 });
  });
});

describe("followedWords", () => {
  const base = "Order #0009 is on bill #0008 now. This is that bill.";
  it("says only where the order went when nothing was waiting", () => {
    expect(followedWords(base, 0, 0)).toBe(base);
  });
  it("says what it rang up again, and what a person must check", () => {
    expect(followedWords(base, 1, 0)).toBe(`${base} 1 dish not yet sent was rung up on it.`);
    expect(followedWords(base, 3, 0)).toBe(`${base} 3 dishes not yet sent were rung up on it.`);
    expect(followedWords(base, 0, 2)).toBe(`${base} 2 dishes may not have gone: check the bill.`);
    expect(followedWords(base, 2, 1)).toBe(`${base} 2 dishes not yet sent were rung up on it. 1 dish may not have gone: check the bill.`);
  });
});
