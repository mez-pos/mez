// The words beside the Z-report chosen in the list (Phase 19 Task 18c1, R2):
// its tips, pooled or not. Every figure is the server's.

import type { TipPoolResponse } from "../../../shared/api-types";
import { formatMoney } from "../../../shared/money";

/**
 * What the shift's tips came to and whether they are pooled; `at` says
 * when, on the venue's clock. Kept by whoever took them is recorded, not
 * pooled: nothing is shared (Phase 19 Task 18c2).
 */
export function tipsLine(pool: Pick<TipPoolResponse, "rule" | "pooled" | "total" | "pooled_at">, at: (iso: string) => string): string {
  if (pool.total.minor === 0) return "No tips were taken in this shift.";
  const kept = pool.rule === "kept";
  const total = kept ? `${formatMoney(pool.total)} in tips, each keeping their own` : `${formatMoney(pool.total)} in tips`;
  const done = kept ? "recorded" : "pooled";
  if (!pool.pooled) return `${total}, not ${done} yet.`;
  return pool.pooled_at ? `${total}, ${done} ${at(pool.pooled_at)}.` : `${total}, ${done}.`;
}

/** What the way to the shift's tips says: to pool or record them, or to see them where that is done or not done here. */
export function tipsAction(pool: Pick<TipPoolResponse, "rule" | "pooled">, away: boolean): string {
  const kept = pool.rule === "kept";
  if (pool.pooled) return kept ? "See the tips" : "See the pool";
  // From away tips are read, not pooled (ADR-308).
  if (away) return "See the tips";
  return kept ? "Record the tips" : "Pool the tips";
}
