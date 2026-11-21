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

// A chip's shape: 15px, bold, in capitals, on one line. An outlined chip draws its line inside its
// box (`inset-ring`), where a border would add 2px: the chip row is one height whatever it holds.
export const chipShape = "shrink-0 whitespace-nowrap rounded-tight px-2 py-px text-base font-bold uppercase";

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
