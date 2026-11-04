// Send the e-bill (Phase 19 Task 15d2b, ADR-462): the invoice's e-bill as a
// QR on the till's screen, turned to the guest, who scans it with a phone's
// camera and keeps the bill. The same address the paper's QR holds
// (ADR-461), drawn by the server, so the till carries no QR code of its own.

import { useQuery } from "@tanstack/react-query";
import { useEffect } from "react";
import { ApiError } from "../../../shared/api";
import type { EBillResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { Button, Sheet } from "../../../shared/ui";
import { failureOf } from "../register/order-messages";
import { EBILL_SHOWN_MS, svgImage } from "./ebill-logic";

interface EBillSheetProps {
  /** The order's id, "ord_...". */
  orderId: string;
  /** The invoice's place in the order's history. */
  seq: number;
  onClose: () => void;
}

export function EBillSheet({ orderId, seq, onClose }: EBillSheetProps) {
  const store = useAuthStore();
  const ebill = useQuery({
    queryKey: ["ebill", orderId, seq],
    queryFn: ({ signal }) => store.api.get<EBillResponse>(`/api/v1/orders/${encodeURIComponent(orderId)}/invoices/${seq}/ebill`, { signal }),
    // The address is the guest's way to the receipt: asked each time it is shown, kept nowhere.
    staleTime: 0,
    gcTime: 0,
    retry: false,
  });
  // A guest's link is not left facing the next guest in the queue.
  useEffect(() => {
    const timer = window.setTimeout(onClose, EBILL_SHOWN_MS);
    return () => window.clearTimeout(timer);
  }, [onClose]);
  const refused = ebill.error instanceof ApiError && ebill.error.code === "no_ebill";
  return (
    <Sheet
      open
      onClose={onClose}
      title="Send the e-bill"
      footer={
        <Button variant="primary" className="w-full" onClick={onClose}>
          Done
        </Button>
      }
    >
      <div className="flex flex-col items-center gap-4 px-6 py-5 text-center">
        {ebill.data ? (
          <>
            <p className="text-base text-fg-2">Turn the screen to the guest: their phone's camera opens the bill, theirs to keep for 45 days.</p>
            <img src={svgImage(ebill.data.svg)} alt="A QR code of the e-bill" width={288} height={288} className="rounded border border-line" />
            <p className="max-w-sm text-sm break-all text-fg-muted">{ebill.data.url}</p>
          </>
        ) : ebill.isError ? (
          <>
            <p role="alert" className="max-w-sm text-base text-danger">
              {failureOf(ebill.error)}
            </p>
            {!refused && (
              <Button variant="secondary" onClick={() => void ebill.refetch()}>
                Try again
              </Button>
            )}
          </>
        ) : (
          <p role="status" className="text-base text-fg-muted">
            Drawing the e-bill
          </p>
        )}
      </div>
    </Sheet>
  );
}
