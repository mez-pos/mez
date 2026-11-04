// Words and figures an invoice preview needs that are not money, and the one
// sum the slip shows that the server's figures leave to it: the total as
// paid. Money goes through <Money>.

import type { InvoicePrices, Money } from "../../../shared/api-types";
import { compositionProfile, registrationLabel } from "../../../shared/tax-words";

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

/** What the document is called under the venue's tax profile. */
export function invoiceTitle(taxProfile: string): string {
  if (taxProfile === "gst_in") return "Tax invoice";
  if (taxProfile === compositionProfile) return "Bill of supply";
  if (taxProfile === "vat_uk") return "VAT receipt";
  return "Invoice";
}

/** What the seller's number is called on the slip, as the printed receipt calls it: "GSTIN" under GST and its composition scheme. */
export function registrationText(taxProfile: string): string {
  return registrationLabel(taxProfile) === "GSTIN" ? "GSTIN" : "VAT No.";
}

/** When it was issued, in the venue's zone; the device's if the zone is unknown. */
export function issuedAtText(iso: string, timeZone: string, locale?: string): string {
  const options: Intl.DateTimeFormatOptions = { dateStyle: "short", timeStyle: "short", hourCycle: "h23" };
  const at = new Date(iso);
  try {
    return new Intl.DateTimeFormat(locale, { ...options, timeZone }).format(at);
  } catch {
    return new Intl.DateTimeFormat(locale, options).format(at);
  }
}
