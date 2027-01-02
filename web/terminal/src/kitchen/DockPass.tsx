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
//
// Too full for that, they turn small (KDS-50, ADR-767): the name over the
// minutes, as many as fit, then "+7 more". A tap on one, or on "more", opens
// the pass as a list with every button (PassList.tsx), and moves nothing. One
// with its Undo on offer, or whose tap failed, stays wide and in view.

import { CheckIcon, ConciergeBellIcon, TriangleAlertIcon, Undo2Icon, XIcon } from "lucide-react";
import { memo } from "react";
import type { KitchenTicketResponse } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { stroke } from "../../../shared/ui/stroke";
import { useClock } from "../../../shared/use-clock";
import { ticketId } from "./board-prefs";
import { AllergyMark } from "./card-parts";
import { GlyphWord, glyphWordPad, opens } from "./Dock";
import { passButtons, passFailed, passTone, passWord, type PassButton, type PassMove, type PassTone } from "./dock-logic";
import { agoText, allVoided, hasAllergy, whereParts, whereText } from "./kitchen-logic";
import type { Pending, TicketButton } from "./move-queue";
import { offeredAt, type UndoOffers } from "./undo-logic";
import { usePassFit } from "./use-pass-fit";

/** How long a ticket has been ready: "7m", and its tone. No words for one with no time. */
export interface ReadyAge {
  readonly ago: string | null;
  readonly tone: PassTone;
}

/** A ticket's minutes on the pass, and their tone (KDS-49). */
export function readyAge(t: Pick<KitchenTicketResponse, "ready_at">, now: number): ReadyAge {
  if (!t.ready_at) return { ago: null, tone: "fresh" };
  const elapsed = now - Date.parse(t.ready_at);
  return { ago: agoText(elapsed), tone: passTone(elapsed) };
}

const ageTones: Readonly<Record<PassTone, string>> = {
  fresh: "font-semibold text-success",
  cooling: "font-bold text-highlight-text",
  // Filled, as a Late card's timer is (`lateTimer`): told from going cold by more than the hue.
  cold: "rounded-tight bg-danger px-1.5 font-bold text-canvas",
};

/** "Ready 7m", or on a small ticket "7m" and the word for a screen reader: mustard from five minutes, filled red from ten. */
export function ReadyFor({ ago, tone, small = false, className }: ReadyAge & { small?: boolean; className?: string }) {
  return (
    <span className={cx("shrink-0 whitespace-nowrap tabular-nums", ageTones[tone], className)}>
      <span className={cx(small && ago && "sr-only")}>Ready{ago && " "}</span>
      {ago}
    </span>
  );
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
  /** Opens the pass as a list, at a ticket, or at its top from "+7 more". */
  onOpen: (at: string | null) => void;
  /** A ticket changed its size: a tap just after is held (KDS-3). */
  onMoved: () => void;
  /** The board's Undos: a ticket just marked ready has its own here (ADR-587). */
  offers: UndoOffers;
}

export function DockPass({ ready, pending, failed, onRecall, onServe, onOpen, onMoved, offers }: DockPassProps) {
  // It counts in minutes, so it looks every fifteen seconds.
  const now = useClock(15_000);
  const tickets = ready.map((t) => {
    const id = ticketId(t);
    const busy = passMoveOf(pending.get(id)?.button ?? null);
    const failedAt = passMoveOf(failed.get(id)?.button ?? null);
    const onUndo = offeredAt(offers, id, "pass");
    const face = { ticket: t, busy, ...readyAge(t, now) };
    return {
      id,
      says: allVoided(t) ? "voided" : face.tone,
      keep: failedAt !== null || (onRecall !== null && (onUndo !== null || busy === "undo")),
      small: face,
      wide: { ...face, failed: failedAt, onRecall, onServe, onUndo },
    };
  });
  const { section, ruler, faces } = usePassFit(tickets, onMoved);
  const hidden = tickets.filter((t) => faces.get(t.id) === "hidden").length;
  return (
    <section ref={section} aria-label={`On the pass, ${ready.length}`} className="relative flex min-w-0 items-center gap-2.5">
      <h2 className="flex shrink-0 items-center gap-1.5 whitespace-nowrap text-meta font-semibold uppercase text-fg-3">
        <ConciergeBellIcon aria-hidden="true" size={16} className="shrink-0" />
        {/* Held upright the bell and the count say it: the words' 80px are a third of a ticket there. */}
        <span className="upright:sr-only">On the pass</span>
        {/* How many, in view or not (EK-9). The section's name says it to a screen reader already. */}
        <span aria-hidden="true" className="text-base font-bold tabular-nums text-success">
          {ready.length}
        </span>
      </h2>
      {ready.length === 0 ? (
        <p className="truncate text-sm text-fg-3">The pass is clear.</p>
      ) : (
        <ul className="relative flex min-w-0 gap-2 overflow-hidden">
          {tickets.map(({ id, small, wide }) => {
            const face = faces.get(id) ?? "wide";
            if (face === "hidden") return null;
            return (
              <li key={id} className="shrink-0">
                {face === "small" ? <SmallTicket id={id} {...small} onOpen={onOpen} /> : <ReadyTicket id={id} {...wide} />}
              </li>
            );
          })}
          {hidden > 0 && (
            <li className="shrink-0">
              <MoreButton count={hidden} onOpen={onOpen} />
            </li>
          )}
        </ul>
      )}
      {/* The ruler (use-pass-fit.ts): each ticket in both its faces and the widest "more", neither seen, heard nor tapped. */}
      <div ref={ruler} aria-hidden="true" className="pointer-events-none invisible absolute top-0 left-0 h-0 w-0 overflow-hidden">
        <div className="flex w-max gap-2">
          {tickets.map(({ id, wide }) => (
            <ReadyTicket key={id} id={null} {...wide} />
          ))}
        </div>
        <div className="flex w-max gap-2">
          {tickets.map(({ id, small }) => (
            <SmallTicket key={id} id={null} {...small} onOpen={onOpen} />
          ))}
        </div>
        <div className="w-max">
          <MoreButton count={ready.length} onOpen={onOpen} />
        </div>
      </div>
    </section>
  );
}

/** A move tapped on the pass. Ready was tapped on the board: a ticket says nothing of it in the moment it arrives. */
export const passMoveOf = (button: TicketButton | null): PassMove | null => (button === "serve" || button === "recall" || button === "undo" ? button : null);

/** How many more are ready than the line shows. */
function MoreButton({ count, onOpen }: { count: number; onOpen: (at: string | null) => void }) {
  return (
    <button
      type="button"
      data-pass-more
      aria-haspopup="dialog"
      onClick={opens(() => onOpen(null))}
      className="flex min-h-tap items-center whitespace-nowrap rounded-button border border-line-strong bg-raised px-3 text-base font-bold tabular-nums -outline-offset-4 outline-focus hover:bg-raised-high focus-visible:outline-2"
    >
      +{count} more<span className="sr-only"> on the pass</span>
    </button>
  );
}

interface SmallTicketProps extends ReadyAge {
  /** Null on the ruler. */
  id: string | null;
  ticket: KitchenTicketResponse;
  busy: PassMove | null;
  onOpen: (at: string | null) => void;
}

/** One ticket on a full pass: its name over its minutes. A tap moves nothing: it opens the list at it. */
const SmallTicket = memo(function SmallTicket({ id, ticket: t, busy, ago, tone, onOpen }: SmallTicketProps) {
  const voided = allVoided(t);
  const { lead, main } = whereParts(t);
  return (
    <button
      type="button"
      data-pass={id ?? undefined}
      aria-haspopup="dialog"
      onClick={opens(() => onOpen(id))}
      className={cx(
        "flex min-h-tap min-w-tap flex-col items-start justify-center gap-px rounded-button border bg-raised px-2.5 leading-[1.15] -outline-offset-4 outline-focus hover:bg-raised-high focus-visible:outline-2",
        voided ? "border-chip-danger-border" : "border-chip-success-border",
        // On its way: dim, and no wider, since a word for it would move the others.
        busy && "opacity-50",
      )}
    >
      <span className="flex items-center gap-1.5 whitespace-nowrap text-lg font-bold leading-[1.15] tracking-title tabular-nums">
        {lead && <span className="sr-only">{lead} · </span>}
        {main}
        {hasAllergy(t) && <AllergyMark sign />}
      </span>
      {voided ? (
        <span className="text-sm font-semibold leading-[1.15] text-danger">Voided</span>
      ) : (
        <ReadyFor ago={ago} tone={tone} small className="text-sm leading-[1.15]" />
      )}
    </button>
  );
});

interface ReadyTicketProps extends ReadyAge {
  /** Null on the ruler. */
  id: string | null;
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
// inside them: the line they are in cuts what is outside.
const passButton =
  "flex min-h-tap min-w-tap items-center justify-center gap-1.5 whitespace-nowrap text-base font-semibold -outline-offset-4 last:rounded-r-[calc(var(--radius-button)-1px)] focus-visible:outline-2 aria-disabled:opacity-50";

const faces: Readonly<Record<PassButton, string>> = {
  // The screen's primary: what the pass is for (ADR-580).
  serve: "bg-accent text-accent-fg outline-current hover:bg-accent-hover",
  recall: "border-l border-line outline-focus hover:bg-raised-high",
  clear: "border-l border-line outline-focus hover:bg-raised-high",
  // Mustard while it asks to be pressed (tokens.md), with ink words.
  undo: "bg-highlight text-highlight-fg outline-current",
};

const glyphs = { serve: CheckIcon, recall: Undo2Icon, undo: Undo2Icon, clear: XIcon } as const satisfies Record<PassButton, unknown>;

/** A pass button's glyph: a warning sign for as long as its tap has failed (ADR-764). */
export function PassGlyph({ button, failed }: { button: PassButton; failed: PassMove | null }) {
  const wrong = passFailed(button, failed);
  const Icon = wrong ? TriangleAlertIcon : glyphs[button];
  return <Icon aria-hidden="true" size={16} strokeWidth={stroke.bold} className={cx("shrink-0", wrong && "text-danger")} />;
}

/** One ticket on the pass: where it goes, how long it has been ready, and what may be done with it. */
const ReadyTicket = memo(function ReadyTicket({ id, ticket: t, busy, failed, ago, tone, onRecall, onServe, onUndo }: ReadyTicketProps) {
  const voided = allVoided(t);
  const buttons = passButtons({ canRecall: onRecall !== null, canServe: onServe !== null, voided, undo: onUndo !== null || busy === "undo" });
  const undoing = buttons.includes("undo");
  // The last button is one element whatever it says, so a focus on Undo is on Recall when its seconds are up
  // (ADR-587).
  const last = buttons[buttons.length - 1];
  const { lead, main } = whereParts(t);
  // Each button names its ticket to a screen reader, after the word it shows.
  const named = <span className="sr-only"> {whereText(t)}</span>;
  return (
    <article
      data-pass={id ?? undefined}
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
        {voided ? <span className="text-sm font-semibold text-danger">Voided</span> : <ReadyFor ago={ago} tone={tone} className="text-sm" />}
      </div>
      {buttons.includes("serve") && (
        // aria-disabled, not disabled, while its move is out: a disabled button lets go of the keyboard's focus, and
        // a tap on it would say nothing (ADR-763).
        <button type="button" aria-disabled={busy !== null} onClick={() => onServe?.(t)} className={cx(passButton, "px-3", faces.serve)}>
          <PassGlyph button="serve" failed={failed} />
          {passWord("serve", busy)}
          {named}
        </button>
      )}
      {last && last !== "serve" && (
        <button
          type="button"
          aria-disabled={busy !== null}
          // Undo tapped, its offer is spent: a second tap on it must not be Recall's.
          onClick={() => (last === "undo" ? onUndo?.() : onRecall?.(t))}
          className={cx(passButton, last === "recall" ? glyphWordPad : "px-3", faces[last])}
        >
          {last === "recall" ? (
            // Under 1280px its word is under it (KDS-58): beside it, the word's 50px are the next ticket's name.
            <GlyphWord glyph={<PassGlyph button="recall" failed={failed} />}>{passWord("recall", busy)}</GlyphWord>
          ) : (
            <>
              <PassGlyph button={last} failed={failed} />
              {passWord(last, busy)}
            </>
          )}
          {named}
        </button>
      )}
    </article>
  );
});
