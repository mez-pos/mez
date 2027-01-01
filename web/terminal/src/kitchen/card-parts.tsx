// The parts of a kitchen card a station's ticket (TicketCard) and the expo's
// order (ExpoCard, ADR-453) both draw: a dish, its choices, an allergy in its
// box (EK-2, ADR-581), a note, VOID, and the timer that ticks by itself.

import { BanIcon, CheckIcon, MinusIcon, TriangleAlertIcon } from "lucide-react";
import type { ReactNode } from "react";
import { allergyWords, choiceParts, type ChoiceAlert } from "../../../shared/allergy";
import type { KitchenTicketResponse } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { stroke } from "../../../shared/ui/stroke";
import { useClock } from "../../../shared/use-clock";
import type { Portion, PortionCount } from "./board-prefs";
import { timerFigures } from "./card-styles";
import { passAllergies, timerText, voidWords } from "./kitchen-logic";
import { focusButton } from "../../../shared/ui/focus";

export interface DishProps {
  line: Portion;
  /**
   * Tapped done, or back (ADR-449); null where it may not be: voided, or someone who may only look. On a big
   * line's row it marks one more made, and is null with none left to make.
   */
  onTap: (() => void) | null;
  /** A big line's row alone (ADR-749): takes the last one made back; null with none made, or where it may not be. */
  onBack?: (() => void) | null;
  /** A big line's row is drawn with its two controls, though either may have nothing to do now. */
  works?: boolean;
  /** A move is out: a tap waits. */
  disabled: boolean;
  /** This card's own move is out: its dishes dim, so a tap is seen to have gone. */
  pending: boolean;
}

/**
 * One dish on the card, at the display's own size (ADR-752) and a label's 1.2
 * (tokens.md), not the sentence's 1.35. One portion a row, so no quantity
 * (ADR-742). A cook taps it done ahead of its ticket (ADR-449): its box is
 * ticked and its words dim, never struck, since struck is a void's. It is a
 * button then, 48px at the least (52 on Far, 40 on Compact); inside a button
 * only inline content may go, so its parts are spans laid out as blocks.
 *
 * DONE stands beside the name only where there is no box to tick, for someone
 * who may only look. Beside the box too it took a line of its own at 1366, so
 * each tick pushed the rows under it down, and the board holds the next tap
 * while its cards move (KDS-3).
 */
export function Dish(props: DishProps) {
  const { line: l, onTap, disabled, pending } = props;
  if (l.count) return <CountedDish {...props} count={l.count} />;
  const voided = l.status === "voided";
  const done = l.done && !voided;
  const body = (
    <span className="block min-w-0 flex-1">
      <span className="block text-ticket-dish font-semibold leading-[1.2]">
        {/* The dish is struck; the word that says so is not, and is read across the pass (KDS-13). */}
        <span className={voided ? "line-through" : undefined}>{l.name}</span>
        {/* Its row says it to the eye; three boxes of one name say nothing to a screen reader. */}
        {l.of > 1 && (
          <span className="sr-only">
            , {l.unit} of {l.of}
          </span>
        )}
        {done && !onTap && (
          <span className="ml-2 inline-block rounded-tight bg-chip-success-bg px-2 py-px align-middle text-ticket-meta font-bold uppercase text-chip-success-fg">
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
  );
  // A dish with its choices fills the row's least height with its padding, and a plain one is held there by the
  // button's, so the rows of a card are one height but where an allergy, a note or a long name needs more.
  const row = cx("flex w-full gap-2 py-ticket-row-pad text-left", (voided || done) && "text-fg-muted");
  if (!onTap) return <span className={row}>{body}</span>;
  return (
    // aria-disabled, not disabled, while a move is out: a disabled button lets go of the keyboard's focus.
    <button
      type="button"
      role="checkbox"
      data-dish=""
      aria-checked={done}
      aria-disabled={disabled}
      onClick={() => {
        if (!disabled) onTap();
      }}
      className={cx(row, "min-h-ticket-row rounded-tight", focusButton, pending && "opacity-60")}
    >
      {body}
      <span
        aria-hidden="true"
        className={cx(
          "flex size-ticket-box shrink-0 items-center justify-center rounded-tight border-2",
          done ? "border-rule-success bg-chip-success-bg text-chip-success-fg" : "border-line-strong",
        )}
      >
        {done && <CheckIcon strokeWidth={stroke.bold} className="size-4/5" />}
      </span>
    </button>
  );
}

/**
 * A line of five or more on one row (ADR-749): the dish once, and how many of it are made, "3 of 12". A tap on
 * the row is one more made; the minus under the name takes the last back. Nothing on it changes size as it
 * counts, so no row moves and no tap is held (KDS-3). All made, the count is green with a tick and the words
 * dim. On the pass, and struck through when voided, it says only how many: "× 12". For someone who may only
 * look, the count and no controls.
 */
function CountedDish({ line: l, onTap, onBack, works, disabled, pending, count }: DishProps & { count: PortionCount }) {
  const voided = l.status === "voided";
  const all = l.done && !voided && !count.total;
  const chip = (
    <span
      aria-hidden="true"
      className={cx(
        "flex min-h-ticket-box shrink-0 items-center gap-1 rounded-tight border-2 px-2 text-ticket-dish font-bold leading-tight tabular-nums",
        all ? "border-rule-success bg-chip-success-bg text-chip-success-fg" : "border-line-strong",
      )}
    >
      {all && <CheckIcon strokeWidth={stroke.bold} className="size-[1em]" />}
      {count.total ? `× ${l.of}` : `${count.made} of ${l.of}`}
    </span>
  );
  const body = (
    <span className="block min-w-0 flex-1">
      <span className="block text-ticket-dish font-semibold leading-[1.2]">
        <span className={voided ? "line-through" : undefined}>{l.name}</span>
        <span className="sr-only">{count.total ? `, ${l.of}` : `, ${count.made} of ${l.of} made`}</span>
      </span>
      {voided && <VoidChip reason={voidWords(l.void_reason)} />}
      <Choices modifiers={l.modifiers} voided={voided} />
      {l.notes.map((n, i) => (
        <Note key={i} className="mt-1">
          {n}
        </Note>
      ))}
    </span>
  );
  const look = cx((voided || all) && "text-fg-muted");
  if (!works)
    return (
      <span className={cx("flex w-full items-start gap-2 py-ticket-row-pad text-left", look)}>
        {body}
        {chip}
      </span>
    );
  const idle = disabled || !onTap;
  const noBack = disabled || !onBack;
  // Two lines of one dish differ by their choices: said, so the two minuses are told apart.
  const backName = [`Take one ${l.name} back`, ...l.modifiers.map((m) => m.name)].join(", ");
  return (
    // The minus is a button of its own, and a button cannot hold another: it lies over the row's foot, at the left.
    <span className="relative block pb-1">
      <button
        type="button"
        data-dish=""
        aria-disabled={idle}
        onClick={() => {
          if (!disabled && onTap) onTap();
        }}
        className={cx("flex w-full flex-col rounded-tight pt-ticket-row-pad text-left", focusButton, look, pending && "opacity-60")}
      >
        {body}
        <span className="flex min-h-ticket-row w-full items-center justify-end">
          <span className="sr-only">{onTap ? "Mark one more made" : "All made"}</span>
          {chip}
        </span>
      </button>
      <button
        type="button"
        data-dish=""
        aria-label={backName}
        aria-disabled={noBack}
        onClick={() => {
          if (!disabled && onBack) onBack();
        }}
        className={cx(
          "absolute bottom-1 left-0 flex size-ticket-row items-center justify-center rounded-tight border border-line-strong",
          focusButton,
          // Dim only with none to take back: a move elsewhere on the board dims no other control either.
          onBack ? "hover:bg-raised-high" : "opacity-40",
        )}
      >
        <MinusIcon aria-hidden="true" strokeWidth={stroke.bold} className="size-ticket-box" />
      </button>
    </span>
  );
}

/** VOID, and why, in a cook's words: "VOID · changed their mind" (KDS-13, ADR-446). Not struck, as its dish is. */
export function VoidChip({ reason }: { reason: string | null }) {
  return (
    // On a line of its own under the struck dish, as K1 draws it; the reason wraps within it on a narrow card.
    <span className="my-0.5 block w-fit max-w-full wrap-break-word rounded-tight bg-chip-danger-bg px-2 py-px text-ticket-meta font-bold text-chip-danger-fg">
      <span className="uppercase">Void</span>
      {reason && ` · ${reason}`}
    </span>
  );
}

/** How long it has waited, by the second: the one part of a card's head that moves on its own. */
export function Timer({ sentAt, className }: { sentAt: string; className: string }) {
  const elapsed = useClock(1000) - Date.parse(sentAt);
  return <span className={cx("ml-auto", timerFigures, className)}>{timerText(elapsed)}</span>;
}

// A removal and an allergy, as the kitchen must not miss them (ADR-445): red, with a glyph and, for a
// screen reader, the word, so "Onion" set as a removal still reads as one. An allergy to make is boxed
// (AllergyBox); this is its look on a voided line, and an allergy's words say Allergy already.
const alertLook: Readonly<Record<ChoiceAlert["kind"], { Icon: typeof BanIcon; said: string; text: string }>> = {
  removal: { Icon: BanIcon, said: "Removal: ", text: "font-semibold" },
  allergy: { Icon: TriangleAlertIcon, said: "", text: "font-bold uppercase" },
};

/** A line's choices: the plain ones on one line, each removal on its own, red with its glyph, and each allergy boxed. */
export function Choices({ modifiers, voided }: { modifiers: KitchenTicketResponse["lines"][number]["modifiers"]; voided: boolean }) {
  const { plain, alerts } = choiceParts(modifiers);
  return (
    <>
      {plain && <span className="block text-ticket-sub font-normal leading-[1.2] text-fg-2">{plain}</span>}
      {alerts.map((a, i) => {
        const words = a.kind === "allergy" ? allergyWords(a.name) : a.name;
        if (a.kind === "allergy" && !voided) return <AllergyBox key={i} words={words} />;
        const look = alertLook[a.kind];
        return (
          // A voided line is not made: its alerts go quiet with it, the allergy out of its box.
          <span key={i} className={cx("flex items-start gap-1.5 text-ticket-sub leading-[1.2]", look.text, voided ? "text-fg-muted" : "text-danger")}>
            <look.Icon aria-hidden="true" strokeWidth={stroke.bold} className="mt-[0.1em] size-[1em] shrink-0" />
            <span>
              {look.said && <span className="sr-only">{look.said}</span>}
              {words}
            </span>
          </span>
        );
      })}
    </>
  );
}

interface AllergyBoxProps {
  /** Its words, Allergy said once (allergyWords). */
  words: string;
  /** On the pass and in Done today, the dish it is on, after it and not in capitals. */
  dish?: string;
  /** A card's, at its choices' size; or the pass's and Done today's, at their lines' size. */
  size?: "card" | "pass";
  className?: string;
}

/**
 * An allergy, boxed (EK-2, ADR-581): the one solid red on a card, its words white in capitals with the warning
 * glyph, never smaller than a choice (ADR-752). A LATE card's band, edge, chip and timer are red too, each a tint, a
 * rule or a word: a block of solid red is none of them, and reads as the allergy from across the pass. A
 * note's box is mustard and starts with Note:, so the two never read as one.
 */
export function AllergyBox({ words, dish, size = "card", className }: AllergyBoxProps) {
  const card = size === "card";
  return (
    <span
      className={cx(
        "flex items-start gap-2 rounded-tight bg-danger-fill px-2 font-bold uppercase text-danger-fg",
        // On a card, a band under its own dish, from where the dish's name starts: with no quantity before the name
        // (ADR-742) there is nothing to reach back under, and a negative margin would take it over the card's edge.
        // A long name takes two lines: never smaller type.
        card ? "mt-1 py-0.5 text-ticket-sub leading-tight" : "py-0.5 text-lg leading-snug",
        className,
      )}
    >
      <TriangleAlertIcon aria-hidden="true" strokeWidth={stroke.bold} className={cx("mt-[0.1em] shrink-0", card ? "size-[1.1em]" : "size-5")} />
      <span className="min-w-0 wrap-break-word">
        {words}
        {dish && <span className="font-semibold normal-case"> · {dish}</span>}
      </span>
    </span>
  );
}

/**
 * The allergies of a ticket on the pass and in Done today (EK-2, ADR-581), each boxed with the dish it is on,
 * "NUT ALLERGY · Masala Dosa": the plate a runner must not hand to the wrong guest. Nothing when none.
 */
export function PassAllergies({ ticket, className }: { ticket: Pick<KitchenTicketResponse, "lines">; className?: string }) {
  const dishes = passAllergies(ticket);
  if (dishes.length === 0) return null;
  return (
    <span className={cx("grid gap-1", className)}>
      {dishes.map((d, i) => (
        <AllergyBox key={i} size="pass" words={d.allergies.join(", ")} dish={d.dish} />
      ))}
    </span>
  );
}

/**
 * The strip's short mark for a ticket with an allergy (ADR-581): the box's red and glyph, and the one word. Heard
 * in the ticket's button as "with an allergy", so the button is not heard as recalling one.
 */
export function AllergyMark() {
  return (
    <span className="flex shrink-0 items-center gap-1 rounded-tight bg-danger-fill px-1.5 text-sm font-bold uppercase leading-snug text-danger-fg">
      <TriangleAlertIcon aria-hidden="true" size={14} strokeWidth={stroke.bold} />
      <span className="sr-only">with an </span>
      Allergy
    </span>
  );
}

export interface NoteProps {
  className?: string;
  children: ReactNode;
}

/** An order's or a line's note: a box that starts with the word, so it reads apart from a choice without its colour. */
export function Note({ className, children }: NoteProps) {
  return (
    <span className={cx("block rounded-tight bg-highlight-tint px-2 py-0.5 text-ticket-sub font-semibold leading-tight text-highlight-text", className)}>
      <span className="font-bold">Note:</span> {children}
    </span>
  );
}
