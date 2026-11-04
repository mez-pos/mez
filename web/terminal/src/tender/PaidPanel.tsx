// The panel a paid bill ends on (T11, Phase 19 Task 9b, ADR-438): that it is
// paid and how much, the daily number to call ("#0142", the largest thing
// after the amount), how it was paid and the change still to hand back, the
// invoice's number, the receipt choice (No receipt, Print, and the e-bill
// where the venue's reach a guest's phone, ADR-462), and Next order, which starts the next
// by itself after the venue's seconds ("Next order in 8 s") unless anything
// is tapped. The slip is beside it (InvoicePanel). A counter sale is closed
// already, by the payment that settled it (ADR-383); a table's ticket is
// closed by Next order. A table's lines the kitchen has not seen are a
// warning here, with Send now (TILL-1), and hold the countdown. No serif, no
// script, no slogan: a working screen carries no decoration (ADR-425).

import { ArrowRightIcon, CheckIcon, PrinterIcon, QrCodeIcon } from "lucide-react";
import { useEffect, useState, type ReactNode } from "react";
import type { Money as Amount, InvoiceResponse, OrderResponse } from "../../../shared/api-types";
import { orderNumberText } from "../../../shared/order-number";
import { Button, Money } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { countdownRuns, receiptChoice, secondsLeft } from "./paid-logic";
import { methodNames } from "./tender-logic";
import { UnsentNote } from "./UnsentNote";

interface PaidPanelProps {
  order: OrderResponse;
  /** The invoice the payment issued, once it has. */
  invoice: InvoiceResponse | undefined;
  /** Cash still to hand back from the last payment, if any. */
  change: Amount | null;
  busy: boolean;
  /** Why Next order failed, or what it waits for. */
  message: { text: string; tone: "hint" | "error" } | null;
  /** Prints the original receipt when the venue prints only on asking. */
  onPrintReceipt: () => void;
  /** Prints a copy of a receipt already printed, with a manager's approval. */
  onPrintCopy: () => void;
  /** Shows the e-bill's QR for the guest's phone; null where it is not offered (ADR-462). */
  onSendEBill: (() => void) | null;
  /** Lines the kitchen has not seen, with Send now; null when there are none. */
  unsent: { words: string; onSend: () => void; busy: boolean } | null;
  /** The venue's "Next order" seconds; 0 is off. */
  nextOrderSeconds: number;
  /** Something on the paid screen was tapped: the countdown stops. */
  stopped: boolean;
  onStop: () => void;
  onNewOrder: () => void;
}

export function PaidPanel(props: PaidPanelProps) {
  const { order, invoice, change, busy, message, onPrintReceipt, onPrintCopy, onSendEBill, unsent, nextOrderSeconds, stopped, onStop, onNewOrder } = props;
  const tenders = order.tenders.filter((t) => t.status !== "voided");
  const methods = [...new Set(tenders.map((t) => methodNames[t.method]))].join(" + ");
  const cashIn = tenders.filter((t) => t.method === "cash").reduce((sum, t) => sum + t.amount.minor, 0);
  const money = (minor: number): Amount => ({ minor, currency: order.currency });
  const receipt = receiptChoice(invoice);
  const left = useNextOrder(
    countdownRuns({
      seconds: nextOrderSeconds,
      invoiced: order.invoiced,
      busy,
      failed: message?.tone === "error",
      unsent: unsent !== null,
      stopped,
    }),
    nextOrderSeconds,
    onNewOrder,
  );

  return (
    <aside aria-label="Payment complete" className="flex w-rail shrink-0 flex-col overflow-y-auto border-l border-line bg-sunken px-5 py-5 short:py-4 2xl:px-6">
      <div aria-live="polite">
        <p className="flex items-center gap-2 text-base font-semibold text-success">
          <CheckIcon aria-hidden="true" size={18} />
          Paid{methods && ` · ${methods}`}
        </p>
        <Money amount={order.totals.net_paid} variant="display" className="mt-1 block leading-tight" />
        {order.number > 0 && (
          // The number the guest is called by: the largest thing after the amount.
          <p className="mt-3 flex items-baseline gap-3 short:mt-2">
            <span className="text-sm text-fg-muted">Call</span>
            <span className="text-number font-bold tabular-nums text-fg">{orderNumberText(order.number)}</span>
          </p>
        )}
      </div>

      <dl className="mt-4 grid gap-1.5 border-t border-line pt-3 text-base short:mt-3">
        {cashIn > 0 && (
          // What cash paid of the bill: the server keeps that, not the notes handed over.
          <Row label="Cash">
            <Money amount={money(cashIn)} />
          </Row>
        )}
        {change && change.minor > 0 && (
          <Row label="Change" strong>
            <Money amount={change} className="text-xl font-semibold text-success" />
          </Row>
        )}
        {order.totals.tips.minor > 0 && (
          <Row label="Tips, apart from the bill">
            <Money amount={order.totals.tips} />
          </Row>
        )}
        {invoice && (
          <Row label="Invoice">
            <span className="tabular-nums">{invoice.invoice_no}</span>
          </Row>
        )}
      </dl>

      <div className="mt-4 grid gap-2.5 short:mt-3">
        {unsent && <UnsentNote words={unsent.words} onSend={unsent.onSend} busy={busy || unsent.busy} />}
        {receipt === "ask" && (
          // The venue prints only on asking: No receipt is the default, chosen; Print prints the original, once.
          <div role="group" aria-label="Receipt" className="grid grid-cols-2 gap-1 rounded-pill bg-raised p-1">
            <span
              aria-current="true"
              className="flex min-h-tap items-center justify-center rounded-pill bg-accent-tint text-base font-semibold text-accent-text"
            >
              No receipt
            </span>
            <button
              type="button"
              disabled={busy}
              onClick={onPrintReceipt}
              className="flex min-h-tap items-center justify-center gap-2 rounded-pill text-base text-fg-2 outline-offset-2 outline-focus hover:bg-raised-high focus-visible:outline-2 disabled:opacity-40"
            >
              <PrinterIcon aria-hidden="true" size={18} />
              Print
            </button>
          </div>
        )}
        {receipt === "printed" && (
          <Button disabled={busy} onClick={onPrintCopy}>
            <PrinterIcon aria-hidden="true" size={18} />
            Print a copy
          </Button>
        )}
        {/* An action beside the receipt, not a third kind of it (ADR-462). */}
        {onSendEBill && (
          <Button disabled={busy} onClick={onSendEBill}>
            <QrCodeIcon aria-hidden="true" size={18} />
            Send the e-bill
          </Button>
        )}
        <Button variant="primary" size="charge" disabled={busy || !order.invoiced} onClick={onNewOrder} aria-describedby={message ? "paid-message" : undefined}>
          {busy ? "Closing" : "Next order"}
          <ArrowRightIcon aria-hidden="true" size={19} />
        </Button>
        {left !== null && (
          <p className="flex items-center justify-between gap-3 text-sm text-fg-2">
            {/* Said once to a screen reader, not every second. */}
            <span>
              <span aria-hidden="true">Next order in {left} s</span>
              <span className="sr-only">The next order starts by itself in {nextOrderSeconds} seconds.</span>
            </span>
            <button
              type="button"
              onClick={onStop}
              className="min-h-tap rounded-button px-3 font-semibold text-fg outline-offset-2 outline-focus hover:bg-raised-high focus-visible:outline-2"
            >
              Stay
            </button>
          </p>
        )}
        {message && (
          <p
            id="paid-message"
            role={message.tone === "error" ? "alert" : undefined}
            className={message.tone === "error" ? "text-sm text-danger" : "text-sm text-fg-muted"}
          >
            {message.text}
          </p>
        )}
      </div>
    </aside>
  );
}

function Row({ label, strong = false, children }: { label: string; strong?: boolean; children: ReactNode }) {
  return (
    <div className="flex items-baseline justify-between gap-4">
      <dt className={cx("text-fg-2", strong && "font-semibold text-fg")}>{label}</dt>
      <dd>{children}</dd>
    </div>
  );
}

/**
 * The seconds left before the next order starts by itself, or null when it
 * does not count down. Starts afresh each time it begins to run.
 */
function useNextOrder(runs: boolean, seconds: number, onDone: () => void): number | null {
  // Set only from the timers, never in the effect's body: the run's start and the latest tick.
  const [tick, setTick] = useState<{ start: number; now: number } | null>(null);
  useEffect(() => {
    if (!runs) return;
    const start = Date.now();
    const update = () => setTick({ start, now: Date.now() });
    const first = window.setTimeout(update, 0);
    const every = window.setInterval(update, 250);
    const done = window.setTimeout(onDone, seconds * 1000);
    return () => {
      window.clearTimeout(first);
      window.clearInterval(every);
      window.clearTimeout(done);
    };
    // onDone changes each render; the countdown is keyed on whether it runs and for how long.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [runs, seconds]);
  if (!runs) return null;
  return tick ? secondsLeft(tick.start, tick.now, seconds) : seconds;
}
