// Reprint a kitchen ticket (Phase 19 Task 16a3, ADR-467): which of an
// order's sent tickets can be printed again, and how each reads in the
// sheet that picks one. No React in this file.

import type { LineResponse, OrderResponse, TicketResponse } from "../../../shared/api-types";

/** A sent ticket as the reprint sheet lists it. */
export interface TicketChoice {
  seq: number;
  /** The station, in words: "Kitchen", "Cold kitchen". */
  station: string;
  /** When it was sent, as an ISO time. */
  at: string;
  /** What is on it still to make: "2 × Masala dosa, 1 × Idli vada". */
  items: string;
}

/**
 * The tickets a reprint can be asked of, newest first: those with a line
 * still to make. A line voided since is left off the copy (its VOIDED slip
 * said so), so a ticket all voided has nothing to print.
 */
export function reprintable(order: Pick<OrderResponse, "tickets" | "lines">): TicketChoice[] {
  const lines = new Map<number, LineResponse>(order.lines.map((l) => [l.id, l]));
  const out: TicketChoice[] = [];
  for (const t of order.tickets) {
    const items = itemsOf(t, lines);
    if (items) out.push({ seq: t.seq, station: stationWords(t.station), at: t.at, items });
  }
  return out.reverse();
}

function itemsOf(t: Pick<TicketResponse, "line_ids">, lines: ReadonlyMap<number, LineResponse>): string {
  return t.line_ids
    .map((id) => lines.get(id))
    .filter((l): l is LineResponse => l !== undefined && l.status !== "voided")
    .map((l) => `${l.qty} × ${l.name}`)
    .join(", ");
}

/** A station's code in words, as the printer heads it: "cold_kitchen" is "Cold kitchen". */
export function stationWords(code: string): string {
  const words = code.replace(/_+/g, " ").trim();
  if (!words) return "Kitchen";
  return words.charAt(0).toUpperCase() + words.slice(1);
}
