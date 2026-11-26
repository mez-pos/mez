// Turning an amount into text. The only place that happens: <Money> calls
// this, and nothing else may render money (docs/design/components.md).
//
// Money arrives as minor units, an integer (docs/02-domain.md). It is never
// divided into a float. The major part goes to Intl as a BigInt, which is
// exact at any size, and the minor digits are cut from the integer's own
// decimal string. A float would show ₹90,07,19,92,54,74,09.91 as .92.

import { currencyExponents, defaultCurrencyExponent, type Money } from "./api-types";

// U+2212, not a hyphen: the same width as a digit in JetBrains Mono, so a
// refund lines up with the charges above it.
const minus = "−";

// Until the venue's own locale arrives with its settings (phase 10), the
// currency picks the grouping its customers expect: a lakh is 1,00,000.
const localeByCurrency: Readonly<Record<string, string>> = {
  INR: "en-IN",
  GBP: "en-GB",
  USD: "en-US",
  EUR: "en-IE",
};

export function exponentOf(currency: string): number {
  return currencyExponents[currency] ?? defaultCurrencyExponent;
}

/**
 * The display text for an amount: "₹1,20,000.00", "¥1,234", "−£0.99".
 * Throws RangeError for an amount that is not a safe integer: that is a bug
 * upstream, not something to round quietly.
 */
export function formatMoney(amount: Money, locale?: string): string {
  const { minor, currency } = amount;
  if (!Number.isSafeInteger(minor)) {
    throw new RangeError(`money must be a safe integer of minor units, got ${minor} ${currency}`);
  }
  const exponent = exponentOf(currency);
  const { major, fraction } = split(Math.abs(minor), exponent);
  const sign = minor < 0 ? minus : "";

  const format = formatterFor(locale ?? localeByCurrency[currency] ?? "en", currency, exponent);
  if (!format) {
    // Not a code Intl accepts. Say what it is rather than fail a till.
    return `${sign}${major}${exponent > 0 ? `.${fraction}` : ""} ${currency}`;
  }
  return (
    sign +
    format
      .formatToParts(BigInt(major))
      .map((part) => (part.type === "fraction" ? fraction : part.value))
      .join("")
  );
}

/**
 * An amount as it is being keyed (ADR-568): typed is how many minor digits
 * were keyed after the point, or null before it. Before it, or with every
 * digit keyed, it is formatMoney's; between, "₹12." and "₹12.5", so the
 * cashier sees what the pad took.
 */
export function formatKeyed(amount: Money, typed: number | null, locale?: string): string {
  const { minor, currency } = amount;
  const exponent = exponentOf(currency);
  if (typed === null || typed >= exponent) return formatMoney(amount, locale);
  if (!Number.isSafeInteger(minor)) {
    throw new RangeError(`money must be a safe integer of minor units, got ${minor} ${currency}`);
  }
  const { major, fraction } = split(Math.abs(minor), exponent);
  const shown = fraction.slice(0, Math.max(0, typed));
  const sign = minor < 0 ? minus : "";
  const format = formatterFor(locale ?? localeByCurrency[currency] ?? "en", currency, exponent);
  if (!format) return `${sign}${major}.${shown} ${currency}`;
  return (
    sign +
    format
      .formatToParts(BigInt(major))
      .map((part) => (part.type === "fraction" ? shown : part.value))
      .join("")
  );
}

/**
 * An amount in short, for a chart's axis: "₹4K", "₹1.5L", "$250". The minor
 * units are dropped, so this is a label for a round tick and never a figure
 * anyone is charged: every figure goes through formatMoney.
 */
export function formatMoneyCompact(amount: Money, locale?: string): string {
  const { minor, currency } = amount;
  if (!Number.isSafeInteger(minor)) {
    throw new RangeError(`money must be a safe integer of minor units, got ${minor} ${currency}`);
  }
  const { major } = split(Math.abs(minor), exponentOf(currency));
  const sign = minor < 0 ? minus : "";
  try {
    const format = new Intl.NumberFormat(locale ?? localeByCurrency[currency] ?? "en", {
      style: "currency",
      currency,
      notation: "compact",
      minimumFractionDigits: 0,
      maximumFractionDigits: 1,
    });
    return sign + format.format(BigInt(major));
  } catch {
    return `${sign}${major} ${currency}`;
  }
}

/**
 * A total over a count, to the nearest minor unit: the average bill. Null
 * with nothing to divide by. The one figure a screen works out from two the
 * server sent; whole numbers in, a whole number out.
 */
export function averageMoney(total: Money, count: number): Money | null {
  if (count <= 0) return null;
  return { ...total, minor: Math.round(total.minor / count) };
}

const basisPointsPerWhole = 10_000;

/**
 * A percentage of an amount, in basis points (1000 is 10%), rounded half to
 * even as the server rounds it (money.Mul): what a percentage discount takes
 * off (Phase 20 Task 46). Integers only: the remainder is cut from the
 * product, so what is divided is a whole multiple and nothing goes through
 * a float's fraction. Exact while the product is a safe integer: at 100%
 * any base under ₹900 crore (9e15 paise over 10,000), which a bill is.
 */
export function percentOf(base: Money, basisPoints: number): Money {
  const product = base.minor * basisPoints;
  const rest = product % basisPointsPerWhole;
  const whole = (product - rest) / basisPointsPerWhole;
  const twice = Math.abs(rest) * 2;
  const away = twice > basisPointsPerWhole || (twice === basisPointsPerWhole && Math.abs(whole) % 2 === 1);
  return { ...base, minor: away ? whole + Math.sign(product) : whole };
}

/** 12345 at exponent 2 is "123" and "45"; 5 is "0" and "05". */
function split(absMinor: number, exponent: number): { major: string; fraction: string } {
  const digits = String(absMinor).padStart(exponent + 1, "0");
  const cut = digits.length - exponent;
  return { major: digits.slice(0, cut), fraction: digits.slice(cut) };
}

const formatters = new Map<string, Intl.NumberFormat | null>();

function formatterFor(locale: string, currency: string, exponent: number): Intl.NumberFormat | null {
  const key = `${locale}|${currency}|${exponent}`;
  let format = formatters.get(key);
  if (format === undefined) {
    try {
      format = new Intl.NumberFormat(locale, {
        style: "currency",
        currency,
        minimumFractionDigits: exponent,
        maximumFractionDigits: exponent,
      });
    } catch {
      format = null;
    }
    formatters.set(key, format);
  }
  return format;
}

// A whole part with commas, as either grouping writes it: one to three digits, groups of two or three, a last group of three.
const grouped = /^\d{1,3}(,\d{2,3})*,\d{3}$/;

/**
 * The minor units of a price typed in major units: "180" is 18000 paise,
 * "180.5" is 18050, "1,80,000.00" is 18000000. Null for anything that is
 * not a price: empty, negative, letters, or more decimals than the currency
 * has ("12.345" in rupees). The text is read as digits and joined, never
 * through a float, so "0.29" is 29 and not 28.999999999999996.
 *
 * Commas are thousands, grouped the Indian way or the Western, and either
 * way the group after the last comma is three digits: "58,50" is a decimal
 * comma, and is refused rather than read as 5850 (ADR-675).
 */
export function parseAmount(text: string, currency: string): number | null {
  const exponent = exponentOf(currency);
  const spaced = text.trim().replace(/\s/g, "");
  if (spaced.includes(",")) {
    const point = spaced.indexOf(".");
    const whole = point === -1 ? spaced : spaced.slice(0, point);
    if (!grouped.test(whole) || spaced.indexOf(",", whole.length) !== -1) return null;
  }
  const cleaned = spaced.replace(/,/g, "");
  const match = /^(\d*)(?:\.(\d*))?$/.exec(cleaned);
  if (!match) return null;
  const [, whole = "", fraction = ""] = match;
  if (whole === "" && fraction === "") return null;
  if (fraction.length > exponent) return null;
  const minor = Number(`${whole || "0"}${fraction.padEnd(exponent, "0")}`);
  return Number.isSafeInteger(minor) ? minor : null;
}

/**
 * The text a price input starts with for an amount: "180.50", "180.00",
 * "1234" for a currency with no minor unit. No grouping and no symbol, so
 * it reads back through parseAmount unchanged.
 */
export function amountInputText(amount: Money): string {
  const exponent = exponentOf(amount.currency);
  const { major, fraction } = split(Math.abs(amount.minor), exponent);
  const sign = amount.minor < 0 ? "-" : "";
  return exponent > 0 ? `${sign}${major}.${fraction}` : `${sign}${major}`;
}
