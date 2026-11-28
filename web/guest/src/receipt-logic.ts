// The receipt, without React (docs/design/screens/guest-receipt.md,
// ADR-240, ADR-241, ADR-511). A settled bill as the counter's invoice has
// it. The phone remembers one thing, which bills were this table's while it
// sat here, so it can ask for each one's receipt once the table's code has
// moved on to the next. Every figure is the server's.

import { ApiError, isUnreachable } from "../../shared/api";
import type { GuestReceiptResponse, PaymentMethod } from "../../shared/api-types";
import { registrationLabel } from "../../shared/tax-words";
import { venueDate, venueDateTime, venueTime } from "../../shared/venue-clock";
import { clockText } from "../../shared/venue-text";
import { rateText } from "../../shared/zreport/zreport-logic";
import type { BillRow, BillState } from "./bill-logic";

/** How long the phone remembers a bill: as long as the venue gives its receipt (ADR-240). */
export const BILL_REMEMBER_MS = 45 * 24 * 60 * 60 * 1000;

/**
 * The most bills a phone keeps for one table (GST-35, ADR-511). Where guests
 * pay first each paid order is a bill of its own (ADR-372), so a visit can
 * have several; past it the oldest is let go.
 */
export const KEEP_BILLS = 12;

export interface KeptBill {
  readonly id: string;
  /** When the phone first saw it, by its own clock. */
  readonly at: number;
}

export function billStorageKey(code: string): string {
  return `mez.bill.${code}`;
}

/** Where the tab keeps which receipt it last asked for (GST-35). */
export function shownReceiptKey(code: string): string {
  return `mez.receipt-shown.${code}`;
}

/** A bill's id as the server draws one. What is in storage is not trusted. */
const BILL_ID = /^ord_[0-9A-Z]{4,32}$/;

export function billIdOf(id: string | undefined | null): string | null {
  return typeof id === "string" && BILL_ID.test(id) ? id : null;
}

/** One kept bill, from a value read from JSON, or null for anything that is not one, or whose receipt the venue would no longer give. */
function keptBillOf(raw: unknown, now: number): KeptBill | null {
  if (typeof raw !== "object" || raw === null) return null;
  const { id, at } = raw as { id?: unknown; at?: unknown };
  if (typeof id !== "string" || !BILL_ID.test(id) || typeof at !== "number" || !Number.isFinite(at)) return null;
  if (now - at > BILL_REMEMBER_MS || at - now > BILL_REMEMBER_MS) return null;
  return { id, at };
}

/**
 * Reads the bills kept for a table, newest first (GST-35, ADR-511). What
 * storage holds is not trusted: each entry is read on its own, and one that
 * is not a bill is left out without the rest. An older page kept one bill,
 * not a list: it is read as a list of one.
 */
export function parseKeptBills(text: string | null, now: number): KeptBill[] {
  if (!text) return [];
  let raw: unknown;
  try {
    raw = JSON.parse(text);
  } catch {
    return [];
  }
  const entries: readonly unknown[] = Array.isArray(raw) ? raw : [raw];
  const bills = entries.map((entry) => keptBillOf(entry, now)).filter((b): b is KeptBill => b !== null);
  return bills.filter((b, i) => bills.findIndex((c) => c.id === b.id) === i).slice(0, KEEP_BILLS);
}

/**
 * The bills storage kept and the ones the page itself kept, as one list,
 * newest first by when each was first seen: where storage refused a write,
 * a bill the page learned since is still there.
 */
export function mergeKept(stored: readonly KeptBill[], page: readonly KeptBill[]): KeptBill[] {
  const all = [...page, ...stored];
  const once = all.filter((b, i) => all.findIndex((c) => c.id === b.id) === i);
  return [...once].sort((a, b) => b.at - a.at).slice(0, KEEP_BILLS);
}

/**
 * The bills with one the venue just named, newest first. One already kept
 * keeps its place and its time, so each is listed once, by when it was first
 * seen; and nothing new is the same list, so nothing is written.
 */
export function withKept(kept: readonly KeptBill[], id: string, now: number): readonly KeptBill[] {
  if (kept.some((b) => b.id === id)) return kept;
  return [{ id, at: now }, ...kept].slice(0, KEEP_BILLS);
}

/**
 * The receipts the bill's screen offers, newest first (GST-35): every bill
 * this phone kept but the table's open bill while something is owed on it,
 * which has no receipt yet. Paid, the open bill is first. A bill closed with
 * nothing paid has none either: its receipt says so when it is asked for.
 */
export function receiptsOffered(kept: readonly KeptBill[], open: string | null, state: BillState, now: number): KeptBill[] {
  const others = kept.filter((b) => b.id !== open);
  if (open === null || state !== "paid") return others;
  return [kept.find((b) => b.id === open) ?? { id: open, at: now }, ...others];
}

/**
 * What a receipt's button says. Alone it is "your receipt", or the earlier
 * bill's while the table owes on a new one; among several, each is told by
 * when the phone first saw its bill, with the day where it was not today.
 */
export function receiptLabel(bill: KeptBill, count: number, owed: boolean, now: number): string {
  if (count === 1) return owed ? "See the receipt of your earlier bill" : "See your receipt";
  const at = new Date(bill.at);
  const today = venueDate(at, null) === venueDate(new Date(now), null);
  return `Receipt from ${today ? venueTime(at, null) : venueDateTime(at, null)}`;
}

/** What the seller's tax number is called on the invoice: "GSTIN", "VAT number", or "Tax registration" for a profile with no name for it (GST-15). */
export function registrationName(seller: Pick<GuestReceiptResponse["seller"], "tax_profile">): string {
  return registrationLabel(seller.tax_profile ?? "") ?? "Tax registration";
}

/** A document's name inside a sentence: "tax invoice", "bill of supply", but "VAT receipt", whose capitals are a name's. */
export function inSentence(title: string): string {
  return /^[A-Z]{2}/.test(title) ? title : title.charAt(0).toLowerCase() + title.slice(1);
}

/** "Sat, 19 Sep 2026 · 10:24 AM", in the venue's own time and not the phone's. */
export function issuedText(receipt: Pick<GuestReceiptResponse, "issued_at" | "time_zone">): string {
  const at = new Date(receipt.issued_at);
  return Number.isNaN(at.getTime()) ? "" : clockText(at, receipt.time_zone || null);
}

/** What a printed MRP's line says under it, as the paper does (ADR-685). */
export const PRICE_INCLUDES_TAX = "Price includes tax";

/**
 * What a line says under it: its choices, in one line, and where its price
 * held its tax on a bill that added tax to the rest, goods at a printed MRP,
 * that it did. The amount beside it is what was paid for it either way.
 */
export function lineNotes(line: Pick<GuestReceiptResponse["lines"][number], "choices" | "price_includes_tax">): string[] {
  const notes = line.choices.length > 0 ? [line.choices.join(", ")] : [];
  return line.price_includes_tax ? [...notes, PRICE_INCLUDES_TAX] : notes;
}

/** The rows between the lines and the total, as the bill has them. */
export function receiptRows(receipt: GuestReceiptResponse): BillRow[] {
  const count = receipt.lines.reduce((sum, l) => sum + l.qty, 0);
  const rows: BillRow[] = [{ label: `Items (${count})`, amount: receipt.items }];
  if (receipt.discounts.minor !== 0) rows.push({ label: "Discount", amount: receipt.discounts, minus: true });
  // What the tax was worked out on, before the taxes, as a tax invoice says it (GST-27): explaining
  // the total, as the taxes do, where the prices hold them. An older server sends none.
  const taxable = receipt.taxable as GuestReceiptResponse["taxable"] | undefined;
  // What exempt lines were worth is said apart above it, as the paper says it (ADR-696).
  if (receipt.taxes.length > 0 && taxable !== undefined) {
    for (const [label, amount] of [
      ["Exempt value", receipt.exempt],
      ["Taxable value", taxable],
    ] as const) {
      if (amount) rows.push(receipt.tax_included ? { label, amount, within: true } : { label, amount });
    }
  }
  for (const t of receipt.taxes) {
    const name = `${t.name} (${rateText(t.rate)})`;
    rows.push(receipt.tax_included ? { label: `Includes ${name}`, amount: t.amount, within: true } : { label: name, amount: t.amount });
  }
  // Cash rounding, as the printed receipt shows it over its TOTAL (ADR-459).
  // An older server sends none.
  const r = receipt.rounding as GuestReceiptResponse["rounding"] | undefined;
  if (r !== undefined && r.minor !== 0)
    rows.push(r.minor < 0 ? { label: "Round off", amount: { ...r, minor: -r.minor }, minus: true } : { label: "Round off", amount: r });
  return rows;
}

const paidBy: Readonly<Record<PaymentMethod, string>> = {
  cash: "Paid by cash",
  card: "Paid by card",
  upi: "Paid by UPI",
  other: "Paid another way",
};

/** How it was paid and what has come back since, under the total. */
export function paidRows(receipt: GuestReceiptResponse): BillRow[] {
  const rows: BillRow[] = receipt.payments.map((p) => ({ label: paidBy[p.method], amount: p.amount }));
  if (receipt.credited.minor > 0) rows.push({ label: "Taken off since, by credit note", amount: receipt.credited, minus: true });
  if (receipt.refunded.minor > 0) rows.push({ label: "Refunded", amount: receipt.refunded, minus: true });
  return rows;
}

export type ReceiptProblem = "none_yet" | "gone" | "unreachable" | "failed";

/**
 * Why a receipt could not be read. Asked by an e-bill link (ADR-460), a
 * receipt the venue does not give is gone: unknown, or past its 45 days.
 */
export function receiptProblem(error: unknown, byLink = false): ReceiptProblem {
  if (error instanceof ApiError) {
    if (error.code === "receipt_not_found" && byLink) return "gone";
    if (error.code === "receipt_not_found" || error.code === "table_code_unknown") return "none_yet";
    if (isUnreachable(error)) return "unreachable";
  }
  return "failed";
}

/** What the screen says for each, in words a guest can act on. */
export function problemWords(problem: ReceiptProblem): string {
  switch (problem) {
    case "none_yet":
      return "There is no receipt for this bill here. A bill has one once it is paid in full. Ask a member of staff for a copy.";
    case "gone":
      return "This receipt is not here. A receipt stays for 45 days after the bill is paid; ask the venue for a copy.";
    case "unreachable":
      return "Can't reach the venue to read your receipt. Check your connection and try again.";
    case "failed":
      return "Your receipt could not be read. Try again, or ask a member of staff for a copy.";
  }
}
