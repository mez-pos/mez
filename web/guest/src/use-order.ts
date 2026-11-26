// Placing an order, and following every order placed at this table this
// visit (guest-order.md, ADR-213, ADR-510). The phone sends its cart with a
// key, keeps each answer by table code, and asks about each order at its own
// address (ADR-238): whether it was accepted or declined, and once it is
// sent how far the kitchen has come.

import { useQueryClient } from "@tanstack/react-query";
import { useCallback, useEffect, useRef, useState } from "react";
import {
  ASK_AGAIN_MS,
  closesOrdering,
  drawKey,
  keyFor,
  keyStorageKey,
  orderGone,
  parseKey,
  placedStorageKey,
  refusalOf,
  toRequest,
  withRound,
} from "./order-logic";
import type { CartApi } from "./use-cart";
import { menuKey, sendOrder, tableKey, trackOrder } from "./use-guest";
import { keepBills } from "./use-receipt";
import { changedBy } from "./tabs-logic";
import { ASK_TICK_MS, dueAsks, liveOrders, noVisit, parseOrders, withAnswer, withBack, withFailure, withPlaced, withSeen, type Visit } from "./visit-logic";

export interface OrderApi {
  /** The orders this phone placed at this table this visit, newest first, and what asking about them has met. */
  visit: Visit;
  placing: boolean;
  /** Why the last try did not place it, or empty. */
  error: string;
  /** Sends the cart. Resolves true once the venue has it. */
  place: () => Promise<boolean>;
  /** Asks now how one order stands: its payment has just been answered. */
  refresh: (id: string) => void;
  /**
   * Marks an order's dishes put back (GST-37). True the first time, so the
   * caller puts them in the cart; false where they went back already, a
   * second tap before the card has changed adding nothing.
   */
  putBack: (id: string) => boolean;
  /** Marks an order's card seen while it needed seeing, so the strip says it no more (GST-37). */
  markSeen: (id: string) => void;
  /** Lets go of the last refusal: the table's own note says why now, and it is not to come back when the table opens (GST-42). */
  clearError: () => void;
}

// Storage can be refused. The orders are then remembered for as long as the
// page, and a retry after a reload is a new order: the venue's staff see
// two requests and decline one.
function load(key: string): string | null {
  try {
    return window.localStorage.getItem(key);
  } catch {
    return null;
  }
}

/** The phone's local storage, or null where it is refused. */
function localStore(): Storage | null {
  try {
    return window.localStorage;
  } catch {
    return null;
  }
}

function save(key: string, value: string | null): void {
  try {
    if (value === null) window.localStorage.removeItem(key);
    else window.localStorage.setItem(key, value);
  } catch {
    // Nothing to do, and nothing a guest could do about it.
  }
}

export function useOrder(code: string, cart: CartApi): OrderApi {
  const queryClient = useQueryClient();
  const [visit, setVisit] = useState<Visit>(() => ({ ...noVisit, orders: parseOrders(load(placedStorageKey(code)), Date.now()) }));
  const [placing, setPlacing] = useState(false);
  const [error, setError] = useState("");
  // The words of the last refusal, where it was the venue not answering (refusalOf); null otherwise.
  const [unreached, setUnreached] = useState<string | null>(null);
  const busy = useRef(false);
  // The visit as it stands, for answers that land between renders: several
  // orders are asked about at once, and each answer goes into the list the
  // one before it left.
  const current = useRef(visit);
  // When each order was last asked about, and which are being asked now: a
  // poll can take ten seconds on 3G, and no order is asked twice at once. One
  // wanted again while it was being asked (its payment just answered) is due
  // again once that answer lands, which may be from before the payment: the
  // next look asks it.
  const lastAsked = useRef<ReadonlyMap<string, number>>(new Map());
  const asking = useRef<ReadonlySet<string>>(new Set());
  const again = useRef<ReadonlySet<string>>(new Set());

  const commit = (next: Visit) => {
    const before = current.current;
    if (next === before) return;
    current.current = next;
    setVisit(next);
    if (next.orders === before.orders) return;
    save(placedStorageKey(code), next.orders.length === 0 ? null : JSON.stringify(next.orders));
    // A sent order says which bill it is on: each is remembered for its
    // receipt, so a bill paid before the next was opened keeps it (GST-35).
    keepBills(
      code,
      next.orders.map((o) => o.round.bill),
    );
  };

  // One order, at its own address. A failure to ask is not news; the next
  // ask says. Not while the page is hidden.
  const ask = (id: string) => {
    if (document.visibilityState === "hidden" || !liveOrders(current.current).includes(id)) return;
    if (asking.current.has(id)) {
      again.current = new Set([...again.current, id]);
      return;
    }
    asking.current = new Set([...asking.current, id]);
    lastAsked.current = new Map([...lastAsked.current, [id, Date.now()]]);
    trackOrder(code, id)
      // Two hands, so a fault in putting the answer away is not taken for the connection's.
      .then(
        (round) => commit(withAnswer(current.current, id, round)),
        (err: unknown) => commit(withFailure(current.current, id, orderGone(err), Date.now())),
      )
      .finally(() => {
        asking.current = new Set([...asking.current].filter((a) => a !== id));
        if (!again.current.has(id)) return;
        again.current = new Set([...again.current].filter((a) => a !== id));
        lastAsked.current = new Map([...lastAsked.current].filter(([a]) => a !== id));
      });
  };
  const askDue = () => {
    for (const id of dueAsks(current.current, lastAsked.current, Date.now())) ask(id);
  };
  // Back from a locked screen, every order is asked about at once.
  const askAll = () => {
    for (const id of liveOrders(current.current)) ask(id);
  };

  // While any order has an answer still to come, each is asked about at its
  // own pace (askAfterMs): accepted or declined, then each thing the kitchen
  // does with it. A page just opened asks about each at once.
  const live = liveOrders(visit).length > 0;
  useEffect(() => {
    if (!live) return;
    askDue();
    const t = setInterval(askDue, ASK_TICK_MS);
    document.addEventListener("visibilitychange", askAll);
    // Back online, every order is asked about at once (EG-8, ADR-668).
    window.addEventListener("online", askAll);
    return () => {
      clearInterval(t);
      document.removeEventListener("visibilitychange", askAll);
      window.removeEventListener("online", askAll);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- askDue and askAll read the visit from current, never from this render
  }, [code, live]);

  // Orders another tab of this phone placed, or heard about, are this
  // tab's too (EG-6, ADR-666): taken up as they are, not saved back, so the
  // tabs never write over each other's list.
  useEffect(() => {
    const fromOtherTab = (e: StorageEvent) => {
      const text = changedBy(e, placedStorageKey(code), localStore());
      if (text === undefined) return;
      const next = { ...current.current, orders: parseOrders(text, Date.now()) };
      current.current = next;
      setVisit(next);
    };
    window.addEventListener("storage", fromOtherTab);
    return () => window.removeEventListener("storage", fromOtherTab);
  }, [code]);

  const place = async (): Promise<boolean> => {
    // Two taps are one order: the second finds the first still going.
    if (busy.current || cart.lines.length === 0) return false;
    busy.current = true;
    setPlacing(true);
    setError("");
    setUnreached(null);
    const request = toRequest(cart.lines, cart.note);
    const record = keyFor(parseKey(load(keyStorageKey(code))), request, drawKey);
    save(keyStorageKey(code), JSON.stringify(record));
    try {
      const round = await sendOrder(code, request, record.key);
      const now = Date.now();
      // The venue has just answered. An order sent straight to the kitchen
      // is asked about at once, for where it is there; one waiting on staff
      // is next asked at its pace.
      if (round.status !== "sent") lastAsked.current = new Map([...lastAsked.current, [round.id, now]]);
      commit(withPlaced(current.current, withRound({ key: record.key, request, at: now }, round), now));
      save(keyStorageKey(code), null);
      // What the order took leaves the cart, and nothing else: a dish added
      // meanwhile, from the menu by the phone's own Back, stays (GST-26).
      cart.takeOut(request.lines);
      // The note went with it: its field was shut while it was sent.
      cart.setNote("");
      return true;
    } catch (err) {
      const refusal = refusalOf(err);
      setError(refusal.text);
      setUnreached(refusal.unreachable === true ? refusal.text : null);
      // The cart is held against the menu when it is read, and says what
      // it took out.
      if (refusal.readMenu) void queryClient.invalidateQueries({ queryKey: menuKey(code) });
      // Closed meanwhile: the table's answer says so, and the menu and the cart with it (GST-16).
      if (closesOrdering(err)) void queryClient.invalidateQueries({ queryKey: tableKey(code) });
      return false;
    } finally {
      busy.current = false;
      setPlacing(false);
    }
  };

  // Read against the visit as it stands, never a render's: two taps in one frame are one.
  const putBack = (id: string): boolean => {
    const before = current.current;
    const next = withBack(before, id);
    if (next === before) return false;
    commit(next);
    return true;
  };
  const markSeen = (id: string) => commit(withSeen(current.current, id));
  const clearError = useCallback(() => {
    setError("");
    setUnreached(null);
  }, []);

  // "Can't reach the venue, so your order was not placed" stays only while it is so: the table is asked
  // again every few seconds, and at once back online, and once the venue answers the words go (EG-8, ADR-668).
  useEffect(() => {
    if (unreached === null) return;
    // An answer landing after the guest placed again, or let it go, clears nothing (the second reader's).
    let live = true;
    const reach = () => {
      // A slow venue's fetch still running is joined, not started over each tick.
      void queryClient.refetchQueries({ queryKey: tableKey(code) }, { cancelRefetch: false }).then(() => {
        if (!live || queryClient.getQueryState(tableKey(code))?.status !== "success") return;
        setUnreached(null);
        // Only those words: a refusal said since is the guest's to read.
        setError((now) => (now === unreached ? "" : now));
      });
    };
    const t = setInterval(reach, ASK_AGAIN_MS);
    window.addEventListener("online", reach);
    return () => {
      live = false;
      clearInterval(t);
      window.removeEventListener("online", reach);
    };
  }, [unreached, code, queryClient]);

  return { visit, placing, error, place, refresh: ask, putBack, markSeen, clearError };
}
