// Which row of the rail was just rung, so the rail follows it (ET-6,
// ADR-574): on a long order the dish just tapped lands below the fold, and
// the cashier could not see it went on. Worked out from the rail before and
// after, without React.

/** The rail as the rule reads it: each line's quantity by id, and the lines on their way. */
export interface RailShape {
  /** The order the rail shows; another order brought to the front is not a ring. */
  readonly orderId: string | null;
  readonly lines: ReadonlyMap<number, number>;
  readonly pending: readonly string[];
}

/** A row to bring into sight: a line by its id, or a line on its way by its key. */
export type Rung = { readonly kind: "line"; readonly id: number } | { readonly kind: "pending"; readonly key: string };

/**
 * What was just rung between two shapes of the rail, or null for nothing to
 * follow: a line on its way that was not there (the tap itself), else a
 * line whose quantity went up (the same dish again), else a line that was
 * not there (one rung on another device, or a line on its way arrived). The
 * last of each kind, the newest. Nothing for another order brought to the
 * front, or a rail emptied.
 */
export function justRung(before: RailShape, after: RailShape): Rung | null {
  if (before.orderId !== after.orderId && before.orderId !== null) return null;
  const known = new Set(before.pending);
  const fresh = after.pending.filter((k) => !known.has(k));
  if (fresh.length > 0) return { kind: "pending", key: fresh[fresh.length - 1]! };
  let raised: number | null = null;
  let added: number | null = null;
  for (const [id, qty] of after.lines) {
    const was = before.lines.get(id);
    if (was === undefined) added = id;
    else if (qty > was) raised = id;
  }
  if (raised !== null) return { kind: "line", id: raised };
  // An order first read (nothing known of it before) is not a ring.
  if (added !== null && (before.lines.size > 0 || before.pending.length > 0)) return { kind: "line", id: added };
  return null;
}
