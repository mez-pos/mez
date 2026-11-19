// What a NumPad key does to what is being typed, apart from the component.
//
// Money is keyed as it is said (ADR-568): 2, 0, 0 is ₹200, and the decimal
// key starts the paise, so 1, 2, dot, 5 is ₹12.50. The value is always an
// integer of minor units (docs/02-domain.md), and what was keyed after the
// point is kept beside it, so "₹12." and "₹12.5" show as the cashier sees
// them; there is no string to parse. A count (notes of one kind, a PIN) is
// keyed digit by digit, as before.

export type Digit = "0" | "1" | "2" | "3" | "4" | "5" | "6" | "7" | "8" | "9";
export type NumKey = Digit | "00" | "dot" | "back" | "clear";

export const digits: readonly Digit[] = ["0", "1", "2", "3", "4", "5", "6", "7", "8", "9"];

/** An amount being keyed: what it comes to, and how far into the paise. */
export interface Keyed {
  /** What it comes to, in minor units. */
  readonly minor: number;
  /** How many minor digits were keyed after the point; null before it. */
  readonly decimals: number | null;
  /** Given, not keyed (keyedOf): a digit or the point starts afresh. */
  readonly given?: boolean;
}

/** Nothing keyed yet. */
export const unkeyed: Keyed = { minor: 0, decimals: null };

/**
 * A value given rather than keyed (the balance, a quick amount, a preset
 * tip): with paise, all of them are shown and a back takes the last; a digit
 * or the point starts a new amount afresh, so ₹500 tapped and then 2 is ₹2,
 * never ₹5,002.
 */
export function keyedOf(minor: number, exponent: number): Keyed {
  return { minor, decimals: exponent > 0 && minor % 10 ** exponent !== 0 ? exponent : null, given: true };
}

/**
 * An amount after a key, keyed as it is said in a currency with exponent
 * minor digits: a digit before the point adds a whole unit's digit, after
 * it the next minor digit, up to the currency's; the point starts the
 * minor digits once; back undoes the last key. A key that would pass max
 * is ignored, not clamped.
 */
export function keyAmount(was: Keyed, key: NumKey, max: number, exponent: number): Keyed {
  // A value given is kept by back and clear, and started afresh by the rest.
  const k: Keyed = was.given === true && key !== "back" && key !== "clear" ? unkeyed : { minor: was.minor, decimals: was.decimals };
  const unit = 10 ** exponent;
  const within = (next: Keyed): Keyed => (next.minor <= max ? next : was);
  switch (key) {
    case "clear":
      return unkeyed;
    case "dot":
      return exponent > 0 && k.decimals === null ? { minor: k.minor, decimals: 0 } : was;
    case "back": {
      if (k.decimals === null) return { minor: Math.trunc(Math.trunc(k.minor / unit) / 10) * unit, decimals: null };
      if (k.decimals === 0) return { minor: k.minor, decimals: null };
      const place = 10 ** (exponent - k.decimals);
      return { minor: k.minor - (Math.trunc(k.minor / place) % 10) * place, decimals: k.decimals - 1 };
    }
    case "00":
      return k.decimals === null ? within({ minor: k.minor * 100, decimals: null }) : was;
    default: {
      const d = Number(key);
      if (k.decimals === null) return within({ minor: (Math.trunc(k.minor / unit) * 10 + d) * unit, decimals: null });
      if (k.decimals >= exponent) return was;
      return within({ minor: k.minor + d * 10 ** (exponent - k.decimals - 1), decimals: k.decimals + 1 });
    }
  }
}

/**
 * A count after a key, digit by digit: 1, 2 is 12. For counts, not money
 * (notes of one kind in the drawer; ADR-568). A key that would pass max is
 * ignored, not clamped; the point means nothing in a count.
 */
export function applyAmountKey(minor: number, key: NumKey, max: number): number {
  switch (key) {
    case "back":
      return Math.trunc(minor / 10);
    case "clear":
      return 0;
    case "dot":
      return minor;
    case "00": {
      const next = minor * 100;
      return next <= max ? next : minor;
    }
    default: {
      const next = minor * 10 + Number(key);
      return next <= max ? next : minor;
    }
  }
}

/** A PIN after a key. PINs are 4 to 8 digits (ADR-056); "00" and the point are not PIN keys. */
export function applyPinKey(pin: string, key: NumKey, maxLength = 8): string {
  switch (key) {
    case "back":
      return pin.slice(0, -1);
    case "clear":
      return "";
    case "00":
    case "dot":
      return pin;
    default:
      return pin.length < maxLength ? pin + key : pin;
  }
}

/** The key a physical keyboard press means, if any. Escape is left alone: it closes a modal. */
export function keyFromKeyboard(key: string): NumKey | null {
  if ((digits as readonly string[]).includes(key)) return key as Digit;
  if (key === ".") return "dot";
  if (key === "Backspace") return "back";
  if (key === "Delete") return "clear";
  return null;
}

/** A keyboard press, as much of it as padPress reads. */
export interface Press {
  readonly key: string;
  readonly target: EventTarget | null;
  readonly defaultPrevented: boolean;
  /** Held down: the browser says the key again. */
  readonly repeat: boolean;
  readonly ctrlKey: boolean;
  readonly metaKey: boolean;
  readonly altKey: boolean;
}

/**
 * What a press anywhere on a sheet means for the one pad on it (PadKeys,
 * ADR-569): one of the pad's keys; "hold", Enter on a key of the pad, held
 * back so a key clicked and then Enter is not that key twice, and a digit or
 * the point held down, said once as the menu's quantity is (a held Backspace
 * goes on taking); or null, a press that is not the pad's (a box of its
 * own, Ctrl and the like, Enter on any other button, which presses it).
 */
export function padPress(press: Press): NumKey | "hold" | null {
  if (press.defaultPrevented || press.ctrlKey || press.metaKey || press.altKey) return null;
  // Duck-typed, not instanceof Element: the logic tests run with no DOM.
  const at = press.target as { closest?: (selector: string) => unknown } | null;
  const within = (selector: string) => at !== null && typeof at.closest === "function" && at.closest(selector) != null;
  if (within("input, textarea, select, [contenteditable=''], [contenteditable='true']")) return null;
  if (press.key === "Enter") return within("[data-numpad]") ? "hold" : null;
  const key = keyFromKeyboard(press.key);
  return key !== null && press.repeat && key !== "back" ? "hold" : key;
}
