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

/** The most a correction's reason may hold: the server's MaxReasonLength (ADR-670). */
export const maxCorrectionReason = 500;

/** Why a correction cannot be issued with this reason yet, or null (EB-12, ADR-670). */
export function correctionProblem(reason: string): string | null {
  const said = reason.trim();
  if (said === "") return "Say why the report is corrected: it is kept with the correction.";
  if ([...said].length > maxCorrectionReason) return `Keep it to ${maxCorrectionReason} characters.`;
  return null;
}

/**
 * Whether a report may be corrected from the back office: by someone who
 * may close a shift, and only the shift's newest report, the one its
 * figures stand in (ADR-670).
 */
export function canCorrect(permissions: readonly string[], z: { readonly replaced_by?: number }): boolean {
  return permissions.includes("shift.manage") && (z.replaced_by ?? 0) === 0;
}

/** What a row of the list says of a correction or a report corrected since: "Corrects 11", "Replaced by 12". */
export function correctionNote(z: { readonly corrects?: number; readonly replaced_by?: number }): string | null {
  if ((z.replaced_by ?? 0) > 0) return `Replaced by ${z.replaced_by}`;
  if ((z.corrects ?? 0) > 0) return `Corrects ${z.corrects}`;
  return null;
}
