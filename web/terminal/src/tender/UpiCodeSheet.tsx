// The venue's UPI code for one payment, as a sheet to turn to the guest
// (Phase 20 Task 38c, ADR-656 to ADR-658): the waiter's bill, which has no
// wait of its own to draw it on, opens it at a tap. The code and its states
// are the till's (use-upi-code.ts, upi-code-logic.ts): for the sum beside
// it or not shown, and never a word that says the tablet will know.

import type { Money as Amount } from "../../../shared/api-types";
import { Button, Money, Sheet } from "../../../shared/ui";
import type { UpiCodeView } from "./upi-code-logic";
import { useUpiCode } from "./use-upi-code";

interface UpiCodeSheetProps {
  /** The order's id, "ord_...". */
  orderId: string;
  /** What this payment takes of the bill. */
  amount: Amount;
  /** The tip on top of it, in the same minor units. */
  tip: number;
  /** Who is paying: "Guest 2", or "the guest". */
  who: string;
  /** The payment as it stands needs a manager who has not been asked (ADR-261). */
  needsManager: boolean;
  /** The bill is being read again (a split asked afresh): the sums may be about to move, so no code is shown meanwhile. */
  settling: boolean;
  onClose: () => void;
}

export function UpiCodeSheet({ orderId, amount, tip, who, needsManager, settling, onClose }: UpiCodeSheetProps) {
  const code = useUpiCode({ orderId, amount: amount.minor, tip, currency: amount.currency, offered: true, needsManager });
  const view: UpiCodeView = settling ? { kind: "drawing" } : code.view;
  const again = code.again;
  const charge: Amount = { minor: amount.minor + tip, currency: amount.currency };
  return (
    <Sheet
      open
      onClose={onClose}
      title="Pay by UPI"
      footer={
        // Close, not Done: nothing is done here, and the payment is recorded on the bill under this sheet.
        <Button variant="primary" className="w-full" onClick={onClose}>
          Close
        </Button>
      }
    >
      <div className="flex flex-col items-center gap-3 px-6 py-5 text-center">
        {view.kind === "shown" ? (
          <>
            <img
              src={view.image}
              alt={`The venue's UPI code for this payment, to ${view.address}`}
              width={288}
              height={288}
              className="size-72 rounded border border-line short:size-64"
            />
            <Money amount={charge} variant="total" className="leading-tight" />
            <p className="max-w-sm text-sm break-all text-fg-2">
              To {view.payee} · {view.address}
            </p>
            <p className="max-w-sm text-base text-fg-2">
              Turn the screen to {who}: they scan and pay. This tablet is not told when they have: check their phone, then mark it paid.
            </p>
          </>
        ) : view.kind === "drawing" ? (
          <p role="status" className="py-8 text-base text-fg-muted">
            Drawing the code
          </p>
        ) : (
          <>
            <p role="alert" className="max-w-sm py-4 text-base text-fg">
              {view.kind === "failed"
                ? `${view.words}${view.again ? "" : " Close this, and look at the bill again."}`
                : "This venue has no UPI address to make a code from. The guest scans the venue's own code."}
            </p>
            {view.kind === "failed" && view.again && (
              <Button variant="secondary" onClick={again}>
                Try the code again
              </Button>
            )}
          </>
        )}
      </div>
    </Sheet>
  );
}
