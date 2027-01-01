// One ticket on the kitchen's board (K1, K2; Phase 19 Task 13a, ADR-444):
// what it is for and how long it has waited, in a head band, then what to
// make, then the one thing to do with it next.
//
// The head band is one row of the ticket's name ("T6", "#0143"), the largest
// thing on the card, and its timer, over a chip row: the state in words, the course or
// ADD-ON when it is a later send, and where it came from and when. A 4px rule
// along the card's top is the state's colour (New mustard, Preparing blue).
// Time escalates the whole card, not just the digits: Waiting tints the band
// mustard and says WAITING; Late tints it red, edges the card in red and says
// LATE (tokens.md). A pass reads the state from across the kitchen, so it is
// never a small word alone.
//
// Under it, each dish with its choices on a line of their own, and a note in a
// box that starts with the word. Every size on the card is the display's own,
// Compact, Regular or Far (`ticket-*`, ADR-752): chosen once for how far off
// the display is read, and not a share of the screen.

import { CheckIcon, PlayIcon, Undo2Icon, XIcon } from "lucide-react";
import { memo, useRef, type ReactNode } from "react";
import type { KitchenTicketResponse } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { stroke } from "../../../shared/ui/stroke";
import { useClock } from "../../../shared/use-clock";
import { clockText } from "../../../shared/venue-text";
import {
  allVoided,
  cardTone,
  hasAllergy,
  latePercent,
  sourceParts,
  stateParts,
  stateWord,
  timerTone,
  whereParts,
  whereText,
  type CardTone,
} from "./kitchen-logic";
import type { ChangeState } from "./seen-changes";
import { useTimerTone } from "./use-timer-tone";
import { Dish, Note, Timer } from "./card-parts";
import {
  actionGlyph,
  actionInRow,
  actionRow,
  band,
  changedRing,
  chipRow,
  chipShape,
  frame,
  keyCap,
  nameFigures,
  pickedEdge,
  stageGives,
  undoInRow,
} from "./card-styles";
import { dishProgress, portions, type Portion } from "./board-prefs";
import { slotKey } from "./keys-logic";
import { focusButton } from "../../../shared/ui/focus";

/** Where a ticket on the board stands: new, or being made. */
type BoardStage = "fresh" | "preparing";

interface Look {
  /** The 4px rule along the card's top, and the card's edge. */
  card: string;
  /** The head band's ground: none while in time. */
  band: string;
  /** The state's chip. */
  chip: string;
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
    timer: "",
  },
  preparing: {
    card: "border-line border-t-rule-info",
    band: "",
    chip: "bg-chip-info-bg text-chip-info-fg",
    timer: "",
  },
  waiting: {
    card: "border-line border-t-rule-warning",
    band: "bg-chip-warning-bg",
    chip: "bg-highlight text-highlight-fg",
    timer: "text-highlight-text",
  },
  late: {
    card: "border-2 border-t-4 border-rule-danger",
    band: "bg-chip-danger-bg",
    chip: "bg-raised text-danger inset-ring inset-ring-rule-danger",
    timer: "text-danger",
  },
};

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
  /** It is arriving now: seen to land, once, by a mustard frame that fades (EK-8, ADR-594). */
  landing?: boolean;
  /** Its course, when a later one, or "Add-on" (KDS-12). */
  chip?: string | null;
  /** New tickets go straight to the pass: the button is Ready (KDS-17). */
  skipPreparing?: boolean;
  /**
   * A dish tapped done, or not after all (ADR-449). Null for someone who may
   * only look. The same function for every card.
   */
  onLine?: ((ticket: KitchenTicketResponse, line: Portion) => void) | null;
  /** Its slot, 1 to 10 (the tenth on 0), when the device has a keyboard and it is on the page in view (ADR-450, EK-9). */
  slot?: number | null;
  /** Picked by the keys: Enter or Space moves it (ADR-450). */
  selected?: boolean;
  /** Changed since it was sent (a void, a note, a move, ADR-589): flashing until seen, then said quietly (ADR-446). */
  changed?: ChangeState;
  /** It was seen: by a tap on the CHANGED chip, or anywhere on the card (the board's). The same for every card. */
  onSeen?: (ticket: KitchenTicketResponse) => void;
  /**
   * Undo, for five seconds after a recall brought it back to the board: beside its button, on the ticket and
   * not in a toast at the top (EK-4, ADR-587). The offer's own, so the card is drawn again only as it comes and goes.
   */
  onUndo?: (() => void) | null;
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
  landing = false,
  chip = null,
  skipPreparing = false,
  changed = null,
  onSeen,
  onLine = null,
  slot = null,
  selected = false,
  onUndo = null,
}: TicketCardProps) {
  const progress = dishProgress(t);
  const timed = useTimerTone(t.sent_at, warnAfter, lateAfter);
  // Every dish voided: nothing to make, so it stays calm, says VOIDED, and its button clears it (KDS-43, ADR-533).
  const voided = allVoided(t);
  const tone = voided ? "calm" : timed;
  const look = looks[cardTone(stage, tone)];
  const state = stateWord(stage, tone);
  const words = stateParts(stage, tone);
  const placed = clockText(new Date(t.sent_at), null).split(" · ")[1] ?? "";
  const source = sourceParts(t);
  // Who sent it and when: what a narrow band drops first (KDS-27).
  const after = [source.by, placed].filter(Boolean).join(" · ");
  // New in its first minute is solid mustard (KDS-1); once Waiting or Late, the time speaks first.
  const stateChip = voided
    ? "bg-chip-danger-bg text-chip-danger-fg"
    : isNew && tone === "calm" && stage === "fresh"
      ? "bg-highlight text-highlight-fg"
      : look.chip;
  const readies = stage === "preparing" || skipPreparing;
  // Where a keyboard goes once CHANGED is seen: the chip it was on goes quiet and is no longer a button.
  const actionRef = useRef<HTMLButtonElement>(null);

  return (
    <article
      aria-label={`${whereText(t)}, ${voided ? "voided" : state.toLowerCase()}${changed ? ", changed" : ""}${hasAllergy(t) ? ", allergy" : ""}${chip ? `, ${chip}` : ""}${slot ? `, key ${slotKey(slot)}` : ""}${selected ? ", picked" : ""}`}
      // A ticket taller than its column goes on into the next (TicketFlow.tsx): each part is a card
      // of its own (its edge, rule and padding cloned), and each part after the first keeps a strip
      // at its top where "T6 · continued" is laid. The first part's band is pulled up into that strip.
      // A change not yet seen frames the card in mustard: it asks to be looked at (tokens.md). A ring inside the
      // edge, laid over the card so the band does not hide it, where one outside would be cut by the board's
      // edge; never an outline, which is focus's (ADR-403).
      className={cx(
        frame,
        selected ? pickedEdge(cardTone(stage, tone) === "late") : look.card,
        changed === "unseen" && changedRing(selected),
        // Landing, its frame is its last child, laid over it (EK-8, ADR-594).
        landing && "relative",
      )}
    >
      {/* A query container for the chip row: the band, which never breaks, and not the card, which must. */}
      {/* Preparing, the bar towards late takes the band's foot, in its padding's place, so it costs no height. */}
      <header className={cx(band, stage === "preparing" && !voided ? "pb-0" : "pb-1.5", look.band)}>
        {/* 6px apart, not 8: "#0002 10:08" holds one row on 1366's card (KDS-27). */}
        <div className="flex flex-wrap items-baseline gap-x-1.5">
          {/* What a runner reads first: the table, or the counter's daily number (ADR-431). */}
          <h3 className={cx("min-w-0 wrap-break-word", nameFigures)}>{whereParts(t).main}</h3>
          <Timer sentAt={t.sent_at} className={look.timer} />
        </div>
        <p className={chipRow}>
          {/* Its key on a keyboard or a bump bar (ADR-450): a key cap, before the state. */}
          {slot && (
            <span aria-hidden="true" className={keyCap}>
              {slotKey(slot)}
            </span>
          )}
          {/* Waiting or Late, a band under 20rem says the time alone: the bar and the button say the stage (KDS-27). */}
          <span className={cx(chipShape, stateChip)}>
            {voided ? "Voided" : (words.time ?? words.stage)}
            {/* The stage after the time, "WAITING · NEW", at every width (EK-9, ADR-596). It gives way, the time
                said alone as its row held before and the button saying the stage, where the row has no room for
                it and the source too: under 20rem beside another chip (CHANGED, a course), and under 17rem (1366)
                beside its key's cap, where WAITING · PREPARING and the cap would leave the source nothing. */}
            {!voided && words.time && <span className={stageGives(Boolean(changed || chip), slot !== null)}> · {words.stage}</span>}
          </span>
          {changed === "unseen" && (
            // Flashing until it is seen; a tap on it, or on the card, is seeing it. Its own button for a keyboard.
            <button
              type="button"
              aria-label="Changed since it was sent. Mark it seen"
              onClick={() => {
                onSeen?.(t);
                actionRef.current?.focus();
              }}
              // The same box as the quiet chip it becomes, so seeing it moves nothing under a finger (KDS-3). Its tap
              // is 48px at every size, and reaches up over the name, not down over the first dish, which is tapped too.
              className={cx(
                chipShape,
                cx(
                  "relative animate-pulse bg-highlight text-highlight-fg after:absolute after:-inset-x-2 after:-top-5 after:-bottom-3 motion-reduce:animate-none",
                  focusButton,
                ),
              )}
            >
              Changed
            </button>
          )}
          {changed === "seen" && <span className={cx(chipShape, "text-highlight-text inset-ring inset-ring-highlight")}>Changed</span>}
          {/* A later course or add-on, so a table sent to twice does not look like the same ticket twice (KDS-12). */}
          {chip && <span className={cx(chipShape, "text-fg-2 inset-ring inset-ring-line-strong")}>{chip}</span>}
          {/* Under 20rem it takes the room the chips leave and is cut short, never a second line: a waiting
              ticket keeps its stage, and the row its one line (EK-9, ADR-596). */}
          <span className="min-w-0 @max-[20rem]:flex-1 @max-[20rem]:basis-0 @max-[20rem]:truncate">
            {source.what}
            {/* Who sent it and when it was placed, where the band has the room (20rem, wider than the
                cards at 1024, 1280 and 1366): there the timer says how long, and the name and the clock
                take a Late chip row onto a second line, which costs a column its second ticket
                (ADR-444; KDS-27, ADR-506). */}
            {after && (
              <span className="@max-[20rem]:hidden">
                {source.what ? " · " : ""}
                {after}
              </span>
            )}
          </span>
        </p>
        {stage === "preparing" && !voided && <LateBar sentAt={t.sent_at} warnAfter={warnAfter} lateAfter={lateAfter} />}
      </header>

      {t.notes.length > 0 && <Note className="mt-1.5">{t.notes.join(" · ")}</Note>}

      {/* From Start on, whatever is made: a line that came with the first dish ticked would push every row under it
          down, and the board holds the next tap while its cards move (KDS-3). */}
      {stage === "preparing" && progress.total > 1 && (
        <p className="pt-1 text-ticket-sub font-semibold leading-tight tabular-nums text-fg-3">
          {progress.completed} of {progress.total} done
        </p>
      )}
      <ul className="divide-y divide-line-soft">
        {portions(t.lines).map((l) => {
          const voided = l.status === "voided";
          // A dish is tapped done, or back (ADR-449): never a voided one, and only by someone who may work. On a New
          // ticket too: a station that skips Preparing, as a bar does, has no other kind (ADR-451).
          const works = Boolean(onLine) && !voided;
          // A big line's row marks its next portion made, and its minus takes the last made back (ADR-749).
          const { next, last } = l.count ?? { next: null, last: null };
          const more = l.count ? (next !== null ? () => onLine?.(t, { ...l, unit: next, done: false }) : null) : () => onLine?.(t, l);
          const back = last !== null ? () => onLine?.(t, { ...l, unit: last, done: true }) : null;
          return (
            // A line is never split between columns.
            <li key={l.row} className="break-inside-avoid">
              <Dish line={l} onTap={works ? more : null} onBack={works ? back : null} works={works} disabled={disabled} pending={busy} />
            </li>
          );
        })}
      </ul>

      {onAct && (
        <ActionRow undo={onUndo} disabled={disabled} where={whereText(t)}>
          {/* Not disabled while an action runs: a disabled button drops the focus to the page, and a
              keyboard's Enter on Start lost its place on the board (TECH-38). It says so and does nothing. */}
          <button
            ref={actionRef}
            type="button"
            aria-disabled={disabled || undefined}
            onClick={disabled ? undefined : () => onAct(t, stage)}
            className={actionInRow}
          >
            {voided ? (
              <XIcon aria-hidden="true" strokeWidth={stroke.bold} className={actionGlyph} />
            ) : readies ? (
              <CheckIcon aria-hidden="true" strokeWidth={stroke.bold} className={actionGlyph} />
            ) : (
              <PlayIcon aria-hidden="true" strokeWidth={stroke.bold} className={actionGlyph} />
            )}
            {voided ? (busy ? "Clearing" : "Clear") : busy ? (readies ? "Marking" : "Starting") : readies ? "Ready" : "Start"}
          </button>
        </ActionRow>
      )}
      {/* Seen to land: the mustard ring a change not yet seen takes, held and then faded, once. Opacity alone, so
          it plays where motion is reduced, and nothing moves: the board measures where its cards are (TicketFlow),
          and a card moving as it lands would read as the board moving. A child of its own, laid over the band as
          the card's last: the card's two rings, the pick's and a change's, are its pseudo-elements. */}
      {landing && <span aria-hidden="true" className="pointer-events-none absolute inset-0 animate-land rounded-[inherit] ring-4 ring-inset ring-highlight" />}
    </article>
  );
});

interface ActionRowProps {
  /** The recall's Undo, while it is offered; null for the one button alone. */
  undo: (() => void) | null;
  disabled: boolean;
  /** The ticket, said after Undo to a screen reader, as the pass's buttons say theirs. */
  where: string;
  children: ReactNode;
}

/**
 * The card's button, and for five seconds Undo before it in the same row (ADR-587). Always the one row, the button
 * in the same place in it, so the button is the same element as Undo comes and goes: a keyboard's focus on Start
 * stays on Start.
 */
function ActionRow({ undo, disabled, where, children }: ActionRowProps) {
  return (
    <div className={actionRow}>
      {/* aria-disabled, not disabled, while a move is out: a disabled button lets go of the keyboard's focus. */}
      {undo && (
        <button type="button" aria-disabled={disabled || undefined} onClick={disabled ? undefined : undo} className={undoInRow}>
          <Undo2Icon aria-hidden="true" strokeWidth={stroke.bold} className={actionGlyph} />
          Undo
          <span className="sr-only"> {where}</span>
        </button>
      )}
      {children}
    </div>
  );
}

/**
 * How far a ticket in preparation is towards late, by the second: mustard,
 * then red once late. A 4px line across the head band's foot, edge to edge,
 * 2px under the chip row: the 6px the band's padding would take (KDS-27).
 */
function LateBar({ sentAt, warnAfter, lateAfter }: { sentAt: string; warnAfter: number; lateAfter: number }) {
  const elapsed = useClock(1000) - Date.parse(sentAt);
  return (
    <div aria-hidden="true" className="-mx-ticket-pad mt-0.5 h-1 bg-sunken">
      <div
        className={cx("h-1", timerTone(elapsed, { warn: warnAfter, late: lateAfter }) === "late" ? "bg-rule-danger" : "bg-rule-warning")}
        style={{ width: `${latePercent(elapsed, lateAfter)}%` }}
      />
    </div>
  );
}
