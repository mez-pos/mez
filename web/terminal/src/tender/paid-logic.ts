// After payment (T11, Phase 19 Task 9b, ADR-438): when the paid panel starts
// the next order by itself, what the receipt choice shows, and when the exact
// cash button pays at once. Kept out of the screen so it can be tested.

import type { InvoiceResponse } from "../../../shared/api-types";

/** Whole seconds left before the next order starts by itself; 0 once it is time. */
export function secondsLeft(startedAt: number, now: number, seconds: number): number {
  return Math.max(0, Math.ceil((startedAt + seconds * 1000 - now) / 1000));
}

export interface CountdownInputs {
  /** The venue's "Next order" seconds; 0 is off. */
  readonly seconds: number;
  readonly invoiced: boolean;
  readonly busy: boolean;
  readonly failed: boolean;
  /** A table's lines the kitchen has not seen: the cashier must see the warning, not be moved on. */
  readonly unsent: boolean;
  /** Anything tapped on the paid screen stops it: the cashier is doing something. */
  readonly stopped: boolean;
}

/** Whether the paid panel counts down to the next order. */
export function countdownRuns(c: CountdownInputs): boolean {
  return c.seconds > 0 && c.invoiced && !c.busy && !c.failed && !c.unsent && !c.stopped;
}

/**
 * What the receipt choice shows for the invoice: "printed" once the original
 * is on paper (Print a copy is then a reprint, a manager's call); "ask" when
 * the venue prints only on asking and it has not printed (No receipt chosen,
 * Print offered); null with no invoice yet.
 */
export function receiptChoice(invoice: Pick<InvoiceResponse, "receipt_printed"> | undefined): "printed" | "ask" | null {
  if (!invoice) return null;
  return invoice.receipt_printed ? "printed" : "ask";
}

export interface FastCashInputs {
  /** The venue's Fast Cash setting. */
  readonly on: boolean;
  readonly cash: boolean;
  /** A tip may need a manager and changes what exact is: the button only fills the amount then. */
  readonly tip: number;
  /** The split went stale, or something else is in the way of paying. */
  readonly blocked: boolean;
}

/** Whether the exact cash button pays at once, rather than filling the amount. */
export function fastCash(f: FastCashInputs): boolean {
  return f.on && f.cash && f.tip === 0 && !f.blocked;
}
