// The pass, in the dock at the board's foot (ADR-752, 7; ADR-757): the tickets
// marked ready, oldest first (EK-1, ADR-580: the plate waiting longest is the
// one in view), for as long as the server keeps them to be recalled (thirty
// minutes). One line at every width. ADR-442's rail beside the board and its
// strip under 1280px retire: a rail was a column of tickets at 1366.
//
// Each is its name, how long it has been ready and an allergy's mark, then
// Served (where no expo serves, ADR-580) and Recall, each a button with its
// word. The name is not a button: a tap on it recalls nothing, where a tap on
// the strip's ticket did. For five seconds after Ready the two are Undo
// (EK-4, ADR-587), and a Served or a Recall has its own after it (ADR-450), so
// a wet tap is undone and a deliberate one is not slowed.

import { CheckIcon, ConciergeBellIcon, TriangleAlertIcon, Undo2Icon, XIcon } from "lucide-react";
import { memo, useEffect, useRef, type ReactNode, type RefObject } from "react";
import type { KitchenTicketResponse } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { stroke } from "../../../shared/ui/stroke";
import { useClock } from "../../../shared/use-clock";
import { ticketId } from "./board-prefs";
import { AllergyMark } from "./card-parts";
import { passButtons, passFailed, passWord, type PassButton, type PassMove } from "./dock-logic";
import { agoText, allVoided, hasAllergy, whereParts, whereText } from "./kitchen-logic";
import type { Pending, TicketButton } from "./move-queue";
import { offeredAt, type UndoOffers } from "./undo-logic";

/** "Ready 2m": it counts in minutes, so it looks every fifteen seconds. */
function ReadyFor({ readyAt, className }: { readyAt: string | undefined; className?: string }) {
  const now = useClock(15_000);
  return <span className={cx("shrink-0 font-semibold text-success", className)}>Ready{readyAt ? ` ${agoText(now - Date.parse(readyAt))}` : ""}</span>;
}

/** A ticket just marked ready is brought into the pass's view, scrolled or not, with its Undo. */
function useInViewWith(undo: (() => void) | null) {
  const ref = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    if (undo) ref.current?.scrollIntoView({ block: "nearest", inline: "nearest" });
  }, [undo]);
  return ref;
}

/**
 * When Undo's seconds are up its ticket grows by Served, which would push Recall past the line's end with nothing
 * to say so. A ticket still in view then is brought back whole; one scrolled away from is left where it is.
 */
function useWholeAfterUndo(ref: RefObject<HTMLButtonElement | null>, undoing: boolean) {
  const was = useRef(undoing);
  useEffect(() => {
    const ended = was.current && !undoing;
    was.current = undoing;
    const ticket = ref.current?.closest("article")?.getBoundingClientRect();
    const line = ref.current?.closest("ul")?.getBoundingClientRect();
    if (ended && ticket && line && ticket.left < line.right && ticket.right > line.left) {
      ref.current?.scrollIntoView({ block: "nearest", inline: "nearest" });
    }
  }, [ref, undoing]);
}

interface DockPassProps {
  /** The tickets on the pass, oldest first. */
  ready: readonly KitchenTicketResponse[];
  /** What of each ticket waits for its answer (ADR-763). */
  pending: ReadonlyMap<string, Pending>;
  /** Where on each a tap failed in the last seconds (ADR-764). */
  failed: ReadonlyMap<string, Pending>;
  /** Null for someone who may only look (ADR-180). */
  onRecall: ((t: KitchenTicketResponse) => void) | null;
  /** Null where an expo serves (ADR-452), and for someone who may only look. */
  onServe: ((t: KitchenTicketResponse) => void) | null;
  /** The board's Undos: a ticket just marked ready has its own here (ADR-587). */
  offers: UndoOffers;
}

export function DockPass({ ready, pending, failed, onRecall, onServe, offers }: DockPassProps) {
  return (
    <section aria-label={`On the pass, ${ready.length}`} className="flex min-w-0 items-center gap-2.5">
      <h2 className="flex shrink-0 items-center gap-1.5 whitespace-nowrap text-meta font-semibold uppercase text-fg-3">
        <ConciergeBellIcon aria-hidden="true" size={16} className="shrink-0" />
        {/* Held upright the bell and the count say it: the words' 80px are a third of a ticket there. */}
        <span className="upright:sr-only">On the pass</span>
        {/* How many: the line scrolls with no scrollbar, so the count says when some are out of view (EK-9).
            The section's name says it to a screen reader already. */}
        <span aria-hidden="true" className="text-base font-bold tabular-nums text-success">
          {ready.length}
        </span>
      </h2>
      {ready.length === 0 ? (
        <p className="truncate text-sm text-fg-3">The pass is clear.</p>
      ) : (
        // Relative: the buttons' words for a screen reader are placed from here, so those scrolled out of view
        // stay in this line's scroll and do not widen the page. No scrollbar: it took 15px from the board (EK-9,
        // ADR-596). A finger, a wheel or a trackpad moves it.
        <ul
          className="relative flex min-w-0 gap-2 overflow-x-auto [scrollbar-width:none] [&::-webkit-scrollbar]:hidden"
          // A mouse's wheel turns up and down: here it moves the line sideways.
          onWheel={(e) => {
            if (Math.abs(e.deltaY) > Math.abs(e.deltaX)) e.currentTarget.scrollLeft += e.deltaY;
          }}
        >
          {ready.map((t) => {
            const id = ticketId(t);
            return (
              <li key={id} className="shrink-0">
                <ReadyTicket
                  ticket={t}
                  busy={passMoveOf(pending.get(id)?.button ?? null)}
                  failed={passMoveOf(failed.get(id)?.button ?? null)}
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
  );
}

/** A move tapped on the pass. Ready was tapped on the board: a ticket says nothing of it in the moment it arrives. */
const passMoveOf = (button: TicketButton | null): PassMove | null => (button === "serve" || button === "recall" || button === "undo" ? button : null);

interface ReadyTicketProps {
  ticket: KitchenTicketResponse;
  /** This ticket's move on its way, and which: its buttons take no other. */
  busy: PassMove | null;
  /** The button whose tap failed in the last seconds (ADR-764): a warning sign, and the ticket's edge red. */
  failed: PassMove | null;
  onRecall: ((t: KitchenTicketResponse) => void) | null;
  onServe: ((t: KitchenTicketResponse) => void) | null;
  /** Ready's Undo, for five seconds after it came onto the pass. The offer's own. */
  onUndo: (() => void) | null;
}

// A ready ticket's buttons stand side by side with no gap, each 48px both ways at least. Their focus is drawn
// inside them: the line they are in scrolls, and cuts what is outside.
const passButton =
  "flex min-h-tap min-w-tap items-center justify-center gap-1.5 whitespace-nowrap px-3 text-base font-semibold -outline-offset-4 last:rounded-r-[calc(var(--radius-button)-1px)] focus-visible:outline-2 aria-disabled:opacity-50";

const faces: Readonly<Record<PassButton, string>> = {
  // The screen's primary: what the pass is for (ADR-580).
  serve: "bg-accent text-accent-fg outline-current hover:bg-accent-hover",
  recall: "border-l border-line outline-focus hover:bg-raised-high",
  clear: "border-l border-line outline-focus hover:bg-raised-high",
  // Mustard while it asks to be pressed (tokens.md), with ink words.
  undo: "bg-highlight text-highlight-fg outline-current",
};

const failedGlyph = <TriangleAlertIcon aria-hidden="true" size={16} strokeWidth={stroke.bold} className="text-danger" />;

/** One ticket on the pass: where it goes, how long it has been ready, and what may be done with it. */
const ReadyTicket = memo(function ReadyTicket({ ticket: t, busy, failed, onRecall, onServe, onUndo }: ReadyTicketProps) {
  const voided = allVoided(t);
  const buttons = passButtons({ canRecall: onRecall !== null, canServe: onServe !== null, voided, undo: onUndo !== null || busy === "undo" });
  const undoing = buttons.includes("undo");
  const ref = useInViewWith(undoing ? onUndo : null);
  useWholeAfterUndo(ref, undoing);
  // The last button is one element whatever it says, so a focus on Undo is on Recall when its seconds are up
  // (ADR-587).
  const last = buttons[buttons.length - 1];
  const { lead, main } = whereParts(t);
  // Each button names its ticket to a screen reader, after the word it shows.
  const named = <span className="sr-only"> {whereText(t)}</span>;
  return (
    <article
      data-pass={ticketId(t)}
      aria-label={`${whereText(t)}, ${voided ? "voided" : "ready"}${hasAllergy(t) ? ", allergy" : ""}`}
      className={cx(
        "flex rounded-button border bg-raised",
        failed ? "border-rule-danger" : undoing ? "border-highlight" : voided ? "border-chip-danger-border" : "border-chip-success-border",
      )}
    >
      <div className="flex min-h-tap items-center gap-2 whitespace-nowrap px-3">
        {/* As the board names it: a counter order by its daily number alone, which is what a runner calls (ADR-431). */}
        <h3 className="text-xl font-bold tracking-title tabular-nums">
          {lead && <span className="sr-only">{lead} · </span>}
          {main}
        </h3>
        {hasAllergy(t) && <AllergyMark />}
        {voided ? <span className="text-sm font-semibold text-danger">Voided</span> : <ReadyFor readyAt={t.ready_at} className="text-sm" />}
      </div>
      {buttons.includes("serve") && (
        // aria-disabled, not disabled, while its move is out: a disabled button lets go of the keyboard's focus, and
        // a tap on it would say nothing (ADR-763).
        <button type="button" aria-disabled={busy !== null} onClick={() => onServe?.(t)} className={cx(passButton, faces.serve)}>
          {passFailed("serve", failed) ? failedGlyph : <CheckIcon aria-hidden="true" size={16} strokeWidth={stroke.bold} />}
          {passWord("serve", busy)}
          {named}
        </button>
      )}
      {last && last !== "serve" && (
        <button
          ref={ref}
          type="button"
          aria-disabled={busy !== null}
          // Undo tapped, its offer is spent: a second tap on it must not be Recall's.
          onClick={() => (last === "undo" ? onUndo?.() : onRecall?.(t))}
          className={cx(passButton, faces[last])}
        >
          {passFailed(last, failed) ? (
            failedGlyph
          ) : last === "clear" ? (
            <XIcon aria-hidden="true" size={16} strokeWidth={stroke.bold} />
          ) : (
            <Undo2Icon aria-hidden="true" size={16} strokeWidth={stroke.bold} />
          )}
          {/* Under 1280px Recall is its glyph (ADR-752, 7): the word's 50px are the next ticket's name. It says Recalling
              while it is on its way. */}
          <ButtonWord folds={last === "recall" && busy !== "recall"}>{passWord(last, busy)}</ButtonWord>
          {named}
        </button>
      )}
    </article>
  );
});

/** A dock button's word: under 1280px one that folds is for a screen reader alone. */
export function ButtonWord({ folds, children }: { folds: boolean; children: ReactNode }) {
  return <span className={cx(folds && "max-xl:sr-only")}>{children}</span>;
}
