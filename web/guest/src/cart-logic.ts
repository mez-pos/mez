// The guest's cart (docs/design/screens/guest-cart.md), without React. It is
// the phone's own until an order is placed: a list of dishes, the choices
// made on each, how many, and the guest's note for the kitchen on each, and
// one on the order (ADR-600).
//
// A line keeps ids and a count and nothing else. Names and prices are read
// from the menu each time the cart is shown, so a price that changed while
// the phone was in a pocket is never shown as it was. Money is integer minor
// units throughout, never a float.

import { allergyWords } from "../../shared/allergy";
import type { GuestItemResponse, GuestMenuResponse, LineModifier, Money } from "../../shared/api-types";
import { belowZero, canPick, firstUnmet, initialSelection, toModifiers, unitPrice } from "../../shared/modifier-selection";
import { noteOf } from "./note-logic";

/** The most of one line. More than any table orders of one dish, and a bound on what a stored cart can claim. */
export const MAX_QTY = 20;

/** Said under a count at MAX_QTY, where + has stopped taking (EG-8, ADR-668). */
export const qtyMostText = `${MAX_QTY} of one dish at most.`;

/** The most lines a cart holds, for the same reason. */
export const MAX_LINES = 50;

export interface CartLine {
  readonly item_id: number;
  /** The chosen modifiers' ids, in the menu's order. */
  readonly modifier_ids: readonly number[];
  readonly qty: number;
  /** The guest's note for the kitchen on this dish (ADR-600); none when absent or empty. */
  readonly note?: string;
}

export type Cart = readonly CartLine[];

export const emptyCart: Cart = [];

/**
 * A line is one dish with one set of choices and one note: the same again is more of it, not another line, and
 * the same dish with another note is another, since the kitchen makes it another way.
 */
export function lineKey(line: Pick<CartLine, "item_id" | "modifier_ids" | "note">): string {
  const key = `${line.item_id}:${line.modifier_ids.join(",")}`;
  return line.note ? `${key}|${line.note}` : key;
}

/** Adds to the cart, onto the line with the same dish, choices and note if there is one. */
export function addLine(cart: Cart, line: CartLine): Cart {
  const qty = clampQty(line.qty);
  if (qty === 0) return cart;
  const note = noteOf(line.note);
  const key = lineKey({ ...line, note });
  const at = cart.findIndex((l) => lineKey(l) === key);
  if (at >= 0) {
    return cart.map((l, i) => (i === at ? { ...l, qty: Math.min(MAX_QTY, l.qty + qty) } : l));
  }
  if (cart.length >= MAX_LINES) return cart;
  return [...cart, { item_id: line.item_id, modifier_ids: [...line.modifier_ids], qty, ...(note ? { note } : {}) }];
}

export interface Added {
  readonly cart: Cart;
  /** Not all of it went in: a line is at its most, or the cart is full. */
  readonly short: boolean;
}

/**
 * Adds several lines, as ordering the same again does (ADR-242): onto what
 * is in the cart already, never in place of it. Says when the cart could
 * not take all of them.
 */
export function addAll(cart: Cart, lines: readonly CartLine[]): Added {
  let next = cart;
  let asked = 0;
  for (const line of lines) {
    asked += Math.max(0, Math.trunc(line.qty));
    next = addLine(next, line);
  }
  return { cart: next, short: countOf(next) - countOf(cart) < asked };
}

/**
 * The lines of an order as it was sent, for the cart: dish ids, choice ids,
 * counts and each dish's note, which is how the guest had it; the order's own
 * note is not carried over. What the phone kept is not trusted, so anything
 * that is not a line is left out, and a note the kitchen could not take.
 */
export function linesOfRequest(request: unknown): CartLine[] {
  if (typeof request !== "object" || request === null) return [];
  const { lines } = request as { lines?: unknown };
  if (!Array.isArray(lines)) return [];
  const out: CartLine[] = [];
  for (const entry of lines.slice(0, MAX_LINES)) {
    if (typeof entry !== "object" || entry === null) continue;
    const { item_id, modifier_ids, qty, note } = entry as { item_id?: unknown; modifier_ids?: unknown; qty?: unknown; note?: unknown };
    if (!isId(item_id) || !Array.isArray(modifier_ids) || !modifier_ids.every(isId) || !isId(qty)) continue;
    const kept = noteOf(note);
    out.push({ item_id, modifier_ids, qty, ...(kept ? { note: kept } : {}) });
  }
  return out;
}

/** What the cart says when it could not take all of an order added again. */
export const cartFullText = "Your cart could not take all of that order: it holds 20 of one dish at most.";

/**
 * Takes out of the cart what an order took (GST-26): each line's count, and
 * the line once none of it is left. Anything added while the order was being
 * placed stays, to be placed next, where emptying the cart lost it.
 */
export function takeOut(cart: Cart, lines: readonly CartLine[]): Cart {
  return lines.reduce((left, line) => {
    const key = lineKey(line);
    const held = left.find((l) => lineKey(l) === key);
    return held === undefined ? left : setQty(left, key, held.qty - line.qty);
  }, cart);
}

/** Sets how many of a line. None takes the line out. */
export function setQty(cart: Cart, key: string, qty: number): Cart {
  const next = clampQty(qty);
  if (next === 0) return cart.filter((l) => lineKey(l) !== key);
  return cart.map((l) => (lineKey(l) === key ? { ...l, qty: next } : l));
}

function clampQty(qty: number): number {
  if (!Number.isFinite(qty)) return 0;
  return Math.max(0, Math.min(MAX_QTY, Math.trunc(qty)));
}

/** A line as the cart shows it, priced from the menu as it is now. */
export interface PricedLine {
  readonly key: string;
  readonly item: GuestItemResponse;
  readonly modifiers: readonly LineModifier[];
  /** The choices in words, "Oat, Extra shot", or empty. Not all of them: an allergy is in `allergies`, and a screen that prints a line's choices prints those too. */
  readonly options: string;
  /**
   * The guest's allergies on this dish, each in its own red chip under the words (EG-5, ADR-583), Allergy said
   * once: "Nut allergy", "Allergy: Peanuts". By the choice's kind, never its words (ADR-445).
   */
  readonly allergies: readonly string[];
  readonly qty: number;
  /** The guest's note for the kitchen on it, or "" (ADR-600). */
  readonly note: string;
  readonly unit: Money;
  readonly total: Money;
}

interface MenuLookup {
  item(id: number): GuestItemResponse | undefined;
  groupsOf(item: GuestItemResponse): GuestMenuResponse["modifier_groups"];
}

function lookup(menu: GuestMenuResponse): MenuLookup {
  const items = new Map(menu.items.map((it) => [it.id, it]));
  const groups = new Map(menu.modifier_groups.map((g) => [g.id, g]));
  return {
    item: (id) => items.get(id),
    groupsOf: (item) => item.modifier_groups.flatMap((id) => groups.get(id) ?? []),
  };
}

/** The groups a dish's choices are made from, in the dish's order. */
export function groupsFor(menu: GuestMenuResponse, item: GuestItemResponse): GuestMenuResponse["modifier_groups"] {
  return lookup(menu).groupsOf(item);
}

/**
 * Prices one line from the menu, or says it can no longer be ordered: the
 * dish is gone or sold out, a choice it was made with is gone or sold out by
 * its stock (ADR-618), or its choices no longer satisfy a group (a group
 * became required since).
 */
function price(look: MenuLookup, line: CartLine): PricedLine | null {
  const item = look.item(line.item_id);
  if (!item || item.sold_out) return null;
  const groups = look.groupsOf(item);
  const offered = new Set(groups.flatMap((g) => g.modifiers.filter(canPick).map((m) => m.id)));
  if (!line.modifier_ids.every((id) => offered.has(id))) return null;

  const chosen = line.modifier_ids.map((id) => ({ modifier_id: id, name: "", price: item.price }));
  const selection = initialSelection(groups, chosen);
  if (firstUnmet(groups, selection) !== null) return null;

  const modifiers = toModifiers(groups, selection);
  // A menu change that took these choices below nothing (ADR-546): no longer
  // orderable as chosen, so out, as a choice no longer offered is.
  if (belowZero(item.price, modifiers)) return null;
  const unit = unitPrice(item.price, modifiers);
  return {
    key: lineKey(line),
    item,
    modifiers,
    options: modifiers
      .filter((m) => m.kind !== "allergy")
      .map((m) => m.name)
      .join(", "),
    allergies: modifiers.filter((m) => m.kind === "allergy").map((m) => allergyWords(m.name)),
    qty: line.qty,
    note: line.note ?? "",
    unit,
    total: { currency: unit.currency, minor: unit.minor * line.qty },
  };
}

export interface Reconciled {
  /** The cart with what can no longer be ordered taken out. */
  readonly cart: Cart;
  readonly lines: readonly PricedLine[];
  /** The dishes taken out, by name where the menu still has one. */
  readonly dropped: readonly string[];
}

/**
 * Holds the cart against the menu as it is now. A line that can no longer
 * be ordered is taken out and named, so the guest is told and does not find
 * out at the counter. What is left is priced at today's prices.
 */
export function reconcile(cart: Cart, menu: GuestMenuResponse): Reconciled {
  const look = lookup(menu);
  const kept: CartLine[] = [];
  const lines: PricedLine[] = [];
  const dropped: string[] = [];
  for (const line of cart) {
    const priced = price(look, line);
    if (priced) {
      kept.push(line);
      lines.push(priced);
    } else {
      dropped.push(look.item(line.item_id)?.name ?? "A dish");
    }
  }
  return { cart: kept.length === cart.length ? cart : kept, lines, dropped };
}

/** How many dishes are in the cart, counting each one of a line. */
export function countOf(cart: Cart): number {
  return cart.reduce((sum, l) => sum + l.qty, 0);
}

/** What the dishes come to at the menu's prices. Any tax the bill adds is not in it (totalNote). */
export function totalOf(lines: readonly PricedLine[], currency: string): Money {
  return { currency, minor: lines.reduce((sum, l) => sum + l.total.minor, 0) };
}

/**
 * How soon after a tap the same finger's next tap can come and be one double
 * tap (GST-44): Android's 300 ms, with room, to Windows' double click of 500.
 */
export const DOUBLE_TAP_MS = 500;

/**
 * Whether a tap on Place order places, this many milliseconds after Place
 * order came on screen (GST-44). A tap that brings up the cart (View cart,
 * Put these back in my cart, Order this again) can be the first of a double
 * tap whose second lands where Place order now is, and nobody has read the
 * cart in that time: inside a double tap's reach it places nothing, and a tap
 * after it places as ever. A time that is not one places nothing either.
 */
export function tapPlaces(sinceShown: number): boolean {
  return sinceShown >= DOUBLE_TAP_MS;
}

/** "3 items", "1 item". */
export function itemsText(count: number): string {
  return count === 1 ? "1 item" : `${count} items`;
}

/**
 * How many of each dish the cart holds, by the dish's id, whatever was chosen
 * on each line: what a card on the menu says is in the cart already (GST-8).
 * Read from the priced lines, so a dish taken out of the cart is not counted.
 */
export function countsByDish(lines: readonly Pick<PricedLine, "item" | "qty">[]): ReadonlyMap<number, number> {
  const counts = new Map<number, number>();
  for (const line of lines) counts.set(line.item.id, (counts.get(line.item.id) ?? 0) + line.qty);
  return counts;
}

/** "2 in cart", on a dish's card. */
export function inCartText(count: number): string {
  return `${count} in cart`;
}

/**
 * Where a total's tax is: on a table's bill, added before an order to
 * collect is paid, or in what was paid for one already.
 */
export type TaxWhen = "bill" | "pay" | "paid";

/**
 * The line under a total of dishes at the menu's prices (ADR-386, GST-2).
 * "Before tax" only where the bill adds it: where the prices hold the tax,
 * or the venue charges none, the total is what the guest pays.
 */
export function totalNote(taxAdded: boolean, when: TaxWhen): string {
  if (!taxAdded) return "Prices include any taxes.";
  switch (when) {
    case "pay":
      return "Before tax, which is added before you pay.";
    case "paid":
      return "Before tax, which was in what you paid.";
    default:
      return "Before tax, which is added on the bill.";
  }
}

/** What an unpaid order to collect asks for, the server's figure: "with tax" only where tax was added to it. */
export function toPayLabel(taxAdded: boolean): string {
  return taxAdded ? "To pay, with tax" : "To pay";
}

/** "Flat white was", "Flat white and Latte were", "Flat white, Latte and Idli were", for the notice. */
export function droppedText(names: readonly string[]): string {
  if (names.length === 0) return "";
  const list = names.length === 1 ? names[0] : `${names.slice(0, -1).join(", ")} and ${names[names.length - 1]}`;
  const verb = names.length === 1 ? "is" : "are";
  return `${list} ${verb} no longer available and ${names.length === 1 ? "was" : "were"} taken out of your cart.`;
}

// Storage. The cart is kept on the phone by table code, so a reload or a
// locked screen does not lose it, and a phone that scans another table's
// sticker starts clean.

export function storageKey(code: string): string {
  return `mez.cart.${code}`;
}

/** Where the note on the order is kept beside the cart, for the same table. */
export function noteStorageKey(code: string): string {
  return `mez.cartnote.${code}`;
}

export function serialize(cart: Cart): string {
  return JSON.stringify(cart.map((l) => ({ i: l.item_id, m: l.modifier_ids, q: l.qty, ...(l.note ? { n: l.note } : {}) })));
}

/**
 * Reads a stored cart. What is in storage is not trusted: another version of
 * the app wrote it, or something else did. Anything that is not a line is
 * left out, and nothing here can throw.
 */
export function parse(text: string | null): Cart {
  if (!text) return emptyCart;
  let raw: unknown;
  try {
    raw = JSON.parse(text);
  } catch {
    return emptyCart;
  }
  if (!Array.isArray(raw)) return emptyCart;
  let cart: Cart = emptyCart;
  for (const entry of raw.slice(0, MAX_LINES)) {
    if (typeof entry !== "object" || entry === null) continue;
    const { i, m, q, n } = entry as { i?: unknown; m?: unknown; q?: unknown; n?: unknown };
    if (!isId(i) || !Array.isArray(m) || !m.every(isId) || typeof q !== "number") continue;
    // addLine keeps a note only where the kitchen could take it.
    cart = addLine(cart, { item_id: i, modifier_ids: m, qty: q, ...(typeof n === "string" ? { note: n } : {}) });
  }
  return cart;
}

function isId(value: unknown): value is number {
  return typeof value === "number" && Number.isSafeInteger(value) && value > 0;
}
