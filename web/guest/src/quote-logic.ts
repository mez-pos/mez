// What the cart's summary says it comes to (EG-3, ADR-599), without React.
// Where the bill adds tax to the menu's prices, the venue prices the cart as
// placing it would (POST .../quote) and the card shows the dishes, the tax
// and what will be owed; where the prices hold the tax, or the venue charges
// none, the dishes are what is owed and nothing is asked.

import type { GuestOrderRequest, GuestQuoteResponse, Money } from "../../shared/api-types";
import { formatMoney } from "../../shared/money";
import { totalNote } from "./cart-logic";
import { closesOrdering, refusalOf } from "./order-logic";

/**
 * How long a cart is still before it is priced: a guest tapping + four times
 * is asked about once, not four times (ADR-599). Until then the card says it
 * is working the tax out.
 */
export const QUOTE_SETTLE_MS = 300;

/** The venue's price for the cart, as far as the phone has it. */
export type QuoteState = { readonly status: "pending" } | { readonly status: "failed" } | { readonly status: "done"; readonly quote: GuestQuoteResponse };

/** Where the order's money goes: onto a table's bill, or paid before an order to collect is made. */
export type QuoteWhen = "bill" | "pay";

/**
 * The summary card:
 * - `dishes`: the total is the dishes at the menu's prices, with the line that
 *   says where tax stands. So where nothing is added, and where the venue's
 *   price could not be had: "before tax", which never promises less than the
 *   bill (ADR-386).
 * - `pricing`: tax is added and the venue's price for this cart is on its way.
 * - `priced`: the venue's figures, which add up: dishes, less a discount
 *   already on the table's bill (null where there is none), with tax, make
 *   the total.
 */
export type CartSum =
  | { readonly kind: "dishes"; readonly total: Money; readonly note: string }
  | { readonly kind: "pricing"; readonly dishes: Money }
  | {
      readonly kind: "priced";
      readonly dishes: Money;
      readonly discount: Money | null;
      readonly tax: Money;
      readonly total: Money;
      readonly note: string;
    };

/** The line under a priced total. */
export function pricedNote(when: QuoteWhen): string {
  return when === "pay" ? "What you pay for this order, with tax." : "What this order adds to the table's bill, with tax.";
}

/**
 * What the card shows for dishes coming to `dishes` at the phone's menu. The
 * venue's price stands only for the same dishes at the same prices: one that
 * says otherwise was worked out from a menu the phone has not read yet, so
 * the card says "before tax" until the two agree (the menu is read again).
 */
export function cartSum(dishes: Money, taxAdded: boolean, quote: QuoteState, when: QuoteWhen): CartSum {
  if (!taxAdded) return { kind: "dishes", total: dishes, note: totalNote(false, when) };
  if (quote.status === "pending") return { kind: "pricing", dishes };
  if (quote.status === "failed" || !agrees(quote.quote, dishes)) return { kind: "dishes", total: dishes, note: totalNote(true, when) };
  const q = quote.quote;
  return {
    kind: "priced",
    dishes: q.dishes,
    discount: q.discount.minor > 0 ? q.discount : null,
    tax: q.tax,
    total: q.total,
    note: pricedNote(when),
  };
}

/**
 * Whether the venue priced the dishes the phone shows, at the prices it
 * shows, in rows that add up: an answer that does not is not shown.
 */
export function agrees(quote: GuestQuoteResponse, dishes: Money): boolean {
  const { currency } = dishes;
  const sameCurrency = [quote.dishes, quote.discount, quote.tax, quote.total].every((m) => m.currency === currency);
  const addsUp = quote.dishes.minor - quote.discount.minor + quote.tax.minor === quote.total.minor;
  return sameCurrency && addsUp && quote.dishes.minor === dishes.minor;
}

/**
 * What a cart is priced by: its ids and counts, and what the phone's menu
 * says they come to. A menu read again with a new price is a new question,
 * never an old answer.
 */
export function quoteId(request: GuestOrderRequest, dishes: Money): string {
  return JSON.stringify([request.lines, dishes.minor, dishes.currency]);
}

/** The question as it stands, and the answer the phone has for it. */
export interface QuoteAsked {
  /** The cart has been still long enough to be asked about, and was. */
  readonly settled: boolean;
  readonly data: GuestQuoteResponse | undefined;
  readonly failed: boolean;
}

/** The card's state: still being asked until the cart is still and answered. */
export function quoteStateOf(asked: QuoteAsked): QuoteState {
  if (!asked.settled) return { status: "pending" };
  if (asked.data !== undefined) return { status: "done", quote: asked.data };
  return asked.failed ? { status: "failed" } : { status: "pending" };
}

/**
 * What the phone reads again after an answer. The menu, where the venue
 * priced dishes the phone's menu prices otherwise, or refused one that has
 * gone: the cart follows the menu read again. The table, where the cart was
 * refused because the table takes no orders now: its note then says why.
 */
export function rereadsFor(data: GuestQuoteResponse | undefined, dishes: Money, error: unknown): { readonly menu: boolean; readonly table: boolean } {
  return {
    menu: (data !== undefined && !agrees(data, dishes)) || (error != null && refusalOf(error).readMenu),
    table: closesOrdering(error),
  };
}

/**
 * What a screen reader is told as the card changes, labels and all: the
 * figures alone ("₹14.00", "₹294.00") say nothing of which is which.
 */
export function sumSpoken(sum: CartSum): string {
  switch (sum.kind) {
    case "pricing":
      return "Working out the tax.";
    case "priced":
      return `Tax ${formatMoney(sum.tax)}. Total ${formatMoney(sum.total)}, with tax.`;
    case "dishes":
      return `Total ${formatMoney(sum.total)}. ${sum.note}`;
  }
}

/** Place order, with the figure the card commits to: none while the venue is still pricing the cart, when it is off. */
export function placeLabel(sum: CartSum): string {
  switch (sum.kind) {
    case "pricing":
      return "Place order";
    case "priced":
      return `Place order · ${formatMoney(sum.total)}`;
    case "dishes":
      return `Place order · ${formatMoney(sum.total)}`;
  }
}
