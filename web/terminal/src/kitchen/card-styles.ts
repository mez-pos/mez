import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
// The classes a kitchen card is set in (tokens.md, "A kitchen card"), for a
// station's ticket (TicketCard) and the expo's order (ExpoCard, ADR-453).
//
// Every size here is the display's own (`ticket-*`, ADR-752): Compact, Regular
// or Far, the whole card together, never a size of the page's scale
// (card-styles.test.ts). Within a size the chrome gives before the type
// (KDS-27, ADR-506; EK-3, ADR-585). Each part after the first, past a column's
// foot, keeps the 40px strip at its top where "T6 · continued" is laid
// (TicketFlow.tsx); the band is pulled up into it on the first.
export const frame = "box-decoration-clone overflow-clip rounded-card border border-t-4 bg-raised px-ticket-pad pb-1.5 pt-10 shadow-rest";

// The head band: 2px under the card's rule (the name's figures carry their own room above), and a
// query container for the chip row, which drops who and when under 20rem.
export const band = "@container -mx-ticket-pad -mt-10 break-inside-avoid px-ticket-pad pt-0.5";

// The name, the largest thing on the card, and the timer under it in size: which ticket is read first, from
// furthest off (ADR-752). Both bold on one baseline, so the pair still reads as one row (K1).
export const nameFigures = "text-ticket-name font-bold leading-[1.1] tracking-[-0.02em] tabular-nums";
export const timerFigures = "text-ticket-timer font-bold leading-[1.1] tracking-[-0.01em] tabular-nums";

// A card picked by the keys (ADR-450; EK-9, ADR-595): its edge and its top rule in the ink, and a 3px ink ring inside
// the edge, a pseudo-element laid over the card. All of it is outside what the card says: the band starts 2px under the
// rule, and the ring that sat 4px in crossed the tops of the name's figures and the timer. A choice is a ring, never an
// outline, which is focus's (ADR-403). Late keeps its 2px edge, in the ink: the band, the chip and the timer still say
// the tone while it is picked. A change not yet seen draws its mustard ring inside this one (`changedRing`).
export function pickedEdge(late: boolean): string {
  return cx(
    late && "border-2 border-t-4",
    "relative border-fg before:pointer-events-none before:absolute before:inset-0 before:rounded-[inherit] before:ring-3 before:ring-inset before:ring-fg",
  );
}

// A change not yet seen (ADR-446): a 4px mustard ring inside the card's edge, laid over it as a pseudo-element. On a
// picked card it is 2px, set 3px in, inside the pick's ink ring, so the two show at once and neither crosses the
// name's figures, whose tops are 5 or 6px under the band's top (EK-9, ADR-595).
export function changedRing(picked: boolean): string {
  return cx(
    "relative after:pointer-events-none after:absolute after:rounded-[inherit] after:ring-inset after:ring-highlight",
    picked ? "after:inset-[3px] after:ring-2" : "after:inset-0 after:ring-4",
  );
}

// A card's key on a keyboard or a bump bar (ADR-450, EK-9): a solid cap in the ink, its digit at the dish's size,
// larger than the chips beside it. Set on the chip row's own line height, so the row and the card are no taller for
// it (ADR-506).
export const keyCap =
  "min-w-8 shrink-0 rounded-tight bg-fg px-1.5 py-px text-center text-ticket-dish leading-[calc(var(--ticket-meta)*1.25)] font-bold tabular-nums text-canvas";

// A chip's shape: bold, in capitals, on one line. An outlined chip draws its line inside its
// box (`inset-ring`), where a border would add 2px: the chip row is one height whatever it holds.
export const chipShape = "shrink-0 whitespace-nowrap rounded-tight px-2 py-px text-ticket-meta font-bold uppercase";

/**
 * Where a waiting or late card's stage gives way in its chip (EK-9, ADR-596): the classes for the " · NEW" after
 * WAITING. Beside another chip (CHANGED, a course) it goes under 20rem, as the row held before; beside the key's
 * cap under 17rem (1366, where the cap and WAITING · PREPARING leave the source 12px). Undefined: it stays.
 */
export function stageGives(otherChip: boolean, keyCap: boolean): string | undefined {
  if (otherChip) return "@max-[20rem]:hidden";
  if (keyCap) return "@max-[17rem]:hidden";
  return undefined;
}

// The card's chip row: its key, its chips and its source.
export const chipRow = "mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-1 text-ticket-meta leading-tight text-fg-2";

// The card's one button (tokens.md): the screen's primary, full width, 48px tall on Regular, 52 on Far and 44 on
// Compact, and clear of the last dish, whose row is tapped too (ADR-752, 3). On night it keeps a 2px edge in the
// muted ink (KDS-9, ADR-391).
const actionFace =
  "flex min-h-ticket-act items-center justify-center gap-2 rounded-button bg-accent text-ticket-act font-semibold text-accent-fg hover:bg-accent-hover disabled:opacity-50 aria-disabled:opacity-50 aria-disabled:hover:bg-accent ink:border-2 ink:border-fg-muted";
export const action = cx("mt-ticket-gap w-full break-before-avoid break-inside-avoid", actionFace, focusButton);

// A station's card sets its button in a row (TicketCard's ActionRow): for five seconds after a recall brought
// the ticket back, its Undo beside it (EK-4, ADR-587), the two sharing the width the one button had, so the
// card is no taller. Undo is mustard, as a button is while it asks to be pressed again (tokens.md), with ink
// words. The expo's card has its one button, `action`.
export const actionRow = "mt-ticket-gap flex gap-2 break-before-avoid break-inside-avoid";
export const actionInRow = cx("min-w-0 flex-1 whitespace-nowrap", actionFace, focusButton);
export const undoInRow = cx(
  "flex min-h-ticket-act min-w-0 flex-1 items-center justify-center gap-2 whitespace-nowrap rounded-button bg-highlight text-ticket-act font-semibold text-highlight-fg aria-disabled:opacity-50",
  focusButton,
);

/** A glyph on one of a card's buttons: sized by its word, so it moves with the display's size. */
export const actionGlyph = "size-[1.2em] shrink-0";
