// How the till draws the menu, as a form (backoffice-settings.md, "On the
// till"; ADR-430): the photo switch, the item dialog's quick notes (Phase 19
// Task 7), and after a payment Fast Cash, the receipt and Next order's
// seconds (Task 9b, ADR-438). The server checks them again; these checks only
// spare a round trip.

import type { TillReceipt, TillSettingsRequest, TillSettingsResponse } from "../../../shared/api-types";
import type { Problem } from "./problem";

/** How many chips the item dialog has room for, and how long each may be: internal/domain/menu's limits. */
export const MAX_QUICK_NOTES = 4;
export const MAX_QUICK_NOTE_CHARS = 30;

export type TillField = "quick_notes" | "fast_cash" | "receipt" | "next_order_seconds";

export const tillFields: readonly TillField[] = ["quick_notes", "fast_cash", "receipt", "next_order_seconds"];

/** Next order's choices: off, or seconds the server takes (3 to 30). */
export const NEXT_ORDER_SECONDS: readonly number[] = [0, 3, 5, 8, 10, 15, 20, 30];

export interface TillForm {
  /** "Show photos on the till". */
  photos: boolean;
  /** One box per chip, in order: "" is a box left unused. Always MAX_QUICK_NOTES long. */
  notes: readonly string[];
  /** Exact cash completes the payment in one tap. */
  fastCash: boolean;
  /** "print": with the payment; "none": only when the cashier asks on the paid panel. */
  receipt: TillReceipt;
  /** Seconds before the paid panel starts the next order by itself; 0 is off. */
  nextOrder: number;
}

export function tillFormFrom(t: TillSettingsResponse): TillForm {
  const notes = t.quick_notes.slice(0, MAX_QUICK_NOTES);
  return {
    photos: t.show_photos,
    notes: [...notes, ...Array<string>(MAX_QUICK_NOTES - notes.length).fill("")],
    fastCash: t.fast_cash,
    receipt: t.receipt,
    nextOrder: t.next_order_seconds,
  };
}

/** The notes as they are sent: trimmed, the empty boxes dropped, in order. */
export function quickNotesOf(notes: readonly string[]): string[] {
  return notes.map((n) => n.trim()).filter((n) => n !== "");
}

export function toTillInput(f: TillForm): TillSettingsRequest {
  return { show_photos: f.photos, quick_notes: quickNotesOf(f.notes), fast_cash: f.fastCash, receipt: f.receipt, next_order_seconds: f.nextOrder };
}

export function tillChanged(draft: TillForm, saved: TillForm): boolean {
  const a = quickNotesOf(draft.notes);
  const b = quickNotesOf(saved.notes);
  return (
    draft.photos !== saved.photos ||
    draft.fastCash !== saved.fastCash ||
    draft.receipt !== saved.receipt ||
    draft.nextOrder !== saved.nextOrder ||
    a.length !== b.length ||
    a.some((n, i) => n !== b[i])
  );
}

/** Next order's choices for the select, with a saved value that is none of them kept in its place. */
export function nextOrderChoices(saved: number): number[] {
  return [...new Set([...NEXT_ORDER_SECONDS, saved])].sort((x, y) => x - y);
}

/** How a Next order choice reads: "Off" or "8 seconds". */
export function nextOrderLabel(seconds: number): string {
  return seconds === 0 ? "Off" : `${seconds} seconds`;
}

/** A box the owner has to fix: its index, and what is wrong with it. */
export interface QuickNoteProblem {
  box: number;
  message: string;
}

/**
 * What is wrong with the boxes, or null. A note too long is named by its
 * box; so is one that repeats an earlier box, which the server would drop
 * without a word (it ignores case, as this does).
 */
export function quickNoteProblem(notes: readonly string[]): QuickNoteProblem | null {
  const seen = new Map<string, number>();
  for (const [box, raw] of notes.entries()) {
    const note = raw.trim();
    if (note === "") continue;
    if ([...note].length > MAX_QUICK_NOTE_CHARS) {
      return { box, message: `Keep quick note ${box + 1} to ${MAX_QUICK_NOTE_CHARS} characters.` };
    }
    const first = seen.get(note.toLowerCase());
    if (first !== undefined) {
      return { box, message: `Quick note ${box + 1} is the same as quick note ${first + 1}.` };
    }
    seen.set(note.toLowerCase(), box);
  }
  return null;
}

export function tillProblem(f: TillForm): Problem<TillField> | null {
  const p = quickNoteProblem(f.notes);
  return p ? { field: "quick_notes", message: p.message } : null;
}

/** What Fast Cash does, for the owner choosing it. */
export function fastCashWords(on: boolean): string {
  return on
    ? "The exact-cash button pays the bill in one tap: no amount to key, no Complete payment."
    : "The exact-cash button fills in the amount; the cashier then taps Complete payment.";
}

/** What each receipt choice does. */
export function receiptWords(r: TillReceipt): string {
  return r === "print"
    ? "The receipt prints with every payment, as a tax invoice must be offered."
    : "No receipt prints unless the guest asks: the cashier taps Print on the paid screen. The cash drawer still opens for cash.";
}

/** What Next order does. */
export function nextOrderWords(seconds: number): string {
  return seconds === 0
    ? "After a payment the till waits for Next order."
    : `After a payment the till starts the next order by itself in ${seconds} seconds, unless the cashier taps anything first.`;
}

/** What the photo switch does, for the owner choosing it. */
export function photosWords(on: boolean): string {
  return on
    ? "A dish with a photo shows it as a band across the top of its tile. The tiles are taller, so fewer dishes fit on the till's screen."
    : "Each tile shows the dish's name and its price, so the whole menu fits on the till's screen. Photos still show on guests' phones.";
}
