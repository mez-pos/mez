// Words and figures an invoice preview needs that are not money, and the one
// sum the slip shows that the server's figures leave to it: the total as
// paid. Money goes through <Money>.

import type { InvoicePrices, Money, PaymentMethod, TenderResponse } from "../../../shared/api-types";
import { registrationLabel } from "../../../shared/tax-words";

const methodWords: Record<PaymentMethod, string> = { cash: "Cash", card: "Card", upi: "UPI", other: "Other" };

/** One row under the slip's total: what it is, and its figure. */
export interface SlipRow {
  label: string;
  amount: Money;
}

/**
 * The rows a payment prints under the total, as the paper prints them
 * (escpos receipt.go): what it paid, its tip, and where cash gave change,
 * the notes handed over and the change, both the server's (ADR-624).
 * Exact cash, and a payment that does not say what was handed over, print
 * the payment and its tip only, as every slip did before.
 */
export function paymentRows(t: Pick<TenderResponse, "method" | "reference" | "amount" | "tip" | "received" | "change">): SlipRow[] {
  const paid: SlipRow = { label: `Paid · ${methodWords[t.method]}${t.reference ? ` · ${t.reference}` : ""}`, amount: t.amount };
  const tip: SlipRow[] = t.tip.minor > 0 ? [{ label: "Tip, apart from the bill", amount: t.tip }] : [];
  const notes: SlipRow[] =
    t.received && t.change && t.change.minor > 0
      ? [
          { label: "Cash received", amount: t.received },
          { label: "Change", amount: t.change },
        ]
      : [];
  return [paid, ...tip, ...notes];
}

/**
 * The total as the bill was settled: the invoice's total with its cash
 * rounding (ADR-377), as the printed receipt's TOTAL under its round-off
 * line (ADR-459). Minor units are whole numbers, so the sum is exact.
 */
export function roundedTotal(p: Pick<InvoicePrices, "total" | "rounding">): Money {
  if (!p.rounding || p.rounding.minor === 0) return p.total;
  return { minor: p.total.minor + p.rounding.minor, currency: p.total.currency };
}

/** A tax rate in thousandths of a percent (tax.Rate, ADR-049) as text, by string: no float. */
export function rateText(rate: number): string {
  const whole = Math.trunc(rate / 1000);
  const rest = String(Math.abs(rate % 1000))
    .padStart(3, "0")
    .replace(/0+$/, "");
  return rest ? `${whole}.${rest}%` : `${whole}%`;
}

/** What the seller's number is called on the slip, as the printed receipt calls it: "GSTIN" under GST and its composition scheme. */
export function registrationText(taxProfile: string): string {
  return registrationLabel(taxProfile) === "GSTIN" ? "GSTIN" : "VAT No.";
}

/**
 * When it was issued, in the venue's zone (the device's if the zone is
 * unknown), as the receipt prints it: "18/09/2026 10:00" (escpos dateLayout).
 * The slip is a picture of the paper, and paper keeps the 24-hour clock
 * (ES-4, ADR-617); it was the browser's locale, which could say "9/18/26".
 */
export function issuedAtText(iso: string, timeZone: string): string {
  const at = new Date(iso);
  if (Number.isNaN(at.getTime())) return "";
  const parts = paperParts(at, timeZone);
  const get = (type: Intl.DateTimeFormatPartTypes) => parts.find((p) => p.type === type)?.value ?? "";
  return `${get("day")}/${get("month")}/${get("year")} ${get("hour")}:${get("minute")}`;
}

/**
 * The day it was issued, in the venue's zone, as paper dates a day:
 * "16/11/2026"; "" with no time to read. A credit note gives its invoice's
 * this way, "Against invoice SLC/26-27/000054 of 16/11/2026", as its paper
 * does (escpos againstLines, Phase 20 Task 64, CGST Rule 53 (1A)(g)).
 */
export function issuedOnText(issuedAt: string | undefined, timeZone: string): string {
  return issuedAt ? (issuedAtText(issuedAt, timeZone).split(" ")[0] ?? "") : "";
}

const paperOptions: Intl.DateTimeFormatOptions = {
  day: "2-digit",
  month: "2-digit",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  hourCycle: "h23",
};

function paperParts(at: Date, timeZone: string): Intl.DateTimeFormatPart[] {
  try {
    return new Intl.DateTimeFormat("en-GB", timeZone ? { ...paperOptions, timeZone } : paperOptions).formatToParts(at);
  } catch {
    // A zone this browser does not know: the device's own clock is better than none.
    return new Intl.DateTimeFormat("en-GB", paperOptions).formatToParts(at);
  }
}
