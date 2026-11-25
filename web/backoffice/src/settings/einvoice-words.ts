// What the tax card says about e-invoicing (Phase 20 Task 36e2, ADR-633,
// 10; ADR-641). mez issues no e-invoices: an Invoice Reference Number is
// got from the GST portal at the moment of issue, over the internet, and a
// till that needs the internet to issue a bill is not this one. Since a bill
// can name a buyer's GSTIN (ADR-633), an owner whose business is under
// e-invoicing must be told not to. Words, no switch: mez cannot know a
// business's turnover across its venues and years.

export interface EInvoiceWords {
  /** The one sentence that must be read. */
  readonly lead: string;
  /** Who it matters to, what not to do, and what is still fine. */
  readonly rest: string;
}

/**
 * The words under the GSTIN on the tax card, or null under a profile they
 * do not concern: e-invoicing is of tax invoices under GST. A composition
 * venue issues bills of supply, and the other profiles are not India's.
 */
export function eInvoiceWords(profile: string): EInvoiceWords | null {
  if (profile !== "gst_in") return null;
  return {
    lead: "mez does not issue e-invoices.",
    rest: "If your business is under e-invoicing (its turnover has passed the limit the Government sets, 5 crore rupees in any year since 2017-18, as of November 2026), do not put a buyer's GSTIN on a mez bill: an invoice to a registered buyer then needs an Invoice Reference Number from the GST portal, and without one it is not a tax invoice. A bill with a buyer's name alone, or to nobody, is as it always was. Your accountant knows whether this is you.",
  };
}
