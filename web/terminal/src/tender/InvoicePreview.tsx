// The invoice as it was issued (terminal-tender.md, Task 3): a paper slip on
// the ink screen, the shape of the 80mm receipt the print queue will send.
// Every figure is from the invoice's own snapshots, never today's bill.

import type { IssuedInvoiceResponse, Money as Amount } from "../../../shared/api-types";
import { buyerLines } from "../../../shared/buyer-lines";
import { sellerContact } from "../../../shared/seller-contact";
import { Money } from "../../../shared/ui";
import { declarationOf } from "../../../shared/tax-words";
import { invoiceTitle } from "../../../shared/tax-words";
import { issuedAtText, paymentRows, rateText, registrationText, roundedTotal } from "./invoice-format";

const negate = (a: Amount): Amount => ({ ...a, minor: -a.minor });

export function InvoicePreview({ invoice }: { invoice: IssuedInvoiceResponse }) {
  const p = invoice.prices;
  const seller = p?.seller;
  const payments = invoice.tenders.filter((t) => t.status !== "voided");
  // The server's: its copy's "Round off on this payment" (State.RoundingPaidAgain).
  const beyond = invoice.paid_rounding && invoice.paid_rounding.minor !== 0 ? invoice.paid_rounding : null;
  return (
    <article
      data-surface="paper"
      aria-label={`Invoice ${invoice.invoice_no}`}
      className="w-88 max-w-full rounded border border-line bg-raised px-5 py-5 text-fg"
    >
      <header className="text-center">
        {seller && (
          <>
            <p className="text-lg font-semibold">{seller.legal_name}</p>
            {seller.name !== seller.legal_name && <p className="text-sm text-fg-2">{seller.name}</p>}
            {/* Where the venue is and how it is reached, as the invoice carried them (Phase 20 Task 28a). */}
            {sellerContact(seller).map((line, i) => (
              <p key={i} className="text-sm text-fg-2 wrap-break-word">
                {line}
              </p>
            ))}
            {seller.registration && (
              <p className="mt-1 text-sm">
                {registrationText(seller.tax_profile)} {seller.registration}
              </p>
            )}
            {/* The food licence, as the invoice carried it (Phase 19 Task 15a). */}
            {seller.fssai && <p className="text-sm">FSSAI {seller.fssai}</p>}
          </>
        )}
        <p className="mt-3 text-meta font-semibold uppercase text-fg-muted">{invoiceTitle(seller?.tax_profile ?? "")}</p>
        {/* Under the title, in the rule's words (CGST Rule 5(1)(g), ADR-401). */}
        {declarationOf(seller?.tax_profile ?? "") && <p className="text-sm text-fg-2">{declarationOf(seller?.tax_profile ?? "")}</p>}
        <p className="text-base">{invoice.invoice_no}</p>
        <p className="text-sm text-fg-2">{issuedAtText(invoice.issued_at, invoice.time_zone)}</p>
        {seller?.state_code && <p className="text-sm text-fg-2">Place of supply: {seller.state_code}</p>}
        {invoice.reprints > 0 && (
          <p className="mt-2 text-sm font-semibold text-fg-2">
            Reprinted {invoice.reprints} {invoice.reprints === 1 ? "time" : "times"}. A copy carries the same number.
          </p>
        )}
      </header>

      {p ? (
        <>
          {/* Who it is billed to, as the invoice named them, between the heading and the lines as
              the paper has it; the number under the word the server sent for it (ADR-633, 6). */}
          {p.buyer && (
            <div className="mt-4 border-t border-dashed border-line pt-2 text-sm">
              <p className="text-meta font-semibold uppercase text-fg-muted">Billed to</p>
              <p className="font-semibold wrap-break-word">{p.buyer.name}</p>
              {buyerLines(p.buyer, invoice.buyer_registration_label).map((line, i) => (
                <p key={i} className="text-fg-2 wrap-break-word">
                  {line}
                </p>
              ))}
            </div>
          )}
          <ol className="mt-4 border-t border-dashed border-line pt-2">
            {p.lines.map((l) => (
              <li key={l.line_id} className="py-1.5">
                <div className="flex items-baseline justify-between gap-3 text-sm">
                  <span className="min-w-0">
                    <span>{l.qty}×</span> {l.name}
                  </span>
                  <Money amount={l.gross} />
                </div>
                {l.modifiers && l.modifiers.length > 0 && <p className="text-sm text-fg-muted">{l.modifiers.map((m) => m.name).join(", ")}</p>}
                {l.hsn && <p className="text-sm text-fg-muted">HSN/SAC {l.hsn}</p>}
                {/* Goods at a printed MRP on a bill that adds tax to the rest, as the paper says (ADR-685). */}
                {l.price_includes_tax && <p className="text-sm text-fg-muted">Price includes tax</p>}
                {l.discount.minor > 0 && (
                  <p className="flex justify-between text-sm text-fg-muted">
                    Discount <Money amount={negate(l.discount)} />
                  </p>
                )}
              </li>
            ))}
          </ol>
          <div className="mt-2 border-t border-dashed border-line pt-2 text-sm">
            {(p.line_discounts.minor > 0 || p.order_discounts.minor > 0) && <Row label="Items" amount={p.gross} />}
            {p.line_discounts.minor > 0 && <Row label="Line discounts" amount={negate(p.line_discounts)} />}
            {p.order_discounts.minor > 0 && <Row label="Order discount" amount={negate(p.order_discounts)} />}
            {/* Taxable value, then each tax, then the total: how a tax invoice
                reads whether the venue prices inclusive or exclusive. What
                exempt lines were worth is said apart, above it, as the paper
                says it (ADR-696); an older server sends no taxable_value. */}
            {invoice.tax ? (
              <>
                {p.exempt && p.exempt.minor !== 0 && <Row label="Exempt value" amount={p.exempt} />}
                <Row label="Taxable value" amount={invoice.taxable_value ?? p.taxable} />
                {invoice.tax.components.map((c) => (
                  <Row key={`${c.name}-${c.rate}`} label={`${c.name} ${rateText(c.rate)}`} amount={c.amount} />
                ))}
              </>
            ) : (
              <Row label="Subtotal" amount={p.subtotal} />
            )}
            {/* Cash rounding, then the total as paid, as the receipt prints it (ADR-459). */}
            {p.rounding && p.rounding.minor !== 0 && <Row label="Round off" amount={p.rounding} />}
          </div>
          <div className="mt-2 flex items-baseline justify-between border-t border-line-strong pt-2">
            <span className="font-title tracking-title text-xl">Total</span>
            <Money amount={roundedTotal(p)} variant="total" />
          </div>
        </>
      ) : (
        <p className="mt-4 text-sm text-fg-2">Issued before invoices kept their prices; the lines are on the order&apos;s history.</p>
      )}

      {payments.length > 0 && (
        <div className="mt-3 border-t border-dashed border-line pt-2 text-sm">
          {payments.map((t) => (
            <div key={t.id}>
              {paymentRows(t).map((row) => (
                <Row key={row.label} label={row.label} amount={row.amount} />
              ))}
            </div>
          ))}
          {/* A bill paid again rounded its cash again, under the invoice's total, as its copy prints it (Phase 20 Task 65a). */}
          {beyond && <Row label="Round off on this payment" amount={beyond} />}
        </div>
      )}
    </article>
  );
}

function Row({ label, amount }: { label: string; amount: Amount }) {
  return (
    <div className="flex items-baseline justify-between gap-3 py-0.5">
      <span className="min-w-0">{label}</span>
      <Money amount={amount} />
    </div>
  );
}
