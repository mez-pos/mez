// The order's lines (T04, Phase 19 Task 6b, ADR-433). Each is one collapsed
// row: how many, the name at 17px, its choices and notes at 13px, what it
// comes to, and under the price where it stands with the kitchen, "Sent 1:34
// PM" quietly or "Not sent" in mustard (Ready on the pass). Every figure is
// the server's projection, never arithmetic done here. A voided line stays,
// struck through, with its chip and reason: nothing is hidden.
//
// A tap opens one line at a time, and its tools under it: the stepper while
// the kitchen has not seen it (one it has seen cannot change quantity: it is
// voided and rung up again, ADR-072), Note, which opens the line's sheet
// (its note, and Modify, Discount, Comp, Remove or Void), the discount from
// `xl`, and the bin: remove before the kitchen, void after. On the 320px rail
// at 1024 the stepper, Note, the discount and the bin do not fit one row, so
// the discount waits in the sheet there. A second tap closes the line.
//
// Collapsed, seven lines stand in view at 1366 and five at 1024 (the fit
// numbers): the stepper and the bin no longer stand beside every line.

import { PercentIcon, PlusIcon, Trash2Icon } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { choiceParts } from "../../../shared/allergy";
import type { LineResponse, Money as Amount, NoteResponse, OrderResponse } from "../../../shared/api-types";
import { formatMoney } from "../../../shared/money";
import { Button, buttonClass, Money, Qty, StatusChip } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { humanise } from "../../../shared/ui/timeline-entries";
import { ChoiceMarks } from "./ChoiceMarks";
import { justRung, type RailShape } from "./just-rung";
import { lineActions, removedBeforeSent } from "./cart-logic";
import { lineState, type LineState } from "./rail-logic";
import { servedLines } from "./send-logic";
import type { PendingLine } from "./ticket-queue";

interface RailLinesProps {
  order: OrderResponse | undefined;
  pending: readonly PendingLine[];
  /** Lines whose ticket is on the pass (ADR-090). */
  ready: ReadonlySet<number>;
  /** The venue's zone, for when a line was sent. */
  timezone: string | null;
  /** The course each held-back line waits for, by line id: Send does not take these. */
  waitsFor: ReadonlyMap<number, string>;
  /** The line's sheet: its note, and Modify, Discount, Comp, Remove or Void. */
  onOpenLine: (line: LineResponse) => void;
  onVoidLine: (line: LineResponse) => void;
  onRemoveLine: (line: LineResponse) => void;
  /** Rings a line removed before the kitchen had it up again (ADR-575); left out, no Undo. */
  onRestoreLine?: (line: LineResponse) => void;
  onDiscountLine: (line: LineResponse) => void;
  onQty: (line: LineResponse, next: number) => void;
  onRetry: (key: string) => void;
  onDrop: (key: string) => void;
  onNote: () => void;
  /** A line's course in words, where the rail shows it (T02). */
  courseName?: (line: LineResponse) => string | null;
  /** Clear, and how many lines it would take off; not drawn when it would take none. */
  clear?: { readonly count: number; readonly onClear: () => void };
}

const negate = (a: Amount): Amount => ({ ...a, minor: -a.minor });
const modifierText = (mods: readonly { name: string }[] | undefined): string => (mods ?? []).map((m) => m.name).join(", ");

// A row runs to the rail's edges, so an open line's ground does too.
const edge = "-mx-4 px-4 2xl:-mx-5 2xl:px-5";
const grid = "grid w-full grid-cols-[1.75rem_minmax(0,1fr)_auto] gap-x-2.5 py-2 text-left";
// A square button with no word: its name is in its label. Size by class, as the button's own padding would win.
const square = (variant: "secondary" | "danger") => cx(buttonClass(variant, null), "size-tap shrink-0");

export function RailLines(props: RailLinesProps) {
  const {
    order,
    pending,
    ready,
    timezone,
    waitsFor,
    onOpenLine,
    onVoidLine,
    onRemoveLine,
    onRestoreLine,
    onDiscountLine,
    onQty,
    onRetry,
    onDrop,
    onNote,
    courseName,
    clear,
  } = props;
  const [openId, setOpenId] = useState<number | null>(null);
  const empty = (order?.lines.length ?? 0) === 0 && pending.length === 0;

  // The rail follows the line just rung, below the fold on a long order (ET-6, ADR-574).
  const box = useRef<HTMLDivElement>(null);
  const shape: RailShape = { orderId: order?.id ?? null, lines: new Map(order?.lines.map((l) => [l.id, l.qty])), pending: pending.map((p) => p.key) };
  const before = useRef<RailShape>(shape);
  useEffect(() => {
    const rung = justRung(before.current, shape);
    before.current = shape;
    if (!rung) return;
    const row = rung.kind === "line" ? `[data-line="${rung.id}"]` : `[data-pending="${rung.key}"]`;
    box.current?.querySelector(row)?.scrollIntoView?.({ block: "nearest" });
  });
  const orderNotes = order?.notes.filter((n) => n.scope === "order") ?? [];
  const paid = order?.tenders.some((t) => t.status !== "voided") ?? false;
  const served = servedLines(order);

  return (
    <div ref={box} className="min-h-0 flex-1 overflow-y-auto px-4 py-1 2xl:px-5">
      {empty ? (
        <div className="py-12 text-center short:py-8">
          <p className="font-title text-xl text-fg-3">No items yet</p>
          <p className="mt-1.5 text-sm text-fg-3">Tap a dish to start the order</p>
        </div>
      ) : (
        <ol>
          {order?.lines.map((line, i) =>
            removedBeforeSent(line) ? (
              <RemovedRow
                key={line.id}
                line={line}
                // Undo while the removal is the last thing on the order: once anything
                // is rung after it, an undone one included, it is history (ADR-575).
                onUndo={onRestoreLine && i === order.lines.length - 1 && pending.length === 0 ? () => onRestoreLine(line) : null}
              />
            ) : (
              <OrderLine
                key={line.id}
                line={line}
                state={lineState(line, order.tickets, ready.has(line.id), timezone, waitsFor.get(line.id) ?? null, served.has(line.id))}
                // A line waiting for its course says so under the price, not twice.
                course={waitsFor.has(line.id) ? null : (courseName?.(line) ?? null)}
                notes={order.notes}
                paid={paid}
                open={openId === line.id}
                onToggle={() => setOpenId((id) => (id === line.id ? null : line.id))}
                onNote={() => onOpenLine(line)}
                onDiscount={() => onDiscountLine(line)}
                onVoid={() => onVoidLine(line)}
                onRemove={() => onRemoveLine(line)}
                onQty={(next) => onQty(line, next)}
              />
            ),
          )}
          {pending.map((p) => (
            <PendingRow key={p.key} line={p} onRetry={onRetry} onDrop={onDrop} />
          ))}
        </ol>
      )}
      {clear && clear.count > 0 && (
        <div className="mt-3 flex justify-end">
          <Button variant="danger" size="tap" onClick={clear.onClear}>
            <Trash2Icon aria-hidden="true" size={16} />
            Clear
          </Button>
        </div>
      )}
      {orderNotes.map((n) => (
        <p key={n.seq} className="mt-2 rounded border border-line bg-sunken p-3 text-sm text-fg-2">
          Note: {n.text}
        </p>
      ))}
      {/* One quiet row (T04): a note is the exception, not a step of every order. */}
      <button
        type="button"
        disabled={!order}
        onClick={onNote}
        className={cx("my-1 flex min-h-tap w-full items-center gap-2 rounded px-1 text-base text-fg-3 hover:bg-raised-high disabled:opacity-40", focusButton)}
      >
        <PlusIcon aria-hidden="true" size={16} />
        Note for the whole order
      </button>
    </div>
  );
}

interface OrderLineProps {
  line: LineResponse;
  state: LineState | null;
  course: string | null;
  notes: readonly NoteResponse[];
  paid: boolean;
  open: boolean;
  onToggle: () => void;
  onNote: () => void;
  onDiscount: () => void;
  onVoid: () => void;
  onRemove: () => void;
  onQty: (next: number) => void;
}

const stateTone: Record<LineState["tone"], string> = {
  quiet: "text-fg-3",
  waiting: "font-semibold text-highlight-text",
  ready: "font-semibold text-success",
};

function OrderLine({ line, state, course, notes, paid, open, onToggle, onNote, onDiscount, onVoid, onRemove, onQty }: OrderLineProps) {
  const can = lineActions(line, paid);
  const row = useRef<HTMLLIElement>(null);
  // An opened line near the foot brings its tools into view.
  useEffect(() => {
    if (open) row.current?.scrollIntoView?.({ block: "nearest" });
  }, [open]);
  const voided = line.status === "voided";
  const mine = notes.filter((n) => n.scope === "line" && n.line_id === line.id);
  const bin = can.remove ? { label: `Remove ${line.name}`, act: onRemove } : can.void ? { label: `Void ${line.name}`, act: onVoid } : null;
  // Its plain choices, notes, course and discount, in one quiet line under the name; a removal or an allergy
  // marked under it, as the kitchen marks it (ET-13, ADR-582). A voided line's are history: in the quiet line.
  const choices = choiceParts(line.modifiers ?? []);
  const details = [
    voided ? modifierText(line.modifiers) : choices.plain,
    ...mine.map((n) => `Note: ${n.text}`),
    course,
    line.discount.minor > 0 ? `Discount ${formatMoney(negate(line.discount))}` : null,
    // Goods at a printed MRP: no tax is added to this one (ADR-686).
    line.price_includes_tax ? "Price includes tax" : null,
  ].filter(Boolean);

  return (
    <li ref={row} data-line={line.id} className={cx("border-b border-line", edge, open && "bg-sunken")}>
      <button type="button" aria-expanded={open} onClick={onToggle} className={cx(grid, "rounded", focusButton, !open && "hover:bg-raised-high")}>
        <span className="pt-px text-base font-semibold tabular-nums text-fg-2">{line.qty}×</span>
        <span className="min-w-0">
          <span className={cx("block text-lg font-semibold leading-tight", voided && "text-fg-3 line-through")}>{line.name}</span>
          {details.length > 0 && <span className={cx("mt-0.5 block text-sm text-fg-2", voided && "line-through")}>{details.join(" · ")}</span>}
          {!voided && <ChoiceMarks alerts={choices.alerts} />}
          {line.status !== "active" && (
            <span className="mt-1 flex items-center gap-2">
              <StatusChip status={{ kind: "line", status: line.status }} />
              {line.reason_code && <span className="text-sm text-fg-3">{humanise(line.reason_code)}</span>}
            </span>
          )}
        </span>
        <span className="flex flex-col items-end">
          <Money
            amount={line.gross}
            tone={line.status === "active" ? "default" : "muted"}
            className={cx("text-base font-semibold", voided && "line-through")}
          />
          {state && (
            <span className={cx("mt-0.5 flex items-center gap-1.5 whitespace-nowrap text-sm", stateTone[state.tone])}>
              {state.tone === "waiting" && <span aria-hidden="true" className="size-2 rounded-[2px] border-[1.5px] border-current" />}
              {state.word}
            </span>
          )}
        </span>
      </button>
      {open && (
        <div className="flex items-center gap-tap-gap pb-3 pt-1">
          {can.change ? (
            <Qty value={line.qty} onChange={onQty} label={line.name} />
          ) : (
            <span className="text-sm text-fg-2">
              <span className="tabular-nums">×{line.qty}</span> {line.status === "active" ? "with the kitchen" : line.status}
            </span>
          )}
          <Button size="tap" onClick={onNote}>
            Note
          </Button>
          {can.discount && (
            // From xl: beside the stepper, Note and the bin, 1024's 288px has no room for it.
            <div className="hidden xl:block">
              <button type="button" className={square("secondary")} aria-label={`Discount ${line.name}`} onClick={onDiscount}>
                <PercentIcon aria-hidden="true" size={18} />
              </button>
            </div>
          )}
          {bin && (
            <button type="button" className={cx(square("danger"), "ml-auto")} aria-label={bin.label} onClick={bin.act}>
              <Trash2Icon aria-hidden="true" size={18} />
            </button>
          )}
        </div>
      )}
    </li>
  );
}

interface PendingRowProps {
  line: PendingLine;
  onRetry: (key: string) => void;
  onDrop: (key: string) => void;
}

// A tap on its way, in the same shape: faint with "Adding", or "Not added" with Retry.
/**
 * A line taken off before the kitchen had it (ET-7, ADR-575): one quiet row,
 * "2× Mango Lassi removed", with Undo while it is the last thing on the
 * order, which rings it up again. It stays in the order's history; its full
 * struck row was a void's, and read as one.
 */
function RemovedRow({ line, onUndo }: { line: LineResponse; onUndo: (() => void) | null }) {
  return (
    <li data-line={line.id} className={cx("flex items-center justify-between gap-3 border-b border-line", edge)}>
      <span className="min-w-0 truncate py-2 text-sm text-fg-3">
        <span className="tabular-nums">{line.qty}×</span> {line.name} removed
      </span>
      {onUndo && (
        <Button variant="ghost" size="tap" onClick={onUndo} aria-label={`Undo removing ${line.name}`}>
          Undo
        </Button>
      )}
    </li>
  );
}

function PendingRow({ line, onRetry, onDrop }: PendingRowProps) {
  const failed = line.status === "failed";
  const { command } = line;
  const pendingChoices = choiceParts(command.modifiers);
  return (
    <li data-pending={line.key} className={cx("border-b border-line", edge)} aria-busy={!failed}>
      <div className={cx(grid, !failed && "text-fg-3")}>
        <span className="pt-px text-base font-semibold tabular-nums">{command.qty}×</span>
        <span className="min-w-0">
          <span className="block text-lg font-semibold leading-tight">{command.name}</span>
          {pendingChoices.plain && <span className="mt-0.5 block text-sm">{pendingChoices.plain}</span>}
          <ChoiceMarks alerts={pendingChoices.alerts} />
        </span>
        <span className={cx("whitespace-nowrap pt-0.5 text-sm font-semibold", failed ? "text-danger" : "text-fg-3")}>{failed ? "Not added" : "Adding"}</span>
      </div>
      {failed && (
        <div className="pb-3">
          <p className="text-sm text-danger">{line.error}</p>
          {line.uncertain && (
            <p className="mt-1 text-sm text-fg-2">It may already be on the order. Retry sends the same line again, once; it is never added twice.</p>
          )}
          <div className="mt-2 flex gap-tap-gap">
            <Button onClick={() => onRetry(line.key)}>Retry</Button>
            {!line.uncertain && (
              <Button variant="ghost" onClick={() => onDrop(line.key)}>
                Remove
              </Button>
            )}
          </div>
        </div>
      )}
    </li>
  );
}
