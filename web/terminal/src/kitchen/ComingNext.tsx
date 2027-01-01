// Coming next (ADR-752, 7 and 9; ADR-758): what this station will be sent when
// a later course is fired. Where the design draws "Upcoming (next 5)"
// (ADR-181) with minutes to go, nothing knows when an order will be sent; what
// is known is the mains behind the starters that have gone. So the list is
// that, with the course where the design has minutes. It shows only when it
// has rows (ADR-381).
//
// Its list has one place, under All day in the panel beside the board
// (AllDayPanel.tsx). While that is shut the dock says how many, and the first
// of them where there is room, and a tap opens the panel. ADR-757's sheet
// retires.

import { HourglassIcon } from "lucide-react";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { chipShape } from "./card-styles";
import { opens } from "./Dock";
import type { ComingRow } from "./kitchen-logic";

export interface ComingProps {
  coming: readonly ComingRow[];
  /** How many more courses wait behind the ones listed. */
  comingMore: number;
}

/** How many courses are held back, and what they are as far as the dock has room. Opens the panel that lists them. */
export function ComingCount({ coming, comingMore, onOpen }: ComingProps & { onOpen: (byKey: boolean) => void }) {
  if (coming.length === 0) return null;
  return (
    // As wide as what the pass leaves, and its own count at the least: the words show where there is room to read
    // one course, and are cut short, never a second line. Held upright the glyph and the count say it alone.
    <div className="@container min-w-24 flex-1 basis-0 upright:min-w-14">
      <button
        type="button"
        aria-expanded={false}
        onClick={opens(onOpen)}
        className={cx(
          "flex min-h-tap min-w-tap max-w-full items-center gap-1.5 whitespace-nowrap rounded-button px-2 text-sm text-fg-2 hover:bg-raised-high",
          focusButton,
        )}
      >
        <HourglassIcon aria-hidden="true" size={15} className="shrink-0 text-fg-3" />
        <span className="shrink-0 text-meta font-semibold uppercase text-fg-3 upright:sr-only">
          <span className="sr-only">Coming </span>Next
        </span>
        <span className="shrink-0 text-base font-bold tabular-nums text-fg">{coming.length + comingMore}</span>
        <span className="hidden min-w-0 truncate @min-[14rem]:block">{coming.map((c) => `${c.where} ${c.course} ${c.items}`).join(" · ")}</span>
      </button>
    </div>
  );
}

/** The rows: where, the course as a chip, the dishes; then how many more wait behind them. */
export function ComingRows({ coming, comingMore }: ComingProps) {
  return (
    <>
      <ul>
        {coming.map((c) => (
          <li key={c.id} className="border-t border-line px-3 py-1.5">
            <div className="flex items-center gap-2">
              <span className="min-w-0 truncate text-ticket-dish font-bold">{c.where}</span>
              <span className={cx(chipShape, "bg-chip-neutral-bg text-chip-neutral-fg")}>{c.course}</span>
            </div>
            <p className="text-ticket-sub leading-snug text-fg-2">{c.items}</p>
          </li>
        ))}
      </ul>
      {comingMore > 0 && <p className="border-t border-line px-3 py-2 text-ticket-sub text-fg-3">And {comingMore} more behind these.</p>}
    </>
  );
}
