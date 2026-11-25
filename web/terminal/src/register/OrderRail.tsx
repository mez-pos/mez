// The order rail (T04): the order's daily number, where it is and how it is
// served, its lines, its totals, and Send and Pay. Everything the design does
// not draw a button for is under the "..." (MoreActions), Save for later
// among them (ADR-432). Its width is the `rail` token (tokens.md, "Layout"):
// 400px on a wide screen, a share of the width on a smaller one, never less
// than the totals and the two buttons need.
//
// The head (T04, ADR-426): "#0142" leads in the number's own size, always
// ink, then one hairline, then the title over "Dine-in · 1:32 PM · 2 guests",
// then the "...". How many orders are open is a badge on the "..." (ADR-393):
// T04's "4 open" button left a table's name 65px even on the widest rail,
// 400px at 1920 (ADR-432).
//
// On a short screen (TILL-2) the order's lines get the room: once the order is
// open its service row gives way, since the title already says how it is
// served (an order at a table is always dine-in, and takeaway and delivery
// have no table); the lines and the foot close up.
//
// A waiter's rail (T02): how many guests are in the top bar, so the head is the
// number, the table's name and the "..." alone, and the name wraps rather than
// being cut short (TBS-13). How it is served is chosen here before the order
// opens, as on the till, and is not shown after (W4, ADR-490). Each line says
// its course, Clear takes off what the kitchen has not seen, and the foot is
// Save and Send to Kitchen.
//
// Below 900px wide, a tablet held upright (Task 22b2, `fold`), the menu takes
// the width: the rail's foot is a bar at the screen's foot (RailFooter), and
// the rail opens from it as a sheet (RailSheet), with Close in its head. One
// rail either way, so Send, Clear and the bill keep one set of rules.

import { ArmchairIcon, ChevronDownIcon, XIcon } from "lucide-react";
import { useId, useState, type ReactNode } from "react";
import type { LineResponse } from "../../../shared/api-types";
import { Button, Confirm, StatusChip, useToast } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { tabIds, tabList } from "../../../shared/ui/radio-group";
import { orderNumberText } from "../../../shared/order-number";
import { useVenue } from "../../../shared/use-venue";
import { firedWords } from "./order-messages";
import { clearableLines } from "./cart-logic";
import { ConfirmSend } from "./ConfirmSend";
import { CourseView } from "./CourseView";
import { MoreActions } from "./MoreActions";
import { RailFooter } from "./RailFooter";
import { RailSheet } from "./RailSheet";
import { RailLines } from "./RailLines";
import { billBlock, endWithoutPay, endWords, needsTable, railDetails, railTitle, saveParks, serviceLabels, serviceLocked, serviceOf } from "./rail-logic";
import { usePrintBill } from "./use-print-bill";
import { ServiceControl } from "./ServiceControl";
import { heldBack, readyLines, sendPlan as planFor, settlePlan } from "./send-logic";
import { chargeBlock as blockFor, chargeLabel as labelFor } from "../tender/tender-logic";
import type { Ticket } from "./use-ticket";
import type { DiscountResponse, ServiceType } from "../../../shared/api-types";
import { focusButton } from "../../../shared/ui/focus";

interface OrderRailProps {
  ticket: Ticket;
  currency: string;
  /** Table names by id, from the floor. */
  names: ReadonlyMap<number, string>;
  /** The line's sheet: its note, and Modify, Discount, Comp, Remove or Void. */
  onOpenLine: (line: LineResponse) => void;
  /** Rings a line removed before the kitchen had it up again (ADR-575). */
  onRestoreLine?: (line: LineResponse) => void;
  /** A discount on one line. */
  onDiscountLine: (line: LineResponse) => void;
  onVoidLine: (line: LineResponse) => void;
  onNote: () => void;
  onDiscount: () => void;
  /** Opens "Bill to": who the bill is to (ADR-633). */
  onBuyer: () => void;
  /** Takes an order discount off (ADR-373). */
  onRemoveDiscount?: (discount: DiscountResponse) => void;
  onOrders: () => void;
  onHistory: () => void;
  onPastBills: () => void;
  onTables: () => void;
  onPay: () => void;
  /** Says why an action the screen started was refused. */
  onFail: (what: string) => (err: unknown) => void;
  /** The waiter's rail (T02). */
  waiter?: boolean;
  /** A course's name by its number; the waiter's rail shows it. */
  courseName?: (course: number | undefined) => string | null;
  /** After Save has parked the order. */
  onSaved?: () => void;
  /** Below 900px: the rail is a sheet opened from a bar at the screen's foot. */
  fold?: RailFold;
}

/** The rail as a sheet (Task 22b2): whether it is open, and the ways to open and close it. */
export interface RailFold {
  open: boolean;
  onOpen: () => void;
  onClose: () => void;
}

export function OrderRail(props: OrderRailProps) {
  const {
    ticket,
    currency,
    names,
    onOpenLine,
    onRestoreLine,
    onDiscountLine,
    onVoidLine,
    onNote,
    onDiscount,
    onBuyer,
    onOrders,
    onHistory,
    onPastBills,
    onTables,
    onPay,
    onFail,
  } = props;
  const { waiter = false, courseName, onSaved, fold } = props;
  const [clearing, setClearing] = useState(false);
  // An order on its way out: a second tap on Remove or Close does nothing.
  const [leaving, setLeaving] = useState(false);
  const [confirmingSend, setConfirmingSend] = useState(false);
  const [tab, setTab] = useState<"order" | "courses">("order");
  const tabsId = useId();
  const { order, orderId, opening } = ticket;
  const plan = planFor(order);
  // The lines a Send leaves for a course to be fired, with the course's name.
  const waitsFor = new Map([...heldBack(order)].map((id) => [id, courseName?.(order?.lines.find((l) => l.id === id)?.course) ?? "the next course"]));
  const service = serviceOf(order, opening);
  const where = order ?? opening;
  const title = railTitle(where, service, names);
  const timezone = useVenue()?.timezone ?? null;
  const bill = usePrintBill(ticket, onFail("Couldn't print the bill"));
  // The top bar says how a waiter's order is served and how many are at it.
  const details = waiter ? "" : railDetails(where.covers, order?.opened_at, timezone);
  const openCount = Math.max(ticket.open?.orders.length ?? 0, orderId ? 1 : 0);
  const held = order?.status === "held";
  const live = order?.lines.some((l) => l.status === "active") ?? false;
  // The waiter's top bar is where a table is picked; the rail only says where.
  const pickTable = !waiter && needsTable(order, opening, service);
  const chargeBlock = blockFor(order, ticket.pending.length);
  const chargeLabel = labelFor(order);
  const clearable = clearableLines(order);
  const locked = serviceLocked(orderId);

  /** Clear: each line the kitchen has not seen, taken off in turn as its own bin would. */
  const clear = async () => {
    setClearing(false);
    try {
      for (const line of clearable) await ticket.removeLine(line.id);
    } catch (err) {
      onFail("Couldn't clear the order")(err);
    }
  };

  const number = orderNumberText(order?.number ?? 0);

  // A counter sale with nothing to pay had, before this, no way out (ADR-532): emptied, it is
  // removed; given away, closed, which sends what waits. The till moves on to a new sale by itself.
  const toast = useToast();
  const ending = waiter ? null : endWithoutPay(order, ticket.pending.length);
  const words = ending ? endWords(ending, settlePlan(order).lines) : null;
  const end = () => {
    if (!words || leaving) return;
    setLeaving(true);
    ticket
      .close()
      .then(() => {
        fold?.onClose();
        toast(`${number ? `Order ${number}` : "The order"} ${words.done}.`, { tone: "success" });
      })
      .catch(onFail(`Couldn't ${words.button.toLowerCase()}`))
      .finally(() => setLeaving(false));
  };

  // Save parks the order (hold), or leaves a waiter's table as it stands (ADR-168).
  const save = () => {
    if (!saveParks(waiter, where)) {
      onSaved?.();
      return;
    }
    ticket
      .hold()
      .then(() => {
        // The till goes on to a new order: upright, the menu is what it wants next.
        fold?.onClose();
        onSaved?.();
      })
      .catch(onFail("Couldn't save"));
  };

  const chooseService = (next: ServiceType) => {
    if (next !== service) ticket.startNew({ ...opening, service: next });
  };

  const footer = {
    ...(props.onRemoveDiscount ? { onRemoveDiscount: props.onRemoveDiscount } : {}),
    order,
    currency,
    sendPlan: plan,
    chargeBlock,
    chargeLabel,
    // A waiter reads what will go before it goes (T04).
    onSend: waiter ? () => setConfirmingSend(true) : () => void ticket.send().catch(onFail("Couldn't send")),
    onSave: save,
    onPrint: bill.print,
    printBlock: billBlock(order, ticket.pending.length, bill.printing),
    onPay,
    waiter,
    courseName,
    ...(words ? { end: { button: words.button, sentence: words.sentence, onEnd: end } } : {}),
  };

  const rail = (
    // As a sheet it is the dialog that is named "Order".
    <aside aria-label={fold ? undefined : "Order"} className={cx("flex flex-col bg-chrome", fold ? "h-full" : "w-rail shrink-0 border-l border-line")}>
      <header className="flex items-center gap-3 border-b border-line px-4 py-3 short:py-2.5 2xl:px-5 2xl:py-4">
        {/* The ticket's token (ADR-426, ADR-431): the first thing read, what the counter calls. */}
        {/* Held at Regular, as the name beside it is: the rail does not grow with the text (Task 22a). */}
        {number && <p className="shrink-0 border-r border-line pr-3 text-head-number font-bold tabular-nums text-fg">{number}</p>}
        <div className="min-w-0 flex-1">
          {pickTable ? (
            <Button onClick={onTables}>
              <ArmchairIcon aria-hidden="true" size={18} />
              Pick a table
              <ChevronDownIcon aria-hidden="true" size={16} />
            </Button>
          ) : (
            // Two lines rather than an ellipsis: a joined party's tables are all named (TBS-13).
            <h2 className="line-clamp-2 font-title text-head-xl leading-tight wrap-break-word xl:text-head-title">{title}</h2>
          )}
          {details && <p className="mt-0.5 truncate text-sm text-fg-3">{details}</p>}
        </div>
        <MoreActions
          orderCount={openCount}
          hasOrder={orderId !== null}
          canDiscount={live && !held && !order?.invoiced}
          // A waiter fires from Course View, where the course is named.
          nextCourse={!waiter && !held && plan.next ? plan.next.course : null}
          onOrders={onOrders}
          onHistory={onHistory}
          onDiscount={onDiscount}
          onBuyer={onBuyer}
          buyerNamed={order?.buyer !== undefined}
          onFire={(course) =>
            ticket
              .fire(course)
              .then(() => toast(firedWords(courseName?.(course) ?? null, course), { tone: "success" }), onFail(`Couldn't fire course ${course}`))
          }
          onPastBills={onPastBills}
          {...(waiter
            ? { pay: { label: chargeLabel === "Pay" ? "Bill and pay" : chargeLabel, blocked: chargeBlock !== null, reason: chargeBlock, onPay } }
            : {
                // An order with nothing on it is not saved: it would wait under Open orders for nothing (ADR-532).
                save: {
                  disabled: order?.status !== "open" || !live,
                  hint: !order
                    ? "Nothing on the order yet."
                    : held
                      ? "It is saved already."
                      : order.status !== "open"
                        ? "Only an open order can be saved."
                        : "Nothing on the order to save.",
                  onSave: save,
                },
                ...(words ? { end: { label: words.menu, onEnd: end } } : {}),
              })}
        />
        {fold && (
          <Button variant="ghost" aria-label="Close" onClick={fold.onClose} className="-mr-2 shrink-0">
            <XIcon aria-hidden="true" size={20} />
          </Button>
        )}
      </header>

      {/* A waiter chooses here only before the order opens, while the rail is empty;
          their top bar has no room for it beside a guest's request and Not printed (ADR-490). */}
      {(!waiter || !locked) && (
        <div className={cx("border-b border-line px-4 py-3 short:py-2 2xl:px-5 2xl:py-3.5", locked && "short:hidden")}>
          <ServiceControl value={service} locked={locked} onChange={chooseService} />
        </div>
      )}

      {held && (
        <div role="status" className="flex items-center justify-between gap-3 border-b border-line bg-raised px-5 py-3 short:py-2">
          <span className="flex items-center gap-2 text-sm text-fg-2">
            <StatusChip status={{ kind: "order", status: "held" }} /> Saved: nothing can be added.
          </span>
          <Button onClick={() => orderId && ticket.resume(orderId).catch(onFail("Couldn't resume"))}>Resume</Button>
        </div>
      )}

      {waiter && (
        <div role="tablist" aria-label="Order views" {...tabList} className="flex gap-6 border-b border-line px-5">
          {(
            [
              ["order", `Current order (${order?.lines.filter((l) => l.status !== "voided").length ?? 0})`],
              ["courses", "Course view"],
            ] as const
          ).map(([id, label]) => (
            <button
              key={id}
              id={tabIds(tabsId, id).tab}
              type="button"
              role="tab"
              aria-selected={tab === id}
              aria-controls={tabIds(tabsId, id).panel}
              onClick={() => setTab(id)}
              className={cx(
                cx("min-h-tap border-b-3 text-base", focusButton),
                tab === id ? "border-accent font-bold text-fg" : "border-transparent text-fg-muted hover:text-fg",
              )}
            >
              {label}
            </button>
          ))}
        </div>
      )}

      <RailPanel ids={waiter ? tabIds(tabsId, tab) : null}>
        {waiter && tab === "courses" ? (
          <CourseView
            order={order}
            courseName={courseName ?? (() => null)}
            ready={readyLines(order)}
            canFire={!held}
            onFire={(course) =>
              ticket.fire(course).then(() => toast(firedWords(courseName?.(course) ?? null, course), { tone: "success" }), onFail("Couldn't fire the course"))
            }
          />
        ) : (
          <RailLines
            // Line ids are per order: a line open on one order must not open on the next.
            key={orderId ?? "new"}
            order={order}
            pending={ticket.pending}
            ready={readyLines(order)}
            timezone={timezone}
            waitsFor={waitsFor}
            onOpenLine={onOpenLine}
            onDiscountLine={onDiscountLine}
            onVoidLine={onVoidLine}
            onRemoveLine={(line) => ticket.removeLine(line.id).catch(onFail(`Couldn't remove ${line.name}`))}
            {...(onRestoreLine ? { onRestoreLine } : {})}
            onQty={(line, next) => ticket.changeQty(line.id, line.qty, next).catch(onFail(`Couldn't change ${line.name}`))}
            onRetry={ticket.retry}
            onDrop={ticket.remove}
            onNote={onNote}
            {...(waiter && courseName ? { courseName: (line: LineResponse) => courseName(line.course) } : {})}
            {...(waiter && !held ? { clear: { count: clearable.length, onClear: () => setClearing(true) } } : {})}
          />
        )}
      </RailPanel>

      <RailFooter {...footer} />
    </aside>
  );

  // What the rail asks before it acts: modals of their own, so they show from the bar as from the rail.
  const asks = (
    <>
      {confirmingSend && order && (
        <ConfirmSend
          order={order}
          title={title}
          service={serviceLabels[service]}
          courseName={(line) => courseName?.(line.course) ?? null}
          onSend={ticket.send}
          onClose={() => setConfirmingSend(false)}
        />
      )}

      <Confirm open={clearing} onClose={() => setClearing(false)} onConfirm={() => void clear()} title="Clear the order?" confirmLabel="Clear" tone="danger">
        {clearable.length === 1 ? "The 1 item" : `The ${clearable.length} items`} the kitchen has not seen will be taken off. Anything already sent stays.
      </Confirm>
    </>
  );

  if (!fold) {
    return (
      <>
        {rail}
        {asks}
      </>
    );
  }
  return (
    <>
      <RailFooter {...footer} summary={{ number, title, open: fold.open, onOpen: fold.onOpen }} />
      <RailSheet open={fold.open} onClose={fold.onClose}>
        {rail}
      </RailSheet>
      {asks}
    </>
  );
}

/**
 * The waiter's order views' panel, labelled by the view shown (TECH-27). The
 * counter's rail has no views, so no panel: it draws exactly as before.
 */
function RailPanel({ ids, children }: { ids: { tab: string; panel: string } | null; children: ReactNode }) {
  if (!ids) return <>{children}</>;
  return (
    <div role="tabpanel" id={ids.panel} aria-labelledby={ids.tab} className="flex min-h-0 flex-1 flex-col">
      {children}
    </div>
  );
}
