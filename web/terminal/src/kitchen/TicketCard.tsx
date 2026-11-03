// One ticket on the kitchen's board (D10): what it is for, when it was placed,
// how long it has waited, what to make, and the one thing to do with it next.
//
// The design draws a card for a desk: 20px titles and 16px lines. A pass is
// read from two or three metres with wet hands, so where it goes and its timer
// are `text-display` and the lines, choices and notes `text-kitchen`, both of
// which grow with the screen (ADR-381, over ADR-176's 32px and 20px). The
// column gives the card its colour, as drawn; the timer keeps its own tone and
// word, calm, Waiting, Late, on the digits' line.
//
// Where it goes and the timer share the first row when the column has room,
// so D10's icon tile is gone and the time it was placed sits in the line under
// them, with a small icon for how it leaves the pass. A 1024 display has three
// columns of 300px; there the timer wraps under where it goes.
//
// On one flowing board (Phase 19 Task 12a, ADR-442) no column says what a
// ticket is waiting for, so the card says it: its rule and edge in its state's
// colour (New mustard, Preparing blue: tokens.md) and the word on the line
// under where it goes. A ticket on the pass is the rail's (PassRail.tsx).
// Task 13 redraws the card itself.

import { BikeIcon, CheckIcon, PlayIcon, ShoppingBagIcon, UtensilsIcon, type LucideIcon } from "lucide-react";
import { memo, type ReactNode } from "react";
import type { KitchenTicketResponse, ServiceType } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { useClock } from "../../../shared/use-clock";
import { clockText } from "../../../shared/venue-text";
import { latePercent, metaText, timerText, timerTone, toneWord, whereParts, whereText, type TimerTone } from "./kitchen-logic";
import { stroke } from "../../../shared/ui/stroke";

/** Where a ticket on the board stands: new, or being made. */
type BoardStage = "fresh" | "preparing";

const serviceIcons: Readonly<Record<ServiceType, LucideIcon>> = { dine_in: UtensilsIcon, takeaway: ShoppingBagIcon, delivery: BikeIcon };

// The state's colour: the rule down the card's left, its border, the
// quantities, and the word under where it goes (tokens.md: New is mustard,
// Preparing blue).
const stageClass: Readonly<Record<BoardStage, { card: string; qty: string; word: string; label: string }>> = {
  fresh: { card: "border-chip-warning-border border-l-highlight", qty: "text-chip-warning-fg", word: "bg-chip-warning-bg text-chip-warning-fg", label: "New" },
  preparing: { card: "border-chip-info-border border-l-info", qty: "text-chip-info-fg", word: "bg-chip-info-bg text-chip-info-fg", label: "Preparing" },
};

// The timer's own tone: how long it has waited against the venue's late time.
const tonePill: Readonly<Record<TimerTone, string>> = {
  calm: "bg-chip-neutral-bg text-chip-neutral-fg",
  waiting: "bg-chip-warning-bg text-chip-warning-fg",
  late: "bg-chip-danger-bg text-chip-danger-fg",
};

// On night every action has a 2px edge in the muted ink, 5:1 on the card:
// the fills alone are 1.3 to 1.5:1 there, and a button with no edge is a
// guess (KDS-9, ADR-391).
const action =
  "mt-4 flex min-h-16 w-full break-before-avoid break-inside-avoid items-center justify-center gap-2.5 rounded-pill text-xl font-semibold outline-offset-2 outline-focus focus-visible:outline-2 disabled:opacity-50 short:mt-3 ink:border-2 ink:border-fg-muted";

interface TicketCardProps {
  ticket: KitchenTicketResponse;
  stage: BoardStage;
  lateAfter: number;
  /** This card's own action is on its way. */
  busy: boolean;
  /** Any action is on its way: one at a time. */
  disabled: boolean;
  /**
   * Start preparing or Mark ready: what this ticket's state does. Null for
   * someone who may only look (ADR-180). The same function for every card,
   * so a card is drawn again only when it changes.
   */
  onAct: ((ticket: KitchenTicketResponse, stage: BoardStage) => void) | null;
  /** It arrived in the last minute: its New is solid, not a tint (KDS-1). */
  isNew?: boolean;
  /** Its course, when a later one, or "Add-on" (KDS-12). */
  chip?: string | null;
  /** New Orders go straight to ready: the button is Mark ready (KDS-17). */
  skipPreparing?: boolean;
}

/**
 * A ticket's card. Drawn again only when what it shows changes: its clocks
 * are leaves that tick by themselves, so a board of twenty tickets is not
 * twenty cards redrawn every second (TECH-19, ADR-392).
 */
export const TicketCard = memo(function TicketCard({
  ticket: t,
  stage,
  lateAfter,
  busy,
  disabled,
  onAct,
  isNew = false,
  chip = null,
  skipPreparing = false,
}: TicketCardProps) {
  const Icon = serviceIcons[t.service];
  const look = stageClass[stage];
  const placed = clockText(new Date(t.sent_at), null).split(" · ")[1] ?? "";
  const where = whereParts(t);

  return (
    <article
      aria-label={`${whereText(t)}, ${look.label.toLowerCase()}${chip ? `, ${chip}` : ""}`}
      // A ticket taller than its column goes on into the next (TicketFlow.tsx): each part is a card
      // of its own (its edge and padding cloned), and each part after the first has a strip at its
      // top where "T6 · continued" is laid. The first part's head is pulled up into that strip.
      className={cx("box-decoration-clone rounded-card border border-l-8 bg-raised px-4 pb-4 pt-11 shadow-rest short:px-3 short:pb-3 short:pt-10", look.card)}
    >
      <header className="-mt-7 break-inside-avoid">
        <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
          {/* Where it goes: what a runner reads first. */}
          <h3 className="min-w-0 wrap-break-word font-serif text-display leading-tight">
            {where.lead && <span className="text-kitchen">{where.lead} · </span>}
            {where.main}
          </h3>
          <TimerPill sentAt={t.sent_at} lateAfter={lateAfter} />
        </div>
        <p className="mt-0.5 flex items-center gap-2 text-lg text-fg-muted">
          {/* Its state, a word: the board has no column to say it. Solid mustard for a minute after it came (KDS-1). */}
          <span
            className={cx(
              "shrink-0 rounded-tight px-2.5 text-lg font-bold uppercase",
              stage === "fresh" && isNew ? "bg-highlight text-highlight-fg" : look.word,
            )}
          >
            {look.label}
          </span>
          {/* A later course or add-on, so a table sent to twice does not look like the same ticket twice (KDS-12). */}
          {chip && <span className="shrink-0 rounded-pill bg-chip-info-bg px-2.5 text-lg font-bold text-chip-info-fg">{chip}</span>}
          <Icon aria-hidden="true" size={18} className="shrink-0" />
          <span className="min-w-0">{[metaText(t), placed].filter(Boolean).join(" · ")}</span>
        </p>
      </header>

      {t.notes.length > 0 && <Note className="mt-3 short:mt-2">{t.notes.join(" · ")}</Note>}

      <ul className="mt-3 space-y-2 border-t border-line-soft pt-3 short:mt-2 short:pt-2">
        {t.lines.map((l) => {
          const voided = l.status === "voided";
          return (
            // A line is never split between columns.
            <li key={l.id} className={cx("flex break-inside-avoid gap-3", voided && "text-fg-muted")}>
              <span className={cx("min-w-7 font-mono text-kitchen font-bold leading-tight tabular-nums", voided ? "line-through" : look.qty)}>{l.qty}</span>
              <div className="grid min-w-0 flex-1 gap-1">
                <p className="text-kitchen font-semibold leading-tight">
                  <span className={voided ? "line-through" : undefined}>{l.name}</span>
                  {/* The dish is struck; the word that says so is not, and is read across the pass (KDS-13). */}
                  {voided && (
                    <span className="ml-2 inline-block rounded-pill bg-chip-danger-bg px-2.5 align-middle text-lg font-bold uppercase text-chip-danger-fg">
                      Void
                    </span>
                  )}
                </p>
                {l.modifiers.length > 0 && <p className="text-kitchen leading-tight text-fg-2">{l.modifiers.join(", ")}</p>}
                {l.notes.map((n, i) => (
                  <Note key={i}>{n}</Note>
                ))}
              </div>
            </li>
          );
        })}
      </ul>

      {stage === "preparing" && <LateBar sentAt={t.sent_at} lateAfter={lateAfter} />}

      {onAct && stage === "fresh" && (
        <button type="button" disabled={disabled} onClick={() => onAct(t, stage)} className={cx(action, "bg-accent text-accent-fg hover:bg-accent-hover")}>
          {skipPreparing ? (
            <CheckIcon aria-hidden="true" size={22} strokeWidth={stroke.bold} />
          ) : (
            <PlayIcon aria-hidden="true" size={22} strokeWidth={stroke.bold} />
          )}
          {busy ? (skipPreparing ? "Marking" : "Starting") : skipPreparing ? "Mark ready" : "Start preparing"}
        </button>
      )}
      {onAct && stage === "preparing" && (
        <button
          type="button"
          disabled={disabled}
          onClick={() => onAct(t, stage)}
          className={cx(action, "border border-line-strong bg-raised hover:bg-raised-high")}
        >
          <CheckIcon aria-hidden="true" size={22} strokeWidth={stroke.bold} />
          {busy ? "Marking" : "Mark ready"}
        </button>
      )}
    </article>
  );
});

/** How long it has waited and in what tone, by the second: the one part of a card that moves on its own. */
function TimerPill({ sentAt, lateAfter }: { sentAt: string; lateAfter: number }) {
  const elapsed = useClock(1000) - Date.parse(sentAt);
  const tone = timerTone(elapsed, lateAfter);
  const word = toneWord[tone];
  return (
    // On a 240px card (1366's columns) its word goes over the digits rather than past the card's edge.
    <span className={cx("ml-auto inline-flex max-w-full flex-wrap items-baseline gap-x-2 rounded-card px-3.5 py-1 font-bold", tonePill[tone])}>
      {word && <span className="text-xl uppercase">{word}</span>}
      <span className="font-mono text-display leading-none tabular-nums">{timerText(elapsed)}</span>
    </span>
  );
}

/** How far a ticket in preparation is towards late, by the second. */
function LateBar({ sentAt, lateAfter }: { sentAt: string; lateAfter: number }) {
  const elapsed = useClock(1000) - Date.parse(sentAt);
  return (
    <div aria-hidden="true" className="mt-4 h-2 rounded-pill bg-sunken short:mt-3">
      <div
        className={cx("h-2 rounded-pill", timerTone(elapsed, lateAfter) === "late" ? "bg-rule-danger" : "bg-highlight")}
        style={{ width: `${latePercent(elapsed, lateAfter)}%` }}
      />
    </div>
  );
}

interface NoteProps {
  className?: string;
  children: ReactNode;
}

/** An order's or a line's note: a box that starts with the word, so it reads apart from a choice without its colour. */
function Note({ className, children }: NoteProps) {
  return (
    <p className={cx("rounded bg-chip-warning-bg px-2.5 py-1 text-kitchen leading-tight text-chip-warning-fg", className)}>
      <span className="font-bold">Note:</span> {children}
    </p>
  );
}
