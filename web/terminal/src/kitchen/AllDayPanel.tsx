// All day, opened (ADR-752, 9; ADR-758): every dish still to make and how many
// of it, most first, and under them what is coming next. A column beside the
// board, as wide as one of its tickets may be, and never over it: the board
// flows again in the room that is left, so no ticket is hidden behind a list
// and the board's keys stay awake.
//
// The head's All day opens it (BoardHead.tsx), and so does Coming next's count
// in the dock (ComingNext.tsx). Open or shut is the display's own and is kept;
// until a cook has said, it is open where the screen is wide enough to spare
// the column.
//
// Its type is the display's ticket size: it is read from where the tickets are.

import { XIcon } from "lucide-react";
import { useEffect, useRef, useState } from "react";
import { browserStorage } from "../../../shared/auth/storage";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { useMedia } from "../../../shared/use-media";
import { allDayShown, readAllDay, writeAllDay } from "./board-prefs";
import { ComingRows, type ComingProps } from "./ComingNext";
import { opens } from "./Dock";
import { allDayPortions, type AllDay } from "./kitchen-logic";

/** The panel's id, for the head's button to name what it opens. */
export const allDayPanelId = "all-day";

/** A screen that can spare a column: at 1600, on Regular, the tickets keep five beside it. */
const WIDE = "(min-width: 1600px)";

interface AllDayChoice {
  open: boolean;
  /** Opens or shuts it, and keeps that on this device. */
  setOpen: (open: boolean) => void;
}

/** Whether All day is open on this display. */
export function useAllDay(): AllDayChoice {
  const wide = useMedia(WIDE);
  const [kept, setKept] = useState(() => readAllDay(browserStorage("local")));
  return {
    open: allDayShown(kept, wide),
    setOpen: (open) => {
      setKept(open);
      writeAllDay(browserStorage("local"), open);
    },
  };
}

interface AllDayPanelProps extends ComingProps {
  /** Undefined until the board has been read: then nothing is said, since "no dishes" would be a guess. */
  counts: readonly AllDay[] | undefined;
  /** Takes the focus as it opens: from the dock by a key, whose button goes as the panel comes. */
  takesFocus: boolean;
  /** `byKey`: shut from a keyboard, whose focus has to go somewhere. */
  onClose: (byKey: boolean) => void;
}

export function AllDayPanel({ counts, coming, comingMore, takesFocus, onClose }: AllDayPanelProps) {
  const panel = useRef<HTMLElement>(null);
  const takes = useRef(takesFocus);
  useEffect(() => {
    if (takes.current) panel.current?.focus();
  }, []);
  const portions = counts && allDayPortions(counts);
  return (
    <aside
      ref={panel}
      id={allDayPanelId}
      tabIndex={-1}
      aria-label="All day"
      className="my-2 mr-2 flex w-ticket shrink-0 flex-col overflow-hidden rounded-card border border-line bg-chrome -outline-offset-2 outline-focus focus-visible:outline-2"
    >
      <div className="flex shrink-0 items-center gap-2 pl-3">
        <h2 className="text-lg font-semibold whitespace-nowrap">All day</h2>
        {/* The same number the head says where it has no room to name a dish. */}
        <span className="flex-1 text-right text-sm tabular-nums text-fg-3">
          {portions !== undefined && (
            <>
              {portions}
              <span className="sr-only"> {portions === 1 ? "dish" : "dishes"} to make</span>
            </>
          )}
        </span>
        <button
          type="button"
          aria-label="Close All day"
          onClick={opens(onClose)}
          className={cx("flex size-tap shrink-0 items-center justify-center rounded-button text-fg-2 hover:bg-raised-high", focusButton)}
        >
          <XIcon aria-hidden="true" size={18} />
        </button>
      </div>
      {/* Each part scrolls by itself, so a long list of dishes never pushes what is coming next out of sight. */}
      {counts?.length === 0 && <p className="border-t border-line px-3 py-2 text-ticket-sub text-fg-3">No dishes to make.</p>}
      {counts && counts.length > 0 && (
        <ul className="min-h-0 overflow-y-auto border-t border-line">
          {counts.map((c) => (
            <li
              key={c.name}
              className="grid grid-cols-[minmax(var(--ticket-qty),auto)_minmax(0,1fr)] items-baseline gap-2 border-line px-3 py-ticket-row-pad text-ticket-dish leading-tight not-first:border-t"
            >
              <span className="text-right font-bold tabular-nums">{c.qty}</span>
              <span className="text-fg-2">{c.name}</span>
            </li>
          ))}
        </ul>
      )}
      {coming.length > 0 && (
        <section aria-label="Coming next" className="flex max-h-1/2 shrink-0 flex-col border-t border-line">
          <h3 className="flex shrink-0 items-baseline justify-between px-3 py-2 text-lg font-semibold">
            Coming next
            <span className="text-sm font-normal tabular-nums text-fg-3">{coming.length + comingMore}</span>
          </h3>
          <div className="min-h-0 overflow-y-auto">
            <ComingRows coming={coming} comingMore={comingMore} />
          </div>
        </section>
      )}
    </aside>
  );
}
