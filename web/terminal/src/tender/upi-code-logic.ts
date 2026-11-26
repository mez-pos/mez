// The venue's UPI code on a payment's wait (Phase 20 Task 38b, ADR-656 and
// ADR-657): whether it is offered, where it is read, and what the wait
// shows of it. The server makes the link and draws it; nothing here knows
// what a UPI link holds, and the till carries no QR code of its own. No
// React in this file.
//
// The code moves no money and tells the till nothing: Mark as paid is what
// records the payment, as before. So nothing here ever says "paid".

import { ApiError } from "../../../shared/api";
import type { PaymentMethod, UpiCodeResponse } from "../../../shared/api-types";
import { svgImage } from "./ebill-logic";

/** Whether a payment's wait shows the venue's UPI code: a UPI payment, at a venue that says a code can be made. */
export function offersUpiCode(venueUpiCode: boolean | undefined, method: PaymentMethod): boolean {
  return venueUpiCode === true && method === "upi";
}

/** Where one payment's code is read: its part of the bill and its tip, apart, in whole minor units. */
export function upiCodePath(orderId: string, amount: number, tip: number): string {
  return `/api/v1/orders/${encodeURIComponent(orderId)}/upi-code?amount=${amount}&tip=${tip}`;
}

/** What the wait shows of the code. */
export type UpiCodeView =
  /** No code here: the card as it always was, the guest on the venue's own code. */
  | { kind: "none" }
  | { kind: "drawing" }
  | { kind: "shown"; image: string; payee: string; address: string }
  /**
   * No code, and why, as a fact: what to do about it is the screen's to
   * say, in the words of its own buttons (the till's wait has Cancel, the
   * waiter's sheet Close). `again` when asking once more may help; without
   * it the sum itself is no longer one to pay, and the screen says so and
   * stops telling the guest to pay it.
   */
  | { kind: "failed"; words: string; again: boolean };

export interface UpiCodeInput {
  offered: boolean;
  /**
   * The payment as it stands needs a manager who has not been asked: its
   * tip went over the venue's ceiling while the wait was up (the bill was
   * part paid elsewhere). No code is shown for a sum nobody may record.
   */
  needsManager: boolean;
  /** What this payment takes of the bill, as the screen has it now, in minor units. */
  amount: number;
  /** The tip on top of it. */
  tip: number;
  currency: string;
  data: UpiCodeResponse | undefined;
  error: unknown;
}

/** Whether the code is asked for at all: only for a payment that could be recorded as it stands. */
export function asksUpiCode({ offered, needsManager, amount }: Pick<UpiCodeInput, "offered" | "needsManager" | "amount">): boolean {
  return offered && !needsManager && amount > 0;
}

const notDrawn = "The code could not be drawn. The guest can scan the venue's own code.";

/**
 * A code is shown only for the sum the screen names beside it: one for
 * another sum is worse than none, since the guest pays what the code says.
 *
 * In order: a payment that cannot be recorded as it stands shows none,
 * whatever was drawn for it before; a refusal the server gave for itself
 * outranks a code drawn earlier (the order was put aside, the bill owes
 * less); a code that is right stays in view when the server is merely not
 * reached while asking again.
 */
export function upiCodeView({ offered, needsManager, amount, tip, currency, data, error }: UpiCodeInput): UpiCodeView {
  if (!offered) return { kind: "none" };
  if (needsManager) {
    return { kind: "failed", words: "The tip is over the venue's limit for this payment now, so no code is shown.", again: false };
  }
  // A split gone stale under the wait leaves nothing to collect: no code is asked for, so none is coming.
  if (amount <= 0) return { kind: "failed", words: "The bill changed under this payment, so no code is shown.", again: false };
  if (error instanceof ApiError && !error.unreachable) {
    switch (error.code) {
      // The venue's address went since the till read the venue: the wait as it was, nothing to say.
      case "no_upi_code":
        return { kind: "none" };
      // Part of the bill was paid on another device: the same sum asked again is refused again.
      case "over_tender":
        return { kind: "failed", words: "The bill owes less than this now, so no code is shown.", again: false };
      case "order_held":
        return { kind: "failed", words: "This order was put aside and takes no payment until it is brought back, so no code is shown.", again: false };
      default:
        return { kind: "failed", words: notDrawn, again: true };
    }
  }
  if (data) {
    if (data.amount.minor !== amount + tip || data.amount.currency !== currency) return { kind: "failed", words: notDrawn, again: true };
    return { kind: "shown", image: svgImage(data.svg), payee: data.payee, address: data.address };
  }
  if (error === null || error === undefined) return { kind: "drawing" };
  if (error instanceof ApiError) {
    return { kind: "failed", words: "The code could not be drawn: the server can't be reached. The guest can scan the venue's own code.", again: true };
  }
  return { kind: "failed", words: notDrawn, again: true };
}
