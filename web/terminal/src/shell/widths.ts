// The widths the terminal's layout changes at (tokens.md, Orientation), as
// media queries for the code. Where only a look changes, CSS says it with the
// `upright:` variant (tokens.css); where what is drawn changes (the rail as
// a sheet, the one line), the code asks here. Both ask in rem, as Tailwind's
// breakpoints do, so they agree at any browser font size (widths.test.ts).

import { setupPath } from "../../../shared/screens/setup/setup-path";
import { useMedia } from "../../../shared/use-media";

/** A tablet held upright: below 900px. */
export const upright = "(width < 56.25rem)";

/** Too narrow for the till or the kitchen: below 640px, where Tailwind's `sm` starts. */
export const tooNarrow = "(width < 40rem)";

/**
 * Whether the one line covers a path below 640px (SET-17): the till's and
 * the kitchen's screens, never the setup wizard's. The wizard is one column
 * with a phone's layout, and the back office's "Set up this venue" opens it
 * from a phone or a narrow window.
 */
export function linedAt(path: string): boolean {
  return path !== setupPath && !path.startsWith(`${setupPath}/`);
}

/** Whether the screen is upright now, kept in step as the tablet turns. */
export function useUpright(): boolean {
  return useMedia(upright);
}
