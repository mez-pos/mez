// One ticket on the kitchen's board (K1, K2; Phase 19 Task 13a, ADR-444):
// what it is for and how long it has waited, in a head band, then what to
// make, then the one thing to do with it next.
//
// The head band is one row of the ticket's name ("T6", "#0143"), the largest
// thing on the card, and its timer, over a chip row: one word, CHANGED, the
// course or ADD-ON when it is a later send, and its source, which starts with
// how far the ticket is and who sent it, and is cut short, never wrapped. The band's ground is
// its word's (ADR-752, 4): New the card's own, Preparing blue, Waiting mustard,
// Late red. Late alone is loud: its timer is filled and the card edged in red,
// so which is worse is said by the fill, not by the hue alone (tokens.md).
//
// Under it, each dish with its choices on one line, and a note in a box that
// starts with the word; then the one button, a bar across the card's foot, blue
// once a cook has begun the ticket (ADR-767), and in the screen's primary only
// on the card picked by the keys. Every size on the
// card is the display's own, Compact, Regular or Far (`ticket-*`, ADR-752):
// chosen once for how far off the display is read, and not a share of the
// screen.

import { CheckIcon, PlayIcon, TriangleAlertIcon, Undo2Icon, XIcon } from "lucide-react";
import { memo, useRef, type ReactNode } from "react";
import type { KitchenTicketResponse } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { stroke } from "../../../shared/ui/stroke";
import { allVoided, cardTone, hasAllergy, isBegun, isTakeaway, madeText, sourceText, stateWord, whereParts, whereText, type CardTone } from "./kitchen-logic";
import type { ChangeState } from "./seen-changes";
import { useTimerTone } from "./use-timer-tone";
import { CardName, Dish, Note, Source } from "./card-parts";
import {
  actionGlyph,
  actionInRow,
  actionRow,
  band,
  bareEnd,
  bareFoot,
  changedRing,
  chipInfo,
  chipLate,
  chipNew,
  chipQuiet,
  chipRow,
  chipShape,
  chipWaiting,
  frame,
  lateEdge,
  lateTimer,
  pickedEdge,
  undoInRow,
} from "./card-styles";
import { dishProgress, portions, type Portion } from "./board-prefs";
import { slotKey } from "./keys-logic";
import type { Pending, TicketButton } from "./move-queue";
import { failedAt } from "./failures";
import { focusButton } from "../../../shared/ui/focus";

/** Where a ticket on the board stands: new, or being made. */
type BoardStage = "fresh" | "preparing";

interface Look {
  /** The card's edge. */
  card: string;
  /** The head band's ground, and the line under it. */
  band: string;
  /** Its word's chip. */
  chip: string;
  /** The timer's digits. */
  timer: string;
}

// tokens.md, "A kitchen card": the band's ground is its word's, and its edge and its line are that colour's rule,
// faint. A tinted band's chip is outlined on the card's own ground, and New's, which has no band, in no colour.
const looks: Readonly<Record<CardTone, Look>> = {
  fresh: { card: "border-line", band: "border-line", chip: chipQuiet, timer: "" },
  preparing: { card: "border-rule-info/30", band: "border-rule-info/30 bg-chip-info-bg", chip: chipInfo, timer: "" },
  waiting: { card: "border-rule-warning/30", band: "border-rule-warning/30 bg-chip-warning-bg", chip: chipWaiting, timer: "text-highlight-text" },
  late: { card: lateEdge, band: "border-rule-danger/30 bg-chip-danger-bg", chip: chipLate, timer: lateTimer },
};

/** The card's button while its own move is on its way; one from elsewhere (an Undo, the pass) leaves it its word. */
const moving: Readonly<Partial<Record<TicketButton, string>>> = { start: "Starting", ready: "Marking", clear: "Clearing" };

interface TicketCardProps {
  ticket: KitchenTicketResponse;
  stage: BoardStage;
  /** Who sent it, as this board calls them (senderNames); empty for a guest's phone. */
  by: string;
  /** The station's two times, in minutes (ADR-447): Waiting from warnAfter, Late from lateAfter. */
  warnAfter: number;
  lateAfter: number;
  /** This ticket's own move, sent or waiting its turn (ADR-763): its button says so, and it takes no other. */
  busy: TicketButton | null;
  /** The dishes whose taps are on their way, by row; null for none. */
  rows: ReadonlySet<string> | null;
  /** Where on it a tap failed in the last seconds (ADR-764); null for nowhere. */
  failed?: Pending | null;
  /**
   * Start or Ready: what this ticket's state does. Null for someone who may
   * only look (ADR-180). The same function for every card, so a card is drawn
   * again only when it changes.
   */
  onAct: ((ticket: KitchenTicketResponse, stage: BoardStage) => void) | null;
  /** It arrived in the last minute: its New is solid, not outlined (KDS-1). */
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
  /**
   * Its slot, 1 to 10 (the tenth on 0), when the device has a keyboard and it is on the page in view (ADR-450,
   * EK-9); 0 when the device has one and this card has no key.
   */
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
 * does: its digits are a leaf that ticks by itself, so a board
 * of twenty tickets is not twenty cards redrawn every second (TECH-19).
 */
export const TicketCard = memo(function TicketCard({
  ticket: t,
  stage,
  by,
  warnAfter,
  lateAfter,
  busy,
  rows,
  failed = null,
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
  // Nothing to make has no stage to say: the card's own ground, as New's.
  const look = looks[voided ? "fresh" : cardTone(stage, tone)];
  const state = voided ? "Voided" : stateWord(stage, tone);
  const made = madeText({ stage, tone, completed: progress.completed, total: progress.total, skipPreparing });
  // New in its first minute is solid (KDS-1); once Waiting or Late, the time speaks first.
  const stateChip = voided ? "bg-chip-danger-bg text-chip-danger-fg" : isNew && tone === "calm" && stage === "fresh" ? chipNew : look.chip;
  const readies = stage === "preparing" || skipPreparing;
  // Its Ready alone is blue: a dish ticked before Start leaves Start as it is (ADR-767, 1).
  const started = !voided && readies && isBegun({ stage, completed: progress.completed });
  const actionFailed = failedAt(failed, voided ? "clear" : readies ? "ready" : "start");
  // While its move is out the button says that move, whatever the card has become since: a Start waiting its turn
  // on a ticket another screen has started is not a Ready (ADR-763).
  const word = (busy && moving[busy]) ?? (voided ? "Clear" : readies ? "Ready" : "Start");
  // Where a keyboard goes once CHANGED is seen: the chip it was on goes quiet and is no longer a button.
  const actionRef = useRef<HTMLButtonElement>(null);

  return (
    <article
      aria-label={`${whereText(t)}, ${state.toLowerCase()}${made ? `, ${made.toLowerCase()}` : ""}${changed ? ", changed" : ""}${hasAllergy(t) ? ", allergy" : ""}${isTakeaway(t) ? ", takeaway" : ""}${chip ? `, ${chip}` : ""}${slot ? `, key ${slotKey(slot)}` : ""}${selected ? ", picked" : ""}`}
      // A ticket taller than its column goes on into the next (TicketFlow.tsx): each part is a card
      // of its own (its edge and padding cloned), and each part after the first keeps a strip
      // at its top where "T6 · continued" is laid. The first part's band is pulled up into that strip.
      // Each part before the last keeps one at its foot, where the board says it goes on (card-styles.ts).
      // A change not yet seen frames the card in mustard: it asks to be looked at (tokens.md). A ring inside the
      // edge, laid over the card so the band does not hide it, where one outside would be cut by the board's
      // edge; never an outline, which is focus's (ADR-403).
      className={cx(
        frame,
        !onAct && bareFoot,
        selected ? pickedEdge : look.card,
        changed === "unseen" && changedRing(selected ? "picked" : tone === "late" ? "late" : "calm"),
        // Landing, its frame is its last child, laid over it (EK-8, ADR-594).
        landing && "relative",
      )}
    >
      <header className={cx(band, look.band)}>
        <CardName name={whereParts(t).main} slot={slot} sentAt={t.sent_at} timer={look.timer} allergy={hasAllergy(t)} takeaway={isTakeaway(t)} />
        <p className={chipRow}>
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
              // The same box as the quiet chip it becomes, so seeing it moves nothing under a finger (KDS-3). Its tap
              // is 48px at every size, and reaches up over the name, not down over the first dish, which is tapped too.
              className={cx(
                chipShape,
                cx(
                  "relative animate-ask bg-highlight text-highlight-fg after:absolute after:-inset-x-2 after:-top-6.5 after:-bottom-1.5 motion-reduce:animate-none",
                  focusButton,
                ),
              )}
            >
              Changed
            </button>
          )}
          {changed === "seen" && <span className={cx(chipShape, "text-highlight-text inset-ring inset-ring-highlight")}>Changed</span>}
          {/* A later course or add-on, so a table sent to twice does not look like the same ticket twice (KDS-12). */}
          {chip && <span className={cx(chipShape, chipQuiet)}>{chip}</span>}
          <Source far={made} from={sourceText(t, by)} allergy={hasAllergy(t)} takeaway={isTakeaway(t)} />
        </p>
      </header>

      {t.notes.length > 0 && <Note className="mt-1.5">{t.notes.join(" · ")}</Note>}

      <ul className={cx("divide-y divide-line", !onAct && bareEnd)}>
        {portions(t.lines).map((l) => {
          const voided = l.status === "voided";
          // A dish is tapped done, or back (ADR-449): never a voided one, and only by someone who may work. On a New
          // ticket too: a station that skips Preparing, as a bar does, has no other kind (ADR-451).
          const works = Boolean(onLine) && !voided;
          // A line of two or more marks its next portion made, and its minus takes the last made back (ADR-753).
          const { next, last } = l.count ?? { next: null, last: null };
          const more = l.count ? (next !== null ? () => onLine?.(t, { ...l, unit: next, done: false }) : null) : () => onLine?.(t, l);
          const back = last !== null ? () => onLine?.(t, { ...l, unit: last, done: true }) : null;
          return (
            // A line is never split between columns.
            <li key={l.row} data-dishes={voided ? 0 : l.qty} className="break-inside-avoid">
              <Dish
                line={l}
                onTap={works ? more : null}
                onBack={works ? back : null}
                works={works}
                pending={busy !== null || (rows?.has(l.row) ?? false)}
                failed={failed?.rows.has(l.row) ?? false}
              />
            </li>
          );
        })}
      </ul>

      {onAct && (
        <ActionRow undo={onUndo} busy={busy} failed={failedAt(failed, "undo")} where={whereText(t)}>
          {/* Not disabled while an action runs: a disabled button drops the focus to the page, and a
              keyboard's Enter on Start lost its place on the board (TECH-38). It says so, and the board takes a second
              tap as the first (ADR-763). */}
          <button
            ref={actionRef}
            type="button"
            aria-disabled={busy !== null || undefined}
            onClick={() => onAct(t, stage)}
            className={actionInRow({ picked: selected, failed: actionFailed, started })}
          >
            {actionFailed ? (
              <TriangleAlertIcon aria-hidden="true" strokeWidth={stroke.bold} className={actionGlyph} />
            ) : voided ? (
              <XIcon aria-hidden="true" strokeWidth={stroke.bold} className={actionGlyph} />
            ) : (busy === "start" ? false : readies) ? (
              <CheckIcon aria-hidden="true" strokeWidth={stroke.bold} className={actionGlyph} />
            ) : (
              <PlayIcon aria-hidden="true" strokeWidth={stroke.bold} className={actionGlyph} />
            )}
            {word}
          </button>
        </ActionRow>
      )}
      {/* Seen to land: the mustard ring a change not yet seen takes, held and then faded, once. Opacity alone, so
          it plays where motion is reduced, and nothing moves: the board measures where its cards are (TicketFlow),
          and a card moving as it lands would read as the board moving. A child of its own, laid over the band as
          the card's last: the card's two rings, the pick's and a change's, are its pseudo-elements. */}
      {landing && (
        <span
          aria-hidden="true"
          className="pointer-events-none absolute inset-0 box-decoration-clone animate-land rounded-[inherit] ring-4 ring-inset ring-highlight"
        />
      )}
    </article>
  );
});

interface ActionRowProps {
  /** The recall's Undo, while it is offered; null for the one button alone. */
  undo: (() => void) | null;
  /** The ticket's move on its way; an Undo's own keeps it in the row, saying so, with its offer spent. */
  busy: TicketButton | null;
  /** The Undo's tap failed in the last seconds, and it is offered again (ADR-764). */
  failed: boolean;
  /** The ticket, said after Undo to a screen reader, as the pass's buttons say theirs. */
  where: string;
  children: ReactNode;
}

/**
 * The card's button, and for five seconds Undo before it in the same row (ADR-587). Always the one row, the button
 * in the same place in it, so the button is the same element as Undo comes and goes: a keyboard's focus on Start
 * stays on Start.
 */
function ActionRow({ undo, busy, failed, where, children }: ActionRowProps) {
  return (
    <div className={actionRow}>
      {/* aria-disabled, not disabled, while a move is out: a disabled button lets go of the keyboard's focus. */}
      {(undo || busy === "undo") && (
        <button
          type="button"
          aria-disabled={busy !== null || undefined}
          onClick={undo ?? undefined}
          className={failed ? actionInRow({ failed: true }) : undoInRow}
        >
          {failed ? (
            <TriangleAlertIcon aria-hidden="true" strokeWidth={stroke.bold} className={actionGlyph} />
          ) : (
            <Undo2Icon aria-hidden="true" strokeWidth={stroke.bold} className={actionGlyph} />
          )}
          {busy === "undo" ? "Undoing" : "Undo"}
          <span className="sr-only"> {where}</span>
        </button>
      )}
      {children}
    </div>
  );
}
