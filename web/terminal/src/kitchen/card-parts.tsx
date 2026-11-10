// The parts of a kitchen card a station's ticket (TicketCard) and the expo's
// order (ExpoCard, ADR-453) both draw: a dish, its choices, a note, VOID, and
// the timer that ticks by itself.

import { BanIcon, TriangleAlertIcon } from "lucide-react";
import type { ReactNode } from "react";
import type { KitchenTicketResponse } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { stroke } from "../../../shared/ui/stroke";
import { useClock } from "../../../shared/use-clock";
import { figures } from "./card-styles";
import { choiceParts, timerText, voidWords, type ChoiceAlert } from "./kitchen-logic";
import { focusButton } from "../../../shared/ui/focus";

export interface DishProps {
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
export function Dish({ line: l, qtyClass, onTap, disabled, pending }: DishProps) {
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
      className={cx(row, cx("min-h-tap rounded-tight", focusButton), pending && "opacity-60")}
    >
      {body}
    </button>
  );
}

/** VOID, and why, in a cook's words: "VOID · changed their mind" (KDS-13, ADR-446). Not struck, as its dish is. */
export function VoidChip({ reason }: { reason: string | null }) {
  return (
    // On a line of its own under the struck dish, as K1 draws it; the reason wraps within it on a narrow card.
    <span className="my-0.5 block w-fit max-w-full wrap-break-word rounded-tight bg-chip-danger-bg px-2 py-px text-base font-bold text-chip-danger-fg">
      <span className="uppercase">Void</span>
      {reason && ` · ${reason}`}
    </span>
  );
}

/** How long it has waited, by the second: the one part of a card's head that moves on its own. */
export function Timer({ sentAt, className }: { sentAt: string; className: string }) {
  const elapsed = useClock(1000) - Date.parse(sentAt);
  return <span className={cx("ml-auto", figures, className)}>{timerText(elapsed)}</span>;
}

// A removal and an allergy, as the kitchen must not miss them (ADR-445): red, with a glyph and, for a
// screen reader, the word, so "Onion" set as a removal still reads as one.
const alertLook: Readonly<Record<ChoiceAlert["kind"], { Icon: typeof BanIcon; said: string; text: string }>> = {
  removal: { Icon: BanIcon, said: "Removal:", text: "font-semibold" },
  allergy: { Icon: TriangleAlertIcon, said: "Allergy:", text: "font-bold uppercase" },
};

/** A line's choices: the plain ones on one line, each removal or allergy on its own, red with its glyph. */
export function Choices({ modifiers, voided }: { modifiers: KitchenTicketResponse["lines"][number]["modifiers"]; voided: boolean }) {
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

export interface NoteProps {
  className?: string;
  children: ReactNode;
}

/** An order's or a line's note: a box that starts with the word, so it reads apart from a choice without its colour. */
export function Note({ className, children }: NoteProps) {
  return (
    <span className={cx("block rounded-tight bg-highlight-tint px-2 py-0.5 text-xl font-semibold leading-snug text-highlight-text", className)}>
      <span className="font-bold">Note:</span> {children}
    </span>
  );
}
