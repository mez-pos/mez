// The order at the table picked (T12, Phase 19 Task 11b, ADR-441). Under the
// table's name, three figures: how long the party has sat, the bill, and the
// kitchen. Then each line with where it stands with the kitchen (Ready,
// Preparing, Not sent, Waits for Mains, Served), so "where is our food?" has
// an answer, and its notes under it; the order's own notes after the lines.
// At the foot one primary, the one the table's state calls for (Add to this
// order while the party eats, Pay once it is paying, or finishing an order
// paid and still open), and under it Send, Bill, Pay or Add, Move, Join and
// Fire. Order history, Guests, Part tables and Guests left are beside the name. The
// lines are read here and changed on the order screen, which is where Add
// goes.

import {
  ArrowRightIcon,
  ArrowRightLeftIcon,
  FlameIcon,
  LinkIcon,
  PlusIcon,
  PrinterIcon,
  ReceiptIcon,
  SendIcon,
  StickyNoteIcon,
  type LucideIcon,
} from "lucide-react";
import { useState, type ReactNode } from "react";
import type { LineResponse, LiveTableResponse, OrderResponse } from "../../../shared/api-types";
import { Button, Money, StatusChip, useToast } from "../../../shared/ui";
import { buttonClass } from "../../../shared/ui/Button";
import { cx } from "../../../shared/ui/cx";
import { useMenu } from "../../../shared/use-menu";
import { HistorySheet } from "../register/HistorySheet";
import { failureOf, firedWords, wordsOf } from "../register/order-messages";
import { billBlock, courseNamer } from "../register/rail-logic";
import { heldBack, passMark, sendPlan } from "../register/send-logic";
import { usePrintBill } from "../register/use-print-bill";
import { chargeBlock, chargeLabel } from "../tender/tender-logic";
import { canCountGuests, guestsShut } from "./guests-logic";
import { GuestsSheet } from "./GuestsSheet";
import { PanelFigures, PanelHead } from "./PanelHead";
import { billFigure, kitchenFigure, kitchenState, panelPrimary, seatedFigure, type KitchenState, type KitchenTone } from "./panel-logic";
import { TableActions } from "./TableActions";
import { useTableOrder } from "./use-table-order";

export type PartyMode = "move" | "join" | "part";

interface TableOrderViewProps {
  table: LiveTableResponse;
  orderId: string;
  /** The panel's head: the table's name, one line under it, and the way to close the panel. */
  head: { readonly title: string; readonly subline: string; readonly onClose: () => void };
  now: number;
  /** Minutes after which a party is late; 0 for never. */
  lateAfter: number;
  /** The way back to the table's other orders, when it has several. */
  allOrders?: ReactNode;
  /** Brings the order to the front on the order screen, off hold if it was held. */
  onAddItems: (orderId: string, held: boolean) => Promise<void>;
  onSettle: (orderId: string) => void;
  onMode: (kind: PartyMode) => void;
  /** Lets go guests who ordered nothing. */
  onRelease: () => Promise<void>;
  /**
   * Items rung up on this till are still on their way to this order: a Send
   * from here would overtake them, and the kitchen would miss them.
   */
  sendWaits: boolean;
}

export function TableOrderView({ table, orderId, head, now, lateAfter, allOrders, onAddItems, onSettle, onMode, onRelease, sendWaits }: TableOrderViewProps) {
  const { order, loading, error, refetch, send, fire, printBill, changeCovers } = useTableOrder(orderId, passMark(table.at_pass));
  const menu = useMenu();
  const toast = useToast();
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);
  const [historyOpen, setHistoryOpen] = useState(false);
  const [guestsOpen, setGuestsOpen] = useState(false);
  const bill = usePrintBill({ printBill }, (err: unknown) => toast(`Couldn't print the bill: ${wordsOf(err)}`, { tone: "warning" }));
  const courseName = courseNamer(menu.data?.courses ?? []);

  if (!order) {
    return (
      <>
        <PanelHead {...head} table={table}>
          {allOrders}
        </PanelHead>
        <div className="flex flex-1 flex-col items-center justify-center gap-4 px-6 text-center">
          <p className="text-base text-fg-3">{loading ? "Opening the order" : failureOf(error)}</p>
          {!loading && <Button onClick={refetch}>Try again</Button>}
        </div>
      </>
    );
  }

  const run = (act: () => Promise<void>) => {
    setBusy(true);
    setFailure(null);
    act()
      .catch((err: unknown) => setFailure(wordsOf(err)))
      .finally(() => setBusy(false));
  };
  const plan = sendPlan(order);
  const held = order.status === "held";
  const waits = heldBack(order);
  const block = chargeBlock(order, 0);
  const billShut = billBlock(order, sendWaits ? 1 : 0, bill.printing);
  const primary = panelPrimary(order);
  const live = order.lines.some((l) => l.status === "active");
  const owed = billFigure(order);
  const next = !held && plan.next ? plan.next.course : null;
  const add = () => run(() => onAddItems(order.id, held));
  const settle = () => onSettle(order.id);

  return (
    <>
      <PanelHead
        {...head}
        table={table}
        more={
          <TableActions
            joined={(order.joined?.length ?? 0) > 0}
            canRelease={table.status === "seated"}
            canCount={canCountGuests(order)}
            disabled={busy}
            onPart={() => onMode("part")}
            onHistory={() => setHistoryOpen(true)}
            onGuests={() => setGuestsOpen(true)}
            onRelease={() => run(onRelease)}
          />
        }
      >
        {allOrders}
        <PanelFigures
          figures={[
            seatedFigure(table, now, lateAfter),
            { label: owed.label, value: <Money amount={owed.amount} />, tone: owed.tone },
            kitchenFigure(order, waits),
          ]}
        />
      </PanelHead>

      <div className="min-h-0 flex-1 overflow-y-auto px-5 py-2">
        {held && (
          <p role="status" className="my-2 flex items-center gap-2 text-sm text-fg-2">
            <StatusChip status={{ kind: "order", status: "held" }} /> Saved. Add to this order brings it back.
          </p>
        )}
        <Lines order={order} waits={waits} courseName={courseName} />
      </div>

      <footer className="border-t border-line px-4 pb-4 pt-3 short:pb-3 short:pt-2 2xl:px-5">
        {failure && (
          <p role="alert" className="mb-2 text-base text-danger">
            {failure}
          </p>
        )}
        {primary === "add" ? (
          <Button variant="primary" size="charge" className="w-full" disabled={busy || order.status === "closed"} onClick={add}>
            <PlusIcon aria-hidden="true" size={19} />
            Add to this order
          </Button>
        ) : (
          <Button
            variant="primary"
            size="charge"
            className="w-full"
            disabled={busy || block !== null}
            aria-describedby={block ? "settle-block" : undefined}
            onClick={settle}
          >
            {primary === "finish" ? chargeLabel(order) : "Pay"}
            {primary === "pay" && <Money amount={order.totals.balance_due} />}
            <ArrowRightIcon aria-hidden="true" size={19} className="shrink-0" />
          </Button>
        )}
        <div className="mt-2 grid grid-cols-3 gap-2">
          <GridButton icon={SendIcon} disabled={busy || held || sendWaits || plan.waiting === 0} onClick={() => run(send)}>
            {/* An order with nothing on it has sent nothing: Send, shut, never "Sent" (TBS-10). */}
            {plan.waiting > 0 ? `Send ${plan.waiting}` : live ? "Sent" : "Send"}
          </GridButton>
          <GridButton icon={PrinterIcon} disabled={busy || billShut !== null} onClick={bill.print}>
            Bill
          </GridButton>
          {primary === "add" ? (
            <GridButton icon={ReceiptIcon} disabled={busy || block !== null} describedBy={block ? "settle-block" : undefined} onClick={settle}>
              Pay
            </GridButton>
          ) : (
            <GridButton icon={PlusIcon} disabled={busy || order.status === "closed"} onClick={add}>
              Add
            </GridButton>
          )}
          <GridButton icon={ArrowRightLeftIcon} disabled={busy} onClick={() => onMode("move")}>
            Move
          </GridButton>
          <GridButton icon={LinkIcon} disabled={busy} onClick={() => onMode("join")}>
            Join
          </GridButton>
          {next !== null && (
            <GridButton
              icon={FlameIcon}
              disabled={busy}
              onClick={() => run(() => fire(next).then(() => toast(firedWords(courseName(next), next), { tone: "success" })))}
            >
              Fire {courseName(next) ?? `course ${next}`}
            </GridButton>
          )}
        </div>
        {/* Why Pay is shut, once there is something to pay: held, items still on their way, money owed back. */}
        {block && live && (
          <p id="settle-block" className="mt-2 text-sm text-fg-3">
            {block}
          </p>
        )}
      </footer>

      {historyOpen && <HistorySheet orderId={order.id} number={order.number} onClose={() => setHistoryOpen(false)} />}
      {guestsOpen && (
        <GuestsSheet
          party={head.title}
          covers={order.covers}
          seats={table.seats}
          shut={guestsShut(order)}
          onSave={changeCovers}
          onStale={refetch}
          onClose={() => setGuestsOpen(false)}
        />
      )}
    </>
  );
}

/**
 * One of the foot's buttons: 48px, its icon from 1536px, where the panel has
 * room for it. A long word ("Fire Dessert") takes two lines rather than an
 * ellipsis.
 */
interface GridButtonProps {
  icon: LucideIcon;
  disabled: boolean;
  /** The words saying why it is shut, when they are under the grid. */
  describedBy?: string | undefined;
  onClick: () => void;
  children: ReactNode;
}

function GridButton({ icon: Icon, disabled, describedBy, onClick, children }: GridButtonProps) {
  return (
    <button
      type="button"
      disabled={disabled}
      aria-describedby={describedBy}
      onClick={onClick}
      className={cx(buttonClass("secondary", null), "min-h-tap min-w-0 gap-1.5 px-2 py-1 text-base")}
    >
      <Icon aria-hidden="true" size={16} className="hidden shrink-0 2xl:block" />
      <span className="line-clamp-2 whitespace-normal text-center leading-tight">{children}</span>
    </button>
  );
}

const modifierText = (line: LineResponse): string => (line.modifiers ?? []).map((m) => m.name).join(" · ");

interface LinesProps {
  order: OrderResponse;
  /** The lines held back for a course still to be fired. */
  waits: ReadonlySet<number>;
  courseName: (course: number | undefined) => string | null;
}

function Lines({ order, waits, courseName }: LinesProps) {
  const orderNotes = order.notes.filter((n) => n.scope !== "line");
  return (
    <>
      {order.lines.length === 0 && (
        <div className="py-12 text-center">
          <p className="text-lg font-semibold text-fg-2">No items yet</p>
          <p className="mt-1 text-sm text-fg-3">Add to this order to start it.</p>
        </div>
      )}
      <ol>
        {order.lines.map((line) => {
          const voided = line.status === "voided";
          const choices = modifierText(line);
          const notes = order.notes.filter((n) => n.scope === "line" && n.line_id === line.id);
          const state = kitchenState(line, order, waits, courseName);
          return (
            <li key={line.id} className="flex items-start gap-3 border-b border-line-soft py-2.5 last:border-b-0">
              <span className="w-7 shrink-0 text-base font-semibold tabular-nums">{line.qty}×</span>
              <span className="min-w-0 flex-1">
                <span className={cx("block text-base font-semibold", voided && "text-fg-3 line-through")}>{line.name}</span>
                {choices && <span className={cx("block text-sm text-fg-2", voided && "line-through")}>{choices}</span>}
                {notes.map((n) => (
                  <span key={n.seq} className="block text-sm text-fg-2">
                    Note: {n.text}
                  </span>
                ))}
              </span>
              {/* A comped dish is still made: its kitchen word and its Comped chip, one over the other. */}
              {(state || line.status !== "active") && (
                <span className="flex shrink-0 flex-col items-end gap-1">
                  {state && <KitchenChip state={state} />}
                  {line.status !== "active" && <StatusChip status={{ kind: "line", status: line.status }} />}
                </span>
              )}
            </li>
          );
        })}
      </ol>
      {orderNotes.length > 0 && (
        <section aria-label="Notes for the order" className="my-2 rounded-card bg-highlight-tint px-3 py-2">
          {orderNotes.map((n) => (
            <p key={n.seq} className="flex items-start gap-2 text-sm text-fg">
              <StickyNoteIcon aria-hidden="true" size={15} className="mt-0.5 shrink-0" />
              {n.text}
            </p>
          ))}
        </section>
      )}
    </>
  );
}

const kitchenTones: Readonly<Record<KitchenTone, string>> = {
  ready: "border-chip-success-border bg-chip-success-bg text-chip-success-fg",
  preparing: "border-chip-info-border bg-chip-info-bg text-chip-info-fg",
  waiting: "border-chip-warning-border bg-chip-warning-bg text-chip-warning-fg",
  held: "border-chip-neutral-border bg-chip-neutral-bg text-chip-neutral-fg",
  served: "border-chip-neutral-border bg-chip-neutral-bg text-chip-neutral-fg",
};

/** Where a line stands with the kitchen: a colour and a word, drawn as a chip is (tokens.md). */
function KitchenChip({ state }: { state: KitchenState }) {
  return (
    <span
      className={cx(
        "inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-tight border px-2 py-1 text-meta font-semibold uppercase",
        kitchenTones[state.tone],
      )}
    >
      <span aria-hidden="true" className="size-1.5 shrink-0 rounded-round bg-current" />
      {state.word}
    </span>
  );
}
