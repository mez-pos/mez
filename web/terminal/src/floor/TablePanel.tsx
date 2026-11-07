// The panel of the tables screen (T12, Phase 19 Task 11b, ADR-441; the `rail`
// width): the table picked, and what can be done with it. Its head says the
// table, its state and who is there since when. A free table seats a party,
// one to clear is cleared, one with an order shows it (TableOrderView), and
// one with several asks which. With no table picked it says so: nothing here
// acts on a table nobody chose.
//
// Below xl the floor needs the whole width (ADR-381): the panel is drawn only
// once a table is picked, over the floor's right edge, with a way to close it,
// and it steps aside while a move or a join wants taps on the tiles. Upright
// (below 900px, Task 22b4) it lies under the floor across the width, over
// none of it: the table picked and the rest of the list in view together.

import { ArmchairIcon, ArrowRightIcon, ChevronLeftIcon } from "lucide-react";
import { useState, type ReactNode } from "react";
import type { LiveTableResponse, TicketSummary } from "../../../shared/api-types";
import { Button, EmptyState, Money, Qty } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { useVenue } from "../../../shared/use-venue";
import { orderNumberText } from "../../../shared/order-number";
import { wordsOf } from "../register/order-messages";
import { elapsed } from "../register/ticket-time";
import { panelFor, startingCovers } from "./floor-logic";
import { PanelHead } from "./PanelHead";
import { panelSubline } from "./panel-logic";
import { TableOrderView, type PartyMode } from "./TableOrderView";

export interface TablePanelProps {
  table: LiveTableResponse | null;
  /** "Table T4 + T7": the party's tables, named. */
  title: string;
  now: number;
  /** Minutes after which an open order is late; 0 for never. */
  lateAfter: number;
  /** The venue's open orders, to describe a table's when it has several. */
  tickets: readonly TicketSummary[];
  /** Seats a party. With `thenOrder` it goes on to the menu, the order in front. */
  onSeat: (table: LiveTableResponse, covers: number, thenOrder: boolean) => Promise<void>;
  onClear: (table: LiveTableResponse) => Promise<void>;
  onRelease: (table: LiveTableResponse) => Promise<void>;
  onAddItems: (orderId: string, held: boolean) => Promise<void>;
  onSettle: (orderId: string) => void;
  onMode: (kind: PartyMode) => void;
  /** Whether the order still has items on their way to the server from this till. */
  sendWaits: (orderId: string) => boolean;
  /** Lets go of the table picked: below xl, that uncovers the floor. */
  onClose: () => void;
  /** A move or a join is on: below xl the panel is not drawn, so every tile can be tapped. */
  stepAside: boolean;
}

export function TablePanel(props: TablePanelProps) {
  return (
    <aside
      aria-label="Table"
      className={cx(
        "flex w-rail shrink-0 flex-col border-l border-line bg-chrome",
        "max-xl:absolute max-xl:inset-y-0 max-xl:right-0 max-xl:z-20 max-xl:shadow-modal",
        // Custom variants are written after the breakpoints, so these win over max-xl's (ADR-382).
        "upright:static upright:z-auto upright:w-full upright:basis-[55%] upright:border-l-0 upright:border-t upright:shadow-none",
        (!props.table || props.stepAside) && "max-xl:hidden",
      )}
    >
      {props.table ? (
        // Keyed by the table: the guests counted and the order picked are its own.
        <Picked key={props.table.id} {...props} table={props.table} />
      ) : (
        <EmptyState icon={<ArmchairIcon />} line="Pick a table to see its order." className="m-auto" />
      )}
    </aside>
  );
}

function Picked({
  table: t,
  title,
  now,
  lateAfter,
  tickets,
  onSeat,
  onClear,
  onRelease,
  onAddItems,
  onSettle,
  onMode,
  sendWaits,
  onClose,
}: TablePanelProps & { table: LiveTableResponse }) {
  const [pickedOrder, setPickedOrder] = useState<string | null>(null);
  const [covers, setCovers] = useState(() => startingCovers(t.seats));
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);
  const timezone = useVenue()?.timezone ?? null;
  const view = panelFor(t, pickedOrder);
  const head = { title, subline: panelSubline(t, timezone), onClose };

  const run = (act: () => Promise<void>) => {
    setBusy(true);
    setFailure(null);
    act()
      .catch((err: unknown) => setFailure(wordsOf(err)))
      .finally(() => setBusy(false));
  };

  if (view.kind === "order") {
    return (
      <TableOrderView
        key={view.orderId}
        table={t}
        orderId={view.orderId}
        head={head}
        now={now}
        lateAfter={lateAfter}
        allOrders={
          t.orders.length > 1 && (
            <button
              type="button"
              onClick={() => setPickedOrder(null)}
              className={cx(
                "mt-1 inline-flex min-h-tap items-center gap-1.5 rounded-button text-base font-semibold text-accent-text hover:underline",
                focusButton,
              )}
            >
              <ChevronLeftIcon aria-hidden="true" size={16} />
              All {t.orders.length} orders at this table
            </button>
          )
        }
        onAddItems={onAddItems}
        onSettle={onSettle}
        onMode={onMode}
        onRelease={() => onRelease(t)}
        sendWaits={sendWaits(view.orderId)}
      />
    );
  }

  return (
    <>
      <PanelHead {...head} table={t} />

      {view.kind === "seat" && (
        <Body
          failure={failure}
          footer={
            // Seat and order is the primary, as on the waiter's tablet; a host
            // who seats and leaves the order for later has the other (TBS-19).
            <div className="flex flex-col gap-2">
              <Button variant="primary" size="charge" className="w-full" disabled={busy} onClick={() => run(() => onSeat(t, covers, true))}>
                {busy ? "Seating" : "Seat and order"}
                <ArrowRightIcon aria-hidden="true" size={17} />
              </Button>
              <Button className="w-full" disabled={busy} onClick={() => run(() => onSeat(t, covers, false))}>
                {`Seat ${covers} ${covers === 1 ? "guest" : "guests"}`}
              </Button>
            </div>
          }
        >
          <p className="text-base text-fg-2">This table is free.</p>
          <div className="mt-4 flex items-center justify-between gap-4">
            <span className="text-base font-semibold">Guests</span>
            <Qty value={covers} onChange={setCovers} label="Guests" bounds={{ min: 1, max: 99 }} />
          </div>
        </Body>
      )}

      {view.kind === "clear" && (
        <Body
          failure={failure}
          footer={
            <Button variant="primary" size="charge" className="w-full" disabled={busy} onClick={() => run(() => onClear(t))}>
              {busy ? "Clearing" : "Clear table"}
            </Button>
          }
        >
          <p className="text-base text-fg-2">The guests have paid and gone. Clear it once it is laid again, and it is free.</p>
        </Body>
      )}

      {view.kind === "choose" && (
        <Body failure={failure}>
          <p className="text-base text-fg-2">{view.orders.length} orders are open at this table. Pick one.</p>
          <ul className="mt-3 flex flex-col gap-2">
            {view.orders.map((id) => {
              const o = tickets.find((s) => s.id === id);
              const opened = o ? elapsed(o.opened_at, now, lateAfter) : null;
              return (
                <li key={id}>
                  <button
                    type="button"
                    onClick={() => setPickedOrder(id)}
                    className={cx(
                      "grid min-h-tap w-full grid-cols-[1fr_auto] items-center gap-3 rounded border border-line bg-raised px-4 py-2.5 text-left hover:bg-raised-high",
                      focusButton,
                    )}
                  >
                    {/* The daily number, as the order is called everywhere else (TBS-7); the id until it has one. */}
                    <span className="flex min-w-0 flex-col gap-0.5">
                      <span className="truncate text-base font-semibold">{o && o.number > 0 ? orderNumberText(o.number) : id}</span>
                      {o && (
                        <span className="text-sm text-fg-3">{o.lines === 0 ? "Nothing ordered yet" : `${o.lines} ${o.lines === 1 ? "item" : "items"}`}</span>
                      )}
                    </span>
                    {o && opened && (
                      <span className="flex flex-col items-end gap-0.5">
                        <Money amount={o.total} className="font-semibold" />
                        <span className={cx("text-sm", opened.late ? "text-danger" : "text-fg-3")}>{opened.text}</span>
                      </span>
                    )}
                  </button>
                </li>
              );
            })}
          </ul>
        </Body>
      )}

      {view.kind === "nothing" && (
        <Body failure={failure}>
          <p className="text-base text-fg-2">Nothing is open at this table.</p>
        </Body>
      )}
    </>
  );
}

function Body({ failure, footer, children }: { failure: string | null; footer?: ReactNode; children: ReactNode }) {
  return (
    <>
      <div className="min-h-0 flex-1 overflow-y-auto px-5 py-4 short:py-3">
        {children}
        {failure && (
          <p role="alert" className="mt-4 text-base text-danger">
            {failure}
          </p>
        )}
      </div>
      {footer && <footer className="border-t border-line px-4 pb-4 pt-3 short:pb-3 short:pt-2 2xl:px-5">{footer}</footer>}
    </>
  );
}
