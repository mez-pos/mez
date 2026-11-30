// The invoice a credit note is against, and the day it was issued, in the
// paper's words (againstInvoiceText, Phase 20 Task 64): the number kept
// whole on one line, as the paper never splits it, so a narrow panel wraps
// before it and not at its hyphen.

import { issuedOnText } from "../tender/invoice-format";

interface AgainstInvoiceProps {
  invoiceNo: string;
  issuedAt: string | undefined;
  timeZone: string;
  className?: string;
}

export function AgainstInvoice({ invoiceNo, issuedAt, timeZone, className }: AgainstInvoiceProps) {
  const day = issuedOnText(issuedAt, timeZone);
  return (
    <span className={className}>
      Against invoice <span className="whitespace-nowrap">{invoiceNo}</span>
      {day && <span className="whitespace-nowrap"> of {day}</span>}
    </span>
  );
}
