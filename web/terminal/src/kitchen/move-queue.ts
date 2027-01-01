// The taps a kitchen board has taken and not yet had answered (ADR-763): kept,
// shown on their cards at once, and sent one after another in the order they
// were made. One is out at a time, because each answer is the whole board and
// an older one must not land over a newer. A slow move holds up the taps
// behind it, and no longer the cook. No React here, so the order of sending
// and each failure are tested directly.

import { isUnreachable } from "../../../shared/api";

/**
 * A button that moves a whole ticket: Start, Ready or Clear on its card, Served and Recall on the pass (where Recall is
 * Clear's too), and an Undo. What was tapped, and not what the card would offer now: started on another screen, a
 * ticket whose Start waits still says Starting.
 */
export type TicketButton = "start" | "ready" | "clear" | "serve" | "recall" | "undo";

/** What a tap is worth as its turn comes: to send, done already, or not to be sent, and why. */
export type Standing = "send" | "done" | { readonly said: string };

export interface Tap {
  /** Whose it is: the ticket's id, or the order's on the expo's board. */
  readonly ticket: string;
  /** The ticket's button it was made on; null for a dish. */
  readonly button: TicketButton | null;
  /** The dish's row it was made on; null for a button. */
  readonly row: string | null;
  /** That row counts its portions: a second tap may mean a second portion, so it is not the same tap. */
  readonly counts: boolean;
  /** Where the ticket goes: onto the pass, off where it is, or nowhere (a Start, a dish). */
  readonly goes: "pass" | "off" | null;
  /** What it moves, as said when it was not sent: "T6", "Masala dosa on T6". */
  readonly what: string;
  /** Looks at the board again, as its turn comes. */
  readonly before: () => Standing;
  /** Sends it; settles once the board has its answer. */
  readonly send: () => Promise<unknown>;
  /** A failure in the kitchen's words. */
  readonly failed: (err: unknown) => string;
  /** An Undo's: offers it again when it was not sent or had no answer, since "tap again" needs something to tap. */
  readonly giveBack?: () => void;
}

/**
 * What became of a tap: kept to be sent; the same as one kept already, and so one tap; or not taken, its ticket being
 * on its way or its row's count not yet known; or the board was left.
 */
export type Taken = "kept" | "same" | "closed" | "left";

export interface MoveQueue {
  readonly keep: (tap: Tap) => Taken;
  /** Lets go of what waits, as the board is left; the one that is out finishes. */
  readonly close: () => void;
  readonly open: () => void;
}

interface MoveQueueEvents {
  /** The taps kept, the one that is out first. */
  readonly onChange: (kept: readonly Tap[]) => void;
  /** A tap was refused, lost or not sent, in the kitchen's words; and those behind it let go, when it had no answer. */
  readonly onFailure: (tap: Tap, text: string, unsent: readonly Tap[]) => void;
}

export function createMoveQueue({ onChange, onFailure }: MoveQueueEvents): MoveQueue {
  let kept: readonly Tap[] = [];
  let running = false;
  let open = true;
  const set = (next: readonly Tap[]) => {
    kept = next;
    onChange(next);
  };

  const sendOne = async (tap: Tap) => {
    try {
      const standing = tap.before();
      if (standing === "done") return;
      if (standing !== "send") {
        onFailure(tap, standing.said, []);
        return;
      }
      await tap.send();
    } catch (err: unknown) {
      // No answer: those behind would each wait as long to fail, or go through minutes late. Refused is its own
      // ticket's affair, and the rest go on.
      const unsent = isUnreachable(err) ? kept.slice(1) : [];
      if (unsent.length > 0) kept = [tap];
      onFailure(tap, tap.failed(err), unsent);
      for (const lost of isUnreachable(err) ? [tap, ...unsent] : []) lost.giveBack?.();
    }
  };
  const run = async () => {
    if (running) return;
    running = true;
    // The tap is shown as taken before it is sent, whatever sending it does.
    await Promise.resolve();
    for (let tap = kept[0]; tap; tap = kept[0]) {
      await sendOne(tap);
      set(kept.slice(1));
    }
    running = false;
  };

  return {
    keep: (tap) => {
      const taken = open ? against(kept, tap) : "left";
      if (taken !== "kept") return taken;
      set([...kept, tap]);
      void run();
      return taken;
    },
    close: () => {
      open = false;
      if (kept.length > 0) set(kept.slice(0, 1));
    },
    open: () => {
      open = true;
    },
  };
}

/** A tap against those kept: a ticket on its way takes no other, and a dish's row one at a time. */
function against(kept: readonly Tap[], tap: Tap): Taken {
  const own = kept.filter((k) => k.ticket === tap.ticket);
  const moving = own.find((k) => k.button !== null);
  if (moving) return moving.button === tap.button ? "same" : "closed";
  if (tap.row !== null && own.some((k) => k.row === tap.row)) return tap.counts ? "closed" : "same";
  return "kept";
}

/** What of a ticket waits for its answer: its own move, by its button, or some of its dishes, by their rows. */
export interface Pending {
  readonly button: TicketButton | null;
  readonly rows: ReadonlySet<string>;
}

/** What waits, by ticket. */
export function pendingOn(kept: readonly Pick<Tap, "ticket" | "button" | "row">[]): ReadonlyMap<string, Pending> {
  return new Map(
    [...new Set(kept.map((k) => k.ticket))].map((id) => {
      const own = kept.filter((k) => k.ticket === id);
      return [id, { button: own.find((k) => k.button !== null)?.button ?? null, rows: new Set(own.flatMap((k) => k.row ?? [])) }];
    }),
  );
}

/** The tickets on their way out of where they are: the keys' next is the one after them. */
export function leavingOf(kept: readonly Tap[]): ReadonlySet<string> {
  return new Set(kept.filter((k) => k.goes !== null).map((k) => k.ticket));
}

/**
 * The last tap that is taking a ticket to the pass, or may be, as its last dish (ADR-451). While there is one
 * Backspace, which recalls the last ticket onto the pass, would bring back the one before it.
 */
export function comingToPass(kept: readonly Tap[]): Tap | null {
  return kept.filter((k) => k.goes === "pass" || k.row !== null).at(-1) ?? null;
}

/** "T7 and T9 were not sent: tap again." */
export function notSentText(what: readonly string[]): string {
  const named = [...new Set(what)];
  // Past three, how many more: the head has room for two lines, and "tap again" is not to be what is cut.
  const last = named.length > 3 ? `${named.length - 2} more` : (named[named.length - 1] ?? "");
  const all = named.length > 1 ? `${named.slice(0, named.length > 3 ? 2 : -1).join(", ")} and ${last}` : last;
  return `${all} ${named.length > 1 ? "were" : "was"} not sent: tap again.`;
}
