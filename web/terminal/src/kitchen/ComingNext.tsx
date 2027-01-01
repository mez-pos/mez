// Coming next in the dock (ADR-752, 7; ADR-757): what this station will be sent
// when a later course is fired. Where the design draws "Upcoming (next 5)"
// (ADR-181) with minutes to go, nothing knows when an order will be sent; what
// is known is the mains behind the starters that have gone. So the list is
// that, with the course where the design has minutes. It shows only when it
// has rows (ADR-381): how many, the first of them beside it where there is
// room, and all of them in a sheet, a tap away at every width. It takes no
// height from the tickets, so it no longer folds as the board pages (ADR-586).

import { HourglassIcon } from "lucide-react";
import { Sheet } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { opens } from "./Dock";
import type { ComingRow } from "./kitchen-logic";

interface ComingProps {
  coming: readonly ComingRow[];
  /** How many more courses wait behind the ones listed. */
  comingMore: number;
}

/** How many courses are held back, and what they are as far as the dock has room. Opens the list. */
export function ComingCount({ coming, comingMore, onOpen }: ComingProps & { onOpen: () => void }) {
  if (coming.length === 0) return null;
  return (
    // As wide as what the pass leaves, and its own count at the least: the words show where there is room to read
    // one course, and are cut short, never a second line. Held upright the glyph and the count say it alone.
    <div className="@container min-w-24 flex-1 basis-0 upright:min-w-14">
      <button
        type="button"
        aria-haspopup="dialog"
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

/** Coming next, opened from its count in the dock. */
export function ComingSheet({ open, onClose, coming, comingMore }: ComingProps & { open: boolean; onClose: () => void }) {
  return (
    <Sheet open={open} onClose={onClose} title="Coming next">
      {/* Fired while it was open, the last course leaves the list: it says so rather than closing under a finger. */}
      {coming.length === 0 ? <p className="text-lg text-fg-3">Nothing is held back now.</p> : <ComingRows coming={coming} comingMore={comingMore} />}
    </Sheet>
  );
}

/** The rows: where, the course as a chip, the dishes; then how many more wait behind them. */
function ComingRows({ coming, comingMore }: ComingProps) {
  return (
    <>
      <ul className="grid content-start gap-2">
        {coming.map((c) => (
          <li key={c.id} className="rounded border border-line p-3 short:p-2.5">
            <div className="flex items-center gap-2.5">
              <span className="min-w-0 flex-1 truncate text-lg font-bold">{c.where}</span>
              <span className="shrink-0 rounded-tight bg-chip-neutral-bg px-2 py-0.5 text-meta font-semibold uppercase text-chip-neutral-fg">{c.course}</span>
            </div>
            <p className="mt-1 text-base text-fg-2">{c.items}</p>
          </li>
        ))}
      </ul>
      {comingMore > 0 && <p className="mt-2 text-base text-fg-3">And {comingMore} more behind these.</p>}
    </>
  );
}
