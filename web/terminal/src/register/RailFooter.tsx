// The foot of the rail (T04, ADR-432): what the order comes to and what to do
// with it. The total never leaves the screen. Above it, "5 items · incl. GST"
// on one line (OrderTotals folds the rows into it); then Send, with how many
// lines wait for the kitchen in a mustard count, and Pay in ink, 56px, with
// what is owed. Send stays in its place with nothing waiting, shut, so Pay
// never moves under a thumb. Under them, one sentence: why Pay is shut, or that
// a counter sale's payment sends what waits (ADR-383). Save for later is under
// the rail's "..." now: Print (Task 6c) takes the third place in this row.
//
// A waiter's foot (T02) is Save and Send to Kitchen: sending is the one primary
// there, and the bill (T05) is reached from the rail's "...", as Bill and pay.

import { ArrowRightIcon, BookmarkIcon, SendIcon } from "lucide-react";
import type { DiscountResponse, OrderResponse } from "../../../shared/api-types";
import { Button, Money } from "../../../shared/ui";
import { OrderTotals } from "./OrderTotals";
import { amountOwed, payNote } from "./rail-logic";
import type { SendPlan } from "./send-logic";
import { sendLabel } from "./send-logic";

interface RailFooterProps {
  order: OrderResponse | undefined;
  currency: string;
  sendPlan: SendPlan;
  /** Why Pay is disabled; null when it can be taken. */
  chargeBlock: string | null;
  /** "Pay", or what finishes an order already paid. */
  chargeLabel: string;
  onSend: () => void;
  /** The waiter's Save; the till's is "Save for later" under the rail's "..." (ADR-432). */
  onSave: () => void;
  onPay: () => void;
  waiter?: boolean;
  /** Takes an order discount off (ADR-373). */
  onRemoveDiscount?: (discount: DiscountResponse) => void;
}

const foot = "border-t border-line px-4 pb-4 pt-2 short:pb-3 2xl:px-5 2xl:pb-5 2xl:pt-3";
const row = "mt-3 flex gap-tap-gap short:mt-2 2xl:gap-3";
// The waiter's Save gives Send to kitchen the room: its word and icon, its own width, no more.
const save = "shrink-0 px-4 2xl:px-5";

export function RailFooter({ order, currency, sendPlan, chargeBlock, chargeLabel, onSend, onSave, onPay, waiter = false, onRemoveDiscount }: RailFooterProps) {
  const totalsProps = { order, currency, fold: true, ...(onRemoveDiscount ? { onRemoveDiscount } : {}) };
  const live = order?.lines.some((l) => l.status === "active") ?? false;
  const held = order?.status === "held";
  const owed = amountOwed(order?.totals, currency);
  const waiting = live && !held ? sendPlan.waiting : 0;
  const charging = chargeLabel === "Pay";
  const note = payNote(order, waiting, order ? chargeBlock : null);

  if (waiter) {
    return (
      <footer className={foot}>
        <OrderTotals {...totalsProps} />
        <div className={row}>
          <Button size="charge" className={save} disabled={order?.status !== "open"} onClick={onSave}>
            <BookmarkIcon aria-hidden="true" size={17} />
            Save
          </Button>
          <Button variant="primary" size="charge" className="min-w-0 flex-1 px-4 2xl:px-7" disabled={waiting === 0} onClick={onSend}>
            {/* Below xl the words need the icon's room: the rail is 320px at 1024. */}
            <SendIcon aria-hidden="true" size={19} className="hidden shrink-0 xl:block" />
            {live ? sendLabel(sendPlan) : "Send to kitchen"}
          </Button>
        </div>
      </footer>
    );
  }

  return (
    <footer className={foot}>
      <OrderTotals {...totalsProps} />
      <div className={row}>
        <Button
          size="charge"
          className="shrink-0 gap-2 px-4"
          disabled={waiting === 0}
          onClick={onSend}
          aria-label={waiting > 0 ? `Send ${waiting} to the kitchen` : "Nothing to send"}
        >
          <SendIcon aria-hidden="true" size={18} />
          Send
          {waiting > 0 && (
            <span
              aria-hidden="true"
              className="grid h-6 min-w-6 place-items-center rounded-pill bg-highlight px-1.5 text-sm font-bold tabular-nums text-highlight-fg"
            >
              {waiting}
            </span>
          )}
        </Button>
        <Button
          variant="primary"
          size="charge"
          disabled={chargeBlock !== null}
          onClick={onPay}
          aria-describedby={note ? "pay-note" : undefined}
          className="min-w-0 flex-1 px-4 2xl:px-6"
        >
          {chargeLabel}
          {charging && <Money amount={owed} className="text-lg" />}
          <ArrowRightIcon aria-hidden="true" size={20} className="hidden shrink-0 2xl:block" />
        </Button>
      </div>
      {note && (
        <p id="pay-note" className="mt-2 text-sm text-fg-3">
          {note}
        </p>
      )}
    </footer>
  );
}
