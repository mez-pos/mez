// The guest's app: a table's code in the path, and the landing, the menu or
// the cart, the order placed, the bill or its receipt in the hash (route.ts).
// An invoice's e-bill link in the path is its receipt alone (ADR-460).
// With the venue's pickup code in the path it is the same screens with no
// table: ordering to collect (guest-collect.md), which has no bill.

import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { Bill } from "./Bill";
import { Cart } from "./Cart";
import { linesOfRequest } from "./cart-logic";
import { Landing } from "./Landing";
import { Menu } from "./Menu";
import { Order, OrderStrip } from "./Order";
import { notOrderingWords, problemOf } from "./menu-logic";
import { Problem } from "./Problem";
import { LinkedReceipt, Receipt } from "./Receipt";
import { hashFor, receiptLinkFrom, viewFrom, wayFrom, type View } from "./route";
import { useCart } from "./use-cart";
import { hasStartedCharge, hasStartedRoundCharge } from "./use-charge";
import { enterCollect, useGuestMenu, useTable } from "./use-guest";
import { useOrder } from "./use-order";
import { useCartQuote } from "./use-quote";
import { showReceipt, shownReceipt } from "./use-receipt";
import { isLost, putsBack, settledAtLoad, stripOpensAt } from "./visit-logic";

export function App() {
  // An e-bill's address (ADR-460): the receipt alone, no table, no menu.
  const link = receiptLinkFrom(window.location.pathname);
  if (link !== null) return <LinkedReceipt link={link} />;
  const way = wayFrom(window.location.pathname);
  // A path with no code in it was not written by a table's sticker.
  if (way === null) return <Problem kind="unknown_code" />;
  // Said before anything is asked: the code is asked under its own API.
  if (way.collect) enterCollect(way.code);
  return <Table code={way.code} collect={way.collect} />;
}

function Table({ code, collect }: { code: string; collect: boolean }) {
  // The order screen may be asked to open at a card (GST-45): the strip's View says which.
  const [view, openAt, go] = useView();
  const table = useTable(code);
  // Asked for as soon as the table is known, so the menu is there by the
  // time the guest has read the landing and tapped.
  const menu = useGuestMenu(code, table.data !== undefined);
  const cart = useCart(code, menu.data);
  const order = useOrder(code, cart);
  // Orders the guest had dealt with before this page loaded: the strip says them no more (EG-8, ADR-668).
  const [settled] = useState(() => settledAtLoad(order.visit));
  // A cart's notice ("Espresso is no longer available...") is said on the screen it came up on, the menu
  // or the cart, and gone once the guest moves on from it: it came back on every visit to either (EG-8).
  const noticeOn = useRef<View | null>(null);
  const { notice, dismissNotice } = cart;
  // Before paint, so a notice let go is not drawn for a frame on the screen moved to.
  useLayoutEffect(() => {
    if (notice === "") noticeOn.current = null;
    else if (noticeOn.current === null) noticeOn.current = view === "menu" || view === "cart" ? view : null;
    else if (noticeOn.current !== view) {
      noticeOn.current = null;
      dismissNotice();
    }
  }, [notice, view, dismissNotice]);
  // The venue's price for the cart, tax and all, while the cart is shown and only where the bill adds tax (EG-3).
  const quote = useCartQuote(code, cart, view === "cart" && table.data?.venue.tax_added === true);
  // Back from a payment gateway's page, the address is the table's alone:
  // a guest who went to pay comes back to what they were paying for, the
  // order or the bill, and not the landing.
  useEffect(() => {
    if (viewFrom(window.location.hash) !== "landing") return;
    if (order.visit.orders.some((o) => hasStartedRoundCharge(code, o.round.id))) go("order");
    else if (hasStartedCharge(code)) go("bill");
    // eslint-disable-next-line react-hooks/exhaustive-deps -- once, on arriving
  }, []);
  // The tab and a saved bookmark carry the venue's name, not mez's (GST-10).
  const venueName = table.data?.venue.name;
  useEffect(() => {
    if (venueName) document.title = venueName;
  }, [venueName]);
  // Once the table takes no orders its note says why, and a refusal from before is let go,
  // so it does not come back over the cart when the table opens again (GST-42).
  const closed = !collect && table.data?.ordering === false;
  const { clearError } = order;
  useEffect(() => {
    if (closed) clearError();
  }, [closed, clearError]);

  if (table.data === undefined) {
    if (table.isPending) return <Waiting line={collect ? "Finding the menu" : "Finding your table"} />;
    const kind = problemOf(table.error);
    return <Problem kind={kind} collect={collect} onRetry={kind === "unknown_code" ? undefined : () => void table.refetch()} />;
  }
  // The orders already placed still show, with their codes: only a new one is refused.
  const placed = order.visit.orders.length > 0;
  if (collect && !table.data.ordering && !(view === "order" && placed)) return <Problem kind="collect_off" onRetry={() => void table.refetch()} />;
  // A table that takes no orders now says why on the landing and the menu, and the menu is there to look at (GST-16).
  const notOrdering = collect || table.data.ordering ? null : notOrderingWords(table.data.not_ordering);
  // The bill from the landing and the menu, once this phone has one to read (GST-19): the table says so,
  // and an order of this visit sent onto a bill says so before the table is read again.
  const hasBill = !collect && (table.data.has_bill === true || order.visit.orders.some((o) => o.round.status === "sent"));
  const onBill = hasBill ? () => go("bill") : undefined;
  if (view === "landing") {
    // A bill being settled is what the guest came back for: the bill first, the menu after.
    const billFirst = table.data.not_ordering === "settling";
    return <Landing table={table.data} collect={collect} onStart={() => go("menu")} notOrdering={notOrdering} onBill={onBill} billFirst={billFirst} />;
  }
  // The orders placed are the server's answers, kept on the phone: they
  // show with or without the menu.
  if (view === "order" && placed) {
    return (
      <Order
        code={code}
        table={table.data}
        visit={order.visit}
        openAt={openAt}
        onRefresh={order.refresh}
        onMenu={() => go("menu")}
        onBill={() => go("bill")}
        onAgain={(again) => {
          // A second tap before the cart is drawn is the same finger's: the screen is on its way to the cart (GST-44).
          if (viewFrom(window.location.hash) !== "order") return;
          // Dishes offered back go back once (GST-37); the same again of a sent order, each time it is asked.
          const offered = putsBack(again, isLost(order.visit, again));
          if (!offered || order.putBack(again.round.id)) cart.addMany(linesOfRequest(again.request));
          // In place of the order: placed, the new one takes the cart's place, and Back is never a press on the same screen.
          go("cart", null, true);
        }}
        onSeen={order.markSeen}
        collect={collect}
      />
    );
  }
  // To collect there is no bill and no receipt: their hashes show the menu.
  if (view === "bill" && !collect) {
    const onReceipt = (bill: string) => {
      showReceipt(code, bill);
      go("receipt");
    };
    return <Bill code={code} table={table.data} onBack={() => go("menu")} onReceipt={onReceipt} />;
  }
  // The receipt of the bill asked for, which may not be the table's bill now (GST-35).
  if (view === "receipt" && !collect) return <Receipt code={code} table={table.data} bill={shownReceipt(code)} onBack={() => go("bill")} />;

  if (menu.data === undefined) {
    if (menu.isPending) return <Waiting line="Loading the menu" />;
    const kind = problemOf(menu.error);
    return <Problem kind={kind} collect={collect} onRetry={kind === "unknown_code" ? undefined : () => void menu.refetch()} />;
  }
  const strip = placed && (
    <OrderStrip
      visit={order.visit}
      venue={table.data.venue.name}
      onOpen={() => go("order", stripOpensAt(order.visit, settled))}
      collect={collect}
      settled={settled}
    />
  );
  if (view === "cart") {
    return (
      <>
        <Cart
          strip={strip}
          cart={cart}
          order={order}
          onBack={() => go("menu")}
          // The order in place of the cart it emptied: Back from it is the menu, not an empty cart (EG-8, ADR-667).
          onPlaced={() => go("order", null, true)}
          // Offered where the menu and the landing offer it, once there is a bill to read (GST-41).
          onBill={onBill}
          collect={collect}
          taxAdded={table.data.venue.tax_added}
          quote={quote}
          notOrdering={notOrdering}
        />
      </>
    );
  }
  return (
    <>
      <Menu table={table.data} menu={menu.data} cart={cart} onViewCart={() => go("cart")} strip={strip} notOrdering={notOrdering} onBill={onBill} />
    </>
  );
}

function Waiting({ line }: { line: string }) {
  return (
    <main className="flex min-h-dvh items-center justify-center bg-canvas p-6 text-fg-3">
      <p role="status" className="text-base">
        {line}
      </p>
    </main>
  );
}

/** A screen, and the order whose card it opens at, or null for its top (GST-45). */
interface Shown {
  readonly view: View;
  readonly at: string | null;
}

/**
 * The screen, kept in the address's hash, so the phone's Back button goes
 * from the menu to the landing and a reload stays where it was. Asked for
 * with a card to open at, it opens there that once: reached by Back,
 * Forward or any other way, at its top.
 */
function useView(): [View, string | null, (view: View, at?: string | null, replace?: boolean) => void] {
  const [shown, setShown] = useState<Shown>(() => ({ view: viewFrom(window.location.hash), at: null }));
  const asked = useRef<string | null>(null);
  useEffect(() => {
    // The next screen opens at its top, scrolled as it is drawn, in the one task: a screen scrolled when
    // the next is only asked for moves under a finger that taps again, onto another button (GST-44).
    const read = () => {
      window.scrollTo(0, 0);
      setShown({ view: viewFrom(window.location.hash), at: asked.current });
      asked.current = null;
    };
    window.addEventListener("hashchange", read);
    return () => window.removeEventListener("hashchange", read);
  }, []);
  return [
    shown.view,
    shown.at,
    (next, at = null, replace = false) => {
      const hash = hashFor(next);
      if (hash === window.location.hash) return;
      asked.current = at;
      // In place of the screen it leaves, so Back passes it by: the cart once its order is placed (EG-8).
      if (replace) window.location.replace(hash);
      else window.location.hash = hash;
    },
  ];
}
