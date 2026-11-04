// The done drawer's words (Phase 19 Task 14b3, ADR-455): a station's tickets
// made today and gone from its pass. No React here, so it is tested directly.

import type { KitchenTicketResponse } from "../../../shared/api-types";
import { venueTime } from "../../../shared/venue-clock";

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
