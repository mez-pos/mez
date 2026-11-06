// The words beside the Z-report chosen in the list (Phase 19 Task 18c1, R2):
// its tips, pooled or not. Every figure is the server's.

import type { TipPoolResponse } from "../../../shared/api-types";
import { formatMoney } from "../../../shared/money";

/** What the shift's tips came to and whether they are pooled; `at` says when, on the venue's clock. */
export function tipsLine(pool: Pick<TipPoolResponse, "pooled" | "total" | "pooled_at">, at: (iso: string) => string): string {
  if (pool.total.minor === 0) return "No tips were taken in this shift.";
  const total = formatMoney(pool.total);
  if (!pool.pooled) return `${total} in tips, not pooled yet.`;
  return pool.pooled_at ? `${total} in tips, pooled ${at(pool.pooled_at)}.` : `${total} in tips, pooled.`;
}
