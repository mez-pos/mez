import { describe, expect, it } from "vitest";
import { newKey, ticketMemory, ticketOnSignIn } from "./ticket-key";

function memoryStorage() {
  const map = new Map<string, string>();
  return {
    getItem: (k: string) => map.get(k) ?? null,
    setItem: (k: string, v: string) => void map.set(k, v),
    removeItem: (k: string) => void map.delete(k),
    map,
  };
}

describe("newKey", () => {
  it("is 32 hex characters from 16 random bytes", () => {
    expect(newKey((b) => b.fill(0xab))).toBe("ab".repeat(16));
    expect(newKey()).toMatch(/^[0-9a-f]{32}$/);
    expect(newKey()).not.toBe(newKey());
  });
});

const meera = { id: "stf_MEERA001", name: "Meera Iyer" };
const arjun = { id: "stf_ARJUN001", name: "Arjun Mehta" };

describe("ticketMemory", () => {
  it("keeps each person's ticket in front and the last one left, and forgets them", () => {
    const s = memoryStorage();
    const m = ticketMemory(s);
    expect(m.read()).toEqual({ fronts: new Map(), last: null });
    m.write("ord_7K3M9QX2", meera);
    expect(m.read()).toEqual({ fronts: new Map([["stf_MEERA001", "ord_7K3M9QX2"]]), last: { orderId: "ord_7K3M9QX2", by: meera } });
    m.write(null, meera);
    expect(m.read()).toEqual({ fronts: new Map(), last: null });
    expect(s.map.has("mez.terminal.ticket")).toBe(false);
  });

  it("reads a bare order id an earlier build kept, as nobody's left ticket (ADR-573)", () => {
    const s = memoryStorage();
    s.map.set("mez.terminal.ticket", "ord_7K3M9QX2");
    expect(ticketMemory(s).read()).toEqual({ fronts: new Map(), last: { orderId: "ord_7K3M9QX2", by: null } });
  });

  it("keeps an order with nobody signed in as nobody's", () => {
    const s = memoryStorage();
    ticketMemory(s).write("ord_7K3M9QX2", null);
    expect(ticketMemory(s).read()).toEqual({ fronts: new Map(), last: { orderId: "ord_7K3M9QX2", by: null } });
  });

  it("cuts a very long name to what it reads back, rather than losing the ticket", () => {
    const s = memoryStorage();
    ticketMemory(s).write("ord_1", { id: "stf_LONG0001", name: "x".repeat(500) });
    expect(ticketMemory(s).read().last?.by?.name).toHaveLength(200);
    expect(ticketMemory(s).read().fronts.get("stf_LONG0001")).toBe("ord_1");
  });

  it("refuses whatever is not what it writes", () => {
    const s = memoryStorage();
    const good = { order: "ord_1", by: meera };
    for (const bad of [
      "../../api/v1/staff",
      JSON.stringify({ fronts: [], last: { ...good, order: "../x" } }),
      JSON.stringify({ fronts: [], last: { order: "ord_1", by: { id: "../x", name: "M" } } }),
      JSON.stringify({ fronts: [], last: { order: "ord_1", by: { id: "stf_1", name: 7 } } }),
      JSON.stringify({ fronts: [], last: { order: "ord_1", by: 0 } }),
      JSON.stringify({ fronts: [["stf_1"]], last: null }),
      JSON.stringify({ fronts: [["stf_1", "../x"]], last: null }),
      JSON.stringify({ fronts: { __proto__: { polluted: true } }, last: null }),
      JSON.stringify({ fronts: Array.from({ length: 21 }, (_, i) => [`stf_${i}`, "ord_1"]), last: null }),
      JSON.stringify({ fronts: [], last: { order: "o".repeat(65), by: null } }),
      "{not json",
      "[]",
    ]) {
      s.map.set("mez.terminal.ticket", bad);
      expect(ticketMemory(s).read(), bad).toEqual({ fronts: new Map(), last: null });
    }
    expect(({} as { polluted?: boolean }).polluted).toBeUndefined();
  });
  it("works with no storage, and with storage that throws", () => {
    expect(ticketMemory(null).read()).toEqual({ fronts: new Map(), last: null });
    const broken = {
      getItem: () => {
        throw new Error("denied");
      },
      setItem: () => {
        throw new Error("denied");
      },
      removeItem: () => {
        throw new Error("denied");
      },
    };
    const m = ticketMemory(broken);
    expect(() => m.write("ord_1", meera)).not.toThrow();
    expect(m.read()).toEqual({ fronts: new Map(), last: null });
  });
});

// Lock and the ticket in front (ET-11, ADR-573): the person who left a
// ticket has it back; anyone else starts on a blank ticket and is told of
// the last one left. One person's start or sale never touches another's.
describe("ticketOnSignIn", () => {
  /** The memory after a run of writes, as a till would make them. */
  const after = (...writes: [string | null, typeof meera | null][]) => {
    const s = memoryStorage();
    const m = ticketMemory(s);
    for (const [order, by] of writes) m.write(order, by);
    return m.read();
  };

  it("starts blank with nothing kept", () => {
    expect(ticketOnSignIn(after(), "stf_ARJUN001")).toEqual({ front: null, left: null });
  });
  it("gives the person who left it their ticket back, with nothing to tell", () => {
    expect(ticketOnSignIn(after(["ord_19", meera]), "stf_MEERA001")).toEqual({ front: "ord_19", left: null });
  });
  it("starts anyone else blank and tells them of the one left", () => {
    expect(ticketOnSignIn(after(["ord_19", meera]), "stf_ARJUN001")).toEqual({ front: null, left: { orderId: "ord_19", by: meera } });
  });
  it("keeps Meera's when Arjun starts a ticket of his own and leaves it blank", () => {
    const kept = after(["ord_19", meera], [null, arjun]);
    expect(ticketOnSignIn(kept, "stf_MEERA001")).toEqual({ front: "ord_19", left: null });
    expect(ticketOnSignIn(kept, "stf_ARJUN001").left).toEqual({ orderId: "ord_19", by: meera });
  });
  it("keeps Meera's when Arjun rings a sale and closes it", () => {
    const kept = after(["ord_19", meera], ["ord_22", arjun], [null, arjun]);
    expect(ticketOnSignIn(kept, "stf_MEERA001")).toEqual({ front: "ord_19", left: null });
  });
  it("gives each their own back when both left one, and names the other's last", () => {
    const kept = after(["ord_19", meera], ["ord_22", arjun]);
    expect(ticketOnSignIn(kept, "stf_MEERA001")).toEqual({ front: "ord_19", left: { orderId: "ord_22", by: arjun } });
    expect(ticketOnSignIn(kept, "stf_ARJUN001")).toEqual({ front: "ord_22", left: null });
  });
  it("has a ticket taken up in front for both, with nothing to tell either", () => {
    const kept = after(["ord_19", meera], ["ord_19", arjun]);
    expect(ticketOnSignIn(kept, "stf_ARJUN001")).toEqual({ front: "ord_19", left: null });
    expect(ticketOnSignIn(kept, "stf_MEERA001")).toEqual({ front: "ord_19", left: null });
  });
  it("treats a ticket kept by nobody, or nobody signed in, as another's", () => {
    expect(ticketOnSignIn(after(["ord_19", null]), "stf_MEERA001")).toEqual({ front: null, left: { orderId: "ord_19", by: null } });
    expect(ticketOnSignIn(after(["ord_19", meera]), null)).toEqual({ front: null, left: { orderId: "ord_19", by: meera } });
  });
});
