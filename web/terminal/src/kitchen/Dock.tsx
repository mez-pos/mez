// The dock (ADR-752, 7 and 8; ADR-757): one row at the foot of the kitchen's
// board, at every width. What is on the pass (DockPass.tsx), what is coming
// next, the board's pages, Done today (the drawer of tickets gone from the
// pass, ADR-455) and Display (what this display is set to, DisplaySheet.tsx).
// The expo's board has the same row with no pass: its cards are the pass.
//
// It replaces the pass rail, the strip it became under 1280px, Coming next's
// strip under the head and ADR-443's row of switches: what is set once a wall
// does not stand on the board all night.
//
// Only the pass gives way: its tickets turn small, and every other part keeps
// its width (ADR-767).
// Under 1280px a button that is a glyph has its word under it, at 12px in the
// dock's height (KDS-58, ADR-767): beside it, the words took the pass's width,
// and with none a cook learned each by pressing it.

import { HistoryIcon, SlidersHorizontalIcon, type LucideIcon } from "lucide-react";
import type { MouseEvent, ReactNode } from "react";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { clickedByPointer } from "./keys-logic";

interface DockProps {
  /** What stands at its left end and takes the room there is: the pass and Coming next; on the expo's, that more orders wait. */
  children?: ReactNode;
  /** The board's pages, when it has more than one. */
  pager?: ReactNode;
  /** Opens Done today (ADR-455). */
  onDone: () => void;
  /** Opens the display's own choices (ADR-743). */
  onDisplay: () => void;
}

export function Dock({ children, pager, onDone, onDisplay }: DockProps) {
  return (
    <footer className="flex min-h-14 shrink-0 items-center gap-2.5 border-t border-line bg-chrome pr-2 pl-3 upright:gap-1.5 upright:pl-2">
      <div className="flex min-w-0 flex-1 items-center gap-2.5 upright:gap-1.5">{children}</div>
      {pager}
      <div className="flex shrink-0 items-center">
        <Tool icon={HistoryIcon} word="Done today" onOpen={onDone} />
        <Tool icon={SlidersHorizontalIcon} word="Display" onOpen={onDisplay} />
      </div>
    </footer>
  );
}

/**
 * Opens a sheet over the board, or All day's panel beside it, from a button in the dock or the head. Opened by a tap, the
 * sheet gives the focus back to the page when it closes, not to the button: a
 * bump bar's Enter then is the board's Bump, not the sheet opened again (EK-9,
 * ADR-598). Opened by a key or a screen reader, the focus comes back; `open` is told which.
 */
export function opens(open: (byKey: boolean) => void): (e: MouseEvent<HTMLButtonElement>) => void {
  return (e) => {
    const byPointer = clickedByPointer(e);
    if (byPointer) e.currentTarget.blur();
    open(!byPointer);
  };
}

/** A dock button's glyph and its word: the word beside it, and under 1280px small and under it (KDS-58). */
export function GlyphWord({ glyph, children }: { glyph: ReactNode; children: ReactNode }) {
  return (
    <span className="flex items-center gap-1.5 max-xl:flex-col max-xl:gap-px">
      {glyph}
      <span className="max-xl:text-meta max-xl:leading-[1.1] max-xl:tracking-normal">{children}</span>
    </span>
  );
}

/** What a button that holds one is padded by. */
export const glyphWordPad = "px-3 max-xl:px-2 upright:px-1";

function Tool({ icon: Icon, word, onOpen }: { icon: LucideIcon; word: string; onOpen: () => void }) {
  return (
    <button
      type="button"
      aria-haspopup="dialog"
      onClick={opens(onOpen)}
      className={cx(
        "flex min-h-tap min-w-tap items-center justify-center whitespace-nowrap rounded-button text-base font-semibold hover:bg-raised-high",
        glyphWordPad,
        focusButton,
      )}
    >
      <GlyphWord glyph={<Icon aria-hidden="true" size={18} className="shrink-0" />}>{word}</GlyphWord>
    </button>
  );
}
