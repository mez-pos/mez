// Who the bill is to, on a screen that shows a bill being settled (ADR-638,
// ADR-639): the pay screen's summary, the waiter's bill, a table's own
// screen. The way to name a buyer while nobody is named; once someone is,
// who, with the number under the order's word for it. Both open "Bill to"
// (BuyerSheet), which says why when the bill can take no buyer.

import { Building2Icon } from "lucide-react";
import type { OrderResponse } from "../../../shared/api-types";
import { buyerRegistration } from "../../../shared/buyer-lines";
import { Button } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { billedToLabel, buyerAccess } from "./buyer-logic";

interface BuyerRowProps {
  order: Pick<OrderResponse, "status" | "invoiced" | "buyer" | "buyer_registration_label">;
  /** Something is on its way that the sheet must not be opened over: a payment, a move. */
  busy: boolean;
  /** Opens "Bill to". */
  onBuyer: () => void;
  /**
   * A name past two lines is cut there: for a column whose height the row
   * takes from something that must stay in view (the waiter's bill, where
   * it is the dishes). The sheet and the row's spoken name have it whole.
   */
  short?: boolean;
}

export function BuyerRow({ order, busy, onBuyer, short = false }: BuyerRowProps) {
  const buyer = order.buyer;
  if (!buyer) {
    return (
      <Button disabled={busy} onClick={onBuyer} className="w-full justify-start">
        <Building2Icon aria-hidden="true" size={17} />
        Add buyer details
      </Button>
    );
  }
  const number = buyerRegistration(buyer, order.buyer_registration_label);
  const edits = buyerAccess(order) === "edit";
  return (
    <button
      type="button"
      disabled={busy}
      onClick={onBuyer}
      aria-label={billedToLabel(buyer, number, edits)}
      className={cx(
        "flex min-h-tap w-full items-start gap-2.5 rounded-button border border-line-strong bg-raised px-4 py-2.5 text-left hover:bg-raised-high disabled:opacity-40",
        focusButton,
      )}
    >
      <Building2Icon aria-hidden="true" size={17} className="mt-1 shrink-0" />
      <span className="min-w-0 flex-1">
        {/* "Change" shares the label's line, so the name and the number have the row's width:
            beside them, in a 320px rail, it parted "GSTIN" from its number. */}
        <span className="flex items-baseline justify-between gap-3">
          <span className="text-sm text-fg-muted">Billed to</span>
          {/* Until the invoice, the same sheet changes the buyer or takes them off. */}
          {edits && <span className="shrink-0 text-sm font-semibold">Change</span>}
        </span>
        <span className={cx("text-base font-semibold wrap-break-word", short ? "line-clamp-2" : "block")}>{buyer.name}</span>
        {number && <span className="block text-sm text-fg-2">{number}</span>}
      </span>
    </button>
  );
}
