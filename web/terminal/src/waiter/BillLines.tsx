// The left of the waiter's bill (W5, Phase 19 Task 19c, ADR-489): what was
// had, line by line, the bill folded into its items and the tax in it, what
// is paid and still owed, and, where it is not that, what this payment
// collects with its tip, said once, apart from the bill. Between the lines
// and the totals, who the bill is to (ADR-639). Every figure is the server's
// but the tip being keyed.

import type { Money as Amount, OrderResponse } from "../../../shared/api-types";
import { Money } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { BuyerRow } from "../register/BuyerRow";
import { OrderTotals } from "../register/OrderTotals";

interface BillLinesProps {
  order: OrderResponse;
  /** What this payment collects of the bill: the share being paid, or null with none being taken. */
  collect: Amount | null;
  /** The tip on this payment, kept apart from the bill. */
  tip: Amount;
  /** Whose share it is, on a split bill. */
  from: string | null;
  /** The split is being worked out again: the figure is the last one until it comes. */
  working: boolean;
  /** A payment is on its way, or its answer is out: "Bill to" is not opened over it. */
  busy: boolean;
  /** Opens "Bill to": who the bill is to (ADR-639). */
  onBuyer: () => void;
}

export function BillLines({ order, collect, tip, from, working, busy, onBuyer }: BillLinesProps) {
  const lines = order.lines.filter((l) => l.status !== "voided");
  const shown = collect !== null && (tip.minor > 0 || from !== null);
  return (
    <section aria-label="The bill" className="flex w-rail shrink-0 flex-col overflow-hidden rounded-card border border-line bg-raised shadow-card">
      <ul aria-label="What was had" className="min-h-0 flex-1 overflow-y-auto px-4 py-3">
        {lines.map((line) => (
          <li key={line.id} className="flex items-baseline gap-3 py-1.5 text-base">
            <span className="w-7 shrink-0 tabular-nums text-fg-3">{line.qty}×</span>
            <span className="min-w-0 flex-1 leading-tight">
              {line.name}
              {/* Goods at a printed MRP: due at their price, no tax added (ADR-686). */}
              {line.price_includes_tax && <span className="block text-sm text-fg-muted">Price includes tax</span>}
            </span>
            <Money amount={line.gross} className="shrink-0" />
          </li>
        ))}
      </ul>
      {/* Who the bill is to, between what was had and what it comes to: asked while it can still be put right. */}
      <div className="border-t border-line px-4 py-3">
        <BuyerRow order={order} busy={busy} onBuyer={onBuyer} short />
      </div>
      <div className="flex flex-col gap-1.5 border-t border-line px-4 py-3">
        {/* The bill, what is paid of it and what is still owed: the till's own. */}
        <OrderTotals order={order} currency={order.currency} fold />
        {shown && tip.minor > 0 && (
          <p className={cx("flex items-baseline justify-between gap-3 text-base text-fg-2", working && "opacity-60")}>
            Tip, apart from the bill
            <Money amount={tip} />
          </p>
        )}
        {/* Said only where it is not the balance already: with a tip, or for one guest's share. */}
        {shown && collect && (
          <p className={cx("mt-1 flex items-baseline justify-between gap-3 border-t border-line pt-2.5", working && "opacity-60")}>
            {/* The guest's name on a line of its own: the rail is too narrow for both beside the total. */}
            <span className="text-base font-semibold">
              To collect
              {from && <span className="block text-sm font-normal text-fg-3">from {from}</span>}
            </span>
            <Money amount={{ minor: collect.minor + tip.minor, currency: collect.currency }} variant="total" />
          </p>
        )}
      </div>
    </section>
  );
}
