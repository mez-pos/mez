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

/** How long food has stood on the pass: in time, going cold, or cold (KDS-49). */
export type PassTone = "fresh" | "cooling" | "cold";

/** The owner's two times (ADR-767, 2), fixed, not settings. */
export const PASS_COOLING_MINUTES = 5;
export const PASS_COLD_MINUTES = 10;

/** The tone of a ticket's minutes on the pass. It turns as the minutes it is beside do ("5m", "10m"). */
export function passTone(elapsedMs: number): PassTone {
  if (elapsedMs >= PASS_COLD_MINUTES * 60_000) return "cold";
  return elapsedMs >= PASS_COOLING_MINUTES * 60_000 ? "cooling" : "fresh";
}

/** How a ready ticket is drawn: wide with its buttons, small (its name over its minutes), or counted in "+7 more". */
export type PassFace = "wide" | "small" | "hidden";

/** What a ready ticket takes of the line in each face, in px. */
export interface PassSize {
  readonly wide: number;
  readonly small: number;
  /** Its Undo is on offer, or its tap failed: wide and in view though the others are small. */
  readonly keep: boolean;
}

interface PassFitGiven {
  /** The line's width. */
  readonly room: number;
  /** Between two on the line. */
  readonly gap: number;
  /** What "+7 more" takes. */
  readonly more: number;
  /** Oldest first. */
  readonly tickets: readonly PassSize[];
}

/**
 * The face of each ticket on the pass (KDS-50, ADR-767, 3). All wide when they fit. Else small, oldest first, as many
 * whole as fit, the rest in "+7 more": none is passed over to fit a shorter name after it. One to keep is wide in its
 * place; of more of those than fit, the newest are kept, since theirs is the Undo just offered, and one always is.
 */
export function passFit({ room, gap, more, tickets }: PassFitGiven): readonly PassFace[] {
  const line = (sizes: readonly number[]) => sizes.reduce((sum, size) => sum + size, 0) + gap * Math.max(0, sizes.length - 1);
  if (line(tickets.map((t) => t.wide)) <= room) return tickets.map(() => "wide");
  if (line(tickets.map((t) => (t.keep ? t.wide : t.small))) <= room) return tickets.map((t) => (t.keep ? "wide" : "small"));

  const left = room - more - gap;
  const faces = tickets.map((): PassFace => "hidden");
  let used = 0;
  const takes = (size: number) => used + size + (used > 0 ? gap : 0);
  for (let i = tickets.length - 1; i >= 0; i--) {
    const t = tickets[i];
    if (!t?.keep) continue;
    if (used > 0 && takes(t.wide) > left) break;
    used = takes(t.wide);
    faces[i] = "wide";
  }
  for (const [i, t] of tickets.entries()) {
    if (faces[i] === "wide") continue;
    if (takes(t.small) > left) break;
    used = takes(t.small);
    faces[i] = "small";
  }
  return faces;
}
