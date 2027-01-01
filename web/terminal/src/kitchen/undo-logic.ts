// Putting a ticket back as it was before it went on the pass (ADR-450,
// ADR-451): recalled, the dish whose tap readied it taken back, and started
// again if it had been Preparing. Three calls, in the one order the server
// takes them (a ticket on the pass refuses a dish). No React here, so the
// sequence is tested directly.

export interface PutBackMoves {
  /** Brings the ticket back from the pass. */
  readonly recall: () => Promise<unknown>;
  /** Takes back the dish whose tap readied the ticket, with its name; null when Ready readied it. */
  readonly dish: { readonly name: string; readonly takeBack: () => Promise<unknown> } | null;
  /** Starts it again; null when it had been New. */
  readonly start: (() => Promise<unknown>) | null;
}

/**
 * Makes the moves, and resolves with what was left undone once the ticket is
 * back, for the cook to finish ("Idli vada not taken back", "not started:
 * tap Start"); empty when all of it went through. Rejects with the recall's
 * failure when the ticket did not come back at all, and then makes nothing
 * else. Half done never says "did not move": that would ask for a tap that
 * moved it twice.
 */
export async function putBack(moves: PutBackMoves): Promise<string[]> {
  await moves.recall();
  const left: string[] = [];
  if (moves.dish) {
    const { name, takeBack } = moves.dish;
    // Refused may be another screen's tap that took it back first: say this one did not, not that it is done.
    await takeBack().catch(() => left.push(`${name} not taken back`));
  }
  if (moves.start) await moves.start().catch(() => left.push("not started: tap Start"));
  return left;
}

/**
 * Where a move's Undo is offered (EK-4, ADR-587): where its ticket went, not a
 * toast at the top. After Ready on the ticket's place on the pass, in the
 * dock, in place of Served and Recall; after a recall on its card, beside
 * Start. Served takes the ticket off the screen, and keeps the toast.
 */
export type UndoPlace = "pass" | "board";

export interface UndoOffer {
  readonly place: UndoPlace;
  /** The move it undoes, counted per ticket: a later move's offer is another. */
  readonly move: number;
  /** Its ticket as said: "T6", "Counter · #0010". */
  readonly where: string;
  readonly run: () => void;
}

/** The Undos on offer, one per ticket, by the ticket's id. */
export type UndoOffers = ReadonlyMap<string, UndoOffer>;

/** With the ticket's offer, in place of any earlier one. */
export function withOffer(offers: UndoOffers, id: string, offer: UndoOffer): UndoOffers {
  return new Map(offers).set(id, offer);
}

/**
 * Without the ticket's offer: whatever it was for when the ticket moves again,
 * or only that move's when its five seconds are up, so an older timer never
 * takes a later offer. The same map when there is nothing to take.
 */
export function withoutOffer(offers: UndoOffers, id: string, move?: number): UndoOffers {
  const offer = offers.get(id);
  if (!offer || (move !== undefined && offer.move !== move)) return offers;
  const next = new Map(offers);
  next.delete(id);
  return next;
}

/** The ticket's Undo at that place, or null. */
export function offeredAt(offers: UndoOffers, id: string, place: UndoPlace): (() => void) | null {
  const offer = offers.get(id);
  return offer && offer.place === place ? offer.run : null;
}

/**
 * What Backspace asks of the ticket put on the pass last. Its Undo, in the five seconds the glass offers it: back as
 * it was, its dishes as they were (KDS-57, ADR-765). After them Recall: to be made again (ADR-597). One voided on the
 * pass is cleared, as its button there says (ADR-534).
 */
export function backAsks(offers: UndoOffers, id: string, voided: boolean): "clear" | "recall" | { readonly undo: () => void } {
  if (voided) return "clear";
  const undo = offeredAt(offers, id, "pass");
  return undo ? { undo } : "recall";
}

/**
 * Where a recall's Undo is seen: on the card, when the ticket starts on the
 * page in view; on another page the toast has it; not yet measured, wait.
 */
export function boardUndoAt(page: number | undefined, shown: number): "card" | "toast" | "wait" {
  if (page === undefined) return "wait";
  return page === shown ? "card" : "toast";
}
