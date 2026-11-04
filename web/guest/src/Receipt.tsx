// The receipt (docs/design/screens/guest-receipt.md, ADR-240, ADR-241): a
// settled bill as the invoice the counter issued has it, for a guest to keep.
// It is the venue's document, read whole from the venue: this draws it and
// works nothing out.

import type { UseQueryResult } from "@tanstack/react-query";
import { useEffect } from "react";
import type { GuestReceiptResponse, GuestTableResponse } from "../../shared/api-types";
import { formatMoney } from "../../shared/money";
import { Button } from "../../shared/ui/Button";
import { cx } from "../../shared/ui/cx";
import type { BillRow } from "./bill-logic";
import { tableLabel } from "./Landing";
import { declarationOf } from "../../shared/tax-words";
import { documentName, issuedText, paidRows, problemWords, receiptProblem, receiptRows, registrationName, type ReceiptProblem } from "./receipt-logic";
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
        {onBack && <BackButton onBack={onBack} />}
        <h1 className="font-serif text-xl">Your receipt</h1>
        {place && <p className="mr-2 ml-auto text-sm text-fg-muted">{place}</p>}
      </header>

      <main className="flex flex-1 flex-col px-4 pb-[max(--spacing(8),env(safe-area-inset-bottom))]">
        {receipt === undefined ? (
          <div className="flex flex-1 flex-col items-center justify-center gap-4 py-16 text-center">
            {problem === null ? (
              <p role="status" className="text-base text-fg-muted">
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

function BackButton({ onBack }: { onBack: () => void }) {
  return (
    <button
      type="button"
      aria-label="Back to the bill"
      onClick={onBack}
      className="flex size-tap items-center justify-center rounded-round outline-focus hover:bg-raised-high focus-visible:outline-2"
    >
      <svg
        aria-hidden="true"
        viewBox="0 0 24 24"
        className="size-5"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
      >
        <path d="M19 12H5M11 6l-6 6 6 6" />
      </svg>
    </button>
  );
}

/** issuedFor is whose it is in the words under it: a table's, or a bill opened by its link (ADR-460). */
function Paper({ receipt, issuedFor }: { receipt: GuestReceiptResponse; issuedFor: "your table" | "your bill" }) {
  const issued = issuedText(receipt);
  const { seller } = receipt;
  const document = documentName(seller);
  const declaration = declarationOf(seller.tax_profile ?? "");
  return (
    <>
      <section aria-label={document} className="mt-4 rounded-card border border-line bg-raised p-4 text-center shadow-rest">
        <h2 className="font-serif text-xl">{seller.name}</h2>
        {seller.legal_name && seller.legal_name !== seller.name && <p className="text-sm text-fg-muted">{seller.legal_name}</p>}
        {seller.registration && (
          <p className="mt-1 text-sm text-fg-muted">
            {registrationName(seller)} <span className="font-mono break-all">{seller.registration}</span>
          </p>
        )}
        {/* The food licence, as the invoice carried it (Phase 19 Task 15a). */}
        {seller.fssai && <p className="text-sm text-fg-muted">FSSAI {seller.fssai}</p>}
        {declaration && <p className="mt-1 text-sm text-fg-muted">{declaration}</p>}
        <dl className="mt-3 border-t border-line-soft pt-3 text-left">
          <div className="flex items-baseline justify-between gap-3 py-1 text-base">
            <dt>{document}</dt>
            <dd className="font-mono break-all tabular-nums">{receipt.invoice_no}</dd>
          </div>
          {issued !== "" && (
            <div className="flex items-baseline justify-between gap-3 py-1 text-base">
              <dt>Issued</dt>
              <dd className="text-right">{issued}</dd>
            </div>
          )}
        </dl>
      </section>

      <ul className="mt-4 rounded-card border border-line bg-raised px-4 shadow-rest">
        {receipt.lines.map((line, i) => (
          <li key={i} className="flex items-start justify-between gap-3 border-b border-line-soft py-3 last:border-b-0">
            <div className="min-w-0">
              <p className="text-base">
                <span className="font-mono tabular-nums">{line.qty}</span> × {line.name}
              </p>
              {line.choices.length > 0 && <p className="mt-0.5 text-sm text-fg-muted">{line.choices.join(", ")}</p>}
            </div>
            <p className="shrink-0 font-mono text-base tabular-nums">{formatMoney(line.amount)}</p>
          </li>
        ))}
      </ul>

      <section aria-label="Summary" className="mt-4 rounded-card border border-line bg-raised p-4">
        <dl>
          <Rows rows={receiptRows(receipt)} />
          <div className="mt-2 flex items-baseline justify-between gap-3 border-t border-line pt-3">
            <dt className="font-serif text-lg">Total</dt>
            <dd className="font-serif text-xl">{formatMoney(receipt.total)}</dd>
          </div>
          <Rows rows={paidRows(receipt)} />
        </dl>
      </section>

      <p className="mt-4 text-center text-sm text-fg-muted">
        This is the {document.toLowerCase()} {seller.name} issued for {issuedFor}. To keep it, take a screenshot: this page is here for a few weeks.
      </p>
    </>
  );
}

function Rows({ rows }: { rows: readonly BillRow[] }) {
  return (
    <>
      {rows.map((row) => (
        <div key={row.label} className={cx("flex items-baseline justify-between gap-3 py-1 text-base", row.within && "text-sm text-fg-muted")}>
          <dt>{row.label}</dt>
          <dd className="font-mono tabular-nums">
            {row.minus && "−"}
            {formatMoney(row.amount)}
          </dd>
        </div>
      ))}
    </>
  );
}
