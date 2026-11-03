// What an order comes to (D03, D05): the rows above the rule, and the one
// total under it. Every figure is the server's projection, never arithmetic
// done here. The order rail and the tables screen's panel both show it.
//
// The rail folds it (T04, ADR-432): the subtotal and the tax rows become one
// line, "5 items · incl. GST" and the tax, a 48px target that opens them out
// under it. Discounts, the rounding and what is paid keep their rows: a
// manager takes a discount off from here. The total is the one large figure.

import { ChevronDownIcon, XIcon } from "lucide-react";
import { useState, type ReactNode } from "react";
import type { DiscountResponse, Money as Amount, OrderResponse } from "../../../shared/api-types";
import { Money } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { humanise } from "../../../shared/ui/timeline-entries";
import { amountOwed, itemsText, summaryTax, taxRows } from "./rail-logic";

interface OrderTotalsProps {
  order: OrderResponse | undefined;
  currency: string;
  /** Offers to take an order discount off (ADR-373); absent where the totals are only read. */
  onRemoveDiscount?: (discount: DiscountResponse) => void;
  /** The subtotal and the tax rows as one line, "5 items · incl. GST": the order rail's. */
  fold?: boolean;
}

const negate = (a: Amount): Amount => ({ ...a, minor: -a.minor });
const discountLabel = (d: DiscountResponse): string => humanise(d.reason) ?? d.reason;

export function OrderTotals({ order, currency, onRemoveDiscount, fold = false }: OrderTotalsProps) {
  const [open, setOpen] = useState(false);
  const totals = order?.totals;
  const zero: Amount = { minor: 0, currency };
  const orderDiscounts = order?.discounts.filter((d) => d.scope === "order") ?? [];
  const paid = totals !== undefined && totals.paid.minor > 0;
  const subtotal = totals?.subtotal ?? zero;
  const taxes = taxRows(order, currency);
  const tax = fold ? summaryTax(order, currency) : null;

  return (
    <>
      <div className="grid gap-1 text-base">
        {totals && (totals.line_discounts.minor > 0 || totals.order_discounts.minor > 0) && <TotalRow label="Items" amount={totals.gross} />}
        {totals && totals.line_discounts.minor > 0 && <TotalRow label="Line discounts" amount={negate(totals.line_discounts)} tone="danger" />}
        {orderDiscounts.map((d) => (
          <TotalRow
            key={d.seq}
            label={`Discount · ${discountLabel(d)}`}
            amount={negate(d.value)}
            tone="danger"
            {...(onRemoveDiscount && order?.status === "open" ? { onRemove: () => onRemoveDiscount(d) } : {})}
          />
        ))}
        {fold ? (
          <Summary items={itemsText(order?.lines)} tax={tax} open={open} onToggle={() => setOpen((o) => !o)}>
            <TotalRow label="Subtotal" amount={subtotal} className="pl-4" />
            {taxes.map((row) => (
              <TotalRow key={row.label} label={row.label} amount={row.amount} className="pl-4" />
            ))}
          </Summary>
        ) : (
          <>
            <TotalRow label="Subtotal" amount={subtotal} />
            {taxes.map((row) => (
              <TotalRow key={row.label} label={row.label} amount={row.amount} />
            ))}
          </>
        )}
        {totals && totals.rounding.minor !== 0 && <TotalRow label="Cash rounding" amount={totals.rounding} />}
        {totals && paid && <TotalRow label="Paid" amount={negate(totals.net_paid)} />}
      </div>
      <div className={cx("flex items-baseline justify-between border-t border-line-strong", fold ? "mt-1 pt-2" : "mt-3 pt-3")}>
        <span className={fold ? "text-base font-semibold" : "font-title text-xl"}>{paid ? "Balance" : "Total"}</span>
        <Money amount={amountOwed(totals, currency)} variant="total" {...(fold ? { className: "leading-tight" } : {})} />
      </div>
    </>
  );
}

interface SummaryProps {
  /** "5 items". */
  items: string;
  /** What the summary names beside the count; null for a venue that charges no tax. */
  tax: { readonly label: string; readonly amount: Amount } | null;
  open: boolean;
  onToggle: () => void;
  /** The rows it opens out: the subtotal and each tax. */
  children: ReactNode;
}

// "5 items · incl. GST  ₹41.90" (T04): one line, which opens the rows it stands for.
function Summary({ items, tax, open, onToggle, children }: SummaryProps) {
  if (!tax) return <span className="py-1 text-fg-2">{items}</span>;
  return (
    <>
      <button
        type="button"
        aria-expanded={open}
        onClick={onToggle}
        className="flex min-h-tap w-full items-center justify-between gap-2 rounded text-left text-fg-2 outline-offset-2 outline-focus hover:bg-raised-high focus-visible:outline-2"
      >
        <span className="flex min-w-0 items-center gap-1.5">
          <span className="truncate">
            {items} · {tax.label}
          </span>
          <ChevronDownIcon aria-hidden="true" size={16} className={cx("shrink-0", open && "rotate-180")} />
        </span>
        <Money amount={tax.amount} />
      </button>
      {open && children}
    </>
  );
}

interface TotalRowProps {
  label: string;
  amount: Amount;
  tone?: "default" | "danger";
  onRemove?: () => void;
  className?: string;
}

// A span, not a div: the folded rows sit inside a button.
function TotalRow({ label, amount, tone = "default", onRemove, className }: TotalRowProps) {
  return (
    <span className={cx("flex items-center justify-between gap-2 text-fg-2", className)}>
      <span className="min-w-0 flex-1 truncate">{label}</span>
      {onRemove && (
        <button
          type="button"
          aria-label={`Remove ${label}`}
          onClick={onRemove}
          className="flex size-tap shrink-0 items-center justify-center rounded-round outline-offset-2 outline-focus hover:bg-raised-high focus-visible:outline-2"
        >
          <XIcon aria-hidden="true" size={16} />
        </button>
      )}
      <Money amount={amount} tone={tone} />
    </span>
  );
}
