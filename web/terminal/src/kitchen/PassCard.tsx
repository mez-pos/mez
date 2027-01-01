// A ready ticket as a card among the board's own, in Lanes and Cards, which
// have no place for it in the dock (ADR-743). Both layouts retire in Phase 21
// Task 22 (ADR-752, 10), and this with them.

import { CheckIcon, Undo2Icon, XIcon } from "lucide-react";
import { memo } from "react";
import type { KitchenTicketResponse } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { stroke } from "../../../shared/ui/stroke";
import { portions } from "./board-prefs";
import { Dish } from "./card-parts";
import { passButtons, passWord, type PassMove } from "./dock-logic";
import { ReadyFor, useInViewWith } from "./DockPass";
import { allVoided, hasAllergy, whereParts, whereText } from "./kitchen-logic";

interface PassCardProps {
  ticket: KitchenTicketResponse;
  /** This ticket's move on its way, tapped on the pass, and which. */
  busy: PassMove | null;
  disabled: boolean;
  onRecall: ((t: KitchenTicketResponse) => void) | null;
  onServe: ((t: KitchenTicketResponse) => void) | null;
  /** Ready's Undo, for five seconds after it came onto the pass: in the others' place. The offer's own. */
  onUndo: (() => void) | null;
}

const button = cx("flex min-h-tap flex-1 items-center justify-center gap-2 rounded-button text-lg font-semibold disabled:opacity-50", focusButton);

/** A ticket on the pass: where it goes, how long it has been ready, its dishes, and Served and Recall. */
export const PassCard = memo(function PassCard({ ticket: t, busy, disabled, onRecall, onServe, onUndo }: PassCardProps) {
  const where = whereParts(t);
  const voided = allVoided(t);
  const buttons = passButtons({ canRecall: onRecall !== null, canServe: onServe !== null, voided, undo: onUndo !== null });
  const undoing = buttons.includes("undo");
  const undoRef = useInViewWith(undoing ? onUndo : null);
  const last = buttons[buttons.length - 1];
  const named = <span className="sr-only"> {whereText(t)}</span>;
  return (
    <article
      aria-label={`${whereText(t)}, ${voided ? "voided" : "ready"}${hasAllergy(t) ? ", allergy" : ""}`}
      className={cx("rounded-card border bg-raised p-3 short:p-2.5", voided ? "border-chip-danger-border" : "border-chip-success-border")}
    >
      <div className="flex flex-wrap items-baseline gap-x-2">
        <h3 className="min-w-0 flex-1 font-title text-title leading-tight">
          {where.lead && <span className="text-lg text-fg-2">{where.lead} · </span>}
          {where.main}
        </h3>
        <ReadyFor readyAt={t.ready_at} className="text-lg" />
      </div>
      {voided ? (
        <p className="mt-1 text-xl leading-snug text-fg">Voided: nothing to run.</p>
      ) : (
        <ul className="mt-2 divide-y divide-line-soft">
          {portions(t.lines, true).map((line) => (
            <li className="py-1" key={line.row}>
              <Dish line={line} onTap={null} disabled={disabled} pending={false} />
            </li>
          ))}
        </ul>
      )}
      {last && (
        <div className="mt-2.5 flex gap-2 short:mt-2">
          {buttons.includes("serve") && (
            <button
              type="button"
              disabled={disabled}
              onClick={() => onServe?.(t)}
              className={cx(button, "bg-accent text-accent-fg hover:bg-accent-hover ink:border-2 ink:border-fg-muted")}
            >
              <CheckIcon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
              {passWord("serve", busy)}
              {named}
            </button>
          )}
          <button
            ref={undoRef}
            type="button"
            disabled={disabled}
            onClick={() => (onUndo ? onUndo() : onRecall?.(t))}
            className={cx(button, undoing ? "bg-highlight text-highlight-fg" : "border border-line-strong bg-raised hover:bg-raised-high")}
          >
            {last === "clear" ? (
              <XIcon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
            ) : (
              <Undo2Icon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
            )}
            {passWord(last, busy)}
            {named}
          </button>
        </div>
      )}
    </article>
  );
});
