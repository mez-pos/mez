// The cart's rules without React (terminal-register.md, Task 4): what a line
// still allows, the reasons a manager picks from, and what a discount entry
// means before it is sent.

import type { DiscountRequest, LineResponse, Money, OrderResponse, Override } from "../../../shared/api-types";
import { formatMoney, percentOf } from "../../../shared/money";
import { percent } from "../../../shared/ui/timeline-entries";

export interface Reason {
  readonly code: string;
  readonly label: string;
}

// Reason codes are stored on the event and read back by reports and the
// timeline (humanise turns wrong_item into "Wrong item"), so a code is never
// renamed once used. The back office will own these lists (phase 10).
export const voidReasons: readonly Reason[] = [
  { code: "wrong_item", label: "Wrong item" },
  { code: "entered_twice", label: "Entered twice" },
  { code: "guest_changed_mind", label: "Guest changed their mind" },
  { code: "kitchen_error", label: "Kitchen error" },
  { code: "walked_out", label: "Guest walked out" },
];

export const compReasons: readonly Reason[] = [
  { code: "long_wait", label: "Long wait" },
  { code: "quality", label: "Not right" },
  { code: "regular", label: "Regular" },
  { code: "staff_meal", label: "Staff meal" },
  { code: "manager_call", label: "Manager's call" },
];

export const reprintReasons: readonly Reason[] = [
  { code: "guest_copy", label: "Guest asked for a copy" },
  { code: "printer_jam", label: "Printer jammed" },
  { code: "lost", label: "Receipt lost" },
  { code: "accounts", label: "For the accounts" },
];

/** Why a discount is taken off again (ADR-373). */
export const removalReasons: readonly Reason[] = [
  { code: "entered_in_error", label: "Entered in error" },
  { code: "wrong_amount", label: "Wrong amount" },
  { code: "not_eligible", label: "Not eligible" },
  { code: "manager_call", label: "Manager's call" },
];

export const discountReasons: readonly Reason[] = [
  { code: "regular", label: "Regular" },
  { code: "staff", label: "Staff" },
  { code: "complaint", label: "Complaint" },
  { code: "promotion", label: "Promotion" },
  { code: "manager_call", label: "Manager's call" },
];

/** What a line still allows. */
export interface LineActions {
  /** Quantity and modifiers: only before the kitchen has it (ADR-071, ADR-072). */
  readonly change: boolean;
  readonly note: boolean;
  /** Taken off with no manager: rung up by mistake, nothing done yet (ADR-073). */
  readonly remove: boolean;
  readonly void: boolean;
  readonly comp: boolean;
  readonly discount: boolean;
}

/** `paid` is whether the order has a payment that is not voided. */
export function lineActions(line: LineResponse, paid: boolean): LineActions {
  const active = line.status === "active";
  const unseen = active && !line.sent && !line.course_fired;
  return { change: unseen, note: true, remove: unseen && !paid, void: active, comp: active, discount: active };
}

/**
 * The lines Clear takes off (T02): every one the kitchen has not seen, each
 * removed as its own bin would remove it. None once money is on the order.
 */
export function clearableLines(order: Pick<OrderResponse, "lines" | "tenders"> | undefined): LineResponse[] {
  if (!order) return [];
  const paid = order.tenders.some((t) => t.status !== "voided");
  return order.lines.filter((l) => lineActions(l, paid).remove);
}

/**
 * A line taken off before the kitchen had it (the bin, ADR-072): voided as
 * entered in error, never sent. The rail folds it to one quiet row with Undo
 * (ET-7, ADR-575); a void after the kitchen had it keeps its full row.
 *
 * Sent is the kitchen having it: a ticket sets it, a carried one too. Not
 * course_fired, which is its course's and set on every line of it, a line
 * taken off included, when a send fires the course (RT-2, ADR-714).
 */
export function removedBeforeSent(line: Pick<LineResponse, "status" | "reason_code" | "sent">): boolean {
  return line.status === "voided" && line.reason_code === "entered_in_error" && !line.sent;
}

/** A discount as keyed (ADR-569): basis points (1250 is 12.5%, keyed 1, 2, the point, 5) or an amount in minor units. */
export type DiscountEntry = { readonly kind: "pct"; readonly basisPoints: number } | { readonly kind: "amount"; readonly minor: number };

/**
 * Why a discount cannot be sent yet, in the till's words, or null. `worth`
 * is what it would come off: the line's value after its own discounts, or
 * the order's before order discounts. `base` is what a percentage is taken
 * of, as the server takes it: the line's gross, or the order's gross less
 * its line discounts; it is `worth` until a discount is already on. A
 * percentage that would take more than is left is refused here as the
 * server refuses it. The server checks again.
 */
export function discountProblem(entry: DiscountEntry, worth: Money, base: Money = worth): string | null {
  if (entry.kind === "pct") {
    if (entry.basisPoints <= 0) return "Enter a percentage.";
    if (entry.basisPoints > 10000) return "A discount can't be more than 100%.";
    if (percentOf(base, entry.basisPoints).minor > worth.minor) return "That's more than it's worth.";
    return null;
  }
  if (entry.minor <= 0) return "Enter an amount.";
  if (entry.minor > worth.minor) return "That's more than it's worth.";
  return null;
}

/** What a discount takes off: a percentage of `base`, rounded as the server rounds it, or the amount keyed. */
export function discountOff(entry: DiscountEntry, base: Money): Money {
  return entry.kind === "pct" ? percentOf(base, entry.basisPoints) : { minor: entry.minor, currency: base.currency };
}

/**
 * The approval's last button (TILL-25, Phase 20 Task 46): what is approved
 * and, for a percentage, what it takes off, "Apply 10% discount, ₹107.00
 * off", so the manager keying the PIN reads the rupees as well as the rate.
 */
export function discountAction(entry: DiscountEntry, base: Money): string {
  if (entry.kind === "amount") return `Apply ${formatMoney({ minor: entry.minor, currency: base.currency })} discount`;
  const rate = percent(entry.basisPoints);
  // Over 100% is refused on the first step: no rupees for what cannot be.
  const off = entry.basisPoints <= 10000 ? discountOff(entry, base) : null;
  return off && off.minor > 0 ? `Apply ${rate} discount, ${formatMoney(off)} off` : `Apply ${rate} discount`;
}

/** The request body for a discount, with the approval. */
export function discountRequest(
  scope: { readonly lineId: number } | "order",
  entry: DiscountEntry,
  currency: string,
  reason: string,
  override: Override,
): DiscountRequest {
  return {
    ...override,
    scope: scope === "order" ? "order" : "line",
    ...(scope === "order" ? {} : { line_id: scope.lineId }),
    kind: entry.kind,
    ...(entry.kind === "pct" ? { basis_points: entry.basisPoints } : { amount: { minor: entry.minor, currency } }),
    reason,
  };
}
