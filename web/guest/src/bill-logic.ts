// The table's bill in words (docs/design/screens/guest-bill.md, ADR-214).
// Every figure is the server's: this decides which rows to draw and what to
// call them, and adds nothing up.

import { ApiError, isUnreachable } from "../../shared/api";
import type { GuestBillResponse, GuestTableResponse, Money } from "../../shared/api-types";
import { rateText } from "../../shared/zreport/zreport-logic";
import { checkNote } from "./order-logic";
import type { KeptBill } from "./receipt-logic";

/** How often an open bill is read again while it is on screen. */
export const BILL_REFRESH_MS = 15_000;

/**
 * What the bill says of its own figures, or null (GST-39): read again and
 * failing, what is shown is the bill as last read, so once that read is
 * twenty seconds old it says it may be out of date, in the order screen's
 * words (GST-3). A read that is only slow says nothing.
 */
export function billOutOfDate(failing: boolean, readAt: number, now: number): string | null {
  return failing ? checkNote(readAt, now) : null;
}

/**
 * What a phone that is not yet part of the table's bill is told (ADR-262).
 * While the table takes orders, its first order lets it join. While it takes
 * none, that is no way in (GST-40): the bill is asked of staff.
 */
export function joinWords(table: Pick<GuestTableResponse, "ordering" | "not_ordering">): { readonly title: string; readonly line: string } {
  if (table.ordering) {
    return {
      title: "Ask a member of staff to accept your first order",
      line: "The table's bill shows on this phone once staff have let it join the table. Order from the menu and they will be asked, or ask them in person.",
    };
  }
  if (table.not_ordering === "settling") {
    return {
      title: "Ask a member of staff for the bill",
      line: "This table's bill is being settled. It shows on the phones that ordered on it, and a member of staff can bring it to you.",
    };
  }
  return {
    title: "Ask a member of staff for the bill",
    line: "The table's bill shows on a phone once staff have accepted an order from it. Ordering is closed right now, so a member of staff can tell you what is on it.",
  };
}

export interface BillRow {
  readonly label: string;
  readonly amount: Money;
  /** A row that explains the total without adding to it: tax already in the prices. */
  readonly within?: boolean;
  /** Money coming off. */
  readonly minus?: boolean;
}

/** "Items (3)" by dishes charged and given, counting each one of a line. */
export function itemsLabel(bill: Pick<GuestBillResponse, "lines">): string {
  const count = bill.lines.reduce((sum, l) => sum + l.qty, 0);
  return `Items (${count})`;
}

/**
 * The rows between the lines and the total: what the dishes come to, what
 * was taken off, and each tax by its name and rate. With tax in the prices
 * the tax rows say "Includes", so nobody adds them to a total that already
 * holds them. Where a line's price holds its tax and the rest add it (goods
 * at a printed MRP, ADR-686), the taxable value goes above the tax, as on
 * the receipt, and the rows add up to the total.
 */
export function summaryRows(bill: GuestBillResponse): BillRow[] {
  const rows: BillRow[] = [{ label: itemsLabel(bill), amount: bill.items }];
  if (bill.discounts.minor !== 0) rows.push({ label: "Discount", amount: bill.discounts, minus: true });
  if (bill.lines.some((l) => l.price_includes_tax)) rows.push({ label: "Taxable value", amount: bill.taxable });
  for (const t of bill.taxes) {
    const name = `${t.name} (${rateText(t.rate)})`;
    rows.push(bill.tax_included ? { label: `Includes ${name}`, amount: t.amount, within: true } : { label: name, amount: t.amount });
  }
  return rows;
}

export type BillState = "none" | "due" | "part_paid" | "paid";

/** Where the bill stands: nothing open, all of it owed, some of it paid, or settled. */
export function billState(bill: GuestBillResponse): BillState {
  if (!bill.open) return "none";
  if (bill.balance_due.minor <= 0 && bill.total.minor > 0) return "paid";
  return bill.paid.minor > 0 ? "part_paid" : "due";
}

/**
 * Whether a UPI link from the server is one to follow. The app follows no
 * link it was handed that is not a UPI payment: what a tap opens is money.
 */
export function upiLinkOf(bill: Pick<GuestBillResponse, "upi">): string | null {
  const link = bill.upi?.link ?? "";
  return link.startsWith("upi://pay?") ? link : null;
}

/**
 * What a guest does after paying by UPI. The link tells the venue nothing,
 * so the bill here does not change until a member of staff has seen the
 * payment and recorded it (ADR-215).
 */
export const upiAfter = "After paying, show the payment to a member of staff. This bill is marked paid once they have seen it.";

/** What to do about the bill. With a UPI link above it, the other ways to pay. */
export function payLine(state: BillState, upi = false): string {
  switch (state) {
    case "none":
      return "Nothing is on this table's bill yet. What you order appears here once it is accepted.";
    case "paid":
      return "This bill is paid. Thank you.";
    case "due":
    case "part_paid":
      return upi ? "Or pay a member of staff, or at the counter." : "To pay, ask a member of staff or pay at the counter.";
  }
}

/**
 * How long after this phone first saw a bill a table with no bill open is
 * taken for that bill just settled (EG-7, ADR-667): a sitting, not a day.
 */
export const JUST_SETTLED_MS = 6 * 60 * 60 * 1000;

/**
 * The bill this phone kept at the table that was most likely just settled:
 * the table has no bill open now, and the newest the phone kept is from
 * this sitting. Null otherwise. Whether it was paid is its receipt's to
 * say: a bill closed with nothing paid has none.
 */
export function justSettled(bill: Pick<GuestBillResponse, "open">, kept: readonly KeptBill[], now: number): string | null {
  if (bill.open) return null;
  const newest = kept[0];
  return newest !== undefined && now - newest.at <= JUST_SETTLED_MS ? newest.id : null;
}

/** What the bill says of a table just paid, its receipt read (EG-7), where it said there was nothing on the bill. */
export const paidThanks = "Paid, thank you. Your receipt is below.";

// "I have paid" (ADR-218). Saying so tells staff to look; it pays nothing.

/** What the bill says once staff have been told, until they have looked. */
export const paidTold = "Staff have been told you paid. This bill is marked paid once they have seen the payment.";

/**
 * The bill with the venue's answer to "I have paid" on it (GST-47): what the
 * server said of being told, on the bill it was told of, until the bill is
 * read again and says where things stand. No bill read yet, none to mark.
 */
export function withTold(bill: GuestBillResponse | undefined, told: boolean): GuestBillResponse | undefined {
  if (bill === undefined || bill.paid_told === told) return bill;
  return { ...bill, paid_told: told };
}

/** Why staff could not be told, in words a guest can act on. */
export function tellFailure(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.code === "nothing_to_pay") return "This bill has nothing left to pay by UPI. Pull down to read it again.";
    if (isUnreachable(error)) {
      return "Can't reach the venue to tell staff. Show them the payment yourself.";
    }
  }
  return "Staff could not be told from here. Show them the payment yourself.";
}
