// What "Guests at Table T4" needs besides the server (Phase 20 Task 37b2,
// ADR-644, 3; ADR-646): where it is offered, where its stepper opens, what
// Save sends, its words, and what the open sheet holds as the order moves
// under it. The server holds the rule (order.covers_changed): the count the
// sheet saw must still be the order's, and an order saved, invoiced or
// closed takes none. The sheet only offers what the server takes and says a
// refusal in its own words.

import { apiErrorOf } from "../../../shared/api";
import type { ChangeCovers, OrderResponse } from "../../../shared/api-types";
import type { QtyBounds } from "../../../shared/ui/qty-step";
import { wordsOf } from "../register/order-messages";
import { startingCovers } from "./floor-logic";

/** What the stepper can show: Seat's own bounds. The server takes more; nobody seats them from here. */
export const guestsBounds: QtyBounds = { min: 1, max: 99 };

const invoicedWords = "This bill is invoiced: its guests are counted.";

/**
 * Why the order takes no count of its guests, or null while it does: while
 * it is open or part paid. Not once invoiced (the Z-report read the guests
 * with the invoice), saved for later or closed. The words are for a sheet
 * left open as the order changed under it.
 */
export function guestsShut(order: Pick<OrderResponse, "status" | "invoiced">): string | null {
  if (order.invoiced) return invoicedWords;
  if (order.status === "held") return "This order is saved. Resume it to count its guests.";
  if (order.status === "closed") return "This order is closed.";
  return null;
}

/** Whether the order's guests can be counted again: what the till's row and the waiter's button are drawn by. */
export function canCountGuests(order: Pick<OrderResponse, "status" | "invoiced">): boolean {
  return guestsShut(order) === null;
}

/**
 * Where the stepper opens: on the order's own count, or, for an order nobody
 * counted (a table opened by a round paid first), on the table's seats, as
 * Seat does.
 */
export function guestsStart(covers: number, seats: number): number {
  return covers > 0 ? Math.min(covers, guestsBounds.max) : startingCovers(seats);
}

/** What Save sends: the count the sheet saw and the count chosen. Null when there is nothing to send. */
export function guestsChange(seen: number, to: number): ChangeCovers | null {
  if (!Number.isInteger(to) || to < guestsBounds.min || to > guestsBounds.max || to === seen) return null;
  return { from: seen, to };
}

/** "Guests at Table T4 + T7", from the party's name as its screen has it. */
export function guestsTitle(party: string): string {
  return `Guests at ${party}`;
}

const guests = (n: number): string => `${n} ${n === 1 ? "guest" : "guests"}`;

/** The line over the stepper: what the order has before anything is saved. */
export function guestsNow(covers: number): string {
  return covers > 0 ? `${guests(covers)} on the order now.` : "No guest count yet.";
}

/** Said when the order's count moved under an open sheet: the number is the one to look at. */
export function countedElsewhere(covers: number): string {
  return `The guests were counted on another screen: ${covers} now. Look at the number again.`;
}

export interface GuestsFailure {
  readonly text: string;
  /** The order is not as the sheet saw it: read it again. */
  readonly stale: boolean;
  /** The refusal is itself that the count moved: the new count, once read, says it better. */
  readonly counted: boolean;
}

/**
 * A refused Save, in the sheet's words. An invoiced bill is said as what it
 * is to someone counting guests, not the register's "Close it and start a new
 * order" (ADR-645). Anything else is the till's own words, never the server's.
 */
export function guestsFailure(err: unknown): GuestsFailure {
  switch (apiErrorOf(err)?.code) {
    case "covers_mismatch":
      return { text: wordsOf(err), stale: true, counted: true };
    case "order_invoiced":
      return { text: invoicedWords, stale: true, counted: false };
    case "order_held":
    case "order_closed":
    // The order went onto another table's bill since the sheet opened (ADR-644): read it again.
    case "order_joined":
      return { text: wordsOf(err), stale: true, counted: false };
    default:
      return { text: wordsOf(err), stale: false, counted: false };
  }
}

/**
 * What the foot says. A count that moved asks to be looked at (mustard); a
 * refusal failed (red). `counted` marks a refusal that only says the count
 * moved, which the new count replaces once it is read.
 */
export interface GuestsNotice {
  readonly text: string;
  readonly failed: boolean;
  readonly counted: boolean;
}

/** What the open sheet holds: the count it showed, the stepper's number, and what its foot says. */
export interface GuestsSheetState {
  /** The order's count as the sheet last showed it: what Save sends as `from`. */
  readonly seen: number;
  readonly value: number;
  readonly notice: GuestsNotice | null;
}

export function sheetOpened(covers: number, seats: number): GuestsSheetState {
  return { seen: covers, value: guestsStart(covers, seats), notice: null };
}

/**
 * The order's count moved under the sheet (another screen counted the table,
 * or this sheet's own Save landed though its answer was lost): the sheet
 * shows the new count and starts its stepper again from it, so nothing is
 * saved over a number nobody saw. A failure that says something else (the
 * server not reached) is kept, with the count after it: it must not read as
 * another screen's doing.
 */
export function sheetMoved(state: GuestsSheetState, covers: number, seats: number): GuestsSheetState {
  if (covers === state.seen) return state;
  const kept = state.notice?.failed && !state.notice.counted ? state.notice : null;
  const notice: GuestsNotice = kept
    ? { ...kept, text: `${kept.text} ${guestsNow(covers)} Look at the number again.` }
    : { text: countedElsewhere(covers), failed: false, counted: true };
  return { seen: covers, value: guestsStart(covers, seats), notice };
}

/** The stepper was tapped: the number was looked at, so the foot has said its piece. */
export function sheetStepped(state: GuestsSheetState, value: number): GuestsSheetState {
  return { ...state, value, notice: null };
}

/** A Save is on its way: the foot is cleared for its answer. */
export function sheetSaving(state: GuestsSheetState): GuestsSheetState {
  return { ...state, notice: null };
}

/** A Save was refused: the sheet stays as it was, with the refusal at its foot. */
export function sheetRefused(state: GuestsSheetState, failure: GuestsFailure): GuestsSheetState {
  return { ...state, notice: { text: failure.text, failed: true, counted: failure.counted } };
}
