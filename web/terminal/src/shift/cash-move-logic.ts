// Cash put into or taken out of the drawer from the till (Phase 20 Task 45b,
// ADR-663; ET-19): change brought in, milk bought from the drawer, a drop to
// the safe. Each names why and the manager who allowed it, so the count at
// close is explained line by line (the shift's own rule). A cash-out over
// what the drawer should hold is refused once, in the server's words, and
// taken when it is confirmed (ADR-621). No React here.

import { apiErrorOf } from "../../../shared/api";
import type { CashMovementKind, CashRequest, Override } from "../../../shared/api-types";

/** The longest reason the shift keeps: a line on the Z-report, not a letter. */
export const maxCashReason = 120;

/** What stops the first step, in words, or null when it is ready. */
export function cashMoveProblem(amountMinor: number, reason: string): string | null {
  if (amountMinor <= 0) return "Key the amount.";
  if (reason.trim() === "") return "Say what it is for: it goes on the Z-report.";
  if (reason.trim().length > maxCashReason) return `Keep the reason to ${maxCashReason} characters.`;
  return null;
}

/** The request, the approval nested as the shift takes it; over_drawer only on the second ask. */
export function cashMoveBody(
  kind: CashMovementKind,
  amountMinor: number,
  currency: string,
  reason: string,
  approval: Override,
  overDrawer: boolean,
): CashRequest {
  return {
    kind,
    amount: { minor: amountMinor, currency },
    reason: reason.trim(),
    override: approval,
    ...(overDrawer ? { over_drawer: true } : {}),
  };
}

/** Whether a refusal is the drawer's: more out than it should hold, to be confirmed. */
export function overDrawerRefused(err: unknown): boolean {
  return apiErrorOf(err)?.code === "over_drawer";
}

/** The last button's word: what pressing it does now. */
export function cashMoveAction(kind: CashMovementKind, confirming: boolean): string {
  if (kind === "cash_in") return "Put it in";
  return confirming ? "Confirm and take it out" : "Take it out";
}

/** What the till says once it is done. */
export function cashMoveDone(kind: CashMovementKind, amountText: string): string {
  return kind === "cash_in" ? `${amountText} put in the drawer.` : `${amountText} taken out of the drawer.`;
}
