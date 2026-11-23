import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
// The classes a kitchen card is set in (tokens.md, "A kitchen card"), for a
// station's ticket (TicketCard) and the expo's order (ExpoCard, ADR-453).
//
// Its chrome is trimmed to the pixel, never its type: two three-line tickets to
// a 654px column at 1366x768, a name on two lines (KDS-27, ADR-506; EK-3,
// ADR-585). Each part after the first, past a column's foot, keeps the 40px
// strip at its top where "T6 · continued" is laid (TicketFlow.tsx); the band is
// pulled up into it on the first.
export const frame = "box-decoration-clone overflow-clip rounded-card border border-t-4 bg-raised px-2 pb-1.5 pt-10 shadow-rest";

// The head band: 2px under the card's rule (the name's figures carry their own room above), and a
// query container for the chip row, which drops who and when under 20rem.
export const band = "@container -mx-2 -mt-10 break-inside-avoid px-2 pt-0.5";

// The name and the timer: the same size and set alike, so the pair reads as one row (K1). Set tight,
// as large figures are: "#0059 12:04" then holds one row on a 241px card at 1366 (215px of them
// in 219), where at the face's own spacing the timer wrapped under.
export const figures = "text-display font-bold leading-none tracking-[-0.04em] tabular-nums";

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

// A card's key on a keyboard or a bump bar (ADR-450, EK-9): a solid cap in the ink, its digit at 20px, read at two
// metres where a 15px digit in an outline was not. Set on the chip row's own line height, so the row and the card are
// no taller for it (ADR-506).
export const keyCap =
  "min-w-8 shrink-0 rounded-tight bg-fg px-1.5 py-px text-center text-xl leading-[calc(var(--text-base)*1.25)] font-bold tabular-nums text-canvas";

// A chip's shape: 15px, bold, in capitals, on one line. An outlined chip draws its line inside its
// box (`inset-ring`), where a border would add 2px: the chip row is one height whatever it holds.
// On a band of 20rem and wider (1920) it is 17px, as the row is (`chipRow`): there the board has the height,
// and at 1366 and 1024 the row has no width for it (EK-9, ADR-596).
export const chipShape = "shrink-0 whitespace-nowrap rounded-tight px-2 py-px text-base font-bold uppercase @min-[20rem]:text-lg";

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

// The card's chip row: its key, its chips and its source, 15px, and 17px on a band of 20rem and wider.
export const chipRow = "mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-1 text-base leading-tight text-fg-2 @min-[20rem]:text-lg";

// The card's one button (tokens.md): the screen's primary, full width, at the kitchen's 48px tap,
// 4px under the dishes (EK-3, ADR-585; 56 and 6 before, which cost 1366 its second ticket when a
// dish's name took two lines). On night it keeps a 2px edge in the muted ink (KDS-9, ADR-391).
const actionFace =
  "flex min-h-tap items-center justify-center gap-2.5 rounded-button bg-accent text-xl font-semibold text-accent-fg hover:bg-accent-hover disabled:opacity-50 aria-disabled:opacity-50 aria-disabled:hover:bg-accent ink:border-2 ink:border-fg-muted";
export const action = cx("mt-1 w-full break-before-avoid break-inside-avoid", actionFace, focusButton);

// A station's card sets its button in a row (TicketCard's ActionRow): for five seconds after a recall brought
// the ticket back, its Undo beside it (EK-4, ADR-587), the two sharing the width the one button had, so the
// card is no taller. Undo is mustard, as a button is while it asks to be pressed again (tokens.md), with ink
// words. The expo's card has its one button, `action`.
export const actionRow = "mt-1 flex gap-2 break-before-avoid break-inside-avoid";
export const actionInRow = cx("min-w-0 flex-1 whitespace-nowrap", actionFace, focusButton);
export const undoInRow = cx(
  "flex min-h-tap min-w-0 flex-1 items-center justify-center gap-2 whitespace-nowrap rounded-button bg-highlight text-xl font-semibold text-highlight-fg aria-disabled:opacity-50",
  focusButton,
);
