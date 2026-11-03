import { describe, expect, it } from "vitest";
import { changeState, readSeen, SEEN_KEPT, seenKey, withSeen, writeSeen } from "./seen-changes";

const ticket = (changed_seq?: number, ticket_seq = 5) => ({ order_id: "ord_NMRNWWW1", ticket_seq, ...(changed_seq ? { changed_seq } : {}) });

describe("a ticket's change, as this display has seen it (ADR-446)", () => {
  it("is nothing for a ticket nothing changed", () => {
    expect(changeState(ticket(), new Map())).toBeNull();
  });

  it("flashes until seen, and again for a later change", () => {
    expect(changeState(ticket(9), new Map())).toBe("unseen");
    const seen = withSeen(new Map(), ticket(9));
    expect(changeState(ticket(9), seen)).toBe("seen");
    expect(changeState(ticket(12), seen)).toBe("unseen");
  });

  it("keeps the newest, another station's too, and no more than it should", () => {
    const old = new Map([
      ["ord_OTHER001-3", 7],
      ["ord_NMRNWWW1-5", 4],
    ]);
    const seen = withSeen(old, ticket(9));
    // Seen again: moved to the newest. Another station's stays.
    expect([...seen]).toEqual([
      ["ord_OTHER001-3", 7],
      ["ord_NMRNWWW1-5", 9],
    ]);
    expect(old.get("ord_NMRNWWW1-5")).toBe(4); // the store passed in is not changed
    let many: Map<string, number> = new Map();
    for (let n = 1; n <= SEEN_KEPT + 5; n++) many = withSeen(many, ticket(3, n));
    expect(many.size).toBe(SEEN_KEPT);
    expect(many.has("ord_NMRNWWW1-1")).toBe(false);
    expect(many.has(`ord_NMRNWWW1-${SEEN_KEPT + 5}`)).toBe(true);
  });

  it("is kept on the device, and reads nothing it cannot trust", () => {
    const store = new Map<string, string>();
    const storage = { getItem: (k: string) => store.get(k) ?? null, setItem: (k: string, v: string) => void store.set(k, v) };
    writeSeen(storage, new Map([["ord_NMRNWWW1-5", 9]]));
    expect(readSeen(storage)).toEqual(new Map([["ord_NMRNWWW1-5", 9]]));

    for (const raw of ["not json", "[1,2]", "null", '{"ord_X-1":"9"}', '{"ord_X-1":-1}', '{"a b":3}']) {
      store.set(seenKey, raw);
      expect(readSeen(storage), raw).toEqual(new Map());
    }
    expect(readSeen(null)).toEqual(new Map());
    const blocked = {
      setItem: () => {
        throw new Error("blocked");
      },
    };
    expect(() => writeSeen(blocked, new Map())).not.toThrow();
  });
});
