// The done drawers' words (Phase 19 Task 14b3, ADR-455): a station's tickets
// made today and gone from its pass, and the expo's orders served today
// (Phase 20 Task 25d2, ADR-593). No React here, so it is tested directly.

import type { ExpoOrderResponse, KitchenTicketResponse, OrderEventType } from "../../../shared/api-types";
import type { RealtimeNotice } from "../../../shared/realtime";
import { venueTime } from "../../../shared/venue-clock";
import { stationName } from "./expo-logic";

/** "7:42 PM", on the device's clock as the board's timers are. */
export function timeOf(at: string): string {
  return venueTime(at, null);
}

/**
 * When it went on the pass, and whether it was served: "Ready 7:42 PM ·
 * Served 7:45 PM", or "· Not served" where the venue serves from a pass
 * (`serves`: anything in the drawer was served). A kitchen with no expo
 * serves nothing by a tap, and "Not served" on every row would read as an
 * alarm: there it says when it was ready alone.
 */
export function doneWhen(t: Pick<KitchenTicketResponse, "ready_at" | "served_at">, serves = true): string {
  const ready = t.ready_at ? `Ready ${timeOf(t.ready_at)}` : "Ready";
  if (t.served_at) return `${ready} · Served ${timeOf(t.served_at)}`;
  return serves ? `${ready} · Not served` : ready;
}

/** A ticket in the drawer may be recalled, as from the pass, while it was not served: served, it went to the table. */
export function recallable(t: Pick<KitchenTicketResponse, "status">): boolean {
  return t.status === "ready";
}

/** One Served of an order in the expo's drawer: when it went, and the tickets it took. */
export interface Serving {
  readonly at: string;
  readonly tickets: readonly KitchenTicketResponse[];
}

/**
 * What went of an order, and when (ADR-593): its served tickets by the Served
 * that took them, the first first. One Served takes all that was up at every
 * station, and its tickets share its instant; within one, the order they were
 * sent. A ticket not served is still on the board, and in no Served.
 */
export function servings(o: Pick<ExpoOrderResponse, "tickets">): Serving[] {
  const by = new Map<number, Serving>();
  for (const t of o.tickets) {
    if (!t.served_at) continue;
    const when = Date.parse(t.served_at);
    const s = by.get(when);
    by.set(when, { at: s?.at ?? t.served_at, tickets: [...(s?.tickets ?? []), t] });
  }
  return [...by].sort(([a], [b]) => a - b).map(([, s]) => s);
}

/** "Served 7:45 PM · Kitchen + Bar": when a Served went, and whose food it took, each station once. */
export function servingLine(s: Serving, names: ReadonlyMap<string, string>): string {
  return `Served ${timeOf(s.at)} · ${stationsOf(s.tickets, names)}`;
}

/**
 * An order in the drawer served in part: "Still on the board: Kitchen", its
 * tickets not served, in the kitchen or on the pass, so a coffee served is not
 * read as the whole table's food. Null when all of it went.
 */
export function stillOnBoard(o: Pick<ExpoOrderResponse, "tickets">, names: ReadonlyMap<string, string>): string | null {
  const left = o.tickets.filter((t) => !t.served_at);
  return left.length > 0 ? `Still on the board: ${stationsOf(left, names)}` : null;
}

/** "Kitchen + Bar": each station once, in the order of its first ticket. */
function stationsOf(tickets: readonly Pick<KitchenTicketResponse, "station">[], names: ReadonlyMap<string, string>): string {
  return [...new Set(tickets.map((t) => stationName(names, t.station)))].join(" + ");
}

/**
 * What changes the expo's drawer: a Served or its Undo; a ticket sent to an
 * order served in part, which is then still on the board; a dish voided (a
 * served ticket may be all voided); the party moved, joined or parted, which
 * renames it.
 */
const expoDoneEvents: ReadonlySet<OrderEventType> = new Set([
  "ticket.served",
  "ticket.sent",
  "line.voided",
  "order.table_changed",
  "order.tables_joined",
  "order.tables_parted",
]);

/**
 * Whether the expo's drawer reads the day again on a notice (ADR-593): on what
 * can change it, and on a stream caught up after a gap. The expo hears every
 * event in the venue a kitchen is given (ADR-726), a dish added at any till
 * among them, and the drawer is up to a hundred orders; anything else is caught
 * by its 20 seconds.
 */
export function rereadsExpoDone(notice: RealtimeNotice): boolean {
  if (notice.kind === "resync") return true;
  return notice.kind === "event" && expoDoneEvents.has(notice.message.event.type);
}
