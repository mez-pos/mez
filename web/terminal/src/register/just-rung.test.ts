import { describe, expect, it } from "vitest";
import { justRung, type RailShape } from "./just-rung";

const shape = (orderId: string | null, lines: [number, number][], pending: string[] = []): RailShape => ({
  orderId,
  lines: new Map(lines),
  pending,
});

// The rail follows the line just rung (ET-6, ADR-574).
describe("justRung", () => {
  it("follows a tap: the line on its way that was not there", () => {
    expect(justRung(shape("o1", [[2, 1]]), shape("o1", [[2, 1]], ["k1"]))).toEqual({ kind: "pending", key: "k1" });
  });

  it("follows the first tap of a new order, before it has an id", () => {
    expect(justRung(shape(null, []), shape(null, [], ["k1"]))).toEqual({ kind: "pending", key: "k1" });
  });

  it("follows the same dish again: the line raised", () => {
    expect(
      justRung(
        shape("o1", [
          [2, 1],
          [5, 1],
        ]),
        shape("o1", [
          [2, 2],
          [5, 1],
        ]),
      ),
    ).toEqual({ kind: "line", id: 2 });
  });

  it("follows a line on its way as it arrives", () => {
    expect(
      justRung(
        shape("o1", [[2, 1]], ["k1"]),
        shape("o1", [
          [2, 1],
          [7, 1],
        ]),
      ),
    ).toEqual({ kind: "line", id: 7 });
  });

  it("follows the first line of an order that had none known but its tap", () => {
    expect(justRung(shape(null, [], ["k1"]), shape("o1", [[2, 1]]))).toEqual({ kind: "line", id: 2 });
  });

  it("does not move for an order brought to the front, or first read", () => {
    expect(justRung(shape("o1", [[2, 1]]), shape("o2", [[9, 1]]))).toBeNull();
    expect(justRung(shape("o1", []), shape("o1", [[9, 1]]))).toBeNull();
  });

  it("does not move for a line lowered, removed or unchanged", () => {
    expect(justRung(shape("o1", [[2, 2]]), shape("o1", [[2, 1]]))).toBeNull();
    expect(
      justRung(
        shape("o1", [
          [2, 1],
          [5, 1],
        ]),
        shape("o1", [[2, 1]]),
      ),
    ).toBeNull();
    expect(justRung(shape("o1", [[2, 1]], ["k1"]), shape("o1", [[2, 1]], ["k1"]))).toBeNull();
  });
});
