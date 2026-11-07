// The widths the terminal's layout changes at (tokens.md, Orientation), as
// media queries for the code. Where only a look changes, CSS says it with the
// `upright:` variant (tokens.css); where what is drawn changes (the rail as
// a sheet, the one line), the code asks here. Both ask in rem, as Tailwind's
// breakpoints do, so they agree at any browser font size (widths.test.ts).

import { useMedia } from "../../../shared/use-media";

/** A tablet held upright: below 900px. */
export const upright = "(width < 56.25rem)";

/** Too narrow for the till or the kitchen: below 640px, where Tailwind's `sm` starts. */
export const tooNarrow = "(width < 40rem)";

/** Whether the screen is upright now, kept in step as the tablet turns. */
export function useUpright(): boolean {
  return useMedia(upright);
}
