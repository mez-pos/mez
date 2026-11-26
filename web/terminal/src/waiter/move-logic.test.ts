import { describe, expect, it } from "vitest";
import type { LiveFloorResponse, LiveTableResponse } from "../../../shared/api-types";
import { asksLabel, asksToJoin, canPick, joinHint, moveActions, moveLabel, moveTiles, pickTile } from "./move-logic";

const table = (id: number, name: string, extra: Partial<LiveTableResponse> = {}): LiveTableResponse => ({
  id,
  area_id: 10,
  name,
  seats: 4,
  shape: "square",
  x: 0,
  y: 0,
  status: "free",
  covers: 0,
  orders: [],
  ...extra,
});

const party = table(4, "T4", { status: "ordered", covers: 6, orders: ["ord_A"] });
const floor: LiveFloorResponse = {
  grid: { columns: 6, rows: 4 },
  areas: [{ id: 10, name: "Main", active: true }],
  tables: [
    table(11, "T11", { status: "dirty" }),
    party,
    table(2, "T2"),
    table(5, "T5", { seats: 6 }),
    table(7, "T7", { status: "ordered", joined_to: 4, orders: ["ord_A"] }),
    table(9, "T9", { status: "settling", orders: ["ord_B"] }),
    table(12, "T12", { status: "ordered", orders: ["ord_C"] }),
    table(13, "T13", { status: "ordered", orders: ["ord_C"], joined_to: 12 }),
    table(14, "T14", { status: "seated", orders: ["ord_D", "ord_E"] }),
  ],
};
const tiles = moveTiles(floor, party);
const byName = (name: string) => tiles.find((t) => t.table.name === name)!;

describe("moveTiles", () => {
  it("lists every other table the way people count, with what each is", () => {
    expect(tiles.map((t) => [t.table.name, t.state, t.word])).toEqual([
      ["T2", "free", "Free · 4"],
      ["T5", "free", "Free · 6"],
      ["T7", "joined", "Joined"],
      // A party's own table with its one order: Join may ask about it, being paid or not (the server says).
      ["T9", "party", "Paying"],
      ["T11", "taken", "To clear"],
      ["T12", "party", "Ordered"],
      // Joined to another party, and one with two orders: not a table a tap can mean.
      ["T13", "taken", tiles.find((t) => t.table.name === "T13")!.word],
      ["T14", "taken", "Seated"],
    ]);
  });
});

describe("pickTile", () => {
  it("takes one free table for a transfer, and the next tap replaces it", () => {
    const one = pickTile("transfer", [], byName("T2"));
    expect(one).toEqual([2]);
    expect(pickTile("transfer", one, byName("T5"))).toEqual([5]);
    expect(pickTile("transfer", one, byName("T2"))).toEqual([]);
  });
  it("takes any number for a merge: free ones to join, joined ones to let go", () => {
    const two = pickTile("merge", pickTile("merge", [], byName("T2")), byName("T7"));
    expect(two).toEqual([2, 7]);
    expect(pickTile("merge", two, byName("T2"))).toEqual([7]);
  });
  it("does not take a table with another party, or a joined one for a transfer", () => {
    expect(pickTile("merge", [], byName("T9"))).toEqual([]);
    expect(pickTile("transfer", [], byName("T11"))).toEqual([]);
    expect(pickTile("transfer", [], byName("T7"))).toEqual([]);
  });
});

describe("moveLabel", () => {
  it("names where the party goes", () => {
    expect(moveLabel("transfer", tiles, [5])).toBe("Move to T5");
  });
  it("names what is joined and what is let go", () => {
    expect(moveLabel("merge", tiles, [2])).toBe("Join T2");
    expect(moveLabel("merge", tiles, [2, 5])).toBe("Join T2, T5");
    expect(moveLabel("merge", tiles, [7])).toBe("Let go T7");
    expect(moveLabel("merge", tiles, [5, 7])).toBe("Join T5 and let go T7");
  });
  it("is nothing until a table is picked", () => {
    expect(moveLabel("transfer", tiles, [])).toBeNull();
    expect(moveLabel("merge", tiles, [])).toBeNull();
  });
});

describe("moveActions", () => {
  it("moves the party's order from its table to the one picked", () => {
    expect(moveActions("transfer", "ord_A", party, tiles, [5])).toEqual([{ kind: "move", orderId: "ord_A", from: 4, to: 5 }]);
  });
  it("joins each free table picked and parts each joined one, in turn", () => {
    expect(moveActions("merge", "ord_A", party, tiles, [2, 7])).toEqual([
      { kind: "join", orderId: "ord_A", table: 2 },
      { kind: "part", orderId: "ord_A", table: 7 },
    ]);
  });
  it("does nothing with nothing picked", () => {
    expect(moveActions("transfer", "ord_A", party, tiles, [])).toEqual([]);
  });
});

describe("a table with guests of its own, in Join (ADR-644, 14)", () => {
  it("asks, and is not picked: the question sends its own request", () => {
    expect(asksToJoin("merge", byName("T12"))).toBe(true);
    expect(asksToJoin("merge", byName("T9"))).toBe(true);
    expect(pickTile("merge", [], byName("T12"))).toEqual([]);
    expect(canPick("merge", byName("T12"))).toBe(false);
    expect(moveLabel("merge", tiles, [12])).toBeNull();
    expect(moveActions("merge", "ord_A", party, tiles, [12])).toEqual([]);
  });

  it("is only another party's table in Move: a party moves to a free one", () => {
    expect(asksToJoin("transfer", byName("T12"))).toBe(false);
    expect(canPick("transfer", byName("T12"))).toBe(false);
  });

  it("does not ask of a free table, a joined one, one to clear, one joined elsewhere or one with two orders", () => {
    for (const name of ["T2", "T7", "T11", "T13", "T14"]) expect(asksToJoin("merge", byName(name))).toBe(false);
  });

  it("is named for what a tap does, to someone who cannot see that it is raised", () => {
    expect(asksLabel(byName("T12"))).toBe("T12, Ordered. Asks before its order joins this bill.");
  });

  it("says so under the Join tab", () => {
    expect(joinHint).toBe("Choose free tables to join to this party, or a table with guests to put on this bill. Tap a joined one to let it go.");
  });
});
