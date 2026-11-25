// The payment screen's left panel (D07): the way back to the order, where it
// is and how it is served, its lines, what it comes to, what has been paid, and
// the things that can still change the bill: a discount, a note and who it is
// to (ADR-633, 8: the last place a counter sale has before its invoice). The
// totals and the payments are pinned at the foot, as the order rail's are, so
// the balance never scrolls away; the lines scroll above them (ADR-381).
//
// Below 900px wide, a tablet held upright (Phase 19 Task 22b3), it folds into
// a strip above the payment, so the amount and the pad have the width: the
// way back, where the order is, and its count and total on a button that
// opens the lines, the discount and the note, and the totals under it.

import { ArrowLeftIcon, Building2Icon, ChevronDownIcon, FileTextIcon, TagIcon, UsersIcon, UtensilsIcon } from "lucide-react";
import { useId, useState } from "react";
import type { OrderResponse, TenderResponse } from "../../../shared/api-types";
import { buyerRegistration } from "../../../shared/buyer-lines";
import { Button, Money } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { useVenueClock } from "../../../shared/use-venue";
import { ticketName } from "../bills/orders-logic";
import { buyerAccess } from "../register/buyer-logic";
import { OrderTotals } from "../register/OrderTotals";
import { guestsText, itemsText, serviceLabels } from "../register/rail-logic";
import { methodNames } from "./tender-logic";
import { focusButton } from "../../../shared/ui/focus";

interface PaySummaryProps {
  order: OrderResponse;
  /** "Table T4", or how the order is served. */
  title: string;
  busy: boolean;
  /** Null once the bill cannot change: it is paid, or its invoice is issued. */
  onDiscount: (() => void) | null;
  onNote: (() => void) | null;
  /** Opens "Bill to". Never null: on an invoiced bill the sheet says why it takes no buyer. */
  onBuyer: () => void;
  onBack: () => void;
  /** Below 900px: a strip above the payment, not a column beside it. */
  folded?: boolean;
}

export function PaySummary(props: PaySummaryProps) {
  return props.folded ? <SummaryStrip {...props} /> : <SummaryColumn {...props} />;
}

function SummaryColumn({ order, title, busy, onDiscount, onNote, onBuyer, onBack }: PaySummaryProps) {
  const { timezone } = useVenueClock();
  const guests = guestsText(order.covers);

  return (
    <aside aria-label="Order" className="flex w-rail shrink-0 flex-col border-r border-line bg-chrome">
      <header className="px-5 pb-4 pt-5 short:pb-3 short:pt-4">
        <Button disabled={busy} onClick={onBack} className="w-full justify-start">
          <ArrowLeftIcon aria-hidden="true" size={18} />
          Back to order
        </Button>
        <div className="mt-5 flex items-center gap-3 short:mt-3">
          <h1 className="min-w-0 truncate font-title tracking-title text-total leading-tight">{title}</h1>
          {/* An order with no table is headed by how it is served: no need to say it twice. */}
          {title !== serviceLabels[order.service] && (
            <span className="inline-flex min-h-8 shrink-0 items-center gap-1.5 rounded-pill bg-sunken px-3 text-sm font-semibold">
              <UtensilsIcon aria-hidden="true" size={14} />
              {serviceLabels[order.service]}
            </span>
          )}
        </div>
        <p className="mt-2 flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-fg-muted short:mt-1">
          {guests && (
            <span className="inline-flex items-center gap-1.5">
              <UsersIcon aria-hidden="true" size={15} />
              {guests}
            </span>
          )}
          <span>{ticketName(order, timezone)}</span>
        </p>
      </header>

      <div className="min-h-0 flex-1 overflow-y-auto px-5 pb-4 short:pb-3">
        <Lines order={order} />
        <Changes order={order} busy={busy} onDiscount={onDiscount} onNote={onNote} onBuyer={onBuyer} />
      </div>

      <footer className="shrink-0 border-t border-line px-5 pb-4 pt-3 short:pb-3">
        <Totals order={order} />
      </footer>
    </aside>
  );
}

/** Upright (Task 22b3): one row above the payment, the order behind its button. */
function SummaryStrip({ order, title, busy, onDiscount, onNote, onBuyer, onBack }: PaySummaryProps) {
  const { timezone } = useVenueClock();
  const [open, setOpen] = useState(false);
  const bodyId = useId();
  const about = [title !== serviceLabels[order.service] ? serviceLabels[order.service] : null, guestsText(order.covers), ticketName(order, timezone)]
    .filter(Boolean)
    .join(" · ");

  return (
    <section aria-label="Order" className="shrink-0 border-b border-line bg-chrome px-4 py-3">
      <div className="flex items-center gap-3">
        <Button disabled={busy} onClick={onBack} className="shrink-0">
          <ArrowLeftIcon aria-hidden="true" size={18} />
          Back to order
        </Button>
        <div className="min-w-0 flex-1 leading-tight">
          <h1 className="truncate text-xl font-semibold">{title}</h1>
          <p className="truncate text-sm text-fg-muted">{about}</p>
        </div>
        <button
          type="button"
          aria-expanded={open}
          aria-controls={bodyId}
          onClick={() => setOpen((o) => !o)}
          className={cx(
            "flex min-h-tap shrink-0 items-center gap-2 rounded-button border border-line bg-raised px-4 text-base hover:bg-raised-high",
            focusButton,
          )}
        >
          {/* Heard as "Order: 2 items, ₹200.00": what it opens, then what it says. */}
          <span className="sr-only">Order: </span>
          <span className="text-fg-2">
            {itemsText(order.lines)} <span aria-hidden="true">·</span>
          </span>
          <Money amount={order.totals.total} className="font-semibold" />
          <ChevronDownIcon aria-hidden="true" size={18} className={cx("text-fg-3 transition-transform", open && "rotate-180")} />
        </button>
      </div>
      {open && (
        // Under the strip, never over the pad: it scrolls on its own past 40% of the screen.
        <div id={bodyId} className="mt-3 max-h-[40dvh] overflow-y-auto">
          <Lines order={order} />
          <Changes order={order} busy={busy} onDiscount={onDiscount} onNote={onNote} onBuyer={onBuyer} />
          <div className="mt-3 border-t border-line pt-3">
            <Totals order={order} />
          </div>
        </div>
      )}
    </section>
  );
}

function Lines({ order }: { order: OrderResponse }) {
  return (
    <ol aria-label="Items">
      {order.lines
        .filter((l) => l.status !== "voided")
        .map((line) => (
          <li key={line.id} className="flex items-start gap-3 border-b border-line-soft py-3">
            <span className="min-w-0 flex-1">
              <span className="block text-base font-bold">{line.name}</span>
              {line.modifiers && line.modifiers.length > 0 && (
                <span className="block text-sm text-fg-muted">{line.modifiers.map((m) => m.name).join(", ")}</span>
              )}
              {line.status === "comped" && <span className="block text-sm text-fg-muted">Comped</span>}
            </span>
            <span className="text-base tabular-nums text-fg-2">×{line.qty}</span>
            <Money amount={line.gross} className={cx("min-w-18 font-semibold", line.status === "active" ? "text-fg-heading" : "text-fg-muted")} />
          </li>
        ))}
    </ol>
  );
}

/** What can still change the bill, and who it is to. */
function Changes({ order, busy, onDiscount, onNote, onBuyer }: Pick<PaySummaryProps, "order" | "busy" | "onDiscount" | "onNote" | "onBuyer">) {
  return (
    <div className="mt-5 grid gap-2.5 short:mt-3">
      {onDiscount && (
        <Button disabled={busy} onClick={onDiscount} className="w-full justify-start">
          <TagIcon aria-hidden="true" size={17} />
          Add discount
        </Button>
      )}
      {onNote && (
        <button
          type="button"
          disabled={busy}
          onClick={onNote}
          className={cx(
            "flex min-h-tap w-full items-center gap-2.5 rounded-pill bg-raised-high px-5 text-left text-base text-fg-muted hover:bg-sunken disabled:opacity-40",
            focusButton,
          )}
        >
          <FileTextIcon aria-hidden="true" size={17} />
          Add order note
        </button>
      )}
      <BuyerRow order={order} busy={busy} onBuyer={onBuyer} />
    </div>
  );
}

/**
 * Who the bill is to: the way to name a buyer, and once one is named, who,
 * with the number under the order's word for it. Both open "Bill to".
 */
function BuyerRow({ order, busy, onBuyer }: Pick<PaySummaryProps, "order" | "busy" | "onBuyer">) {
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
      // Heard as what it does, then who: the row's words in reading order would say "Billed to Change Acme".
      aria-label={`${edits ? "Change who the bill is to" : "Who the bill is to"}: ${buyer.name}${number ? `, ${number}` : ""}`}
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
        <span className="block text-base font-semibold wrap-break-word">{buyer.name}</span>
        {number && <span className="block text-sm text-fg-2">{number}</span>}
      </span>
    </button>
  );
}

/** What the bill comes to, and what has been paid of it. */
function Totals({ order }: { order: OrderResponse }) {
  const payments = order.tenders.filter((t) => t.status !== "voided");
  return (
    <>
      <OrderTotals order={order} currency={order.currency} />
      {payments.length > 0 && (
        // A bill split many ways scrolls its payments here rather than push the lines off.
        <ol aria-label="Payments taken" className="mt-3 max-h-40 overflow-y-auto border-t border-line pt-2">
          {payments.map((t) => (
            <PaymentRow key={t.id} tender={t} />
          ))}
        </ol>
      )}
    </>
  );
}

function PaymentRow({ tender }: { tender: TenderResponse }) {
  return (
    <li className="py-1.5">
      <div className="flex justify-between gap-3 text-sm text-fg-muted">
        <span className="min-w-0 truncate">
          Paid · {methodNames[tender.method]}
          {tender.reference && <span> · {tender.reference}</span>}
        </span>
        <Money amount={tender.amount} />
      </div>
      {tender.tip.minor > 0 && (
        <div className="flex justify-between text-sm text-fg-muted">
          <span>Tip, apart from the bill</span>
          <Money amount={tender.tip} />
        </div>
      )}
    </li>
  );
}
