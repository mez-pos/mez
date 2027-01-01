// What a ready ticket in the dock offers (ADR-752, 7): which buttons, and the
// word on each. No React here, so the rules are tested directly.

/** A button on a ready ticket, left to right. */
export type PassButton = "serve" | "recall" | "undo" | "clear";

/** A move tapped on the pass, sent or waiting its turn (ADR-763): the one its ticket's button says it is making. */
export type PassMove = "serve" | "recall" | "undo";

interface PassButtonsGiven {
  /** They may move tickets (kitchen.work, ADR-180). */
  readonly canRecall: boolean;
  /** This station serves its own pass: no expo does (ADR-580). */
  readonly canServe: boolean;
  /** Every dish was voided: nothing to run (ADR-534). */
  readonly voided: boolean;
  /** Ready's Undo is on offer, for five seconds (ADR-587), or was tapped and is on its way. */
  readonly undo: boolean;
}

/**
 * Served and Recall; Undo alone in their place for five seconds after Ready;
 * Clear alone for a ticket with nothing left to run; nothing for someone who
 * may only look.
 */
export function passButtons({ canRecall, canServe, voided, undo }: PassButtonsGiven): readonly PassButton[] {
  if (!canRecall) return [];
  if (undo) return ["undo"];
  if (voided) return ["clear"];
  return canServe ? ["serve", "recall"] : ["recall"];
}

/** Whether a button wears a failed tap's mark: the one tapped, not the Recall that has taken a spent Undo's place. Clear is a recall's. */
export const passFailed = (button: PassButton, failed: PassMove | null): boolean => failed !== null && failed === (button === "clear" ? "recall" : button);

/** A button's word, and while its own move is on its way, that it is. `busy` is the move tapped on this ticket. */
export function passWord(button: PassButton, busy: PassMove | null): string {
  switch (button) {
    case "serve":
      return busy === "serve" ? "Serving" : "Served";
    case "recall":
      return busy === "recall" ? "Recalling" : "Recall";
    case "clear":
      return busy === "recall" ? "Clearing" : "Clear";
    case "undo":
      return busy === "undo" ? "Undoing" : "Undo";
  }
}
