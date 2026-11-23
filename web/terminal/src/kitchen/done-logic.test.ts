import { describe, expect, it } from "vitest";
import type { KitchenTicketResponse } from "../../../shared/api-types";
import type { RealtimeNotice } from "../../../shared/realtime";
import { doneWhen, recallable, rereadsExpoDone, servingLine, servings, stillOnBoard, timeOf } from "./done-logic";

describe("the done drawer (ADR-455)", () => {
  it("says when a ticket went on the pass, and whether it was served", () => {
    const ready = "2026-11-04T14:12:00Z";
    const served = "2026-11-04T14:15:00Z";
    expect(doneWhen({ ready_at: ready, served_at: served })).toBe(`Ready ${timeOf(ready)} · Served ${timeOf(served)}`);
    expect(doneWhen({ ready_at: ready })).toBe(`Ready ${timeOf(ready)} · Not served`);
    // Where nothing is served by a tap, a kitchen with no expo: when it was ready alone.
    expect(doneWhen({ ready_at: ready }, false)).toBe(`Ready ${timeOf(ready)}`);
    expect(timeOf(ready)).toMatch(/^\d{1,2}:\d{2} (AM|PM)$/);
  });

  it("recalls a ticket not served, and not one served", () => {
    expect(recallable({ status: "ready" })).toBe(true);
    expect(recallable({ status: "collected" })).toBe(false);
  });
});

describe("the expo's Done today (ADR-593)", () => {
  const ticket = (seq: number, station: string, servedAt?: string) =>
    ({
      order_id: "ord_A",
      ticket_seq: seq,
      station,
      status: servedAt ? "collected" : "ready",
      served_at: servedAt,
      lines: [],
    }) as unknown as KitchenTicketResponse;
  const names = new Map([
    ["kitchen", "Kitchen"],
    ["bar", "Bar"],
  ]);
  const first = "2026-11-04T14:10:00Z";
  const second = "2026-11-04T14:22:00Z";

  it("says what went by the Served that took it, the first first", () => {
    // The dosa went second though it was sent first; the coffee and the lassi went together.
    const got = servings({ tickets: [ticket(1, "kitchen", second), ticket(2, "bar", first), ticket(4, "grill"), ticket(5, "bar", first)] });
    expect(got.map((s) => [s.at, s.tickets.map((t) => t.ticket_seq)])).toEqual([
      [first, [2, 5]],
      [second, [1]],
    ]);
    expect(servingLine(got[0]!, names)).toBe(`Served ${timeOf(first)} · Bar`);
    expect(servings({ tickets: [] })).toEqual([]);
  });

  it("names each station a Served took once, and one the board does not name by its code", () => {
    const both = servings({ tickets: [ticket(1, "kitchen", first), ticket(2, "bar", first), ticket(3, "kitchen", first), ticket(4, "grill", first)] });
    expect(both.length).toBe(1);
    expect(servingLine(both[0]!, names)).toBe(`Served ${timeOf(first)} · Kitchen + Bar + grill`);
  });

  it("says what of an order is still on the board, and nothing when all of it went", () => {
    const part = { tickets: [ticket(1, "kitchen"), ticket(2, "bar", first), ticket(3, "kitchen"), ticket(4, "bar")] };
    expect(stillOnBoard(part, names)).toBe("Still on the board: Kitchen + Bar");
    expect(stillOnBoard({ tickets: [ticket(2, "bar", first)] }, names)).toBeNull();
  });

  it("takes one instant written two ways as one Served", () => {
    // The same moment, once in UTC and once with an offset and its fraction: one Served, at the first's words.
    const got = servings({ tickets: [ticket(1, "kitchen", "2026-11-04T14:10:00Z"), ticket(2, "bar", "2026-11-04T19:40:00.000+05:30")] });
    expect(got.map((s) => [s.at, s.tickets.length])).toEqual([["2026-11-04T14:10:00Z", 2]]);
  });

  it("reads the day again on a Served, its Undo, a send, a void or a table's change, and on a resync; not on a dish added at a till", () => {
    const event = (type: string) => ({ kind: "event", message: { event: { type } } }) as unknown as RealtimeNotice;
    for (const type of ["ticket.served", "ticket.sent", "line.voided", "order.table_changed", "order.tables_joined", "order.tables_parted"])
      expect(rereadsExpoDone(event(type))).toBe(true);
    for (const type of ["line.added", "ticket.bumped", "ticket.started", "payment.tendered"]) expect(rereadsExpoDone(event(type))).toBe(false);
    expect(rereadsExpoDone({ kind: "resync", from: 4 })).toBe(true);
    expect(rereadsExpoDone({ kind: "menu", version: 2 })).toBe(false);
  });
});
