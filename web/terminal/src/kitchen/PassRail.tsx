// The pass (K1, K2; Phase 19 Task 12a, ADR-442): the tickets marked ready,
// the oldest on top (EK-1, ADR-580: the plate waiting longest is the one in
// view), each with Recall, for as long as the server keeps them to be
// recalled (thirty minutes). From 1280px it is a rail beside the board, with
// Coming next and the day's line under it; narrower, a one-line strip above
// the foot, its tickets a tap to recall. ADR-091's Ready column retires: a
// pass that is a third of the screen when it is empty wasted the screen.
//
// Recall is one tap, and the board offers Undo for five seconds after it, as
// after Ready (Phase 19 Task 14a2, ADR-450), in place of asking for a second
// tap (KDS-15): a wet tap is undone, and a deliberate one is not slowed.
// After Ready that Undo is here, on the ticket that just came onto the pass,
// in its Recall's place and its box (EK-4, ADR-587), not in a toast at the top.
//
// Where no expo serves (EK-1, ADR-580), each ticket on the pass has Served
// too, the first of the two: the station that made it takes it off the pass
// when it goes to the table, with Undo after, as the expo's Served (ADR-452).

import { CheckIcon, ConciergeBellIcon, Undo2Icon, XIcon } from "lucide-react";
import { memo, useEffect, useRef, type ReactNode } from "react";
import type { KitchenTicketResponse } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { stroke } from "../../../shared/ui/stroke";
import { useClock } from "../../../shared/use-clock";
import { portions, ticketId } from "./board-prefs";
import { AllergyMark, Dish, PassAllergies } from "./card-parts";
import { agoText, allVoided, hasAllergy, passLines, whereParts, whereText } from "./kitchen-logic";
import { offeredAt, type UndoOffers } from "./undo-logic";

/** "Ready 2m": it counts in minutes, so it looks every fifteen seconds. */
function ReadyFor({ readyAt, className }: { readyAt: string | undefined; className?: string }) {
  const now = useClock(15_000);
  return <span className={cx("shrink-0 font-semibold text-success", className)}>Ready{readyAt ? ` ${agoText(now - Date.parse(readyAt))}` : ""}</span>;
}

/** A move tapped on the pass: the one its ticket's button says it is making. */
export type PassMove = "serve" | "recall";

interface PassProps {
  /** The tickets on the pass, oldest first. */
  ready: readonly KitchenTicketResponse[];
  /** The ticket whose move is on its way. */
  busy: string | null;
  /**
   * That move, when it was tapped on the pass; null for any other (an Undo, a ticket on the board), so a
   * ticket coming back onto the pass does not say Recalling or Serving for the moment before it is done.
   */
  passMove: PassMove | null;
  /** Any move is on its way: one at a time. */
  disabled: boolean;
  /** Null for someone who may only look (ADR-180). */
  onRecall: ((t: KitchenTicketResponse) => void) | null;
  /** Null where an expo serves (ADR-452), and for someone who may only look. */
  onServe: ((t: KitchenTicketResponse) => void) | null;
  /** The board's Undos: a ticket just marked ready has its own here, in Recall's place (ADR-587). */
  offers: UndoOffers;
}

interface PassRailProps extends PassProps {
  /** Coming next and the board's pages, under the pass. */
  children?: ReactNode;
}

interface PassStripProps extends PassProps {
  /** The board's pages, at the strip's right end. */
  trailing?: ReactNode;
}

/** The rail beside the board, from 1280px wide (the `pass` width: 300 at 1366, 380 at 1920). */
export function PassRail({ ready, busy, passMove, disabled, onRecall, onServe, offers, children }: PassRailProps) {
  return (
    <aside aria-label="The pass" className="hidden min-h-0 w-pass shrink-0 flex-col gap-3 xl:flex">
      <section aria-label={`On the pass, ${ready.length}`} className="flex min-h-0 flex-1 flex-col rounded-card border border-line bg-chrome">
        <header className="flex shrink-0 items-center gap-2.5 px-4 py-3 short:py-2">
          <ConciergeBellIcon aria-hidden="true" size={22} className="shrink-0 text-fg-3" />
          <h2 className="font-title text-xl">On the pass</h2>
          <span className="ml-auto text-xl font-bold tabular-nums text-success">{ready.length}</span>
        </header>
        {ready.length === 0 ? (
          <p className="px-4 pb-4 text-lg text-fg-3">The pass is clear.</p>
        ) : (
          // Relative, as the strip's: the buttons' words for a screen reader are placed from here, in its scroll.
          <ul className="relative grid min-h-0 flex-1 content-start gap-2 overflow-y-auto px-3 pb-3">
            {ready.map((t) => {
              const id = ticketId(t);
              return (
                <li key={id}>
                  <PassCard
                    ticket={t}
                    busy={busy === id ? passMove : null}
                    disabled={disabled}
                    onRecall={onRecall}
                    onServe={onServe}
                    onUndo={offeredAt(offers, id, "pass")}
                  />
                </li>
              );
            })}
          </ul>
        )}
      </section>
      {children}
    </aside>
  );
}

interface PassCardProps {
  /** Each portion on a row of its own, as the board draws it: Cards and Lanes, which have the room (ADR-743). */
  detailed?: boolean;
  ticket: KitchenTicketResponse;
  /** This ticket's move on its way, tapped on the pass, and which. */
  busy: PassMove | null;
  disabled: boolean;
  onRecall: ((t: KitchenTicketResponse) => void) | null;
  onServe: ((t: KitchenTicketResponse) => void) | null;
  /** Ready's Undo, for five seconds after it came onto the pass: in Recall's place. The offer's own. */
  onUndo: (() => void) | null;
}

/** The pass's Served: the screen's primary, as a card's button, at the pass's 48px. */
const serveButton = cx(
  "flex min-h-tap items-center justify-center gap-2 rounded-button bg-accent font-semibold text-accent-fg hover:bg-accent-hover disabled:opacity-50 ink:border-2 ink:border-fg-muted",
  focusButton,
);

// Undo where Recall was: mustard while it asks to be pressed (tokens.md), with ink words, in Recall's box.
const undoButton = cx(
  "flex min-h-tap items-center justify-center gap-2 rounded-button bg-highlight font-semibold text-highlight-fg disabled:opacity-50",
  focusButton,
);

/** A ticket just marked ready is brought into the pass's view, scrolled or not, with its Undo. */
function useInViewWith(undo: (() => void) | null) {
  const ref = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    if (undo) ref.current?.scrollIntoView({ block: "nearest", inline: "nearest" });
  }, [undo]);
  return ref;
}

/** A ticket on the pass: where it goes, how long it has been ready, what it holds, and Served and Recall. */
export const PassCard = memo(function PassCard({ ticket: t, detailed, busy, disabled, onRecall, onServe, onUndo }: PassCardProps) {
  const undoRef = useInViewWith(onRecall ? onUndo : null);
  const where = whereParts(t);
  // Each button names its ticket to a screen reader, after the word it shows: tabbing down the rail hears
  // "Served Counter · #0010", not a run of Served and Recall (label in name holds: the word comes first).
  const named = <span className="sr-only"> {whereText(t)}</span>;
  // Every dish voided once it was on the pass: nothing to run, so Clear in Recall's place, and no Served (KDS-43, ADR-534).
  const voided = allVoided(t);
  const serve = voided ? null : onServe;
  return (
    <article
      aria-label={`${whereText(t)}, ${voided ? "voided" : "ready"}${hasAllergy(t) ? ", allergy" : ""}`}
      className={cx("rounded-card border bg-raised p-3 short:p-2.5", voided ? "border-chip-danger-border" : "border-chip-success-border")}
    >
      <div className="flex flex-wrap items-baseline gap-x-2">
        {/* The daily number large and "Counter" small, as on the board: the number is what a runner calls. */}
        <h3 className="min-w-0 flex-1 font-title text-title leading-tight">
          {where.lead && <span className="text-lg text-fg-2">{where.lead} · </span>}
          {where.main}
        </h3>
        <ReadyFor readyAt={t.ready_at} className="text-lg" />
      </div>
      {detailed && !voided ? (
        <ul className="mt-2 divide-y divide-line-soft">
          {portions(t.lines, true).map((line) => (
            <li className="py-1" key={`${line.id}-${line.unit}`}>
              <Dish line={line} onTap={null} disabled={disabled} pending={false} />
            </li>
          ))}
        </ul>
      ) : (
        <>
          <p className="mt-1 text-xl leading-snug text-fg">{voided ? "Voided: nothing to run." : passLines(t)}</p>
          <PassAllergies ticket={t} className="mt-1.5" />
        </>
      )}
      {(onRecall || serve) && (
        <div className="mt-2.5 flex gap-2 short:mt-2">
          {serve && (
            <button type="button" disabled={disabled} onClick={() => serve(t)} className={cx(serveButton, "flex-1 text-lg")}>
              <CheckIcon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
              {busy === "serve" ? "Serving" : "Served"}
              {named}
            </button>
          )}
          {onRecall && (
            // One button, Undo for five seconds and then Recall: the same element, so a focus on it stays (ADR-587).
            <button
              ref={undoRef}
              type="button"
              disabled={disabled}
              onClick={() => (onUndo ? onUndo() : onRecall(t))}
              className={
                onUndo
                  ? cx(undoButton, "flex-1 text-lg")
                  : cx(
                      "flex min-h-tap flex-1 items-center justify-center gap-2 rounded-button border border-line-strong bg-raised text-lg font-semibold hover:bg-raised-high disabled:opacity-50",
                      focusButton,
                    )
              }
            >
              {voided && !onUndo ? (
                <XIcon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
              ) : (
                <Undo2Icon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
              )}
              {onUndo ? "Undo" : voided ? (busy === "recall" ? "Clearing" : "Clear") : busy === "recall" ? "Recalling" : "Recall"}
              {named}
            </button>
          )}
        </div>
      )}
    </article>
  );
});

/**
 * The pass as a strip under 1280px (tokens.md: "On the pass: T3, T11 ·
 * Recall"): one line above the foot, oldest first, each ticket a 48px button
 * that recalls it, with Undo after (ADR-450), and where no expo serves a
 * Served beside it (ADR-580). It scrolls sideways when the pass is fuller than the
 * line, so no ticket is out of reach. The board's pages sit at its right end
 * (Task 12b). Drawn only when it has either.
 */
export function PassStrip({ ready, busy, passMove, disabled, onRecall, onServe, offers, trailing }: PassStripProps) {
  if (ready.length === 0 && !trailing) return null;
  return (
    // Named for the pass while it holds tickets; with only the pages, its nav says what it is.
    <section
      {...(ready.length > 0 ? { "aria-label": `On the pass, ${ready.length}` } : {})}
      className="flex shrink-0 items-center gap-3 border-t border-line bg-chrome px-4 py-1 xl:hidden"
    >
      {ready.length > 0 && (
        <h2 className="flex shrink-0 items-center gap-2 text-meta font-semibold uppercase text-fg-3">
          <ConciergeBellIcon aria-hidden="true" size={18} className="shrink-0" />
          On the pass
          {/* How many, as the rail says it: with no scrollbar, the count says when some are out of view (EK-9).
              The section's name says it to a screen reader already. */}
          <span aria-hidden="true" className="text-base font-bold tabular-nums text-success">
            {ready.length}
          </span>
        </h2>
      )}
      {/* Relative: the buttons' words for a screen reader are placed from here, so those scrolled out of view
          stay in the strip's scroll and do not widen the page. It scrolls with no scrollbar: a fuller pass took
          a 15px bar under the strip from the board, which then held one ticket a column at 1024 (EK-9, ADR-596).
          A finger, a wheel or a trackpad still moves it, and the count above says how many there are. */}
      <ul
        className="relative flex min-w-0 flex-1 gap-3 overflow-x-auto [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
        // A mouse's wheel turns up and down: on the strip it moves it sideways, as its bar did.
        onWheel={(e) => {
          if (Math.abs(e.deltaY) > Math.abs(e.deltaX)) e.currentTarget.scrollLeft += e.deltaY;
        }}
      >
        {ready.map((t) => {
          const id = ticketId(t);
          return (
            <li key={id} className="flex shrink-0 gap-1">
              <PassChip
                ticket={t}
                busy={busy === id ? passMove : null}
                disabled={disabled}
                onRecall={onRecall}
                onServe={onServe}
                onUndo={offeredAt(offers, id, "pass")}
              />
            </li>
          );
        })}
      </ul>
      {trailing}
    </section>
  );
}

/**
 * One ticket on the strip: where it goes and how long ready; a tap recalls it, with Undo after (ADR-450).
 * Served beside it, where no expo serves, is the primary: it is what the pass is for (ADR-580).
 */
const PassChip = memo(function PassChip({ ticket: t, busy, disabled, onRecall, onServe, onUndo }: PassCardProps) {
  const where = whereText(t);
  const voided = allVoided(t);
  const serve = voided ? null : onServe;
  const recalling = busy === "recall";
  // Just marked ready: for five seconds the button is its Undo, mustard, where its tap would recall (ADR-587).
  const undo = onRecall ? onUndo : null;
  const ref = useInViewWith(undo);
  const body = (
    <>
      {/* Said aloud first, as the button's name; the eye has the hand's place already. */}
      {onRecall && !recalling && <span className="sr-only">{undo ? "Undo " : voided ? "Clear " : "Recall "}</span>}
      <span className="font-title text-lg">{where}</span>
      {hasAllergy(t) && <AllergyMark />}
      {undo ? (
        <span aria-hidden="true" className="flex items-center gap-1 text-base font-semibold">
          <Undo2Icon size={18} strokeWidth={stroke.bold} />
          Undo
        </span>
      ) : recalling ? (
        <span className="text-base">{voided ? "Clearing" : "Recalling"}</span>
      ) : voided ? (
        <span className="text-base text-danger">Voided</span>
      ) : (
        <ReadyFor readyAt={t.ready_at} className="text-base" />
      )}
    </>
  );
  const served = serve && (
    <button type="button" disabled={disabled} onClick={() => serve(t)} className={cx(serveButton, "whitespace-nowrap px-3 text-base")}>
      <CheckIcon aria-hidden="true" size={18} strokeWidth={stroke.bold} />
      {busy === "serve" ? "Serving" : "Served"}
      <span className="sr-only"> {where}</span>
    </button>
  );
  if (!onRecall) {
    return (
      <>
        <span className="flex min-h-tap items-center gap-2 rounded-button border border-chip-success-border bg-raised px-3">{body}</span>
        {served}
      </>
    );
  }
  return (
    <>
      <button
        ref={ref}
        type="button"
        disabled={disabled}
        onClick={() => (undo ? undo() : onRecall(t))}
        className={cx(
          "flex min-h-tap items-center gap-2 whitespace-nowrap rounded-button border px-3 disabled:opacity-50",
          undo ? "border-highlight bg-highlight text-highlight-fg" : "border-chip-success-border bg-raised hover:bg-raised-high",
          focusButton,
        )}
      >
        {body}
      </button>
      {served}
    </>
  );
});
