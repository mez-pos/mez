// A control of a few choices side by side, one chosen (T12, W1): the floor's
// areas and its two views, and the waiter's groups of tables. One look on the
// till and the tablet. Each is a radiogroup with the arrow keys
// (`radioGroup`, shared/ui/radio-group.ts).

import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";

/** The sunken track the segments sit in. */
export const segmentTrack = "gap-1 rounded-pill bg-sunken p-1";

/** One segment: 48px, the chosen one in ink (tokens.md). */
export function segmentClass(on: boolean): string {
  return cx(
    "flex min-h-tap items-center justify-center gap-2 whitespace-nowrap rounded-pill px-4 text-base disabled:opacity-40",
    focusButton,
    on ? "bg-accent font-semibold text-accent-fg" : "text-fg-2 hover:bg-raised-high",
  );
}
