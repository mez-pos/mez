// A table's own screen with its order (W3, Phase 19 Task 19b, ADR-488): its
// name, where it is in its turn and how late, who is there since when; the
// items course by course; and beside them the food at the pass, the total,
// four equal actions (Print bill, Take payment, Move, Join) and Add to the
// order, the one primary, at the thumb.
//
// Food at the pass is the kitchen's to clear (ADR-180): the card says it, and
// the waiter takes it to the table. Splitting the bill is the pay screen's.
// A note, the guests counted again (ADR-644) and the order's history are in
// the head, as their own small buttons.
// A table seated with nothing on its order says so, with Guests left beside
// it, the till's own (ADR-532): guests who sit and go are a daily thing.

import {
  ArrowLeftRightIcon,
  ClockIcon,
  ConciergeBellIcon,
  GitMergeIcon,
  LogOutIcon,
  PlusIcon,
  PrinterIcon,
  ReceiptTextIcon,
  StickyNoteIcon,
  UsersIcon,
} from "lucide-react";
import { useState } from "react";
import type { LiveFloorResponse, LiveTableResponse } from "../../../shared/api-types";
import { orderNumberText } from "../../../shared/order-number";
import { Button, StatusChip, useToast } from "../../../shared/ui";
import { chipClass } from "../../../shared/ui/StatusChip";
import { tablePaid } from "../../../shared/ui/status";
import { stroke } from "../../../shared/ui/stroke";
import { useClock } from "../../../shared/use-clock";
import { useMenu } from "../../../shared/use-menu";
import { useVenue } from "../../../shared/use-venue";
import { lateOf, type FloorAction } from "../floor/floor-logic";
import { canCountGuests, guestsShut } from "../floor/guests-logic";
import { GuestsSheet } from "../floor/GuestsSheet";
import { useTableOrder } from "../floor/use-table-order";
import { ConfirmSend } from "../register/ConfirmSend";
import { HistorySheet } from "../register/HistorySheet";
import { NoteSheet } from "../register/NoteSheet";
import { failureOf, firedWords, wordsOf } from "../register/order-messages";
import { BuyerRow } from "../register/BuyerRow";
import { BuyerSheet } from "../register/BuyerSheet";
import { OrderTotals } from "../register/OrderTotals";
import { billBlock, courseNamer, serviceLabels } from "../register/rail-logic";
import { passMark, sendPlan } from "../register/send-logic";
import { usePrintBill } from "../register/use-print-bill";
import { useTerminal } from "../shell/terminal-context";
import { chargeBlock, chargeLabel } from "../tender/tender-logic";
import type { MoveMode } from "./move-logic";
import { MoveTable } from "./MoveTable";
import { passText, seatedText } from "./table-logic";
import { TableItems } from "./TableItems";

interface TableDetailOrderProps {
  table: LiveTableResponse;
  /** "Table T4 + T7". */
  title: string;
  orderId: string;
  sendWaits: boolean;
  /** Brings the order to the front on the order screen, off hold if it was held. */
  onAddItems: (held: boolean) => Promise<void>;
  onBill: () => void;
  /** The floor, to move the party or join tables to it. */
  floor: LiveFloorResponse;
  act: (action: FloorAction, idempotencyKey?: string) => Promise<void>;
  /** Reads the floor again. */
  refresh: () => void;
  onMoving: (to: number | null) => void;
  /** Lets the guests go: given while the table is seated, nothing on its order (ADR-532). */
  onGuestsLeft?: () => Promise<void>;
}

export function TableDetailOrder({ table, title, orderId, sendWaits, onAddItems, onBill, floor, act, refresh, onMoving, onGuestsLeft }: TableDetailOrderProps) {
  const { order, loading, error, refetch, send, fire, addNote, printBill, setBuyer, clearBuyer, changeCovers } = useTableOrder(
    orderId,
    passMark(table.at_pass),
  );
  const { ticket } = useTerminal();
  const menu = useMenu();
  const venue = useVenue();
  const toast = useToast();
  const now = useClock(30_000);
  const [sheet, setSheet] = useState<"note" | "history" | "send" | "buyer" | "guests" | MoveMode | null>(null);
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);
  const bill = usePrintBill({ printBill }, (err: unknown) => toast(`Couldn't print the bill: ${wordsOf(err)}`, { tone: "warning" }));

  if (!order) {
    return (
      <div className="flex flex-1 flex-col items-center justify-center gap-4 px-6 text-center">
        <p className="text-base text-fg-muted">{loading ? "Opening the order" : failureOf(error)}</p>
        {!loading && <Button onClick={refetch}>Try again</Button>}
      </div>
    );
  }

  const run = (todo: () => Promise<void>) => {
    setBusy(true);
    setFailure(null);
    todo()
      .catch((err: unknown) => setFailure(wordsOf(err)))
      .finally(() => setBusy(false));
  };
  const timezone = venue?.timezone ?? null;
  const courseName = courseNamer(menu.data?.courses ?? []);
  const held = order.status === "held";
  const plan = sendPlan(order);
  const block = chargeBlock(order, 0);
  // Print waits as the till's does (ADR-434): never a bill short of what is still being added here.
  const billShut = billBlock(order, sendWaits ? 1 : 0, bill.printing);
  const sendShut = held ? "Put aside: Add to the order brings it back to send it." : sendWaits ? "Items rung up on this tablet are still on their way." : null;
  const notes = order.notes.filter((n) => n.scope === "order");
  const late = lateOf(table, now, ticket.open?.late_after_minutes ?? 20);
  const seated = seatedText(order.covers, table.since ?? order.opened_at, timezone);

  return (
    <div className="flex min-h-0 min-w-0 flex-1 flex-col gap-3 px-5 py-4 short:py-3">
      <header className="flex flex-wrap items-center gap-x-3 gap-y-2">
        <h1 className="font-title text-title leading-tight">{title}</h1>
        {held ? (
          // An order put aside to finish later: not the table's turn, its own word.
          <span className={chipClass("neutral")}>
            <span aria-hidden="true" className="size-1.5 shrink-0 rounded-round bg-current" />
            Saved
          </span>
        ) : (
          <StatusChip status={{ kind: "table", status: table.status, paid: tablePaid(table) }} />
        )}
        {late && <span className={chipClass("danger")}>Late · {late}</span>}
        {/* The order's daily number, small beside the table that names it (ADR-426, ADR-431). */}
        {order.number > 0 && <span className="text-sm tabular-nums text-fg-3">{orderNumberText(order.number)}</span>}
        <span className="ml-auto text-base text-fg-2">
          {[seated, order.service === "dine_in" ? null : serviceLabels[order.service]].filter(Boolean).join(" · ")}
        </span>
        <Button onClick={() => setSheet("note")}>
          <StickyNoteIcon aria-hidden="true" size={18} />
          Note
        </Button>
        {canCountGuests(order) && (
          <Button onClick={() => setSheet("guests")}>
            <UsersIcon aria-hidden="true" size={18} />
            Guests
          </Button>
        )}
        <Button onClick={() => setSheet("history")}>
          <ClockIcon aria-hidden="true" size={18} />
          History
        </Button>
      </header>

      <div className="flex min-h-0 flex-1 gap-4">
        <TableItems
          order={order}
          courseName={courseName}
          notes={notes}
          canFire={!held && !busy}
          onFire={(course) => run(() => fire(course).then(() => toast(firedWords(courseName(course), course), { tone: "success" })))}
          toSend={plan.waiting}
          onSend={sendShut || busy ? null : () => setSheet("send")}
          sendShut={sendShut}
        />

        <div className="flex w-rail shrink-0 flex-col gap-3">
          {/* The pass and the totals scroll if they must; the actions below them never do. */}
          <div className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto">
            {table.at_pass && table.at_pass.dishes > 0 && (
              // Good news is green: the one thing here a waiter must act on, food to take to the table.
              <section
                aria-label="At the pass"
                className="flex gap-3 rounded-card border border-chip-success-border bg-chip-success-bg p-4 text-chip-success-fg"
              >
                <ConciergeBellIcon aria-hidden="true" size={22} strokeWidth={stroke.large} className="shrink-0" />
                <div className="leading-tight">
                  <p className="text-base font-semibold">At the pass</p>
                  <p className="mt-1 text-sm">{passText(table.at_pass, timezone)}</p>
                </div>
              </section>
            )}
            <section aria-label="Totals" className="rounded-card border border-line bg-raised p-4 shadow-card">
              <OrderTotals order={order} currency={order.currency} fold />
            </section>
            {/* Who the bill is to (ADR-639): named at the table, before the bill is printed or paid. */}
            {order.lines.some((l) => l.status !== "voided") && <BuyerRow order={order} busy={busy} onBuyer={() => setSheet("buyer")} />}
          </div>

          <div className="flex shrink-0 flex-col gap-2.5">
            {onGuestsLeft && !held ? (
              // Nothing on the order: Print and Take payment are shut, and this is the way out.
              <div className="flex items-center justify-between gap-3">
                <p className="text-sm text-fg-3">Nothing on the order.</p>
                <Button disabled={busy} onClick={() => run(onGuestsLeft)}>
                  <LogOutIcon aria-hidden="true" size={18} className="shrink-0" />
                  Guests left
                </Button>
              </div>
            ) : (
              // Why Print or Take payment is shut, when one is; the bill's reason first.
              order.lines.length > 0 && (billShut ?? block) && <p className="text-sm text-fg-3">{billShut ?? block}</p>
            )}
            {failure && (
              <p role="alert" className="text-base text-danger">
                {failure}
              </p>
            )}
            {/* Four actions, equals; the primary is the order's own. */}
            <div className="grid grid-cols-2 gap-2.5">
              <Button disabled={billShut !== null} onClick={bill.print}>
                <PrinterIcon aria-hidden="true" size={18} className="shrink-0" />
                Print bill
              </Button>
              <Button disabled={block !== null} onClick={onBill}>
                <ReceiptTextIcon aria-hidden="true" size={18} className="shrink-0" />
                {/* A paid order still open is closed, not paid again. */}
                {chargeLabel(order) === "Pay" ? "Take payment" : chargeLabel(order)}
              </Button>
              <Button onClick={() => setSheet("transfer")}>
                <ArrowLeftRightIcon aria-hidden="true" size={18} className="shrink-0" />
                Move
              </Button>
              <Button onClick={() => setSheet("merge")}>
                <GitMergeIcon aria-hidden="true" size={18} className="shrink-0" />
                Join
              </Button>
            </div>
            <Button variant="primary" size="charge" className="w-full" disabled={busy || order.status === "closed"} onClick={() => run(() => onAddItems(held))}>
              <PlusIcon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
              Add to the order
            </Button>
          </div>
        </div>
      </div>

      {sheet === "note" && <NoteSheet onSave={(text) => addNote({ scope: "order", text }).then(() => setSheet(null))} onClose={() => setSheet(null)} />}
      {sheet === "buyer" && <BuyerSheet order={order} onSave={setBuyer} onRemove={clearBuyer} onClose={() => setSheet(null)} />}
      {sheet === "history" && <HistorySheet orderId={order.id} number={order.number} onClose={() => setSheet(null)} />}
      {sheet === "guests" && (
        <GuestsSheet
          party={title}
          covers={order.covers}
          seats={table.seats}
          shut={guestsShut(order)}
          onSave={changeCovers}
          onStale={refetch}
          onClose={() => setSheet(null)}
        />
      )}
      {(sheet === "transfer" || sheet === "merge") && (
        <MoveTable
          floor={floor}
          party={table}
          title={title}
          order={order}
          startIn={sheet}
          act={act}
          refresh={refresh}
          onMoving={onMoving}
          onClose={() => setSheet(null)}
        />
      )}
      {sheet === "send" && (
        <ConfirmSend
          order={order}
          title={title}
          service={serviceLabels[order.service]}
          courseName={(line) => courseName(line.course)}
          onSend={send}
          onClose={() => setSheet(null)}
        />
      )}
    </div>
  );
}
