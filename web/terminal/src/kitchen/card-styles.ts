import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
// The classes a kitchen card is set in (tokens.md, "A kitchen card"), for a
// station's ticket (TicketCard) and the expo's order (ExpoCard, ADR-453).

// The name and the timer: the same size and set alike, so the pair reads as one row (K1). Set tight,
// as large figures are: "#0059 12:04" then holds one row on a 241px card at 1366 (215px of them
// in 219), where at the face's own spacing the timer wrapped under.
export const figures = "text-display font-bold leading-none tracking-[-0.04em] tabular-nums";

// A chip's shape: 15px, bold, in capitals, on one line.
export const chipShape = "shrink-0 whitespace-nowrap rounded-tight px-2 py-px text-base font-bold uppercase";

// The card's one button (tokens.md): the screen's primary, 56px, full width, 6px under
// the dishes, not 8: two three-line tickets to a column at 768 (KDS-27).
// On night it keeps a 2px edge in the muted ink (KDS-9, ADR-391).
export const action = cx(
  "mt-1.5 flex min-h-charge w-full break-before-avoid break-inside-avoid items-center justify-center gap-2.5 rounded-button bg-accent text-xl font-semibold text-accent-fg hover:bg-accent-hover disabled:opacity-50 aria-disabled:opacity-50 aria-disabled:hover:bg-accent ink:border-2 ink:border-fg-muted",
  focusButton,
);
