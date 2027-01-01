// What of a board's taps failed in the last seconds (ADR-764): in words, for
// the head, and by ticket, for the button each was made on. No React here, so
// it is tested directly.

import { notSentText, pendingOn, type Pending, type Tap, type TicketButton } from "./move-queue";

/** A tap as it failed: where it was made, and what it was to move. */
type Tapped = Pick<Tap, "ticket" | "button" | "row" | "what">;

interface Failure {
  /** Whose it is. */
  readonly ticket: string;
  /** In the kitchen's words; null for a tap that was let go unsent, which is named with the others. */
  readonly text: string | null;
  /** The tap; null for words that are of none ("T6 has moved since"). */
  readonly tap: Tapped | null;
}

export type Failures = readonly Failure[];

export const noFailures: Failures = [];

/** A failure more. The same tap failing again the same way takes the place of the first. */
export function withFailure(all: Failures, ticket: string, text: string, tap: Tapped | null = null): Failures {
  const again = (f: Failure) => f.ticket === ticket && f.text === text && f.tap?.button === tap?.button && f.tap?.row === tap?.row;
  return [...all.filter((f) => !again(f)), { ticket, text, tap }];
}

/** The taps let go unsent behind one that had no answer. */
export function withUnsent(all: Failures, taps: readonly Tapped[]): Failures {
  return [...all, ...taps.map((tap) => ({ ticket: tap.ticket, text: null, tap }))];
}

/** Without a ticket's, as it is tapped again. The same list when it had none. */
export function withoutTicket(all: Failures, ticket: string): Failures {
  return all.some((f) => f.ticket === ticket) ? all.filter((f) => f.ticket !== ticket) : all;
}

/**
 * All of it in one line, the same words once; null with none. The newest first, as the head has room for two lines and
 * the tap just made is the one whose answer is looked for. Those not sent are last, and together.
 */
export function failureText(all: Failures): string | null {
  const said = [...new Set(all.flatMap((f) => f.text ?? []).reverse())];
  const unsent = all.flatMap((f) => (f.text === null && f.tap ? [f.tap.what] : []));
  const words = unsent.length > 0 ? [...said, notSentText(unsent)] : said;
  return words.length > 0 ? words.join(" ") : null;
}

/** Where on each ticket a tap failed. */
export function failedOn(all: Failures): ReadonlyMap<string, Pending> {
  return pendingOn(all.flatMap((f) => f.tap ?? []));
}

/**
 * Whether a button wears the mark: the one tapped, and no other. A Start with no answer may have gone through, and the
 * Ready now in its place did not fail.
 */
export const failedAt = (failed: Pending | null, button: TicketButton): boolean => failed?.button === button;
