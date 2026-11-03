// What the split is drawn from (T09, Phase 19 Task 10, ADR-439): the frame
// (a head with the way back, the bill in one line, the guests and the mode;
// the guests as columns; a foot along the bottom, as the payment's is), one
// guest's column, and the word saying where their share stands.
//
// Guests are the layout: each is a column with their lines and what they
// owe, so the split reads as the table sees it. The tab takes the whole
// width (the order's rail steps aside), so four guests stand side by side
// at 1024 and five at 1366.

import { ArrowLeftIcon, XIcon } from "lucide-react";
import type { ReactNode } from "react";
import type { Money as Amount } from "../../../shared/api-types";
import { Money } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton, selectedRing } from "../../../shared/ui/focus";
import type { GuestLine, ShareState } from "./split-logic";

/** The payment's own side padding, so the split lines up with the tabs over it and the foot under it. */
const sides = "px-4 xl:px-6 2xl:px-7";

interface SplitFrameProps {
  /** "Table T4", or how the order is served. */
  title: string;
  /** The bill in one line: what is split, and how many guests or how many have paid. */
  summary: ReactNode;
  /** Held while a payment's answer is out: leaving would lose the question. */
  backDisabled: boolean;
  /** Where the arrow goes, said aloud: "Back to order", or the waiter's "Back to the bill". */
  backLabel?: string;
  onBack: () => void;
  /** How many guests, while the split is made. */
  guests?: ReactNode;
  /** The mode: a control to choose it while the split is made, its name once it is in use. */
  mode: ReactNode;
  /** A refusal, over the guests. */
  alert?: ReactNode;
  footer: ReactNode;
  /** The guests' columns. */
  children: ReactNode;
}

export function SplitFrame({ title, summary, backDisabled, backLabel = "Back to order", onBack, guests, mode, alert, footer, children }: SplitFrameProps) {
  return (
    <section aria-label="Split bill" className="flex min-h-0 flex-1 flex-col">
      <header className={cx("flex shrink-0 flex-wrap items-center gap-x-4 gap-y-2", sides)}>
        <button
          type="button"
          aria-label={backLabel}
          disabled={backDisabled}
          onClick={onBack}
          className={cx(
            "flex size-tap shrink-0 items-center justify-center rounded-button border border-line bg-raised text-fg hover:bg-raised-high disabled:opacity-40",
            focusButton,
          )}
        >
          <ArrowLeftIcon aria-hidden="true" size={20} />
        </button>
        <div className="min-w-0 flex-1">
          <h2 className="truncate font-title text-title leading-tight">Split {title}</h2>
          <p className="mt-0.5 text-sm text-fg-3">{summary}</p>
        </div>
        {guests}
        {mode}
      </header>
      {alert && <div className={cx("mt-3 shrink-0", sides)}>{alert}</div>}
      {/* The columns scroll, not the page: the foot stays put. A hair of padding keeps a focus ring clear of the edge. */}
      <div className={cx("mt-4 min-h-0 flex-1 overflow-y-auto pb-4 pt-1 short:mt-3 short:pb-3", sides)}>{children}</div>
      <footer className={cx("flex shrink-0 flex-wrap items-center gap-x-5 gap-y-2 border-t border-line bg-canvas py-3.5 short:py-2", sides)}>{footer}</footer>
    </section>
  );
}

/**
 * The guests' columns, as many across as the width holds. One row of them
 * stretches to the foot, so every Collect sits on one line; more rows share
 * the height, and each is never less than what it holds.
 */
export function GuestGrid({ children }: { children: ReactNode }) {
  return <div className="grid min-h-full auto-rows-[1fr] grid-cols-[repeat(auto-fill,minmax(14rem,1fr))] gap-3">{children}</div>;
}

/** The small capital heading over a column. */
export function ColumnHeading({ children }: { children: ReactNode }) {
  return <h3 className="text-meta font-semibold uppercase text-fg-3">{children}</h3>;
}

/** A line on a guest's column, with what can be done to it while the split is made. */
export interface ShareLine extends GuestLine {
  /** Takes this guest off the line. Absent once the split is in use. */
  onRemove?: (() => void) | undefined;
}

interface GuestColumnProps {
  /** Counted from one. */
  seat: number;
  name: string;
  /** Where the share stands once the split is in use; nothing while it is made. */
  state?: ShareState;
  lines: readonly ShareLine[];
  /** Said where there are no lines: "An equal share". */
  note?: string | undefined;
  /** "Due", or "Paid · UPI". */
  dueLabel: string;
  /** The server's figure for this guest, once it has answered. */
  due: Amount | undefined;
  /** The figure shown is the last answer, and the next is on its way. */
  settling?: boolean;
  /** The guest the next item tapped goes to. */
  picked?: boolean;
  onPick?: (() => void) | undefined;
  /** Collect, or Remove: what can be done with this share. */
  children?: ReactNode;
}

export function GuestColumn({ seat, name, state, lines, note, dueLabel, due, settling = false, picked = false, onPick, children }: GuestColumnProps) {
  // The guest the next item goes to, or the share collected next, is the one in ink.
  const ink = picked || state === "next";
  const title = (
    <>
      <span
        aria-hidden="true"
        className={cx(
          "flex size-9 shrink-0 items-center justify-center rounded-round text-base font-bold",
          ink ? "bg-accent text-accent-fg" : state === "paid" ? "bg-chip-success-bg text-chip-success-fg" : "bg-sunken text-fg",
        )}
      >
        {seat}
      </span>
      <span className="min-w-0 flex-1 truncate text-lg font-semibold text-fg">{name}</span>
    </>
  );
  return (
    <article aria-label={name} className={cx("flex min-w-0 flex-col rounded-card border border-line bg-raised shadow-card", ink && selectedRing)}>
      <div className="flex items-center gap-2.5 border-b border-line-soft px-4 py-3 short:py-2">
        {onPick ? (
          <button
            type="button"
            aria-pressed={picked}
            onClick={onPick}
            className={cx("-m-1 flex min-h-tap min-w-0 flex-1 items-center gap-2.5 rounded-button p-1 text-left", focusButton)}
          >
            {title}
          </button>
        ) : (
          <div className="flex min-h-tap min-w-0 flex-1 items-center gap-2.5">{title}</div>
        )}
        {state && <SharePill state={state} />}
      </div>

      <div className="flex-1 px-4 py-1">
        {lines.length > 0 ? (
          <ul>
            {lines.map((l) => (
              <LineRow key={l.line.id} line={l} guest={name} settling={settling} />
            ))}
          </ul>
        ) : (
          note && <p className="py-2.5 text-sm text-fg-3">{note}</p>
        )}
      </div>

      <div className="border-t border-line-soft px-4 pb-4 pt-3 short:pb-3 short:pt-2">
        <div className="flex items-baseline justify-between gap-3">
          <span className="text-sm text-fg-2">{dueLabel}</span>
          {due ? <Money amount={due} className={cx("font-title text-title", settling && "opacity-50")} /> : <span className="text-title text-fg-3">…</span>}
        </div>
        {children && <div className="mt-3 grid short:mt-2">{children}</div>}
      </div>
    </article>
  );
}

/** One of a guest's lines: its name, "Shared by 3" or its choices under it, and this guest's part of it. */
function LineRow({ line: l, guest, settling }: { line: ShareLine; guest: string; settling: boolean }) {
  // "2 × Filter coffee"; one of a thing is just its name, as the design draws it.
  const label = l.line.qty > 1 ? `${l.line.qty} × ${l.line.name}` : l.line.name;
  const under = [l.sharedBy > 1 ? `Shared by ${l.sharedBy}` : null, ...(l.line.modifiers ?? []).map((m) => m.name)].filter(Boolean).join(" · ");
  return (
    <li className="flex items-center gap-2 border-b border-line-soft py-2 last:border-b-0">
      <span className="min-w-0 flex-1 text-base">
        {label}
        {under && <span className="block text-sm text-fg-3">{under}</span>}
      </span>
      {l.amount ? <Money amount={l.amount} className={cx(settling && "opacity-50")} /> : <span className="text-fg-3">…</span>}
      {l.onRemove && (
        <button
          type="button"
          aria-label={`Take ${label} off ${guest}`}
          onClick={l.onRemove}
          className={cx("-mr-3 flex size-tap shrink-0 items-center justify-center rounded-button text-fg-3 hover:bg-raised-high", focusButton)}
        >
          <XIcon aria-hidden="true" size={18} />
        </button>
      )}
    </li>
  );
}

const pills: Readonly<Record<ShareState, { word: string; tone: string }>> = {
  paid: { word: "Paid", tone: "border-chip-success-border bg-chip-success-bg text-chip-success-fg" },
  next: { word: "Next", tone: "border-chip-warning-border bg-chip-warning-bg text-chip-warning-fg" },
  waiting: { word: "Waiting", tone: "border-chip-neutral-border bg-chip-neutral-bg text-chip-neutral-fg" },
};

/** Paid, Next or Waiting: a colour and a word, drawn as a chip is (tokens.md). */
function SharePill({ state }: { state: ShareState }) {
  const { word, tone } = pills[state];
  return (
    <span className={cx("inline-flex shrink-0 items-center gap-1.5 whitespace-nowrap rounded-tight border px-2 py-1 text-meta font-semibold uppercase", tone)}>
      <span aria-hidden="true" className="size-1.5 shrink-0 rounded-round bg-current" />
      {word}
    </span>
  );
}
