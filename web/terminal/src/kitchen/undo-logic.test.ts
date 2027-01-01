import { describe, expect, it } from "vitest";
import { backAsks, boardUndoAt, offeredAt, putBack, withOffer, withoutOffer, type PutBackMoves, type UndoOffer, type UndoOffers } from "./undo-logic";

// Each move records itself, and fails when told to.
const rig = (fail: readonly string[] = []) => {
  const made: string[] = [];
  const move = (name: string) => () => {
    made.push(name);
    return fail.includes(name) ? Promise.reject(new Error(name)) : Promise.resolve();
  };
  return { made, move };
};

describe("putting a ticket back (ADR-450, ADR-451)", () => {
  it("recalls, takes the dish back and starts it again, in that order", async () => {
    const { made, move } = rig();
    const moves: PutBackMoves = { recall: move("recall"), dish: { name: "Idli vada", takeBack: move("undone") }, start: move("start") };
    await expect(putBack(moves)).resolves.toEqual([]);
    expect(made).toEqual(["recall", "undone", "start"]);
  });

  it("makes only the moves it is given: Ready's undo has no dish, New's no start", async () => {
    const { made, move } = rig();
    await expect(putBack({ recall: move("recall"), dish: null, start: null })).resolves.toEqual([]);
    expect(made).toEqual(["recall"]);
  });

  it("makes nothing more when the ticket did not come back", async () => {
    const { made, move } = rig(["recall"]);
    await expect(putBack({ recall: move("recall"), dish: { name: "Idli vada", takeBack: move("undone") }, start: move("start") })).rejects.toThrow("recall");
    expect(made).toEqual(["recall"]);
  });

  it("says what is left when half of it went through, and still makes the rest", async () => {
    const { made, move } = rig(["undone"]);
    await expect(putBack({ recall: move("recall"), dish: { name: "Idli vada", takeBack: move("undone") }, start: move("start") })).resolves.toEqual([
      "Idli vada not taken back",
    ]);
    expect(made).toEqual(["recall", "undone", "start"]);

    const both = rig(["undone", "start"]);
    await expect(
      putBack({ recall: both.move("recall"), dish: { name: "Idli vada", takeBack: both.move("undone") }, start: both.move("start") }),
    ).resolves.toEqual(["Idli vada not taken back", "not started: tap Start"]);
  });
});

describe("an Undo by its ticket (EK-4, ADR-587)", () => {
  const none: UndoOffers = new Map();
  const offer = (place: UndoOffer["place"], move: number): UndoOffer => ({ place, move, where: "T6", run: () => undefined });

  it("is offered where the ticket went: on the pass after Ready, on the board after a recall", () => {
    const ready = offer("pass", 1);
    const offers = withOffer(none, "a", ready);
    expect(offeredAt(offers, "a", "pass")).toBe(ready.run);
    expect(offeredAt(offers, "a", "board")).toBeNull();
    expect(offeredAt(offers, "b", "pass")).toBeNull();
    // The map it was given is not changed.
    expect(none.size).toBe(0);
  });

  it("is one per ticket: a later move's offer takes the place of the earlier", () => {
    const offers = withOffer(withOffer(none, "a", offer("pass", 1)), "a", offer("board", 2));
    expect(offeredAt(offers, "a", "pass")).toBeNull();
    expect(offers.get("a")?.move).toBe(2);
  });

  it("goes when its five seconds are up, unless a later move's offer took its place", () => {
    const offers = withOffer(none, "a", offer("pass", 1));
    expect(withoutOffer(offers, "a", 1).has("a")).toBe(false);
    const later = withOffer(offers, "a", offer("board", 2));
    // The first offer's timer runs out on the second: it stays.
    expect(withoutOffer(later, "a", 1)).toBe(later);
  });

  it("goes at once when the ticket moves again, whatever move it was for", () => {
    const offers = withOffer(none, "a", offer("pass", 3));
    expect(withoutOffer(offers, "a").has("a")).toBe(false);
    expect(withoutOffer(offers, "b")).toBe(offers);
  });

  it("is Backspace's too while the glass offers it, and Recall after (KDS-57)", () => {
    const ready = offer("pass", 1);
    const offers = withOffer(none, "a", ready);
    expect(backAsks(offers, "a", false)).toEqual({ undo: ready.run });
    // Its five seconds up, or readied on another screen: made again.
    expect(backAsks(none, "a", false)).toBe("recall");
    expect(backAsks(offers, "b", false)).toBe("recall");
    // Voided since it was ready: nothing to put back.
    expect(backAsks(offers, "a", true)).toBe("clear");
  });

  // After a recall the Undo is on the card when its card is on the page in view; on another, the toast has it.
  it.each([
    [undefined, 0, "wait"],
    [0, 0, "card"],
    [2, 2, "card"],
    [0, 2, "toast"],
    [3, 1, "toast"],
  ] as const)("a recalled ticket starting on page %s, page %i in view: %s", (page, shown, want) => {
    expect(boardUndoAt(page, shown)).toBe(want);
  });
});
