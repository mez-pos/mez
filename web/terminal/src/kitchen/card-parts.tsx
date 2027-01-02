// The parts of a kitchen card a station's ticket (TicketCard) and the expo's
// order (ExpoCard, ADR-453) both draw: a dish, its choices, an allergy in its
// box (EK-2, ADR-581), a note, VOID, and the timer that ticks by itself.

import { BanIcon, CheckIcon, MinusIcon, ShoppingBagIcon, TriangleAlertIcon } from "lucide-react";
import { Fragment, useEffect, useRef, type ReactNode } from "react";
import { allergyWords, choiceParts } from "../../../shared/allergy";
import type { KitchenTicketResponse } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { stroke } from "../../../shared/ui/stroke";
import { useClock } from "../../../shared/use-clock";
import { madeOf, madeSaid, type Portion } from "./board-prefs";
import {
  allergyGlyph,
  bagByChips,
  bagByName,
  keyCap,
  minusKey,
  minusTap,
  nameFigures,
  nameRow,
  noteBox,
  quantity,
  quantityOverMinus,
  sourceWords,
  tickBox,
  tickBoxWidth,
  timerFigures,
} from "./card-styles";
import { slotKey } from "./keys-logic";
import { useSayNotTaken } from "./NotTaken";
import { farShort, passAllergies, plainDish, tapHeld, timerText, voidWords } from "./kitchen-logic";
import { focusButton } from "../../../shared/ui/focus";

export interface DishProps {
  line: Portion;
  /**
   * Tapped done, or back (ADR-449); null where it may not be: voided, or someone who may only look. On a row
   * that counts it is one more made, and is null with none left to make.
   */
  onTap: (() => void) | null;
  /** A row that counts alone (ADR-753): takes the last one made back; null with none made, or where it may not be. */
  onBack?: (() => void) | null;
  /** Someone may work this row, though there may be nothing to tap now. */
  works?: boolean;
  /** Its ticket is on the pass: nothing of it is said to be made, so its name has the mark's room too. */
  onPass?: boolean;
  /** Its own tap, or its ticket's move, is on its way (ADR-763): it dims, so a tap is seen to have been taken. */
  pending?: boolean;
  /** Its tap failed in the last seconds (ADR-764): its box is red. */
  failed?: boolean;
}

/**
 * One dish on the card, a line of the order a row (ADR-753), at the display's own size (ADR-752) and a label's 1.2
 * (tokens.md), not the sentence's 1.35: how many, the dish, and its box. A cook taps it done ahead of its ticket
 * (ADR-449): its box is ticked and its words dim, never struck, since struck is a void's. It is a button then, 48px
 * at the least (52 on Far, 40 on Compact), a plain dish in the middle of it (ADR-752, 5); inside a button only
 * inline content may go, so its parts are spans laid out as blocks.
 *
 * For someone who may only look, on the expo's board and of a voided line it is words, and no button: what is made
 * is the same mark in the same place, and where nothing is there is no empty box to tap, only its room, so a tick
 * moves nothing (ADR-759; KDS-3). DONE beside the name took a line of its own at 1366 and pushed the cards down.
 */
export function Dish(props: DishProps) {
  const { line: l, onTap, works = false, onPass = false, pending = false, failed = false } = props;
  if (works && l.count) return <CountedDish {...props} />;
  const look = cx(dishRow, plainDish(l) && "items-center", dims(l) && "text-fg-muted");
  if (!works || !onTap) {
    return (
      <span className={look}>
        <DishWords line={l} boxed={false} />
        {!onPass && l.status !== "voided" && <TickBox line={l} looked />}
      </span>
    );
  }
  return (
    // aria-disabled, not disabled, while its move is out: a disabled button lets go of the keyboard's focus. A tap
    // on it still reaches the board, which says it was not taken, or that it is the tap already taken (ADR-763).
    <button
      type="button"
      role="checkbox"
      data-dish=""
      aria-checked={l.done}
      aria-disabled={pending}
      onClick={onTap}
      className={cx(look, "min-h-ticket-row rounded-tight", focusButton, pending && "opacity-60")}
    >
      <DishWords line={l} />
      <TickBox line={l} failed={failed} />
    </button>
  );
}

// A dish with its choices fills the row's least height with its padding, and a plain one is held there by the
// button's, so the rows of a card are one height but where an allergy, a note or a long name needs more.
const dishRow = "flex w-full gap-[5px] py-ticket-row-pad text-left";

/** Nothing of the row is left to make: its words dim. */
const dims = (l: Portion) => l.status === "voided" || madeOf(l) === "all";

interface TickBoxProps {
  line: Portion;
  /** The row may only be looked at: an empty box is not drawn, and its room is kept. */
  looked?: boolean;
  /** Its tap failed: red, and a warning sign but where it holds a count, which is still wanted. */
  failed?: boolean;
}

/** The row's box: empty, its tick, or how many of the line are made, in the ink inside the tick's green edge (ADR-753). */
function TickBox({ line: l, looked = false, failed = false }: TickBoxProps) {
  const made = madeOf(l);
  return (
    <span
      aria-hidden="true"
      className={cx(
        tickBox,
        tickBoxWidth(l.qty),
        failed ? "border-rule-danger bg-chip-danger-bg text-chip-danger-fg" : made === "none" ? "border-line-field" : "border-rule-success",
        made === "all" && !failed && "bg-chip-success-bg text-chip-success-fg",
        looked && made === "none" && "invisible",
      )}
    >
      {made === "all" && !failed && <CheckIcon strokeWidth={stroke.bold} className="h-4/5" />}
      {made === "some" && l.count?.made}
      {failed && made !== "some" && <TriangleAlertIcon strokeWidth={stroke.bold} className="h-3/5" />}
    </span>
  );
}

/**
 * Two or more of a dish on one row (ADR-753): a tap is one more made, and its box holds how many. The minus under the
 * quantity takes the last back, as far from the box as the row allows, since the box is where a finger goes to
 * tick. It is there only while one is made, in room the row has kept from the start, so nothing moves (KDS-3). All
 * made, the row takes no more taps and the minus still does.
 *
 * As the minus comes, and as it goes, it and the row trade places under a finger on the quantity. What has just come
 * there takes no tap for as long as a card that slid there takes none: a double tap would undo itself (ADR-756). It says
 * so (ADR-763).
 */
function CountedDish({ line: l, onTap, onBack, pending = false, failed = false }: DishProps) {
  const sayNotTaken = useSayNotTaken();
  const rowRef = useRef<HTMLButtonElement>(null);
  const hasMinus = Boolean(onBack);
  const minus = useRef({ there: hasMinus, changedAt: 0, tapped: false });
  useEffect(() => {
    const was = minus.current;
    if (was.there === hasMinus) return;
    minus.current = { there: hasMinus, changedAt: Date.now(), tapped: false };
    // The last one taken back takes the minus with it: a keyboard's place goes to the row, not to the page. Only once
    // it has gone: a tap that did not take is tried again from the minus.
    if (!hasMinus && was.tapped) rowRef.current?.focus({ preventScroll: true });
  }, [hasMinus]);
  return (
    // The minus is a button of its own, and a button cannot hold another: it lies over the row's left end.
    <span className="relative block">
      <button
        ref={rowRef}
        type="button"
        data-dish=""
        aria-disabled={pending || !onTap}
        onClick={() => {
          if (!onTap) return;
          if (!hasMinus && tapHeld(minus.current.changedAt)) sayNotTaken();
          else onTap();
        }}
        className={cx(dishRow, "min-h-ticket-row rounded-tight", focusButton, dims(l) && "text-fg-muted", pending && "opacity-60", !onTap && "cursor-default")}
      >
        <DishWords line={l} overMinus />
        <TickBox line={l} failed={failed} />
      </button>
      {onBack && (
        <button
          type="button"
          data-dish=""
          // Two lines of one dish differ by their choices: said, so the two minuses are told apart.
          aria-label={[`Take one back: ${l.name}`, ...l.modifiers.map((m) => m.name)].join(", ")}
          aria-disabled={pending}
          onClick={() => {
            if (tapHeld(minus.current.changedAt)) {
              sayNotTaken();
              return;
            }
            minus.current.tapped = true;
            onBack();
          }}
          className={minusTap}
        >
          <span aria-hidden="true" className={minusKey}>
            <MinusIcon strokeWidth={stroke.bold} className="size-[1em]" />
          </span>
        </button>
      )}
    </span>
  );
}

interface DishWordsProps {
  line: Portion;
  /** The row is a box to tick, and says itself whether it is; false where it may only be looked at. */
  boxed?: boolean;
  /** The row counts: its quantity keeps the minus's room under it. */
  overMinus?: boolean;
}

/**
 * What a row says: how many, in its gutter, in the full ink for two or more where one is in the second (ADR-767); the
 * dish, its choices on one line under it, then each allergy and each note in its box. A voided line is its struck
 * name and its VOID chip alone (ADR-752, 5): nothing of it is to be made. Made, its choices dim with its name, and
 * an allergy's box does not: the plate is still to be handed over.
 */
function DishWords({ line: l, boxed = true, overMinus = false }: DishWordsProps) {
  const voided = l.status === "voided";
  const quiet = dims(l);
  return (
    <span className="flex min-w-0 flex-1 items-start gap-[5px]">
      <span aria-hidden="true" className={cx(quantity, overMinus && quantityOverMinus, !quiet && (l.qty > 1 ? "text-fg" : "text-fg-2"))}>
        {l.qty}×
      </span>
      <span className="block min-w-0 flex-1">
        <span className="block text-ticket-dish font-semibold leading-[1.2]">
          <span className="sr-only">{l.qty} </span>
          {/* The dish is struck; the word that says so is not, and is read across the pass (KDS-13). */}
          <span className={voided ? "line-through" : undefined}>{l.name}</span>
          <span className="sr-only">{madeSaid(l, boxed)}</span>
        </span>
        {voided ? (
          <VoidChip reason={voidWords(l.void_reason)} />
        ) : (
          <>
            <Choices modifiers={l.modifiers} quiet={quiet} />
            {l.notes.map((n, i) => (
              <Note key={i} className="mt-1">
                {n}
              </Note>
            ))}
          </>
        )}
      </span>
    </span>
  );
}

/** VOID, and why, in a cook's words: "VOID · changed their mind" (KDS-13, ADR-446). Not struck, as its dish is. */
export function VoidChip({ reason }: { reason: string | null }) {
  return (
    // On a line of its own under the struck dish, as K1 draws it; the reason wraps within it on a narrow card.
    <span className="my-0.5 block w-fit max-w-full wrap-break-word rounded-ticket bg-chip-danger-bg px-1.5 py-px text-ticket-meta font-bold text-chip-danger-fg">
      <span className="uppercase">Void</span>
      {reason && ` · ${reason}`}
    </span>
  );
}

interface CardNameProps {
  /** The table, or the counter's daily number (ADR-431): what a runner reads first. */
  name: string;
  /** Its key, 1 to 10; 0 on a display with keys where this card has none; null where there are no keys. */
  slot: number | null;
  sentAt: string;
  /** The timer's look. */
  timer: string;
  /** A dish on it carries an allergy: marked beside the name, before any dish is read (KDS-55, ADR-765). */
  allergy: boolean;
  /** It is packed to go: a bag beside the name, where the allergy's sign is not (KDS-53, ADR-770). */
  takeaway: boolean;
}

/**
 * The head band's first row, a station's ticket's and the expo's order's alike: its key, its name and its timer.
 * On a display with keys every card keeps the cap's room, seen or not. Only a card on the page in view has a key,
 * so a name that wrapped for its cap would grow, be sent to the next page, lose the cap and come back, for ever.
 */
export function CardName({ name, slot, sentAt, timer, allergy, takeaway }: CardNameProps) {
  const cap = slot !== null && (
    <span aria-hidden="true" className={cx(keyCap, slot === 0 && "invisible")}>
      {slotKey(slot) || "0"}
    </span>
  );
  return (
    <div className={nameRow}>
      <div className="flex min-w-0 items-center gap-x-1.5">
        {slot !== 0 && cap}
        <h3 className={cx("min-w-0 wrap-break-word", nameFigures)}>{name}</h3>
        {allergy && <AllergyGlyph />}
        {takeaway && !allergy && <BagGlyph className={bagByName} />}
        {slot === 0 && cap}
      </div>
      <Timer sentAt={sentAt} className={timer} />
    </div>
  );
}

interface SourceProps {
  /** How far it is, "2 of 4 made" or "1 of 2 up"; empty where the card's word says it. */
  far: string;
  /** Who sent it, its number and its guests (sourceText). */
  from: string;
  /** As the name's (CardNameProps): packed to go, with an allergy's sign beside the name, its bag is here. */
  allergy: boolean;
  takeaway: boolean;
}

/**
 * The rest of the chip row, after its chips (KDS-53, ADR-767): "2/4 made · Kabir · #0001 · 3 guests", cut short where
 * the chips leave no room, the guests first. A screen reader hears "2 of 4", which "2/4" is not read as.
 */
export function Source({ far, from, allergy, takeaway }: SourceProps) {
  const short = farShort(far);
  return (
    <>
      {takeaway && allergy && <BagGlyph className={bagByChips} />}
      <span className={sourceWords}>
        {short === far ? (
          far
        ) : (
          <>
            <span aria-hidden="true">{short}</span>
            <span className="sr-only">{far}</span>
          </>
        )}
        {far && from && " · "}
        {from}
      </span>
    </>
  );
}

/** How long it has waited, by the second: the one part of a card's head that moves on its own. */
function Timer({ sentAt, className }: { sentAt: string; className: string }) {
  const elapsed = useClock(1000) - Date.parse(sentAt);
  return <span className={cx("ml-auto", timerFigures, className)}>{timerText(elapsed)}</span>;
}

interface ChoicesProps {
  modifiers: KitchenTicketResponse["lines"][number]["modifiers"];
  /** The dish is made: its choices dim with its name. */
  quiet: boolean;
}

/**
 * A dish's choices, on one line under its name (ADR-752, 5): the plain ones in the second ink, then each removal in
 * bold ink after a stop sign in red, and, for a screen reader, the word, so "Onion" set as a removal still reads as
 * one (ADR-445). Each allergy is in its box under them. Inline, so a line too long for its row goes on into the
 * next wherever it breaks, and no removal is given a line of its own.
 */
function Choices({ modifiers, quiet }: ChoicesProps) {
  const { plain, alerts } = choiceParts(modifiers, " · ");
  const removals = alerts.filter((a) => a.kind === "removal");
  const allergies = alerts.filter((a) => a.kind === "allergy");
  return (
    <>
      {(plain || removals.length > 0) && (
        <span className={cx("block text-ticket-sub leading-[1.2]", quiet ? "text-fg-muted" : "text-fg-2")}>
          {plain}
          {removals.map((r, i) => (
            <Fragment key={i}>
              {(plain || i > 0) && " \u00a0"}
              <span className={cx("inline-block font-bold", !quiet && "text-fg")}>
                <BanIcon
                  aria-hidden="true"
                  strokeWidth={stroke.bold}
                  className={cx("mr-1 inline-block size-[1em] align-[-0.125em]", !quiet && "text-danger")}
                />
                <span className="sr-only">Removal: </span>
                {r.name}
              </span>
            </Fragment>
          ))}
        </span>
      )}
      {allergies.map((a, i) => (
        <AllergyBox key={i} words={allergyWords(a.name)} />
      ))}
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
 * glyph, never smaller than a choice (ADR-752). A LATE card's band, edge and word are red too, each a tint, a rule
 * or an outline, and its filled timer is digits in the head: a block of solid red under a dish is none of them. A
 * note's box is mustard and starts with Note:, so the two never read as one.
 */
export function AllergyBox({ words, dish, size = "card", className }: AllergyBoxProps) {
  const card = size === "card";
  return (
    <span
      className={cx(
        "flex items-start gap-1.5 bg-danger-fill font-bold uppercase text-danger-fg",
        // On a card, a band under its own dish, from where the dish's name starts: under the quantity is the minus's
        // room (ADR-753).
        // A long name takes two lines: never smaller type.
        card ? "mt-1 rounded-ticket px-1.5 py-0.5 text-ticket-sub leading-tight" : "rounded-tight px-2 py-0.5 text-lg leading-snug",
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
 * An allergy on the ticket, in the red and the sign its dish's box has: beside the card's name, and where a long
 * ticket goes on. Never the word, which those rows have no room for; the card's own name says it to a screen reader.
 */
export function AllergyGlyph() {
  return (
    <span aria-hidden="true" data-allergy-mark className={allergyGlyph}>
      <TriangleAlertIcon strokeWidth={stroke.bold} className="size-full" />
    </span>
  );
}

/** Packed to go. The card's own name says "takeaway" to a screen reader, and so does this. */
export function BagGlyph({ className }: { className: string }) {
  return (
    <span role="img" aria-label="Takeaway" data-bag-mark className={className}>
      <ShoppingBagIcon aria-hidden="true" strokeWidth={stroke.bold} className="size-full" />
    </span>
  );
}

/**
 * The dock's short mark for a ready ticket with an allergy (ADR-581): the box's red and glyph, and the one word.
 * Heard after the ticket's name as "with an allergy". `sign` is the glyph alone, on a small one (ADR-767).
 */
export function AllergyMark({ sign = false }: { sign?: boolean }) {
  return (
    <span
      className={cx(
        "flex shrink-0 items-center gap-1 rounded-tight bg-danger-fill text-sm font-bold uppercase leading-snug text-danger-fg",
        sign ? "p-0.5" : "px-1.5",
      )}
    >
      <TriangleAlertIcon aria-hidden="true" size={14} strokeWidth={stroke.bold} />
      <span className="sr-only">with an </span>
      <span className={cx(sign && "sr-only")}>Allergy</span>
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
    <span className={cx(noteBox, className)}>
      <span className="font-bold">Note:</span> {children}
    </span>
  );
}
