// The pass (K1, K2; Phase 19 Task 12a, ADR-442): the tickets marked ready,
// newest on top, each with Recall, for as long as the server keeps them to be
// recalled (thirty minutes). From 1280px it is a rail beside the board, with
// Coming next and the day's line under it; narrower, a one-line strip above
// the foot, its tickets a tap to recall. ADR-091's Ready column retires: a
// pass that is a third of the screen when it is empty wasted the screen.
//
// Recall undoes a cook's work, so it asks for a second tap: one wet tap is not
// enough (KDS-15).

import { ConciergeBellIcon, Undo2Icon } from "lucide-react";
import { memo, useEffect, useState, type ReactNode } from "react";
import type { KitchenTicketResponse } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { stroke } from "../../../shared/ui/stroke";
import { useClock } from "../../../shared/use-clock";
import { ticketId } from "./board-prefs";
import { agoText, passLines, whereParts, whereText } from "./kitchen-logic";

/** How long Recall waits for its second tap. */
const recallArmedMs = 4000;

/** A tap that arms, and a second within four seconds that acts. */
function useArmed(): [boolean, () => boolean] {
  const [armed, setArmed] = useState(false);
  useEffect(() => {
    if (!armed) return;
    const timer = setTimeout(() => setArmed(false), recallArmedMs);
    return () => clearTimeout(timer);
  }, [armed]);
  // True when this tap is the second: the caller acts.
  const tap = () => {
    if (!armed) {
      setArmed(true);
      return false;
    }
    setArmed(false);
    return true;
  };
  return [armed, tap];
}

/** "Ready 2m": it counts in minutes, so it looks every fifteen seconds. */
function ReadyFor({ readyAt, className }: { readyAt: string | undefined; className?: string }) {
  const now = useClock(15_000);
  return <span className={cx("shrink-0 font-semibold text-success", className)}>Ready{readyAt ? ` ${agoText(now - Date.parse(readyAt))}` : ""}</span>;
}

interface PassProps {
  /** The tickets on the pass, newest first. */
  ready: readonly KitchenTicketResponse[];
  /** The ticket whose move is on its way. */
  busy: string | null;
  /** Any move is on its way: one at a time. */
  disabled: boolean;
  /** Null for someone who may only look (ADR-180). */
  onRecall: ((t: KitchenTicketResponse) => void) | null;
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
export function PassRail({ ready, busy, disabled, onRecall, children }: PassRailProps) {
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
          <ul className="grid min-h-0 flex-1 content-start gap-2 overflow-y-auto px-3 pb-3">
            {ready.map((t) => {
              const id = ticketId(t);
              return (
                <li key={id}>
                  <PassCard ticket={t} busy={busy === id} disabled={disabled} onRecall={onRecall} />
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
  ticket: KitchenTicketResponse;
  busy: boolean;
  disabled: boolean;
  onRecall: ((t: KitchenTicketResponse) => void) | null;
}

/** A ticket on the pass: where it goes, how long it has been ready, what it holds, and Recall. */
const PassCard = memo(function PassCard({ ticket: t, busy, disabled, onRecall }: PassCardProps) {
  const [armed, tap] = useArmed();
  const where = whereParts(t);
  return (
    <article aria-label={`${whereText(t)}, ready`} className="rounded-card border border-chip-success-border bg-raised p-3 short:p-2.5">
      <div className="flex flex-wrap items-baseline gap-x-2">
        {/* The daily number large and "Counter" small, as on the board: the number is what a runner calls. */}
        <h3 className="min-w-0 flex-1 font-title text-title leading-tight">
          {where.lead && <span className="text-lg text-fg-2">{where.lead} · </span>}
          {where.main}
        </h3>
        <ReadyFor readyAt={t.ready_at} className="text-lg" />
      </div>
      <p className="mt-1 text-lg leading-snug text-fg-2">{passLines(t)}</p>
      {onRecall && (
        <button
          type="button"
          disabled={disabled}
          onClick={() => tap() && onRecall(t)}
          className={cx(
            "mt-2.5 flex min-h-tap w-full items-center justify-center gap-2 rounded-button border text-lg font-semibold disabled:opacity-50 short:mt-2",
            focusButton,
            armed ? "border-highlight bg-highlight text-highlight-fg" : "border-line-strong bg-raised hover:bg-raised-high",
          )}
        >
          <Undo2Icon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
          {busy ? "Recalling" : armed ? "Tap again to recall" : "Recall"}
        </button>
      )}
    </article>
  );
});

/**
 * The pass as a strip under 1280px (tokens.md: "On the pass: T3, T11 ·
 * Recall"): one line above the foot, each ticket a 48px button that recalls
 * it on a second tap. It scrolls sideways when the pass is fuller than the
 * line, so no ticket is out of reach. The board's pages sit at its right end
 * (Task 12b). Drawn only when it has either.
 */
export function PassStrip({ ready, busy, disabled, onRecall, trailing }: PassStripProps) {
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
        </h2>
      )}
      <ul className="flex min-w-0 flex-1 gap-2 overflow-x-auto">
        {ready.map((t) => {
          const id = ticketId(t);
          return (
            <li key={id} className="shrink-0">
              <PassChip ticket={t} busy={busy === id} disabled={disabled} onRecall={onRecall} />
            </li>
          );
        })}
      </ul>
      {trailing}
    </section>
  );
}

/** One ticket on the strip: where it goes and how long ready; a tap arms Recall, a second recalls. */
const PassChip = memo(function PassChip({ ticket: t, busy, disabled, onRecall }: PassCardProps) {
  const [armed, tap] = useArmed();
  const where = whereText(t);
  const body = (
    <>
      {/* Said aloud first, as the button's name; the eye has the hand's place already. */}
      {onRecall && !armed && !busy && <span className="sr-only">Recall </span>}
      <span className="font-title text-lg">{where}</span>
      {busy ? (
        <span className="text-base">Recalling</span>
      ) : armed ? (
        <span className="text-base">Tap again to recall</span>
      ) : (
        <ReadyFor readyAt={t.ready_at} className="text-base" />
      )}
    </>
  );
  if (!onRecall) {
    return <span className="flex min-h-tap items-center gap-2 rounded-button border border-chip-success-border bg-raised px-3">{body}</span>;
  }
  return (
    <button
      type="button"
      disabled={disabled}
      onClick={() => tap() && onRecall(t)}
      className={cx(
        "flex min-h-tap items-center gap-2 whitespace-nowrap rounded-button border px-3 disabled:opacity-50",
        focusButton,
        armed ? "border-highlight bg-highlight text-highlight-fg" : "border-chip-success-border bg-raised hover:bg-raised-high",
      )}
    >
      {body}
    </button>
  );
});
