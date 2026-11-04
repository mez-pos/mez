// One ticket on the kitchen's board (K1, K2; Phase 19 Task 13a, ADR-444):
// what it is for and how long it has waited, in a head band, then what to
// make, then the one thing to do with it next.
//
// The head band is one row of the ticket's name ("T6", "#0143") and its timer,
// both at `text-display`, over a chip row: the state in words, the course or
// ADD-ON when it is a later send, and where it came from and when. A 4px rule
// along the card's top is the state's colour (New mustard, Preparing blue).
// Time escalates the whole card, not just the digits: Waiting tints the band
// mustard and says WAITING; Late tints it red, edges the card in red and says
// LATE (tokens.md). A pass reads the state from across the kitchen, so it is
// never a 15px word alone.
//
// The lines are read from two or three metres with wet hands: the quantity and
// the name at `text-kitchen`, the choices at `text-xl` on their own line, a
// note in a box that starts with the word. The type grows with the screen
// (ADR-381); the card meets its height by its chrome, never by its type.

import { BanIcon, CheckIcon, PlayIcon, TriangleAlertIcon } from "lucide-react";
import { memo, useRef, type ReactNode } from "react";
import type { KitchenTicketResponse } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { stroke } from "../../../shared/ui/stroke";
import { useClock } from "../../../shared/use-clock";
import { clockText } from "../../../shared/venue-text";
import {
  cardTone,
  choiceParts,
  latePercent,
  sourceText,
  stateWord,
  timerText,
  timerTone,
  voidWords,
  whereParts,
  whereText,
  type CardTone,
  type ChoiceAlert,
} from "./kitchen-logic";
import type { ChangeState } from "./seen-changes";
import { useTimerTone } from "./use-timer-tone";

/** Where a ticket on the board stands: new, or being made. */
type BoardStage = "fresh" | "preparing";

interface Look {
  /** The 4px rule along the card's top, and the card's edge. */
  card: string;
  /** The head band's ground: none while in time. */
  band: string;
  /** The state's chip. */
  chip: string;
  /** The quantities. */
  qty: string;
  /** The timer's digits. */
  timer: string;
}

// tokens.md, "A kitchen card": calm carries its stage in the rule and the chip;
// Waiting tints the band; Late tints it red and edges the card. The chip on a
// tinted band is solid mustard (Waiting) or outlined in red (Late): a tint on
// its own tint would vanish, and a solid red fill is for a destructive last step.
const looks: Readonly<Record<CardTone, Look>> = {
  fresh: {
    card: "border-line border-t-rule-warning",
    band: "",
    chip: "bg-chip-warning-bg text-chip-warning-fg",
    qty: "text-highlight-text",
    timer: "",
  },
  preparing: {
    card: "border-line border-t-rule-info",
    band: "",
    chip: "bg-chip-info-bg text-chip-info-fg",
    qty: "text-info",
    timer: "",
  },
  waiting: {
    card: "border-line border-t-rule-warning",
    band: "bg-chip-warning-bg",
    chip: "bg-highlight text-highlight-fg",
    qty: "text-highlight-text",
    timer: "text-highlight-text",
  },
  late: {
    card: "border-2 border-t-4 border-rule-danger",
    band: "bg-chip-danger-bg",
    chip: "border border-rule-danger bg-raised text-danger",
    qty: "text-danger",
    timer: "text-danger",
  },
};

// The name and the timer: the same size and set alike, so the pair reads as one row (K1). Set tight,
// as large figures are: "#0059 12:04" then holds one row on a 241px card at 1366 (215px of them
// in 219), where at the face's own spacing the timer wrapped under.
const figures = "text-display font-bold leading-none tracking-[-0.04em] tabular-nums";

// A chip's shape: 15px, bold, in capitals, on one line.
const chipShape = "shrink-0 whitespace-nowrap rounded-tight px-2 py-px text-base font-bold uppercase";

// The card's one button (tokens.md): the screen's primary, 56px, full width.
// On night it keeps a 2px edge in the muted ink (KDS-9, ADR-391).
const action =
  "mt-2 flex min-h-charge w-full break-before-avoid break-inside-avoid items-center justify-center gap-2.5 rounded-button bg-accent text-xl font-semibold text-accent-fg outline-offset-2 outline-focus hover:bg-accent-hover focus-visible:outline-2 disabled:opacity-50 ink:border-2 ink:border-fg-muted";

interface TicketCardProps {
  ticket: KitchenTicketResponse;
  stage: BoardStage;
  /** The station's two times, in minutes (ADR-447): Waiting from warnAfter, Late from lateAfter. */
  warnAfter: number;
  lateAfter: number;
  /** This card's own action is on its way. */
  busy: boolean;
  /** Any action is on its way: one at a time. */
  disabled: boolean;
  /**
   * Start or Ready: what this ticket's state does. Null for someone who may
   * only look (ADR-180). The same function for every card, so a card is drawn
   * again only when it changes.
   */
  onAct: ((ticket: KitchenTicketResponse, stage: BoardStage) => void) | null;
  /** It arrived in the last minute: its New is solid, not a tint (KDS-1). */
  isNew?: boolean;
  /** Its course, when a later one, or "Add-on" (KDS-12). */
  chip?: string | null;
  /** New tickets go straight to the pass: the button is Ready (KDS-17). */
  skipPreparing?: boolean;
  /**
   * A dish tapped done, or not after all (ADR-449). Null for someone who may
   * only look. The same function for every card.
   */
  onLine?: ((ticket: KitchenTicketResponse, line: KitchenTicketResponse["lines"][number]) => void) | null;
  /** Its key, 1 to 9, when the device has a keyboard and it is on the page in view (ADR-450). */
  slot?: number | null;
  /** Picked by the keys: Enter or Space moves it (ADR-450). */
  selected?: boolean;
  /** Changed since it was sent (a void or a note): flashing until seen, then said quietly (ADR-446). */
  changed?: ChangeState;
  /** It was seen: by a tap on the CHANGED chip, or anywhere on the card (the board's). The same for every card. */
  onSeen?: (ticket: KitchenTicketResponse) => void;
}

/**
 * A ticket's card. Drawn again only when what it shows changes, or its tone
 * does: its digits and its bar are leaves that tick by themselves, so a board
 * of twenty tickets is not twenty cards redrawn every second (TECH-19).
 */
export const TicketCard = memo(function TicketCard({
  ticket: t,
  stage,
  warnAfter,
  lateAfter,
  busy,
  disabled,
  onAct,
  isNew = false,
  chip = null,
  skipPreparing = false,
  changed = null,
  onSeen,
  onLine = null,
  slot = null,
  selected = false,
}: TicketCardProps) {
  const tone = useTimerTone(t.sent_at, warnAfter, lateAfter);
  const look = looks[cardTone(stage, tone)];
  const state = stateWord(stage, tone);
  const placed = clockText(new Date(t.sent_at), null).split(" · ")[1] ?? "";
  const source = sourceText(t);
  // New in its first minute is solid mustard (KDS-1); once Waiting or Late, the time speaks first.
  const stateChip = isNew && tone === "calm" && stage === "fresh" ? "bg-highlight text-highlight-fg" : look.chip;
  const readies = stage === "preparing" || skipPreparing;
  // Where a keyboard goes once CHANGED is seen: the chip it was on goes quiet and is no longer a button.
  const actionRef = useRef<HTMLButtonElement>(null);

  return (
    <article
      aria-label={`${whereText(t)}, ${state.toLowerCase()}${changed ? ", changed" : ""}${chip ? `, ${chip}` : ""}${slot ? `, key ${slot}` : ""}${selected ? ", picked" : ""}`}
      // A ticket taller than its column goes on into the next (TicketFlow.tsx): each part is a card
      // of its own (its edge, rule and padding cloned), and each part after the first keeps a strip
      // at its top where "T6 · continued" is laid. The first part's band is pulled up into that strip.
      // A change not yet seen frames the card in mustard: it asks to be looked at (tokens.md). A ring inside the
      // edge, laid over the card so the band does not hide it, where one outside would be cut by the board's
      // edge; never an outline, which is focus's (ADR-403).
      className={cx(
        "box-decoration-clone overflow-clip rounded-card border border-t-4 bg-raised px-2.5 pb-2.5 pt-10 shadow-rest",
        look.card,
        changed === "unseen" &&
          "relative after:pointer-events-none after:absolute after:inset-0 after:rounded-[inherit] after:ring-4 after:ring-inset after:ring-highlight",
        // Picked by the keys: a ring in the ink, inset a little so a CHANGED frame and the pick both show; a choice is a ring, never an outline (ADR-403).
        selected &&
          "relative before:pointer-events-none before:absolute before:inset-1 before:rounded-[inherit] before:ring-4 before:ring-inset before:ring-fg",
      )}
    >
      {/* A query container for the chip row: the band, which never breaks, and not the card, which must. */}
      <header className={cx("@container -mx-2.5 -mt-10 break-inside-avoid px-2.5 pb-1.5 pt-1.5", look.band)}>
        <div className="flex flex-wrap items-baseline gap-x-2">
          {/* What a runner reads first: the table, or the counter's daily number (ADR-431). */}
          <h3 className={cx("min-w-0 wrap-break-word", figures)}>{whereParts(t).main}</h3>
          <Timer sentAt={t.sent_at} className={look.timer} />
        </div>
        <p className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-1 text-base leading-tight text-fg-2">
          {/* Its key on a keyboard or a bump bar (ADR-450): a key cap, before the state. */}
          {slot && (
            <span
              aria-hidden="true"
              className="min-w-7 shrink-0 rounded-tight border-2 border-fg-muted px-1.5 text-center text-base font-bold tabular-nums text-fg"
            >
              {slot}
            </span>
          )}
          <span className={cx(chipShape, stateChip)}>{state}</span>
          {changed === "unseen" && (
            // Flashing until it is seen; a tap on it, or on the card, is seeing it. Its own button for a keyboard.
            <button
              type="button"
              aria-label="Changed since it was sent. Mark it seen"
              onClick={() => {
                onSeen?.(t);
                actionRef.current?.focus();
              }}
              // The same box as the quiet chip it becomes, so seeing it moves nothing under a finger (KDS-3).
              className={cx(
                chipShape,
                "relative animate-pulse border border-highlight bg-highlight text-highlight-fg outline-offset-2 outline-focus after:absolute after:-inset-x-2 after:-inset-y-3 focus-visible:outline-2 motion-reduce:animate-none",
              )}
            >
              Changed
            </button>
          )}
          {changed === "seen" && <span className={cx(chipShape, "border border-highlight text-highlight-text")}>Changed</span>}
          {/* A later course or add-on, so a table sent to twice does not look like the same ticket twice (KDS-12). */}
          {chip && <span className={cx(chipShape, "border border-line-strong text-fg-2")}>{chip}</span>}
          <span className="min-w-0">
            {source}
            {/* When it was placed, where the band has the room: on 1366's 241px card the timer says
                how long, and the clock would take the chip row onto a second line (ADR-444). */}
            {placed && (
              <span className="@max-[16rem]:hidden">
                {source ? " · " : ""}
                {placed}
              </span>
            )}
          </span>
        </p>
      </header>

      {t.notes.length > 0 && <Note className="mt-2">{t.notes.join(" · ")}</Note>}

      <ul className="divide-y divide-line-soft">
        {t.lines.map((l) => {
          const voided = l.status === "voided";
          // A dish is tapped done, or back (ADR-449): never a voided one, and only by someone who may work.
          const tap = onLine && !voided ? () => onLine(t, l) : null;
          return (
            // A line is never split between columns.
            <li key={l.id} className="break-inside-avoid">
              <Dish line={l} qtyClass={look.qty} onTap={tap} disabled={disabled} pending={busy} />
            </li>
          );
        })}
      </ul>

      {stage === "preparing" && <LateBar sentAt={t.sent_at} warnAfter={warnAfter} lateAfter={lateAfter} />}

      {onAct && (
        <button ref={actionRef} type="button" disabled={disabled} onClick={() => onAct(t, stage)} className={action}>
          {readies ? <CheckIcon aria-hidden="true" size={24} strokeWidth={stroke.bold} /> : <PlayIcon aria-hidden="true" size={24} strokeWidth={stroke.bold} />}
          {busy ? (readies ? "Marking" : "Starting") : readies ? "Ready" : "Start"}
        </button>
      )}
    </article>
  );
});

interface DishProps {
  line: KitchenTicketResponse["lines"][number];
  /** The quantity's colour while it is to make: the card's (ADR-444). */
  qtyClass: string;
  /** Tapped done, or back (ADR-449); null where it may not be: voided, or someone who may only look. */
  onTap: (() => void) | null;
  /** A move is out: a tap waits. */
  disabled: boolean;
  /** This card's own move is out: its dishes dim, so a tap is seen to have gone. */
  pending: boolean;
}

/**
 * One dish on the card. A label's 1.2 (tokens.md), not the sentence's 1.35:
 * three lines with their choices hold a column of two tickets at 768 by the
 * leading, not by smaller type (ADR-444). A cook taps it done ahead of its
 * ticket (ADR-449): its quantity in green and DONE beside it, its words
 * dimmed, never struck, since struck is a void's. It is a button then, 48px
 * at the least; inside a button only inline content may go, so its parts are
 * spans laid out as blocks.
 */
function Dish({ line: l, qtyClass, onTap, disabled, pending }: DishProps) {
  const voided = l.status === "voided";
  const done = l.done && !voided;
  const body = (
    <>
      <span className={cx("min-w-6 text-kitchen font-bold leading-[1.2] tabular-nums", voided ? "line-through" : done ? "text-success" : qtyClass)}>
        {l.qty}
      </span>
      <span className="block min-w-0 flex-1">
        <span className="block text-kitchen font-semibold leading-[1.2]">
          {/* The dish is struck; the word that says so is not, and is read across the pass (KDS-13). */}
          <span className={voided ? "line-through" : undefined}>{l.name}</span>
          {done && (
            <span className="ml-2 inline-block rounded-tight bg-chip-success-bg px-2 py-px align-middle text-base font-bold uppercase text-chip-success-fg">
              Done
            </span>
          )}
        </span>
        {voided && <VoidChip reason={voidWords(l.void_reason)} />}
        <Choices modifiers={l.modifiers} voided={voided} />
        {l.notes.map((n, i) => (
          <Note key={i} className="mt-1">
            {n}
          </Note>
        ))}
      </span>
    </>
  );
  // 2px above and below: a dish with its choices is taller than 48px anyway, and a plain one is held
  // there by the button's least height, so the rows keep a ticket to a column's half (ADR-449).
  const row = cx("flex w-full gap-2 py-0.5 text-left", (voided || done) && "text-fg-muted");
  if (!onTap) return <span className={row}>{body}</span>;
  return (
    // aria-disabled, not disabled, while a move is out: a disabled button lets go of the keyboard's focus.
    <button
      type="button"
      aria-pressed={done}
      aria-disabled={disabled}
      onClick={() => {
        if (!disabled) onTap();
      }}
      className={cx(row, "min-h-tap rounded-tight outline-offset-2 outline-focus focus-visible:outline-2", pending && "opacity-60")}
    >
      {body}
    </button>
  );
}

/** VOID, and why, in a cook's words: "VOID · changed their mind" (KDS-13, ADR-446). Not struck, as its dish is. */
function VoidChip({ reason }: { reason: string | null }) {
  return (
    // On a line of its own under the struck dish, as K1 draws it; the reason wraps within it on a narrow card.
    <span className="my-0.5 block w-fit max-w-full wrap-break-word rounded-tight bg-chip-danger-bg px-2 py-px text-base font-bold text-chip-danger-fg">
      <span className="uppercase">Void</span>
      {reason && ` · ${reason}`}
    </span>
  );
}

/** How long it has waited, by the second: the one part of a card's head that moves on its own. */
function Timer({ sentAt, className }: { sentAt: string; className: string }) {
  const elapsed = useClock(1000) - Date.parse(sentAt);
  return <span className={cx("ml-auto", figures, className)}>{timerText(elapsed)}</span>;
}

/** How far a ticket in preparation is towards late, by the second: mustard, then red once late. */
function LateBar({ sentAt, warnAfter, lateAfter }: { sentAt: string; warnAfter: number; lateAfter: number }) {
  const elapsed = useClock(1000) - Date.parse(sentAt);
  return (
    <div aria-hidden="true" className="mt-2 h-2 rounded-pill bg-sunken">
      <div
        className={cx("h-2 rounded-pill", timerTone(elapsed, { warn: warnAfter, late: lateAfter }) === "late" ? "bg-rule-danger" : "bg-rule-warning")}
        style={{ width: `${latePercent(elapsed, lateAfter)}%` }}
      />
    </div>
  );
}

// A removal and an allergy, as the kitchen must not miss them (ADR-445): red, with a glyph and, for a
// screen reader, the word, so "Onion" set as a removal still reads as one.
const alertLook: Readonly<Record<ChoiceAlert["kind"], { Icon: typeof BanIcon; said: string; text: string }>> = {
  removal: { Icon: BanIcon, said: "Removal:", text: "font-semibold" },
  allergy: { Icon: TriangleAlertIcon, said: "Allergy:", text: "font-bold uppercase" },
};

/** A line's choices: the plain ones on one line, each removal or allergy on its own, red with its glyph. */
function Choices({ modifiers, voided }: { modifiers: KitchenTicketResponse["lines"][number]["modifiers"]; voided: boolean }) {
  const { plain, alerts } = choiceParts(modifiers);
  return (
    <>
      {plain && <span className="block text-xl font-normal leading-[1.2] text-fg-2">{plain}</span>}
      {alerts.map((a, i) => {
        const look = alertLook[a.kind];
        return (
          // A voided line is not made: its alerts go quiet with it.
          <span key={i} className={cx("flex items-start gap-1.5 text-xl leading-[1.2]", look.text, voided ? "text-fg-muted" : "text-danger")}>
            <look.Icon aria-hidden="true" size={20} strokeWidth={stroke.bold} className="mt-0.5 shrink-0" />
            <span>
              <span className="sr-only">{look.said} </span>
              {a.name}
            </span>
          </span>
        );
      })}
    </>
  );
}

interface NoteProps {
  className?: string;
  children: ReactNode;
}

/** An order's or a line's note: a box that starts with the word, so it reads apart from a choice without its colour. */
function Note({ className, children }: NoteProps) {
  return (
    <span className={cx("block rounded-tight bg-highlight-tint px-2 py-0.5 text-xl font-semibold leading-snug text-highlight-text", className)}>
      <span className="font-bold">Note:</span> {children}
    </span>
  );
}
