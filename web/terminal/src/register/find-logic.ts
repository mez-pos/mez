// Finding a dish from a keyboard (Phase 19 Task 8, ADR-436): a shortcode typed
// in the search ("2 fc", two Filter coffees, Enter to ring them up), and a
// quantity typed before a tap ("3", then a dish). Kept out of the screen so
// it can be tested.

import type { MenuItemResponse } from "../../../shared/api-types";

/** One line takes at most this many from a typed quantity, as from the dialog's stepper. */
export const maxTypedQty = 99;

/** "2 fc", "2fc", "2 x fc", "2×fc" or "fc": a quantity (1 when none) and a code. */
export interface QuickCode {
  readonly qty: number;
  readonly code: string;
}

// What the server takes as a code: letters and digits, never digits alone,
// so "12" is always a quantity.
const codeShape = /^[a-z0-9]*[a-z][a-z0-9]*$/;
const isCode = (s: string) => s.length <= 8 && codeShape.test(s);

/**
 * Every way a search can read as a quantity and a shortcode, the likeliest
 * first: the whole of it as a code ("12b", "7up", "2xl" are codes a venue may
 * give), then two leading digits as the quantity, then one; after the
 * quantity, the rest as a code, or the rest past an "x", "×" or "*". The
 * menu decides which reading names a dish (`quickMatch`).
 */
export function quickReadings(query: string): QuickCode[] {
  const q = query.trim().toLowerCase();
  const out: QuickCode[] = [];
  const add = (qty: number, code: string) => {
    if (qty >= 1 && qty <= maxTypedQty && isCode(code) && !out.some((r) => r.qty === qty && r.code === code)) out.push({ qty, code });
  };
  add(1, q);
  for (const digits of [2, 1]) {
    const lead = q.slice(0, digits);
    if (!/^\d+$/.test(lead) || lead.length < digits) continue;
    const rest = q.slice(digits).trim();
    add(Number(lead), rest);
    if (/^[x×*]/.test(rest)) add(Number(lead), rest.slice(1).trim());
  }
  return out;
}

/** The dish a shortcode names, if any: exact, any case. */
export function byShortcode(items: readonly MenuItemResponse[], code: string): MenuItemResponse | undefined {
  const wanted = code.toLowerCase();
  return items.find((i) => i.shortcode !== "" && i.shortcode.toLowerCase() === wanted);
}

/** A search that rings a dish up on Enter: how many, and which. */
export interface QuickMatch {
  readonly qty: number;
  readonly item: MenuItemResponse;
}

/** The first reading of the search that names a dish on this menu. */
export function quickMatch(items: readonly MenuItemResponse[], query: string): QuickMatch | null {
  for (const reading of quickReadings(query)) {
    const item = byShortcode(items, reading.code);
    if (item) return { qty: reading.qty, item };
  }
  return null;
}

/** What the hint knows of the dish a code names, besides its name. */
export interface QuickState {
  /** Sold out by hand or by its stock: Enter will not add it. */
  readonly soldOut: boolean;
  /** "None left: Beans" (ADR-618), or null. */
  readonly runOut: string | null;
}

/**
 * What Enter will do, in the search's hint: "Enter adds 2 × Filter coffee",
 * and what has run out after it, "· None left: Beans", since it still
 * rings. A dish sold out, by hand or by its stock, reads "Chocolate brownie
 * is sold out", which is what Enter then says: the hint never offers what
 * Enter will refuse.
 */
export function quickHint(match: QuickMatch, state: QuickState = { soldOut: false, runOut: null }): string {
  if (state.soldOut) return `${match.item.name} is sold out`;
  const adds = `Enter adds ${match.qty} × ${match.item.name}`;
  return state.runOut ? `${adds} · ${state.runOut}` : adds;
}

/**
 * A quantity typed before a tap: the digits so far, after a key. Digits add
 * up to two (1 to 99); Backspace takes one off; anything else leaves it.
 * Null is no quantity waiting. A leading 0 is ignored.
 */
export function nextTypedQty(current: string | null, key: string): string | null {
  if (key === "Backspace") return current && current.length > 1 ? current.slice(0, -1) : null;
  if (!/^\d$/.test(key)) return current;
  const next = `${current ?? ""}${key}`.replace(/^0+/, "");
  if (next === "") return null;
  return Number(next) > maxTypedQty ? current : next;
}

/**
 * Whether a key pressed with focus on this element is the menu's to take:
 * not while typing in a field, nor with a dialog or sheet open over it.
 */
export function menuTakesKey(target: EventTarget | null, dialogOpen: boolean): boolean {
  if (dialogOpen) return false;
  // Duck-typed, not instanceof Element: the logic tests run with no DOM.
  const el = target as { closest?: (selector: string) => unknown } | null;
  if (!el || typeof el.closest !== "function") return true;
  return !el.closest("input, textarea, select, [contenteditable=''], [contenteditable='true']");
}
