// Every order a phone placed at a table this visit (GST-25, ADR-510),
// without React: the list kept on the phone, how the venue's answers go into
// it, when each order is asked about, and what the strip over the menu says
// of them. One order's own words are order-logic.ts's.

import type { GuestRoundResponse } from "../../shared/api-types";
import {
  ASK_AGAIN_MS,
  REMEMBER_MS,
  askAfterMs,
  jsonOf,
  lostWords,
  orderTone,
  orderWords,
  pickupCodeOf,
  placedOf,
  withRound,
  type OrderTone,
  type Placed,
  type StatusWords,
} from "./order-logic";

/**
 * The most orders a phone keeps of one visit. Past it the oldest is let go:
 * each kept order is asked about, and a table that has ordered a dozen times
 * has long eaten the first.
 */
export const KEEP_ORDERS = 12;

/**
 * How often the phone looks whether an order is due to be asked about. Each
 * is asked at its own pace (askAfterMs); this is only how close to it.
 */
export const ASK_TICK_MS = 2_000;

export interface Visit {
  /** Newest first. */
  readonly orders: readonly Placed[];
  /** The orders the venue answered "not found" for (GST-3): not asked about again. */
  readonly lost: readonly string[];
  /** Since when asking has failed, by the phone's clock, or null while the venue answers (GST-3). */
  readonly failingSince: number | null;
}

export const noVisit: Visit = { orders: [], lost: [], failingSince: null };

/** The orders as they are kept: in the order given, each once, none older than REMEMBER_MS, at most KEEP_ORDERS. */
export function keptOrders(orders: readonly Placed[], now: number): Placed[] {
  const fresh = orders.filter((o, i) => now - o.at <= REMEMBER_MS && orders.findIndex((p) => p.round.id === o.round.id) === i);
  return fresh.slice(0, KEEP_ORDERS);
}

/**
 * Reads the kept orders. What storage holds is not trusted: each entry is
 * read as one order is (placedOf), and one that is not an order, or is from
 * another sitting, is left out without the rest. An older page kept one
 * order, not a list: it is read as a list of one.
 */
export function parseOrders(text: string | null, now: number): Placed[] {
  const raw = jsonOf(text);
  const entries: readonly unknown[] = Array.isArray(raw) ? raw : [raw];
  const orders = entries.map((entry) => placedOf(entry, now)).filter((o): o is Placed => o !== null);
  return keptOrders(orders, now);
}

/** A new order, first. The venue has just answered, so nothing is failing. */
export function withPlaced(visit: Visit, placed: Placed, now: number): Visit {
  const orders = keptOrders([placed, ...visit.orders], now);
  return { orders, lost: visit.lost.filter((id) => orders.some((o) => o.round.id === id)), failingSince: null };
}

/** The visit with nothing failing: the venue has answered. The same visit when nothing was. */
function reached(visit: Visit): Visit {
  return visit.failingSince === null ? visit : { ...visit, failingSince: null };
}

/**
 * The venue's answer about one order, from its own address. It goes into
 * that order wherever it is in the list; an answer that lands after its
 * order was let go (a slow poll on 3G, the list past KEEP_ORDERS) changes no
 * order, and nor does one that says what was known, so a ready order asked
 * every thirty seconds for hours writes nothing. Either way the venue
 * answered, so nothing is failing.
 */
export function withAnswer(visit: Visit, id: string, round: GuestRoundResponse): Visit {
  const held = visit.orders.find((o) => o.round.id === id);
  if (held === undefined) return reached(visit);
  const next = withRound(held, round, true);
  // Only the venue's part can change: the round, and what it says of paying first and of being asked.
  const same = next.paidFirst === held.paidFirst && next.tracked === held.tracked && JSON.stringify(next.round) === JSON.stringify(held.round);
  if (same) return reached(visit);
  return { ...visit, orders: visit.orders.map((o) => (o === held ? next : o)), failingSince: null };
}

/**
 * A question about one order that was not answered. "Not found" marks that
 * order lost, and it is not asked about again: the venue answered it, so
 * nothing is failing. Any other failure is the connection's, and starts the
 * clock GST-3 waits on. About an order no longer kept it changes nothing.
 */
export function withFailure(visit: Visit, id: string, gone: boolean, now: number): Visit {
  if (!visit.orders.some((o) => o.round.id === id)) return visit;
  if (gone) return visit.lost.includes(id) ? reached(visit) : { ...visit, lost: [...visit.lost, id], failingSince: null };
  return visit.failingSince === null ? { ...visit, failingSince: now } : visit;
}

export function isLost(visit: Pick<Visit, "lost">, placed: Placed): boolean {
  return visit.lost.includes(placed.round.id);
}

/** The orders still to ask about: not lost, and with more to come (askAfterMs). */
export function liveOrders(visit: Visit): string[] {
  return visit.orders.filter((o) => !isLost(visit, o) && askAfterMs(o) !== null).map((o) => o.round.id);
}

/**
 * The orders due to be asked about now: each at its own pace, counted from
 * when it was last asked. One never asked is due at once.
 */
export function dueAsks(visit: Visit, lastAsked: ReadonlyMap<string, number>, now: number): string[] {
  return liveOrders(visit).filter((id) => {
    const last = lastAsked.get(id);
    const pace = askAfterMs(visit.orders.find((o) => o.round.id === id) ?? null);
    // While asking fails, again soon: the screen says it cannot reach the venue on the second failure, not the
    // third at the ready pace (EG-8, ADR-668).
    const every = pace !== null && visit.failingSince !== null ? Math.min(pace, ASK_AGAIN_MS) : pace;
    return last === undefined || (every !== null && now - last >= every);
  });
}

// Words.

/** What an order dealt with says under its title: its dishes went back, whatever was done with them since (GST-37). */
export const backLine = "Its dishes went back to your cart.";

/**
 * The words an order is shown with: its own, or that the venue no longer
 * has it (GST-30). One whose dishes were put back says so where it said
 * what to do about it.
 */
export function wordsOf(placed: Placed, lost: boolean, venue: string, collect = false): StatusWords {
  const words = lost ? lostWords : orderWords(placed, venue, collect);
  return placed.back && putsBack(placed, lost) ? { ...words, line: backLine } : words;
}

/** The colour an order is drawn in: its own (orderTone), or the danger tone once the venue no longer has it. */
export function toneOf(placed: Placed, lost: boolean): OrderTone {
  return lost ? "danger" : orderTone(placed.round.status, placed.round.progress, false);
}

/**
 * Whether an order's dishes are offered back to the cart (GST-5, GST-30):
 * it was turned down or cancelled, so nothing of it is coming, or the venue
 * no longer has it and nobody here can say.
 */
export function putsBack(placed: Placed, lost: boolean): boolean {
  const { status, progress } = placed.round;
  return lost || status === "declined" || (status === "sent" && progress === "cancelled");
}

/** Whether its card offers its dishes back now: they have not gone back once already (GST-37). */
export function offersBack(placed: Placed, lost: boolean): boolean {
  return putsBack(placed, lost) && !placed.back;
}

/** What an order needs the guest to see, though it is not the newest: nothing of it is coming, or it waits on their payment. */
type Needs = "declined" | "cancelled" | "lost" | "unpaid";

const needsInOrder: readonly Needs[] = ["declined", "cancelled", "lost", "unpaid"];
const needsWords: Readonly<Record<Needs, string>> = { declined: "not accepted", cancelled: "cancelled", lost: "not found", unpaid: "to pay for" };

/**
 * What an order needs the guest to see, or null. Nothing of it coming is
 * news until the guest has seen its card or put its dishes back (GST-37);
 * one waiting on their payment needs them to act, so it is said until it is
 * paid, seen or not.
 */
function needsOf(placed: Placed, lost: boolean): Needs | null {
  const { status, progress } = placed.round;
  if (status === "unpaid" && !lost) return "unpaid";
  if (placed.back || placed.seen) return null;
  if (lost) return "lost";
  if (status === "declined") return "declined";
  if (status === "sent" && progress === "cancelled") return "cancelled";
  return null;
}

/** Whether an order's card is still to be seen: nothing of it is coming, and the guest has not seen it or put its dishes back. */
export function needsSeeing(placed: Placed, lost: boolean): boolean {
  const needs = needsOf(placed, lost);
  return needs !== null && needs !== "unpaid";
}

/** Whether nothing of an order is coming and the guest has dealt with it: seen, or its dishes put back. */
function dealtWith(placed: Placed, lost: boolean): boolean {
  return putsBack(placed, lost) && (placed.back || placed.seen);
}

/**
 * The orders a page found dealt with when it loaded (EG-8, ADR-668): said
 * once, on the visit they were dealt with on. The strip leaves them out on
 * any later load of the page, where "Your order: Not accepted" came back.
 */
export function settledAtLoad(visit: Pick<Visit, "orders">): ReadonlySet<string> {
  // Seen or put back is set only once nothing of an order is coming (withSeen, withBack), so it is read
  // as kept: which orders were lost is not kept, and one lost and seen came back (the second reader's).
  return new Set(visit.orders.filter((o) => o.back || o.seen).map((o) => o.round.id));
}

/** How much of a card's words, or of the screen, must show them for them to count as seen. */
export const SEEN_SHARE = 0.6;

/**
 * Whether a card's words are on screen enough to count as read (GST-37): most
 * of them, or, where they are taller than most of the screen, most of the
 * screen. A sliver at the foot is not seen.
 */
export function seenEnough(ratio: number, shownHeight: number, screenHeight: number): boolean {
  return ratio >= SEEN_SHARE || (screenHeight > 0 && shownHeight >= SEEN_SHARE * screenHeight);
}

/**
 * The visit with one order's dishes put back (GST-37), or the same visit
 * where they cannot go back or already went: the card offers them once.
 */
export function withBack(visit: Visit, id: string): Visit {
  const held = visit.orders.find((o) => o.round.id === id);
  if (held === undefined || !offersBack(held, isLost(visit, held))) return visit;
  return { ...visit, orders: visit.orders.map((o) => (o === held ? { ...o, back: true } : o)) };
}

/** The visit with one order's card seen while it needed seeing, or the same visit where it did not (GST-37). */
export function withSeen(visit: Visit, id: string): Visit {
  const held = visit.orders.find((o) => o.round.id === id);
  if (held === undefined || !needsSeeing(held, isLost(visit, held))) return visit;
  return { ...visit, orders: visit.orders.map((o) => (o === held ? { ...o, seen: true } : o)) };
}

/**
 * Where the order screen says an earlier bill begins (GST-38): for each
 * order, newest first, the words over it where its bill is not the one the
 * orders above it went onto, or null. An order on no bill (waiting,
 * declined, lost) starts none.
 */
export function billBreaks(visit: Visit): (string | null)[] {
  let above: string | null = null;
  return visit.orders.map((o) => {
    const bill = o.round.status === "sent" && !isLost(visit, o) ? (o.round.bill ?? null) : null;
    if (bill === null) return null;
    const breaks = above !== null && bill !== above;
    above = bill;
    return breaks ? (o.round.bill_paid === true ? "Earlier bill · Paid" : "Earlier bill") : null;
  });
}

/** A strip line's tone: a state's, or quiet for an order dealt with, which asks nothing more. */
export type StripTone = OrderTone | "quiet";

export interface StripWords {
  /** The newest order: "Your order: Being made", or "Latest order: Ready · 4821" once there are more. */
  readonly latest: string;
  /**
   * The newest order's own tone: "Ready" is drawn as ready, whatever an
   * earlier order needs, and one not made that the guest has dealt with is
   * quiet (GST-37).
   */
  readonly tone: StripTone;
  /** What earlier orders need the guest to see, in their own tone, or null: "1 earlier order not accepted". */
  readonly earlier: { readonly text: string; readonly tone: OrderTone } | null;
}

/**
 * The strip over the menu and the cart (GST-4, GST-25): the newest order's
 * state, and under it anything an earlier one needs the guest to see, so a
 * dish the till declined while the next order went through is told. Each
 * line has its own tone, so good news is never drawn as bad (GST-37). An
 * earlier order that is waiting, with the kitchen or ready is not repeated,
 * nor one dealt with: the order screen has each one.
 */
export function stripWords(visit: Visit, venue: string, collect = false, settled: ReadonlySet<string> = new Set()): StripWords | null {
  const [newest, ...rest] = visit.orders.filter((o) => !settled.has(o.round.id));
  if (newest === undefined) return null;
  const lost = isLost(visit, newest);
  const pickup = lost ? null : pickupCodeOf(newest.round);
  const latest = `${rest.length === 0 ? "Your order" : "Latest order"}: ${wordsOf(newest, lost, venue, collect).brief}${pickup !== null ? ` · ${pickup}` : ""}`;
  const needs = rest.map((o) => needsOf(o, isLost(visit, o)));
  const counts = needsInOrder.map((n) => ({ n, count: needs.filter((m) => m === n).length })).filter((c) => c.count > 0);
  const text = earlierText(counts);
  // Nothing of it coming is the danger tone; waiting on a payment, the warning tone.
  const earlierTone: OrderTone = counts.some(({ n }) => n !== "unpaid") ? "danger" : "warning";
  const tone: StripTone = dealtWith(newest, lost) ? "quiet" : toneOf(newest, lost);
  return { latest, tone, earlier: text === null ? null : { text, tone: earlierTone } };
}

/**
 * The order the strip's View opens the order screen at (GST-45): the first,
 * down the screen, of the earlier orders its second line counts, so the rest
 * of them are below it, where a guest reading on goes. It can be below the
 * fold of a screen that opens newest first. Null where the strip counts none,
 * and the screen opens at its top.
 */
export function stripOpensAt(visit: Visit, settled: ReadonlySet<string> = new Set()): string | null {
  // The strip's newest is the newest it says: those dealt with before the page loaded are left out (ADR-668).
  const named = visit.orders
    .filter((o) => !settled.has(o.round.id))
    .slice(1)
    .find((o) => needsOf(o, isLost(visit, o)) !== null);
  return named === undefined ? null : named.round.id;
}

function earlierText(counts: readonly { n: Needs; count: number }[]): string | null {
  const [first] = counts;
  if (first === undefined) return null;
  if (counts.length === 1) return `${first.count} earlier ${first.count === 1 ? "order" : "orders"} ${needsWords[first.n]}`;
  return `Earlier orders: ${counts.map(({ n, count }) => `${count} ${needsWords[n]}`).join(", ")}`;
}
