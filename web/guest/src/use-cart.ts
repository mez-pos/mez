// The cart as the screens use it: kept on the phone by table code, held
// against the menu each time the menu is read, and priced from it. The
// note on the order is kept beside it (ADR-600).

import { useCallback, useEffect, useMemo, useState } from "react";
import type { GuestMenuResponse, Money } from "../../shared/api-types";
import {
  addAll,
  addLine,
  cartFullText,
  countOf,
  droppedText,
  emptyCart,
  noteStorageKey,
  parse,
  reconcile,
  serialize,
  setQty,
  storageKey,
  takeOut,
  totalOf,
  type Cart,
  type CartLine,
  type PricedLine,
} from "./cart-logic";
import { noteOf } from "./note-logic";
import { changedBy, noteFromOtherTab } from "./tabs-logic";

export interface CartApi {
  /** Each line, priced from the menu as it is now. Empty until the menu has been read. */
  lines: readonly PricedLine[];
  /** How many dishes, counting each one of a line. */
  count: number;
  total: Money;
  /** What was taken out because it can no longer be ordered, or empty. */
  notice: string;
  dismissNotice: () => void;
  add: (line: CartLine) => void;
  /** Adds an order's lines onto what is in the cart, and says if not all of it went in. */
  addMany: (lines: readonly CartLine[]) => void;
  setQty: (key: string, qty: number) => void;
  /** Takes out what an order took, and nothing added since (GST-26). */
  takeOut: (lines: readonly CartLine[]) => void;
  /** The guest's note on the order for the kitchen, as typed (ADR-600). */
  note: string;
  setNote: (note: string) => void;
  /** Empties the cart and its note. */
  clear: () => void;
}

/** The phone's local storage, or null where it is refused. */
function storage(): Storage | null {
  try {
    return window.localStorage;
  } catch {
    return null;
  }
}

// Storage can be switched off, full, or refused in a private window. The
// cart then lasts as long as the page, which is still a cart.
function read(key: string): Cart {
  try {
    return parse(window.localStorage.getItem(key));
  } catch {
    return emptyCart;
  }
}

function write(key: string, cart: Cart): void {
  try {
    if (cart.length === 0) window.localStorage.removeItem(key);
    else window.localStorage.setItem(key, serialize(cart));
  } catch {
    // Nothing to do, and nothing a guest could do about it.
  }
}

// Not trusted, as the cart's lines are not: a note the kitchen could not take is left out.
function readNote(key: string): string {
  try {
    return noteOf(window.localStorage.getItem(key));
  } catch {
    return "";
  }
}

function writeNote(key: string, note: string): void {
  try {
    if (note === "") window.localStorage.removeItem(key);
    else window.localStorage.setItem(key, note);
  } catch {
    // As for the cart: it lasts as long as the page.
  }
}

export function useCart(code: string, menu: GuestMenuResponse | undefined): CartApi {
  const key = storageKey(code);
  const noteKey = noteStorageKey(code);
  const [cart, setCart] = useState<Cart>(() => read(key));
  const [note, setNote] = useState(() => readNote(noteKey));
  const [notice, setNotice] = useState("");
  // Stable: the app lets a notice go once the guest moves on from it (ADR-668).
  const dismissNotice = useCallback(() => setNotice(""), []);

  useEffect(() => write(key, cart), [key, cart]);
  useEffect(() => writeNote(noteKey, note), [noteKey, note]);
  // Another tab of this phone on the same table: its cart is this one's
  // (EG-6, ADR-666). An order placed there empties the cart here, so the
  // same dishes are not placed twice from a tab left open.
  useEffect(() => {
    const fromOtherTab = (e: StorageEvent) => {
      const local = storage();
      const cartText = changedBy(e, key, local);
      if (cartText !== undefined) setCart(parse(cartText));
      const noteText = changedBy(e, noteKey, local);
      if (noteText !== undefined) setNote((typed) => noteFromOtherTab(typed, noteText));
    };
    window.addEventListener("storage", fromOtherTab);
    return () => window.removeEventListener("storage", fromOtherTab);
  }, [key, noteKey]);
  // A cart emptied a dish at a time takes its note with it, as Clear does: the field is not shown with
  // nothing to order, and a note left unseen would go with the next order unread.
  useEffect(() => {
    if (cart.length === 0 && note !== "") setNote("");
  }, [cart, note]);

  const held = useMemo(() => (menu ? reconcile(cart, menu) : null), [cart, menu]);

  // The menu was read again and something in the cart has gone from it.
  useEffect(() => {
    if (held && held.cart !== cart) {
      setCart(held.cart);
      setNotice(droppedText(held.dropped));
    }
  }, [held, cart]);

  const lines = held?.lines ?? [];
  return {
    lines,
    count: held ? countOf(held.cart) : countOf(cart),
    total: totalOf(lines, menu?.currency ?? ""),
    notice,
    dismissNotice,
    add: (line) => setCart((c) => addLine(c, line)),
    addMany: (lines) => {
      const added = addAll(cart, lines);
      setCart(added.cart);
      // What the menu no longer has is said when the cart is next held
      // against it, in the same place.
      setNotice(added.short ? cartFullText : "");
    },
    setQty: (lineKey, qty) => setCart((c) => setQty(c, lineKey, qty)),
    takeOut: (taken) => setCart((c) => takeOut(c, taken)),
    note,
    setNote,
    clear: () => {
      setCart(emptyCart);
      setNote("");
    },
  };
}
