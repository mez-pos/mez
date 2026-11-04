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
