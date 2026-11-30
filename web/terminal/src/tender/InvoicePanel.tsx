// What the payment screen shows once the bill is paid: the slip, the invoice
// the settling payment issued. The paid panel beside it has the receipt
// choice (ADR-438): Print when the venue prints only on asking, once; after
// that Print a copy, a reprint: a manager's call, logged on the order, and
// never a new number.

import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import type { IssuedInvoiceResponse, OrderResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { Button } from "../../../shared/ui";
import { ApprovalSheet } from "../register/ApprovalSheet";
import { reprintReasons } from "../register/cart-logic";
import { failureOf } from "../register/order-messages";
import { ReasonPicker } from "../register/ReasonPicker";
import { orderQueryKey, type Ticket } from "../register/use-ticket";
import { receiptState } from "../print/print-queue";
import { usePrintJobs } from "../print/use-print-jobs";
import { InvoicePreview } from "./InvoicePreview";

interface InvoicePanelProps {
  order: OrderResponse;
  ticket: Pick<Ticket, "issueInvoice">;
  /** Says why issuing a late invoice failed. */
  onError: (message: string) => void;
}

export function InvoicePanel({ order, ticket, onError }: InvoicePanelProps) {
  const store = useAuthStore();
  const latest = order.invoices.at(-1);
  const [issuing, setIssuing] = useState(false);
  // What became of the receipt the payment printed, from the queue (TILL-19).
  const jobs = usePrintJobs();
  const receipt = latest ? receiptState(jobs.jobs, latest.invoice_no) : null;

  // Keyed by the reprint count, so a reprint redraws "Reprinted 1 time", and by
  // the payments, so a bill paid again shows them now, not the slip kept from
  // its first payment, the one voided since (Phase 20 Task 65a).
  const payments = order.tenders.map((t) => `${t.id}:${t.status}`).join(",");
  const invoice = useQuery({
    queryKey: [...orderQueryKey(order.id), "invoice", latest?.seq, latest?.reprints, payments],
    queryFn: ({ signal }) => store.api.get<IssuedInvoiceResponse>(`/api/v1/orders/${encodeURIComponent(order.id)}/invoices/${latest?.seq ?? 0}`, { signal }),
    enabled: latest !== undefined,
    staleTime: Infinity,
  });

  if (!latest) {
    // A bill paid before invoices came with the settling payment.
    return (
      <div className="m-auto flex flex-col items-center gap-4 text-center">
        <p className="text-total font-semibold">Paid in full</p>
        <p className="text-base text-fg-muted">This bill has no invoice yet.</p>
        <Button
          disabled={issuing}
          onClick={() => {
            setIssuing(true);
            ticket
              .issueInvoice()
              .catch((err: unknown) => onError(err instanceof Error ? err.message : String(err)))
              .finally(() => setIssuing(false));
          }}
        >
          {issuing ? "Issuing" : "Issue the invoice"}
        </Button>
      </div>
    );
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col items-center gap-4 overflow-y-auto">
      <p className="w-88 max-w-full text-xl font-semibold">Paid in full</p>
      {invoice.isPending && <p className="text-base text-fg-muted">Loading the invoice</p>}
      {invoice.isError && (
        <p role="alert" className="text-base text-danger">
          {failureOf(invoice.error)}
        </p>
      )}
      {invoice.data && <InvoicePreview invoice={invoice.data} />}
      {receipt && (
        <p
          role={receipt.failed ? "alert" : "status"}
          className={receipt.failed ? "w-88 max-w-full text-base text-danger" : "w-88 max-w-full text-sm text-fg-muted"}
        >
          {receipt.text}
        </p>
      )}
      {latest?.receipt_printed && <p className="w-88 max-w-full text-sm text-fg-muted">Print a copy prints one marked DUPLICATE and keeps the number.</p>}
    </div>
  );
}

export interface ReprintSheetProps {
  invoiceNo: string;
  onSubmit: (reason: string, approval: Parameters<Ticket["reprint"]>[2]) => Promise<void>;
  onClose: () => void;
}

export function ReprintSheet({ invoiceNo, onSubmit, onClose }: ReprintSheetProps) {
  const [reason, setReason] = useState<string | null>(null);
  return (
    <ApprovalSheet
      title={`Reprint ${invoiceNo}`}
      permission="invoice.reprint"
      action="Reprint"
      ready={reason !== null}
      problem={reason ? null : "Choose a reason."}
      onSubmit={(approval) => onSubmit(reason ?? "", approval)}
      onClose={onClose}
    >
      <div className="flex flex-col gap-6">
        <p className="text-base text-fg-2">A copy with the same number. It is logged on this order with who allowed it.</p>
        <ReasonPicker label="Why?" reasons={reprintReasons} chosen={reason} onChoose={setReason} />
      </div>
    </ApprovalSheet>
  );
}
