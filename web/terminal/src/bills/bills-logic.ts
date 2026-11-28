// What the past bills screens decide for themselves (terminal-past-bills.md).
// Every money figure is the server's: the credit note preview, the order's
// totals. These only count units, choose, and word.

import type { CreditPlanResponse, CreditSelection, LineResponse, Money, OrderResponse, PastBillResponse, TenderResponse } from "../../../shared/api-types";
import type { Reason } from "../register/cart-logic";
import type { Keyed } from "../../../shared/ui/numpad-keys";

export const refundReasons: readonly Reason[] = [
  { code: "wrong_item", label: "Dish was wrong" },
  { code: "cold_or_late", label: "Cold or late" },
  { code: "guest_changed_mind", label: "Guest changed their mind" },
  { code: "overcharged", label: "Overcharged" },
  { code: "goodwill", label: "Goodwill" },
];

export const paymentVoidReasons: readonly Reason[] = [
  { code: "declined_after", label: "Card declined after" },
  { code: "charged_twice", label: "Charged twice" },
  { code: "upi_reversed", label: "UPI reversed" },
  { code: "wrong_method", label: "Wrong method recorded" },
];

/** A refund reason as the till offered it; a code it no longer offers, in words. */
export function refundReasonText(code: string): string {
  const offered = refundReasons.find((r) => r.code === code);
  if (offered) return offered.label;
  const words = code.replace(/_/g, " ").trim();
  return words ? words[0]!.toUpperCase() + words.slice(1) : "";
}

/** Units of a line not yet credited: what its stepper goes up to. */
export function unitsLeft(line: Pick<LineResponse, "qty" | "credited_qty" | "status">): number {
  return line.status === "active" ? Math.max(0, line.qty - line.credited_qty) : 0;
}

/** Whether anything on the bill can still be credited. */
export function anythingLeft(order: OrderResponse): boolean {
  return order.lines.some((l) => l.status === "active" && l.credited.minor < l.due.minor);
}

/** Everything on the bill not yet credited, as a selection; null when nothing is left. */
export function fullSelection(lines: readonly Pick<LineResponse, "id" | "qty" | "credited_qty" | "status">[]): CreditSelection | null {
  const left = lines.map((l) => ({ line_id: l.id, qty: unitsLeft(l) })).filter((l) => l.qty > 0);
  return left.length > 0 ? { lines: left } : null;
}

/** "1 × Iced Latte, 2 × Masala dosa": the units chosen for a partial refund. */
export function unitsText(units: Readonly<Record<number, number>>, lines: readonly Pick<LineResponse, "id" | "name">[]): string {
  return lines
    .filter((l) => (units[l.id] ?? 0) > 0)
    .map((l) => `${units[l.id]} × ${l.name}`)
    .join(", ");
}

/** What a payment can still give back, in minor units. */
export function leftOn(t: Pick<TenderResponse, "amount" | "refunded">): number {
  return t.amount.minor - t.refunded.minor;
}

/** A refund a credit note pays out: how much goes back against which payment. */
export interface RefundTo {
  payment_id: number;
  amount: Money;
}

/**
 * The refunds a credit note goes back as: what it gives back, all to the
 * payment chosen. None where it gives nothing back: the rest of a bill whose
 * payments are all back books its last paise and its round off, and no money
 * moves (ADR-695).
 */
export function refundsOf(paymentId: number | null, back: Money): RefundTo[] {
  if (back.minor === 0 || paymentId === null) return [];
  return [{ payment_id: paymentId, amount: back }];
}

/** Whether a credit note's figures give nothing back, so no payment is asked for. */
export function givesNothingBack(plan: Pick<CreditPlanResponse, "refund"> | undefined): boolean {
  return plan !== undefined && plan.refund.minor === 0;
}

/** What stops the refund sheet's Refund, in the words it says, or null when nothing does. */
export function refundProblem(
  plan: Pick<CreditPlanResponse, "refund"> | undefined,
  payment: Pick<TenderResponse, "amount" | "refunded"> | undefined,
  reason: string | null,
): string | null {
  if (!plan) return "Choose what goes back.";
  if (!givesNothingBack(plan)) {
    if (!payment) return "Choose the payment it goes back to.";
    if (plan.refund.minor > leftOn(payment)) return "That is more than this payment has left. Refund it in parts, one payment each.";
  }
  return reason === null ? "Choose a reason." : null;
}

/** What the refund asks the server to plan: chosen items, the whole bill, or an amount, as it is keyed (ADR-569). */
export type RefundDraft = { kind: "items"; units: Readonly<Record<number, number>> } | { kind: "full" } | { kind: "amount"; keyed: Keyed };

/** The selection for a draft, or null while it asks for nothing. The whole bill needs its lines. */
export function selectionOf(
  draft: RefundDraft,
  currency: string,
  billLines: readonly Pick<LineResponse, "id" | "qty" | "credited_qty" | "status">[] = [],
): CreditSelection | null {
  if (draft.kind === "full") return fullSelection(billLines);
  if (draft.kind === "amount") {
    return draft.keyed.minor > 0 ? { amount: { minor: draft.keyed.minor, currency } } : null;
  }
  const lines = Object.entries(draft.units)
    .filter(([, qty]) => qty > 0)
    .map(([id, qty]) => ({ line_id: Number(id), qty }))
    .sort((a, b) => a.line_id - b.line_id);
  return lines.length > 0 ? { lines } : null;
}

/** Payments money can go back to: taken, and not all refunded already. */
export function refundable(tenders: readonly TenderResponse[]): TenderResponse[] {
  return tenders.filter((t) => t.status === "captured" && t.refunded.minor < t.amount.minor);
}

/** A payment a person may void: taken, and nothing refunded against it. */
export function voidable(t: TenderResponse): boolean {
  return t.status === "captured" && t.refunded.minor === 0;
}

/** Where a past bill was: "Table 4" or "Counter". */
export function whereOf(b: Pick<PastBillResponse, "table_id">): string {
  return b.table_id ? `Table ${b.table_id}` : "Counter";
}

/** The fields that carry a manager's approval: who gave it and their PIN. */
const approvalFields: ReadonlySet<string> = new Set(["authorised_by", "pin"]);

/**
 * What a bill command's idempotency key is kept for: where it goes (the bill,
 * the payment, the invoice) and what it asks (the selection, the amount, the
 * reason), never whose approval it carries. A refund whose answer was lost and
 * that another manager approves again is the same refund, and must replay
 * rather than be issued twice.
 */
export function commandIdentity(suffix: string, body: unknown): string {
  if (body === null || typeof body !== "object" || Array.isArray(body)) return JSON.stringify({ suffix, body: body ?? null });
  const command = Object.fromEntries(Object.entries(body).filter(([field]) => !approvalFields.has(field)));
  return JSON.stringify({ suffix, command });
}

/**
 * Where money owed back to a guest goes, on a bill not yet invoiced (TILL-53,
 * ADR-534): back against the payment with the most still to give back, as
 * much of what is owed as that payment holds. Null when nothing is owed or no
 * payment stands to take it. What is left, if one payment cannot hold it all,
 * is given back again against the next.
 */
export function giveBackFrom(tenders: readonly TenderResponse[], owed: Money): { tender: TenderResponse; amount: Money } | null {
  if (owed.minor <= 0) return null;
  let best: TenderResponse | null = null;
  for (const t of tenders) {
    if (t.status !== "captured") continue;
    const left = t.amount.minor - t.refunded.minor;
    if (left > 0 && (best === null || left > best.amount.minor - best.refunded.minor)) best = t;
  }
  if (!best) return null;
  return { tender: best, amount: { ...owed, minor: Math.min(owed.minor, best.amount.minor - best.refunded.minor) } };
}
