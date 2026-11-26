// M04's cart and M11a (docs/design/screens/guest-cart.md): what the guest has
// chosen, how many of each, what it comes to, a note on the order for the
// kitchen (ADR-600), and Place order. The list is the phone's own until then;
// what is sent is ids, counts and notes, and the venue prices it (ADR-210,
// ADR-213).

import { useEffect, useLayoutEffect, useRef, useState, type MouseEvent, type ReactNode } from "react";
import { formatMoney } from "../../shared/money";
import { Button } from "../../shared/ui/Button";
import { DietMark } from "../../shared/ui/DietMark";
import { Qty } from "../../shared/ui/Qty";
import { AllergyChips } from "./AllergyMark";
import { BackButton } from "./BackButton";
import { MAX_QTY, itemsText, qtyMostText, tapPlaces } from "./cart-logic";
import { Notice } from "./Notice";
import { cartSum, placeLabel, sumSpoken, type CartSum, type QuoteState } from "./quote-logic";
import type { CartApi } from "./use-cart";
import type { OrderApi } from "./use-order";
import { NotOrderingNote } from "./Landing";
import { noteProblem } from "./note-logic";
import { NoteField } from "./NoteField";

interface CartProps {
  cart: CartApi;
  order: OrderApi;
  onBack: () => void;
  /** The venue has the order: on to how it stands. */
  onPlaced: () => void;
  /** Left out where there is no bill: an order to collect is paid for by itself. */
  onBill?: (() => void) | undefined;
  /** Ordering to collect: there is no bill, and it is paid for before it is sent. */
  collect?: boolean;
  /** The bill adds tax to the menu's prices (the venue's tax_added, ADR-386). */
  taxAdded: boolean;
  /** The venue's price for the cart where it adds tax (EG-3, ADR-599): the tax and what will be owed. */
  quote: QuoteState;
  /** The order placed, over the head, sticking with it (GST-4). */
  strip?: ReactNode;
  /** Why the table takes no orders now, or null while it does (GST-16): the cart is kept, and not placed. */
  notOrdering?: string | null;
}

export function Cart({ cart, order, onBack, onPlaced, onBill, collect = false, taxAdded, quote, strip, notOrdering = null }: CartProps) {
  const [armed, arm] = useArmed();
  const sum = cartSum(cart.total, taxAdded, quote, collect ? "pay" : "bill");
  const shownAt = useShownAt(cart.count > 0);
  // A note on the order the kitchen could not take says why under it, and the order waits for it (ADR-600).
  const noteBad = noteProblem(cart.note) !== null;
  const place = (e: MouseEvent<HTMLButtonElement>) => {
    // The tap that brought the cart up can be the first of a double tap, and its second lands here
    // before anyone has read the cart: it places nothing, and a tap after it places (GST-44). Timed by
    // the tap's own time, not the handler's, so a busy phone that hands it over late does not let it by.
    if (!tapPlaces(e.timeStamp - shownAt.current)) return;
    void order.place().then((ok) => {
      if (ok) onPlaced();
    });
  };
  return (
    <div className="mx-auto flex min-h-dvh w-full max-w-md flex-col bg-canvas text-fg">
      {/* The order's strip and the head stick together: a decline is never scrolled out of sight (GST-4). */}
      <div className="sticky top-0 z-10">
        {strip}
        <header className="flex h-14 items-center gap-3 border-b border-line bg-chrome px-2">
          {/* Shut while the order is being placed, with the steppers and Add more dishes: what is shown is what goes (GST-26). */}
          <BackButton label="Back to the menu" onBack={onBack} disabled={order.placing} />
          {/* "Your cart", where G4 says "Your order": the strip over this screen names the order placed, and one name for two things is none. */}
          <h1 className="text-xl font-title">Your cart</h1>
          {/* The count steps aside while Clear asks, so the question fits a 360 phone (GST-7). */}
          {cart.count > 0 && !armed && <p className="rounded-tight bg-sunken px-2.5 py-1 text-sm font-semibold">{itemsText(cart.count)}</p>}
          {cart.count > 0 && !order.placing && (
            <Button variant="danger" className="mr-2 ml-auto" onClick={armed ? cart.clear : arm}>
              {armed ? "Tap again to clear" : "Clear"}
            </Button>
          )}
        </header>
      </div>

      <main className="flex flex-1 flex-col px-4 pb-[max(--spacing(8),env(safe-area-inset-bottom))]">
        <Notice text={cart.notice} onDismiss={cart.dismissNotice} />

        {cart.count === 0 ? (
          <div className="flex flex-1 flex-col items-center justify-center py-16 text-center">
            <h2 className="text-xl font-title">Your cart is empty</h2>
            {/* At a table that takes no orders, why, as the landing and the menu say: not an ask for dishes the menu has no Add for (GST-46). */}
            {notOrdering === null ? (
              <p className="mt-2 max-w-64 text-base text-fg-2">Add something delicious and it'll show up right here.</p>
            ) : (
              <NotOrderingNote text={notOrdering} className="mt-3" />
            )}
            <Button variant="primary" className="mt-5" onClick={onBack}>
              {notOrdering === null ? "Browse the menu" : "See the menu"}
            </Button>
            {onBill && (
              <Button variant="ghost" className="mt-2" onClick={onBill}>
                See the table's bill
              </Button>
            )}
          </div>
        ) : (
          <>
            {/* The lines in one card, on hairlines (G4), and the way back to the menu as its last row. */}
            <div className="mt-4 rounded-card border border-line bg-raised">
              <ul>
                {cart.lines.map((line) => (
                  <li key={line.key} className="flex items-center justify-between gap-3 border-b border-line-soft px-4 py-3">
                    <div className="min-w-0">
                      <div className="flex items-start gap-1.5">
                        <DietMark diet={line.item.diet} className="mt-1" />
                        <h2 className="text-base leading-snug font-semibold">{line.item.name}</h2>
                      </div>
                      {line.options && <p className="mt-0.5 text-sm text-fg-2">{line.options}</p>}
                      {/* An allergy is not quiet words among the choices: it is the one the guest checks the venue has (EG-5, ADR-583). */}
                      <AllergyChips allergies={line.allergies} />
                      {/* In the guest's words, as the till's table view says a line's note. */}
                      {line.note && <p className="mt-0.5 text-sm wrap-break-word text-fg-2">Note: {line.note}</p>}
                      {line.qty >= MAX_QTY && <p className="mt-0.5 text-sm text-fg-2">{qtyMostText}</p>}
                      <p className="mt-1 text-base font-semibold">
                        {formatMoney(line.total)}
                        {line.qty > 1 && <span className="text-sm font-normal text-fg-3"> · {formatMoney(line.unit)} each</span>}
                      </p>
                    </div>
                    {/* Down from one takes the line out: there is no other way to remove a dish. */}
                    <Qty
                      value={line.qty}
                      onChange={(qty) => cart.setQty(line.key, qty)}
                      bounds={{ min: 0, max: MAX_QTY }}
                      label={line.item.name}
                      disabled={order.placing}
                    />
                  </li>
                ))}
              </ul>
              {/* Inside the card, so its focus ring is drawn inside it, as TableList's rows. */}
              <button
                type="button"
                onClick={onBack}
                disabled={order.placing}
                className="flex min-h-tap w-full items-center gap-3 rounded-b-card px-4 text-left text-base font-semibold outline-offset-[-3px] outline-focus enabled:hover:bg-raised-high focus-visible:outline-2 disabled:opacity-40"
              >
                <svg
                  aria-hidden="true"
                  viewBox="0 0 24 24"
                  className="size-4.5 shrink-0"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="1.75"
                  strokeLinecap="round"
                  strokeLinejoin="round"
                >
                  <path d="M12 5v14M5 12h14" />
                </svg>
                Add more dishes
              </button>
            </div>

            <NoteField
              className="mt-4"
              label="A note for the order"
              placeholder="It's a birthday, all at once"
              value={cart.note}
              onChange={cart.setNote}
              disabled={order.placing}
            />

            <Summary sum={sum} count={cart.count} />
            {/* Kept in place whichever card is drawn, so each change is read out, with its labels. */}
            <p role="status" className="sr-only">
              {sumSpoken(sum)}
            </p>

            {/* A note reaches the kitchen; an allergy is told to a person as well, who can say what is in a dish. */}
            <p className="mt-4 text-center text-sm text-fg-3">An allergy? Please tell a member of staff as well.</p>

            {/* Once the table takes no orders, its note says why, and an older refusal is not left over it (GST-42). */}
            {order.error && notOrdering === null && (
              <p role="alert" className="mt-4 rounded-card border border-line bg-danger-tint p-4 text-base text-danger">
                {order.error}
              </p>
            )}
            {notOrdering !== null && <NotOrderingNote text={notOrdering} className="mt-4" />}
            {/* Off while the venue prices the cart: a guest places an order at a figure they have seen (ADR-599). */}
            <Button
              variant="primary"
              size="charge"
              className="mt-4 w-full"
              disabled={order.placing || notOrdering !== null || sum.kind === "pricing" || noteBad}
              onClick={place}
            >
              {order.placing ? "Placing your order" : noteBad ? "Change the note to order" : placeLabel(sum)}
            </Button>
          </>
        )}
      </main>
    </div>
  );
}

/**
 * What the cart comes to. Where the bill adds no tax, or the venue's price
 * could not be had, the dishes and a line saying where tax stands; where it
 * adds tax, the venue's rows as the bill's summary has them, the dishes, any
 * discount, the tax and the total, which add up (EG-3, ADR-599). While the
 * venue works it out the figures it owes are dots, in rows that do not move.
 */
function Summary({ sum, count }: { sum: CartSum; count: number }) {
  if (sum.kind === "dishes") {
    return (
      <section aria-label="Summary" className="mt-4 rounded-card border border-line bg-raised p-4">
        <div className="flex items-baseline justify-between gap-3">
          <h2 className="text-lg font-semibold">
            Total <span className="text-sm font-normal text-fg-3">({itemsText(count)})</span>
          </h2>
          <p className="text-title font-title">{formatMoney(sum.total)}</p>
        </div>
        <p className="mt-1 text-sm text-fg-3">{sum.note}</p>
      </section>
    );
  }
  const priced = sum.kind === "priced" ? sum : null;
  return (
    <section aria-label="Summary" aria-busy={priced === null} className="mt-4 rounded-card border border-line bg-raised p-4">
      <dl>
        <div className="flex items-baseline justify-between gap-3 py-1 text-base">
          <dt>Items ({count})</dt>
          <dd>{formatMoney(sum.dishes)}</dd>
        </div>
        {priced?.discount && (
          <div className="flex items-baseline justify-between gap-3 py-1 text-base">
            <dt>Discount on the bill</dt>
            <dd>−{formatMoney(priced.discount)}</dd>
          </div>
        )}
        <div className="flex items-baseline justify-between gap-3 py-1 text-base">
          <dt>Tax</dt>
          <dd>{priced ? formatMoney(priced.tax) : <Pending />}</dd>
        </div>
        <div className="mt-2 flex items-baseline justify-between gap-3 border-t border-line pt-3">
          <dt className="text-lg font-semibold">Total</dt>
          <dd className="text-title font-title">{priced ? formatMoney(priced.total) : <Pending />}</dd>
        </div>
      </dl>
      <p className="mt-1 text-sm text-fg-3">{priced ? priced.note : "Working out the tax."}</p>
    </section>
  );
}

/** A figure on its way: dots for the eye, words for a screen reader. */
function Pending() {
  return (
    <>
      <span aria-hidden="true">…</span>
      <span className="sr-only">Working it out</span>
    </>
  );
}

/**
 * When Place order came on screen, by the page's clock (an event's
 * timeStamp counts from the same origin): the cart shown with dishes in it,
 * or dishes come into a cart shown empty. Read at the tap, so a double
 * tap's second is told from a guest's own (GST-44).
 */
function useShownAt(filled: boolean): { readonly current: number } {
  // Set as the cart is first drawn with dishes, before any tap can reach it.
  const at = useRef(0);
  useLayoutEffect(() => {
    if (filled) at.current = performance.now();
  }, [filled]);
  return at;
}

/**
 * Clear, asked twice: the first tap arms it and says so, a second within a
 * few seconds empties the cart. No dialog for one question on a phone.
 */
function useArmed(): [boolean, () => void] {
  const [armed, setArmed] = useState(false);
  useEffect(() => {
    if (!armed) return;
    const t = setTimeout(() => setArmed(false), 4000);
    return () => clearTimeout(t);
  }, [armed]);
  return [armed, () => setArmed(true)];
}
