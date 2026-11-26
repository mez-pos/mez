// The orders the guest placed at this table this visit
// (docs/design/screens/guest-order.md, ADR-510), newest first: how each
// stands, in the venue's real answer and not a timer, and what was in it as
// the server priced it. Once one is sent it follows the kitchen (ADR-236):
// with the kitchen, being made, ready, as someone there does each.
//
// Where guests pay first (ADR-225 to ADR-228) an order is held until it is
// paid for: its card says what to pay, and Pay leaves for the gateway's
// page. Whether it was paid is the venue's server's to say, never this
// page's.

import { Fragment, useEffect, useLayoutEffect, useRef, type RefObject } from "react";
import type { GuestTableResponse } from "../../shared/api-types";
import { formatMoney } from "../../shared/money";
import { Button } from "../../shared/ui/Button";
import { cx } from "../../shared/ui/cx";
import { focusButton } from "../../shared/ui/focus";
import { useClock } from "../../shared/use-clock";
import { BackButton } from "./BackButton";
import { chargeTones } from "./Bill";
import { itemsText, toPayLabel, totalNote } from "./cart-logic";
import { canPayRound, chargeOpen, checkoutUrlOf, paymentStuck, roundChargeWords, stuckWords } from "./charge-logic";
import { tableLabel } from "./Landing";
import {
  billSettled,
  checkNote,
  dueOf,
  kitchenSteps,
  pickupCodeOf,
  placedText,
  sentNote,
  stepIndex,
  waitingNudge,
  type OrderTone,
  type Placed,
} from "./order-logic";
import { useCharge, type ChargeApi } from "./use-charge";
import { useOffline } from "./use-offline";
import {
  billBreaks,
  isLost,
  needsSeeing,
  offersBack,
  putsBack,
  seenEnough,
  stripWords,
  SEEN_SHARE,
  toneOf,
  wordsOf,
  type StripTone,
  type Visit,
} from "./visit-logic";

/** The strip over the menu and the cart: a band in the state's tint, its ink on it; sunken for an order dealt with. */
const bands: Readonly<Record<StripTone, string>> = {
  warning: "border-chip-warning-border bg-chip-warning-bg text-chip-warning-fg",
  info: "border-chip-info-border bg-chip-info-bg text-chip-info-fg",
  success: "border-chip-success-border bg-chip-success-bg text-chip-success-fg",
  danger: "border-chip-danger-border bg-chip-danger-bg text-chip-danger-fg",
  quiet: "border-line bg-sunken text-fg",
};

/** On the order's card: the line over its title in the state's ink, with a dot. */
const inks: Readonly<Record<OrderTone, string>> = { warning: "text-warning", info: "text-info", success: "text-success", danger: "text-danger" };
const dots: Readonly<Record<OrderTone, string>> = { warning: "bg-rule-warning", info: "bg-rule-info", success: "bg-rule-success", danger: "bg-rule-danger" };
/** The steps it has reached, in the state's rule colour. */
const rules: Readonly<Record<OrderTone, string>> = {
  warning: "border-rule-warning",
  info: "border-rule-info",
  success: "border-rule-success",
  danger: "border-rule-danger",
};

interface OrderProps {
  code: string;
  table: GuestTableResponse;
  /** At least one order: App shows the menu where the phone remembers none. */
  visit: Visit;
  /** The order whose card the screen opens at, the strip's View having named it (GST-45), or null for the top. */
  openAt?: string | null;
  /** Asks the venue how one order stands now. */
  onRefresh: (id: string) => void;
  onMenu: () => void;
  onBill: () => void;
  /** Puts an order's dishes in the cart again (ADR-242). It places nothing. */
  onAgain: (placed: Placed) => void;
  /** An order's card was on screen while it needed seeing: the strip says it no more (GST-37). */
  onSeen: (id: string) => void;
  /** Orders to collect (guest-collect.md): no table and no bill, and a code to be called by. */
  collect?: boolean;
}

export function Order({ code, table, visit, openAt = null, onRefresh, onMenu, onBill, onAgain, onSeen, collect = false }: OrderProps) {
  const { orders } = visit;
  // "3 minutes ago" moves on, and a failing connection is said once it has lasted.
  // Five seconds: the note on a lost connection comes in seconds, not half a minute (EG-8, ADR-668).
  const now = useClock(5_000);
  const offline = useOffline();
  const note = checkNote(visit.failingSince, now, offline);
  // Sent, and coming: the guest can order more, and the bill has it.
  const sent = orders.find((o) => o.round.status === "sent" && o.round.progress !== "cancelled" && !isLost(visit, o));
  // An order whose dishes are offered back has the screen's one primary; once they went back, Order more has it (GST-37).
  const backs = orders.some((o) => offersBack(o, isLost(visit, o)));
  // Where an earlier bill's orders begin (GST-38).
  const breaks = billBreaks(visit);
  // How ordering more and paying go, for the newest of them; once its table has paid, a new bill (GST-18, ADR-513).
  const foot = sent ? sentNote(sent.paidFirst, collect, billSettled(sent)) : null;
  return (
    <div className="mx-auto flex min-h-dvh w-full max-w-md flex-col bg-canvas text-fg">
      {/* A way back, as the bill and the cart have (GST-23): the phone's own Back is not every guest's. */}
      <header className="sticky top-0 z-10 flex h-14 items-center gap-3 border-b border-line bg-chrome px-2">
        <BackButton label="Back to the menu" onBack={onMenu} />
        <h1 className="text-xl font-title">{orders.length > 1 ? "Your orders" : "Your order"}</h1>
        <p className="mr-2 ml-auto min-w-0 truncate rounded-tight bg-sunken px-2.5 py-1 text-sm font-semibold">{tableLabel(table.table.name)}</p>
      </header>

      <main className="flex flex-1 flex-col px-4 pb-[max(--spacing(8),env(safe-area-inset-bottom))]">
        {/* What this screen cannot know: the venue has not been reached (GST-3). Once, over every order. */}
        {note && (
          <p role="alert" className="mt-4 rounded-card border border-chip-warning-border bg-chip-warning-bg p-4 text-base text-chip-warning-fg">
            {note}
          </p>
        )}
        {orders.map((placed, i) => {
          const lost = isLost(visit, placed);
          const id = placed.round.id;
          return (
            <Fragment key={id}>
              {/* A heading, so a screen reader moving by headings meets the bill's edge as well as the cards. */}
              {breaks[i] && <h2 className="mt-8 border-t border-line pt-3 text-base font-semibold text-fg-2">{breaks[i]}</h2>}
              <OrderCard
                code={code}
                table={table}
                placed={placed}
                // Numbered from the oldest kept, so two placed in one minute are told apart (GST-43); an order
                // let go after REMEMBER_MS takes the rest down one, hours on.
                number={orders.length > 1 ? orders.length - i : null}
                lost={lost}
                now={now}
                opens={id === openAt}
                onRefresh={() => onRefresh(id)}
                onAgain={() => onAgain(placed)}
                onSeen={needsSeeing(placed, lost) ? () => onSeen(id) : undefined}
                collect={collect}
              />
            </Fragment>
          );
        })}

        <div className="mt-auto flex flex-col gap-3 pt-8">
          {foot && <p className="text-center text-sm text-fg-3">{foot}</p>}
          <Button variant={sent && !backs ? "primary" : "secondary"} size="charge" className="w-full" onClick={onMenu}>
            {!sent ? "Back to the menu" : collect ? "Order something else" : "Order more"}
          </Button>
          {/* The bill has an order on it only once it is accepted. */}
          {sent && !collect && (
            <Button variant="secondary" className="w-full" onClick={onBill}>
              See the table's bill
            </Button>
          )}
        </div>
      </main>
    </div>
  );
}

interface CardProps {
  code: string;
  table: GuestTableResponse;
  placed: Placed;
  /** Its place in the visit, the first being 1, or null for a visit of one order. */
  number: number | null;
  /** The venue no longer has this order (GST-3, GST-30). */
  lost: boolean;
  now: number;
  /** The screen opens at this card (GST-45). */
  opens: boolean;
  onRefresh: () => void;
  onAgain: () => void;
  /** Called once its words have been on screen, where it still needs seeing; none otherwise. */
  onSeen: (() => void) | undefined;
  collect: boolean;
}

/** Where the observer looks again: often enough to catch most of a card, or most of the screen, coming into view. */
const SEEN_STEPS = [0, 0.2, 0.4, SEEN_SHARE, 0.8, 1];

/**
 * Calls onSeen once the element's words are on screen enough (seenEnough)
 * while the page is showing (GST-37). An earlier order's card may be below
 * the fold, so the screen being open is not its being seen, nor is a card
 * on a locked phone. Watched while onSeen is given, with the latest one
 * called; a browser with no observer counts it on screen.
 */
function useSeen(onSeen: (() => void) | undefined): RefObject<HTMLDivElement> {
  const ref = useRef<HTMLDivElement>(null);
  const latest = useRef(onSeen);
  useEffect(() => {
    latest.current = onSeen;
  });
  const armed = onSeen !== undefined;
  useEffect(() => {
    const el = ref.current;
    if (!armed || el === null) return;
    let shown = typeof IntersectionObserver === "undefined";
    const tell = () => {
      if (shown && document.visibilityState === "visible") latest.current?.();
    };
    const watch =
      typeof IntersectionObserver === "undefined"
        ? null
        : new IntersectionObserver(
            (entries) => {
              const e = entries[entries.length - 1];
              shown = e !== undefined && seenEnough(e.intersectionRatio, e.intersectionRect.height, e.rootBounds?.height ?? window.innerHeight);
              tell();
            },
            { threshold: SEEN_STEPS },
          );
    watch?.observe(el);
    tell();
    document.addEventListener("visibilitychange", tell);
    return () => {
      watch?.disconnect();
      document.removeEventListener("visibilitychange", tell);
    };
  }, [armed]);
  return ref;
}

/**
 * Opens the screen at the card (GST-45): scrolled to under the head before
 * the screen is drawn, as the strip's View asked, and given the focus, so a
 * screen reader starts at it too. An earlier order's card can be below the
 * fold of a screen that opens newest first.
 */
function useOpens(opens: boolean): RefObject<HTMLElement> {
  const ref = useRef<HTMLElement>(null);
  useLayoutEffect(() => {
    const el = ref.current;
    if (!opens || el === null) return;
    el.scrollIntoView({ block: "start" });
    el.focus({ preventScroll: true });
  }, [opens]);
  return ref;
}

/**
 * One order, in one card: how it stands (G5, G6), when it went, in the
 * state's colour beside the words; its code to be called by; what was in it
 * and what it came to, on hairlines; paying for it, where it is held for its
 * payment; and its dishes again.
 */
function OrderCard({ code, table, placed, number, lost, now, opens, onRefresh, onAgain, onSeen, collect }: CardProps) {
  const { round } = placed;
  // The charge this phone started for this order, if it started one. An
  // order the venue did not hold has none, and this asks nothing.
  const online = useCharge(code, { round: round.id, onAnswered: onRefresh });
  const stuck = !lost && paymentStuck(round.status, online.charge?.status);
  const words = stuck ? stuckWords : wordsOf(placed, lost, table.venue.name, collect);
  const tone: OrderTone = stuck ? "danger" : toneOf(placed, lost);
  // What the phone last knew of an order the venue no longer has is not said (GST-30).
  const nudge = lost ? null : waitingNudge(placed, now);
  const pickup = lost || round.progress === "cancelled" ? null : pickupCodeOf(round);
  const at = !lost && round.status === "sent" ? stepIndex(round.progress, collect) : -1;
  const count = round.lines.reduce((sum, l) => sum + l.qty, 0);
  const due = dueOf(round);
  // Offered back once: gone back, the card says so and offers nothing (GST-37).
  const back = offersBack(placed, lost);
  const again = !putsBack(placed, lost) && round.status === "sent";
  const seenRef = useSeen(onSeen);
  const opensRef = useOpens(opens);
  const titleId = `order-${round.id}`;
  return (
    // Named by its words, its number and its time: two orders waiting say the same words, and two placed in one minute the same time.
    // Its top clears the sticking head when the screen opens at it (GST-45); only then can it take the focus.
    <article
      ref={opensRef}
      tabIndex={opens ? -1 : undefined}
      aria-labelledby={`${titleId} ${titleId}-at`}
      className={cx("mt-4 scroll-mt-18 rounded-card border border-line bg-raised shadow-card", focusButton)}
    >
      <div ref={seenRef} role="status" aria-live="polite" className="p-5">
        {/* When it went: a guest can judge a slow venue only by the time (GST-3), and tell two orders apart by it.
            Not announced: "3 minutes ago" moves every minute, and the card is announced for what it says. */}
        <p id={`${titleId}-at`} aria-live="off" className={cx("flex items-center gap-2 text-sm font-semibold", inks[tone])}>
          <span aria-hidden="true" className={cx("size-2 shrink-0 rounded-pill", dots[tone])} />
          {number !== null && `Order ${number} · `}
          {placedText(placed.at, now)}
        </p>
        <h2 id={titleId} className="mt-2 text-title leading-tight font-title">
          {words.title}
        </h2>
        {words.line !== "" && <p className="mt-2 text-base text-fg-2">{words.line}</p>}
        {nudge && <p className="mt-3 text-base font-semibold">{nudge}</p>}
        {/* Where it is among the kitchen's steps: each is a word, and the one it is at is said as well as drawn. */}
        {at >= 0 && (
          <ol className="mt-4 grid grid-cols-3 gap-2 text-sm">
            {kitchenSteps.map(({ step, label }, i) => (
              <li
                key={step}
                aria-current={i === at ? "step" : undefined}
                className={cx("border-t-4 pt-2", i <= at ? rules[tone] : "border-line-strong text-fg-3", i === at && "font-semibold")}
              >
                {label}
              </li>
            ))}
          </ol>
        )}
      </div>

      {/* What the counter calls out. Large, since it is read at arm's length and said aloud (G9). Each card's
          parts are not regions of their own: a page of three orders would have three of each. */}
      {pickup !== null && (
        <div className="border-t border-line-soft p-5 text-center">
          <h3 className="text-base font-semibold text-fg-2">Your code</h3>
          <p className="mt-1 text-display font-bold tracking-[.12em]">{pickup}</p>
          {/* An order to collect is held until paid (ADR-248), and a code is on it only once it is sent. */}
          {collect && <p className="mt-1 text-sm text-fg-2">Paid. Nothing more to pay.</p>}
        </div>
      )}

      {/* Every root sets tabular figures (tokens.md), so the rupees align with no face of their own. */}
      <ul className="border-t border-line-soft px-5">
        {round.lines.map((line, i) => (
          <li key={i} className="flex items-start justify-between gap-3 border-b border-line-soft py-3 last:border-b-0">
            <div className="min-w-0">
              <p className="text-base">
                {line.qty} × {line.name}
              </p>
              {line.choices.length > 0 && <p className="mt-0.5 text-sm text-fg-2">{line.choices.join(", ")}</p>}
              {/* What the guest wrote, as the venue took it to the kitchen (ADR-600). */}
              {line.note && <p className="mt-0.5 text-sm wrap-break-word text-fg-2">Note: {line.note}</p>}
            </div>
            <p className="shrink-0 text-base">{formatMoney(line.total)}</p>
          </li>
        ))}
      </ul>
      {round.note && <p className="border-t border-line-soft px-5 py-3 text-sm wrap-break-word text-fg-2">Note for the order: {round.note}</p>}

      <div className="border-t border-line-soft px-5 py-4">
        <div className="flex items-baseline justify-between gap-3">
          <h3 className="text-lg font-semibold">
            Total <span className="text-sm font-normal text-fg-3">({itemsText(count)})</span>
          </h3>
          <p className="text-xl font-title">{formatMoney(round.subtotal)}</p>
        </div>
        {due === null ? (
          <p className="mt-1 text-sm text-fg-3">{totalNote(table.venue.tax_added, collect || billSettled(placed) ? "paid" : "bill")}</p>
        ) : (
          <div className="mt-2 flex items-baseline justify-between gap-3 border-t border-line-soft pt-2">
            <p className="text-base">{toPayLabel(table.venue.tax_added)}</p>
            <p className="text-base font-semibold">{formatMoney(due)}</p>
          </div>
        )}
      </div>

      {round.status === "unpaid" && !lost && <PayForOrder placed={placed} online={online} />}

      {/* Turned down, cancelled or lost, its dishes go back to the cart it emptied, to change and place again
          (GST-5, GST-30); sent, the same again goes to the cart, to be read and placed from there (ADR-242). */}
      {(back || again) && (
        <div className="border-t border-line-soft p-4">
          {back ? (
            <Button variant="primary" size="charge" className="w-full" onClick={onAgain}>
              Put these back in my cart
            </Button>
          ) : (
            <Button variant="secondary" className="w-full" onClick={onAgain}>
              Order this again
            </Button>
          )}
        </div>
      )}
    </article>
  );
}

/**
 * Pay for an order the venue is holding. The button starts a charge and the
 * phone leaves for the gateway's page; back here, the charge is asked about
 * until it has an answer, and the order is then read again.
 */
function PayForOrder({ placed, online }: { placed: Placed; online: ChargeApi }) {
  const { round } = placed;
  const charge = online.charge;
  const words = charge ? roundChargeWords(charge.status) : null;
  const again = charge && chargeOpen(charge.status) ? checkoutUrlOf(charge.url) : null;
  const due = dueOf(round);
  return (
    <div className="border-t border-line-soft p-4 text-center">
      {charge && words && (
        <div role="status" aria-live="polite" className={cx("rounded border p-3", chargeTones[words.tone])}>
          <p className="text-base font-semibold">
            {words.title} · {formatMoney(charge.amount)}
          </p>
          <p className="mt-1 text-base">{words.line}</p>
          {again && (
            <a href={again} className={cx("mt-2 inline-flex min-h-tap items-center font-semibold underline", focusButton)}>
              Open the payment page again
            </a>
          )}
        </div>
      )}
      {/* Not offered while a payment may yet land, or has: a second one is money to refund. */}
      {canPayRound(round.status, charge?.status) && due !== null && (
        <>
          <Button variant="primary" size="charge" className={cx("w-full", charge && "mt-3")} disabled={online.starting} onClick={() => online.pay()}>
            {online.starting ? "Opening the payment page" : `Pay ${formatMoney(due)}`}
          </Button>
          <p className="mt-2 text-sm text-fg-3">Card, UPI and more, on the payment provider's own page. Your order is sent as soon as it is paid.</p>
        </>
      )}
      {online.error && (
        <p role="alert" className="mt-2 text-sm text-danger">
          {online.error}
        </p>
      )}
    </div>
  );
}

/**
 * The orders' state over the menu and the cart, so a guest who went back to
 * browse still sees it and can return to it: the newest, and under it what
 * an earlier one needs them to see (GST-25).
 */
export function OrderStrip({
  visit,
  venue,
  onOpen,
  collect = false,
  settled,
}: {
  visit: Visit;
  venue: string;
  onOpen: () => void;
  collect?: boolean;
  /** Orders dealt with before the page loaded, left out (settledAtLoad). */
  settled?: ReadonlySet<string>;
}) {
  const words = stripWords(visit, venue, collect, settled);
  if (words === null) return null;
  const { earlier } = words;
  const said = earlier === null ? words.latest : `${words.latest}. ${earlier.text}`;
  return (
    // A band across the page, so its focus ring is drawn inside it, as TableList's rows.
    // Named in full, the words in the order they are seen: a live region's words are left out
    // of its button's name, which was "View" alone. Each line is a band in its own tone, so
    // "Ready" is never drawn red for a dish declined before it (GST-37): whether a payment is
    // stuck is the charge's, which only the order's screen asks about. One live region, always
    // there, says both lines: a region that comes with its words is not announced.
    <button
      type="button"
      aria-label={`${said}. View`}
      onClick={onOpen}
      className="mx-auto flex w-full max-w-md flex-col text-left text-base font-semibold outline-offset-[-3px] outline-focus focus-visible:outline-2"
    >
      <span role="status" className="sr-only">
        {said}
      </span>
      <span className={cx("flex min-h-tap w-full items-center justify-between gap-3 border-b px-4 py-2", bands[words.tone])}>
        <span className="min-w-0">{words.latest}</span>
        <span className="shrink-0 underline">View</span>
      </span>
      {earlier !== null && <span className={cx("block w-full border-b px-4 py-2", bands[earlier.tone])}>{earlier.text}</span>}
    </button>
  );
}
