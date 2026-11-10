// Below 640px wide the till and the kitchen show one line and nothing else
// (tokens.md, Orientation; Phase 19 Task 22b1): a phone, or a small tablet
// held upright. A till's three columns are never squeezed into a phone's
// width; the back office, which has a phone's layout, is the way out.
//
// The screens stay in the page under the line, hidden: the lines of an order
// still being added live in memory alone (use-ticket.ts), and so does what
// holds the Android app's update back (quiet.ts); a tablet turned back is
// where it was, a sheet still open. Hidden, nothing can be tapped or
// focused, and no key reaches them: the till's and the board's keys listen on
// the window (a dish's code and Enter, the bump bar), so while the line is up
// every key is stopped before they hear it.
//
// The line is a modal dialog of its own, opened last: a sheet left open when
// the tablet turned is a modal too, and would make the line's link inert.
//
// The setup wizard is not under it (SET-17): one column with a phone's
// layout, and opened from a phone by the back office's "Set up this venue".

import { useEffect, useId, type ReactNode } from "react";
import { useLocation } from "wouter";
import { useDialog } from "../../../shared/ui/use-dialog";
import { cx } from "../../../shared/ui/cx";
import { useMedia } from "../../../shared/use-media";
import { backOffice } from "./nav-logic";
import { linedAt, tooNarrow } from "./widths";
import { focusButton } from "../../../shared/ui/focus";

export function TooNarrow({ children }: { children: ReactNode }) {
  // Read where the page is now, so leaving the wizard for the till brings the line up.
  const [path] = useLocation();
  const narrow = useMedia(tooNarrow) && linedAt(path);
  // Escape asks it to close, and it stays: only a wider screen closes it.
  const line = useDialog(narrow, () => undefined);
  const said = useId();
  useEffect(() => {
    if (!narrow) return;
    // The line holds the focus itself, not its link: an Enter from a bump bar
    // follows nothing. Tab still reaches the link.
    line.current?.focus();
    // The window's capture runs before any listener the screens added to it.
    const stop = (event: KeyboardEvent) => event.stopImmediatePropagation();
    window.addEventListener("keydown", stop, true);
    return () => window.removeEventListener("keydown", stop, true);
  }, [narrow, line]);
  return (
    <>
      <dialog
        ref={line}
        aria-labelledby={said}
        tabIndex={-1}
        className="m-0 h-screen max-h-none w-screen max-w-none items-center justify-center border-0 bg-canvas px-6 text-fg outline-none open:flex"
      >
        {/* The link's padding makes its words a finger's target without moving the line. */}
        <p id={said} className="max-w-[20ch] text-center text-title font-semibold text-balance">
          Turn the tablet sideways, or{" "}
          <a href={backOffice.home} className={cx("py-2.5 underline underline-offset-4", focusButton)}>
            open the back office
          </a>
        </p>
      </dialog>
      {/* No box of its own while the screens show, so they lay out as before. */}
      <div className={cx(narrow ? "hidden" : "contents")}>{children}</div>
    </>
  );
}
