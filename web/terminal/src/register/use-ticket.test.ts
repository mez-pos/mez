import { QueryClient } from "@tanstack/react-query";
import { describe, expect, it } from "vitest";
import type { OrderResponse } from "../../../shared/api-types";
import { newer, openTicketsKey, orderGone, orderQueryKey, resetOrders, withoutLost } from "./use-ticket";

describe("orderGone", () => {
  // ADR-383: the payment that settles a counter sale closes it. The order
  // this till paid stays in front, so its paid panel is not snatched away.
  const cases: ReadonlyArray<{ name: string; missing: boolean; status: OrderResponse["status"] | undefined; paidHere: string | null; gone: boolean }> = [
    { name: "the server no longer has it", missing: true, status: undefined, paidHere: null, gone: true },
    { name: "closed on another till", missing: false, status: "closed", paidHere: null, gone: true },
    { name: "closed by the payment this till took", missing: false, status: "closed", paidHere: "ord_1", gone: false },
    { name: "closed, after this till paid another order", missing: false, status: "closed", paidHere: "ord_2", gone: true },
    { name: "still open", missing: false, status: "open", paidHere: null, gone: false },
    { name: "a table's ticket, paid here and kept open", missing: false, status: "settling", paidHere: "ord_1", gone: false },
    { name: "not read yet", missing: false, status: undefined, paidHere: null, gone: false },
  ];
  it.each(cases)("$name: gone $gone", ({ missing, status, paidHere, gone }) => {
    expect(orderGone({ missing, status }, "ord_1", paidHere)).toBe(gone);
  });

  // An order that went onto another table's bill was never paid here: a payment
  // tried on it and refused marks it as this till's, and must not hold it in front.
  it("is gone once it has joined another bill, whatever this till tried to take on it", () => {
    expect(orderGone({ missing: false, status: "closed", joined: true }, "ord_1", "ord_1")).toBe(true);
    expect(orderGone({ missing: false, status: "closed", joined: false }, "ord_1", "ord_1")).toBe(false);
  });
});

const order = (id: string, lastSeq: number, status: OrderResponse["status"]) => ({ id, last_seq: lastSeq, status }) as OrderResponse;

describe("newer", () => {
  it("keeps the later copy, whichever arrives last", () => {
    const resumed = order("ord_1", 4, "open");
    const staleRead = order("ord_1", 3, "held");
    expect(newer(resumed, staleRead)).toBe(resumed);
    expect(newer(staleRead, resumed)).toBe(resumed);
  });

  it("takes the incoming copy when there is nothing newer", () => {
    const a = order("ord_1", 4, "open");
    expect(newer(undefined, a)).toBe(a);
    expect(newer(order("ord_1", 4, "open"), a)).toBe(a);
    expect(newer(order("ord_2", 9, "open"), a)).toBe(a);
  });
});

describe("resetOrders", () => {
  it("forgets every cached order, and nothing else, so the next read is taken as it comes", async () => {
    const queryClient = new QueryClient();
    queryClient.setQueryData(orderQueryKey("ord_1"), order("ord_1", 9, "open"));
    queryClient.setQueryData(orderQueryKey("ord_2"), order("ord_2", 4, "held"));
    queryClient.setQueryData(openTicketsKey, { orders: [] });

    await resetOrders(queryClient);

    expect(queryClient.getQueryData(orderQueryKey("ord_1"))).toBeUndefined();
    expect(queryClient.getQueryData(orderQueryKey("ord_2"))).toBeUndefined();
    expect(queryClient.getQueryData(openTicketsKey)).toEqual({ orders: [] });
    // A restored backup is behind what the till saw: its copy now wins.
    const restored = order("ord_1", 2, "open");
    expect(newer(queryClient.getQueryData<OrderResponse>(orderQueryKey("ord_1")), restored)).toBe(restored);
  });
});

describe("withoutLost", () => {
  const acme = JSON.stringify({ name: "Acme" });
  const kept = new Map([
    [`ord_1|/buyer|${acme}`, "k1"],
    ["ord_1|/buyer/remove|null", "k2"],
    ["ord_1|/payments|{}", "k3"],
    [`ord_2|/buyer|${acme}`, "k4"],
  ]);

  it("lets go of one order's buyer keys, the set and the remove, and no other key", () => {
    const left = withoutLost(kept, "ord_1", "/buyer");
    expect([...left.values()]).toEqual(["k3", "k4"]);
  });

  it("leaves the map it was given as it was", () => {
    withoutLost(kept, "ord_1", "/buyer");
    expect(kept.size).toBe(4);
  });

  it("is the same keys for an order with none kept", () => {
    expect([...withoutLost(kept, "ord_9", "/buyer").values()]).toEqual(["k1", "k2", "k3", "k4"]);
  });
});
