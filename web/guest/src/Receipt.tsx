// The receipt (docs/design/screens/guest-receipt.md, ADR-240, ADR-241): a
// settled bill as the invoice the counter issued has it, for a guest to keep.
// It is the venue's document, read whole from the venue: this draws it and
// works nothing out.

import type { UseQueryResult } from "@tanstack/react-query";
import { useEffect } from "react";
import type { GuestReceiptResponse, GuestTableResponse } from "../../shared/api-types";
import { buyerLines } from "../../shared/buyer-lines";
import { formatMoney } from "../../shared/money";
import { Button } from "../../shared/ui/Button";
import { cx } from "../../shared/ui/cx";
import { BackButton } from "./BackButton";
import type { BillRow } from "./bill-logic";
import { tableLabel } from "./Landing";
import { sellerContact } from "../../shared/seller-contact";
import { declarationOf, invoiceTitle } from "../../shared/tax-words";
import { inSentence, issuedText, lineNotes, paidRows, problemWords, receiptProblem, receiptRows, registrationName, type ReceiptProblem } from "./receipt-logic";
import { useReceipt, useReceiptByLink } from "./use-receipt";

interface ReceiptProps {
  code: string;
  table: GuestTableResponse;
  /** The bill it is the receipt of, or null when the phone remembers none. */
  bill: string | null;
  onBack: () => void;
}

export function Receipt({ code, table, bill, onBack }: ReceiptProps) {
  const query = useReceipt(code, bill);
  const problem = bill === null ? "none_yet" : query.isError ? receiptProblem(query.error) : null;
  return <ReceiptScreen query={query} problem={problem} onBack={onBack} place={tableLabel(table.table.name)} />;
}

/**
 * The receipt an invoice's e-bill link opens (ADR-460): reached from the QR
 * on a paid bill or the till's screen, with no table and nothing to go back
 * to. The tab carries the venue's name once the receipt says it.
 */
export function LinkedReceipt({ link }: { link: string }) {
  const query = useReceiptByLink(link);
  const name = query.data?.seller.name;
  useEffect(() => {
    if (name) document.title = `${name}: your receipt`;
  }, [name]);
  const problem = query.isError ? receiptProblem(query.error, true) : null;
  return <ReceiptScreen query={query} problem={problem} onBack={null} place={null} />;
}

interface ReceiptScreenProps {
  query: UseQueryResult<GuestReceiptResponse>;
  problem: ReceiptProblem | null;
  /** Back to the bill, for a table's receipt; none for one opened by its link. */
  onBack: (() => void) | null;
  /** The table, at the right of the bar, or nothing. */
  place: string | null;
}

function ReceiptScreen({ query, problem, onBack, place }: ReceiptScreenProps) {
  const receipt = query.data;
  return (
    <div className="mx-auto flex min-h-dvh w-full max-w-md flex-col bg-canvas text-fg">
      <header className={cx("sticky top-0 z-10 flex h-14 items-center gap-3 border-b border-line bg-chrome", onBack ? "px-2" : "px-4")}>
        {onBack && <BackButton label="Back to the bill" onBack={onBack} />}
        <h1 className="text-xl font-title">Your receipt</h1>
        {place && <p className="mr-2 ml-auto min-w-0 truncate rounded-tight bg-sunken px-2.5 py-1 text-sm font-semibold">{place}</p>}
      </header>

      <main className="flex flex-1 flex-col px-4 pb-[max(--spacing(8),env(safe-area-inset-bottom))]">
        {receipt === undefined ? (
          <div className="flex flex-1 flex-col items-center justify-center gap-4 py-16 text-center">
            {problem === null ? (
              <p role="status" className="text-base text-fg-3">
                Reading your receipt
              </p>
            ) : (
              <>
                <p role="alert" className="max-w-72 text-base text-fg-2">
                  {problemWords(problem)}
                </p>
                {problem !== "none_yet" && problem !== "gone" && (
                  <Button variant="secondary" onClick={() => void query.refetch()}>
                    Try again
                  </Button>
                )}
              </>
            )}
          </div>
        ) : (
          <Paper receipt={receipt} issuedFor={place === null ? "your bill" : "your table"} />
        )}
      </main>
    </div>
  );
}

/** issuedFor is whose it is in the words under it: a table's, or a bill opened by its link (ADR-460). */
function Paper({ receipt, issuedFor }: { receipt: GuestReceiptResponse; issuedFor: "your table" | "your bill" }) {
  const issued = issuedText(receipt);
  const { seller, buyer } = receipt;
  // Named as the paper names it: a tax invoice at a GST venue (GST-27), a bill of supply under the composition scheme.
  const document = invoiceTitle(seller.tax_profile ?? "");
  const declaration = declarationOf(seller.tax_profile ?? "");
  return (
    <>
      {/* The venue's document in the app's one face: the guest loads Geist alone (ADR-397), and
          every root sets tabular figures, so its numbers align with no face of their own. */}
      <section aria-label={document} className="mt-4 rounded-card border border-line bg-raised p-4 text-center shadow-card">
        <h2 className="text-xl font-title">{seller.name}</h2>
        {seller.legal_name && seller.legal_name !== seller.name && <p className="text-sm text-fg-2">{seller.legal_name}</p>}
        {/* Where the venue is and how it is reached, as the invoice carried them (Phase 20 Task 28a). */}
        {sellerContact(seller).map((line, i) => (
          <p key={i} className="text-sm text-fg-2 wrap-break-word">
            {line}
          </p>
        ))}
        {seller.registration && (
          <p className="mt-1 text-sm text-fg-2">
            {registrationName(seller)} <span className="break-all">{seller.registration}</span>
          </p>
        )}
        {/* The food licence, as the invoice carried it (Phase 19 Task 15a). */}
        {seller.fssai && <p className="text-sm text-fg-2">FSSAI {seller.fssai}</p>}
        {declaration && <p className="mt-1 text-sm text-fg-2">{declaration}</p>}
        <dl className="mt-3 border-t border-line-soft pt-3 text-left">
          <div className="flex items-baseline justify-between gap-3 py-1 text-base">
            <dt className="font-semibold">{document}</dt>
            <dd className="text-right break-all">{receipt.invoice_no}</dd>
          </div>
          {issued !== "" && (
            <div className="flex items-baseline justify-between gap-3 py-1 text-base">
              <dt>Issued</dt>
              <dd className="text-right">{issued}</dd>
            </div>
          )}
          {/* Who the invoice is to, as it named them; the number under the venue's word for it, beside
              the label where both fit and under it where they do not, so the two never part (ADR-637). */}
          {buyer && (
            <div className="flex flex-wrap items-baseline justify-between gap-x-3 py-1 text-base">
              <dt className="shrink-0">Billed to</dt>
              <dd className="ml-auto min-w-0 text-right wrap-break-word">
                {buyer.name}
                {buyerLines(buyer, receipt.buyer_registration_label).map((line, i) => (
                  <span key={i} className="block text-sm text-fg-2">
                    {line}
                  </span>
                ))}
              </dd>
            </div>
          )}
        </dl>
      </section>

      <ul className="mt-4 rounded-card border border-line bg-raised px-4">
        {receipt.lines.map((line, i) => (
          <li key={i} className="flex items-start justify-between gap-3 border-b border-line-soft py-3 last:border-b-0">
            <div className="min-w-0">
              <p className="text-base">
                {line.qty} × {line.name}
              </p>
              {lineNotes(line).map((note) => (
                <p key={note} className="mt-0.5 text-sm text-fg-2">
                  {note}
                </p>
              ))}
            </div>
            <p className="shrink-0 text-base">{formatMoney(line.amount)}</p>
          </li>
        ))}
      </ul>

      <section aria-label="Summary" className="mt-4 rounded-card border border-line bg-raised p-4">
        <dl>
          <Rows rows={receiptRows(receipt)} />
          <div className="mt-2 flex items-baseline justify-between gap-3 border-t border-line pt-3">
            <dt className="text-lg font-semibold">Total</dt>
            <dd className="text-title font-title">{formatMoney(receipt.total)}</dd>
          </div>
          <Rows rows={paidRows(receipt)} />
        </dl>
      </section>

      <p className="mt-4 text-center text-sm text-fg-3">
        This is the {inSentence(document)} {seller.name} issued for {issuedFor}. To keep it, take a screenshot: this page is here for a few weeks.
      </p>
    </>
  );
}

function Rows({ rows }: { rows: readonly BillRow[] }) {
  return (
    <>
      {rows.map((row) => (
        <div key={row.label} className={cx("flex items-baseline justify-between gap-3 py-1 text-base", row.within && "text-sm text-fg-3")}>
          <dt>{row.label}</dt>
          <dd>
            {row.minus && "−"}
            {formatMoney(row.amount)}
          </dd>
        </div>
      ))}
    </>
  );
}
