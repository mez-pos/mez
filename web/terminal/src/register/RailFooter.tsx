// The foot of the rail (T04, ADR-432): what the order comes to and what to do
// with it. The total never leaves the screen. Above it, "5 items · incl. GST"
// on one line (OrderTotals folds the rows into it); then Print, a square that
// prints the bill before payment (ADR-434), Send, with how many lines wait for
// the kitchen in a mustard count, and Pay in ink, 56px, with what is owed from
// 2xl. Send stays in its place with nothing waiting, shut, so Pay never moves
// under a thumb. Under them, one sentence: why Pay is shut, or that a counter
// sale's payment sends what waits (ADR-383). Save for later is under the
// rail's "..." (ADR-432). A counter sale with nothing to pay has Pay shut and
// its way out in that sentence's place: Remove order, or Close order for a
// staff meal (ADR-532).
//
// A waiter's foot (T02) is Save and Send to Kitchen: sending is the one primary
// there, and the bill (T05) is reached from the rail's "...", as Bill and pay.
//
// Below 900px (a tablet held upright, Task 22b2) the rail is a sheet, and this
// foot is the bar at the screen's foot that never scrolls away: in place of
// the totals, one button with where the order is, its count and what it
// comes to, which opens the sheet; beside it the same buttons, Pay at the far
// end; the sentence under them.

import { ArrowRightIcon, BookmarkIcon, PanelRightOpenIcon, PrinterIcon, SendIcon } from "lucide-react";
import { useId } from "react";
import type { DiscountResponse, OrderResponse } from "../../../shared/api-types";
import { Button, buttonClass, Money } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { OrderTotals } from "./OrderTotals";
import { amountOwed, itemsText, payNote } from "./rail-logic";
import type { SendPlan } from "./send-logic";
import { sendLabel, settlePlan } from "./send-logic";
import { focusButton } from "../../../shared/ui/focus";

interface RailFooterProps {
  order: OrderResponse | undefined;
  currency: string;
  sendPlan: SendPlan;
  /** Why Pay is disabled; null when it can be taken. */
  chargeBlock: string | null;
  /** "Pay", or what finishes an order already paid. */
  chargeLabel: string;
  onSend: () => void;
  /** Prints the bill before payment (ADR-434). */
  onPrint: () => void;
  /** Why the bill cannot be printed, or null. */
  printBlock: string | null;
  /** The waiter's Save; the till's is "Save for later" under the rail's "..." (ADR-432). */
  onSave: () => void;
  onPay: () => void;
  waiter?: boolean;
  /** Takes an order discount off (ADR-373). */
  onRemoveDiscount?: (discount: DiscountResponse) => void;
  /** Below 900px: the foot is the screen's bar, and this is the order it opens. */
  summary?: RailSummary;
  /** A course's name ("Dessert"), for what a counter sale's payment sends with it (ADR-509). */
  courseName?: ((course: number | undefined) => string | null) | undefined;
  /** How a counter sale with nothing to pay ends (ADR-532): its way out, where Pay is shut. */
  end?: { readonly button: string; readonly sentence: string; readonly onEnd: () => void };
}

/** The order the bar stands for, and how to open it (Task 22b2). */
export interface RailSummary {
  /** "#0142", or "" before the order has a number. */
  number: string;
  /** Where it is: "Takeaway", a table's name. */
  title: string;
  /** Whether the sheet is open. */
  open: boolean;
  onOpen: () => void;
}

const foot = "border-t border-line px-4 pb-4 pt-2 short:pb-3 2xl:px-5 2xl:pb-5 2xl:pt-3";
const row = "mt-3 flex gap-tap-gap short:mt-2 2xl:gap-3";
// The bar: one row across the screen's foot, on the rail's ground.
const barFoot = "shrink-0 border-t border-line bg-chrome px-4 py-3";
const barRow = "flex gap-tap-gap";
// The waiter's Save gives Send to kitchen the room: its word and icon, its own width, no more.
const save = "shrink-0 px-4 2xl:px-5";

export function RailFooter(props: RailFooterProps) {
  const {
    order,
    currency,
    sendPlan,
    chargeBlock,
    chargeLabel,
    onSend,
    onPrint,
    printBlock,
    onSave,
    onPay,
    waiter = false,
    onRemoveDiscount,
    summary,
    courseName,
    end,
  } = props;
  const totalsProps = { order, currency, fold: true, ...(onRemoveDiscount ? { onRemoveDiscount } : {}) };
  // The bar and the sheet's own foot can both be in the page: each its own id.
  const noteId = useId();
  // In the bar the order's button stands where the totals stood.
  const head = summary ? <OrderButton summary={summary} order={order} currency={currency} /> : <OrderTotals {...totalsProps} />;
  const live = order?.lines.some((l) => l.status === "active") ?? false;
  const held = order?.status === "held";
  const owed = amountOwed(order?.totals, currency);
  const waiting = live && !held ? sendPlan.waiting : 0;
  const charging = chargeLabel === "Pay";
  // A counter sale's payment sends every line still to go, a later course too (TILL-35, ADR-509).
  const settle = settlePlan(order);
  const laterCourses = settle.held.map((c) => courseName?.(c) ?? `Course ${c}`);
  const note = payNote(order, live && !held ? settle.lines : 0, order ? chargeBlock : null, laterCourses);

  if (waiter) {
    return (
      <footer className={summary ? barFoot : foot}>
        {!summary && head}
        <div className={summary ? barRow : row}>
          {summary && head}
          <Button size="charge" className={save} disabled={order?.status !== "open"} onClick={onSave}>
            <BookmarkIcon aria-hidden="true" size={17} />
            Save
          </Button>
          <Button
            variant="primary"
            size="charge"
            className={summary ? "shrink-0 px-6" : "min-w-0 flex-1 px-4 2xl:px-7"}
            disabled={waiting === 0}
            onClick={onSend}
          >
            {/* Below xl the words need the icon's room: the rail is 320px at 1024. */}
            <SendIcon aria-hidden="true" size={19} className="hidden shrink-0 xl:block" />
            {live ? sendLabel(sendPlan) : "Send to kitchen"}
          </Button>
        </div>
      </footer>
    );
  }

  return (
    <footer className={summary ? barFoot : foot}>
      {!summary && head}
      <div className={summary ? barRow : row}>
        {summary && head}
        {/* The bill before payment (ADR-434): a square, so Send and Pay keep the row at 1024. */}
        <button
          type="button"
          className={cx(buttonClass("secondary", null), "size-charge shrink-0")}
          aria-label="Print the bill"
          title={printBlock ?? "Print the bill"}
          disabled={printBlock !== null}
          onClick={onPrint}
        >
          <PrinterIcon aria-hidden="true" size={20} />
        </button>
        {/* Its padding by class: a size's own would win (cx does not merge), and Pay must keep the room. */}
        <button
          type="button"
          className={cx(buttonClass("secondary", null), "min-h-charge shrink-0 gap-2 px-4 text-lg")}
          disabled={waiting === 0}
          onClick={onSend}
          aria-label={waiting > 0 ? `Send ${waiting} to the kitchen` : "Nothing to send"}
        >
          <SendIcon aria-hidden="true" size={18} className="hidden 2xl:block" />
          Send
          {waiting > 0 && (
            <span
              aria-hidden="true"
              className="grid h-6 min-w-6 place-items-center rounded-pill bg-highlight px-1.5 text-sm font-bold tabular-nums text-highlight-fg"
            >
              {waiting}
            </span>
          )}
        </button>
        <Button
          variant="primary"
          size="charge"
          disabled={chargeBlock !== null}
          onClick={onPay}
          aria-describedby={note ? noteId : undefined}
          // In the bar Pay keeps its own width at the far end: the order's button takes the rest.
          className={summary ? "w-44 shrink-0 px-4" : "min-w-0 flex-1 px-4 2xl:px-6"}
        >
          {chargeLabel}
          {/* Beside Print and Send the amount fits from 2xl; the total is just above it. */}
          {charging && (
            <span className="hidden 2xl:inline">
              <Money amount={owed} className="text-lg" />
            </span>
          )}
          <ArrowRightIcon aria-hidden="true" size={20} className="hidden shrink-0 2xl:block" />
        </Button>
      </div>
      {end ? (
        // Nothing to pay: the sentence says so and offers the way out.
        <div className="mt-2 flex items-center justify-between gap-3">
          <p id={noteId} className="text-sm text-fg-3">
            {end.sentence}
          </p>
          <Button size="tap" className="shrink-0" onClick={end.onEnd}>
            {end.button}
          </Button>
        </div>
      ) : (
        note && (
          <p id={noteId} className="mt-2 text-sm text-fg-3">
            {note}
          </p>
        )
      )}
    </footer>
  );
}

/**
 * The bar's order (Task 22b2): where it is and its count over what it comes
 * to, the one total on the bar. It opens the rail as a sheet.
 */
function OrderButton({ summary, order, currency }: { summary: RailSummary; order: OrderResponse | undefined; currency: string }) {
  const where = [summary.number, summary.title].filter(Boolean).join(" ");
  return (
    <button
      type="button"
      onClick={summary.onOpen}
      aria-haspopup="dialog"
      aria-expanded={summary.open}
      className={cx(
        "flex min-h-charge min-w-0 flex-1 items-center gap-3 rounded-button border border-line bg-raised px-4 text-left hover:bg-raised-high",
        focusButton,
      )}
    >
      <span className="min-w-0 flex-1 leading-tight">
        <span className="sr-only">Open the order: </span>
        <span className="block truncate text-sm text-fg-2">
          {where} · {itemsText(order?.lines)}
        </span>
        <Money amount={amountOwed(order?.totals, currency)} className="block text-xl font-bold" />
      </span>
      <PanelRightOpenIcon aria-hidden="true" size={20} className="shrink-0 text-fg-3" />
    </button>
  );
}
