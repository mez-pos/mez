import { describe, expect, it } from "vitest";
import { putBack, type PutBackMoves } from "./undo-logic";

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
