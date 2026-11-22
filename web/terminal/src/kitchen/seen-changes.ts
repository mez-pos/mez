// Which changes this display has seen (Phase 19 Task 13b2, ADR-446): a ticket
// voided or noted after it was sent, or moved to another table before it was
// served (ADR-589), flashes CHANGED until a cook taps it, and
// a tap is kept on the device, so a reload does not flash it again. It is
// kept by the change, not the ticket: a later change flashes again.

import type { KitchenTicketResponse } from "../../../shared/api-types";
import { ticketId } from "./board-prefs";

/** Where the seen changes are kept: each ticket's id and the change seen on it. */
export const seenKey = "mez.kitchen.seen";

/** A ticket's id and the last change of it this display has seen. */
export type Seen = ReadonlyMap<string, number>;

/** What a card says of a change: none, one not yet seen (it flashes), or one seen. */
export type ChangeState = "unseen" | "seen" | null;

export function changeState(t: Pick<KitchenTicketResponse, "order_id" | "ticket_seq" | "changed_seq">, seen: Seen): ChangeState {
  const changed = t.changed_seq ?? 0;
  if (changed <= 0) return null;
  return changed > (seen.get(ticketId(t)) ?? 0) ? "unseen" : "seen";
}

/** The most changes kept: a busy day's, across the stations a device is moved between. */
export const SEEN_KEPT = 200;

/**
 * The seen changes once t's is seen: the newest last, and no more than
 * SEEN_KEPT, so the store holds a day's and not a year's, and a device moved
 * to another station and back still knows what it saw at the first.
 */
export function withSeen(seen: Seen, t: Pick<KitchenTicketResponse, "order_id" | "ticket_seq" | "changed_seq">): Map<string, number> {
  const id = ticketId(t);
  const out = new Map(seen);
  out.delete(id);
  out.set(id, t.changed_seq ?? 0);
  for (const old of out.keys()) {
    if (out.size <= SEEN_KEPT) break;
    out.delete(old);
  }
  return out;
}

export function readSeen(storage: Pick<Storage, "getItem"> | null): Map<string, number> {
  try {
    const raw: unknown = JSON.parse(storage?.getItem(seenKey) ?? "{}");
    if (!raw || typeof raw !== "object" || Array.isArray(raw)) return new Map();
    return new Map(Object.entries(raw).filter((e): e is [string, number] => /^[\w-]{1,80}$/.test(e[0]) && Number.isSafeInteger(e[1]) && (e[1] as number) > 0));
  } catch {
    return new Map();
  }
}

/** Keeps the seen changes; a display whose storage is blocked keeps them until it is reloaded. */
export function writeSeen(storage: Pick<Storage, "setItem"> | null, seen: Seen): void {
  try {
    storage?.setItem(seenKey, JSON.stringify(Object.fromEntries(seen)));
  } catch {
    // Blocked or full: the change was seen all the same, for as long as the page is open.
  }
}
