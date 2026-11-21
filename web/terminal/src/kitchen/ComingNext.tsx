// Coming next in the pass rail (Phase 19 Task 12a, ADR-442): what this station
// will be sent when a later course is fired. Where the design draws "Upcoming
// (next 5)" (ADR-181) with minutes to go, nothing knows when an order will be
// sent; what is known is the mains behind the starters that have gone. So the
// list is that, with the course where the design has minutes. It shows only
// when it has rows (ADR-381); without the rail it is a strip (BoardHead.tsx),
// and while that board pages, a count in the head that opens it in a sheet
// (EK-3, ADR-586). Today's stats left the board in Task 12b (ADR-443): prep
// times are the owner's.

import { HourglassIcon } from "lucide-react";
import { Sheet } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import type { ComingRow } from "./kitchen-logic";

interface ComingListProps {
  coming: readonly ComingRow[];
  /** How many more courses wait behind the ones listed. */
  comingMore: number;
}

/** Coming next, in the rail: where, the course as a chip, and the dishes. */
export function ComingList({ coming, comingMore }: ComingListProps) {
  return (
    <section aria-label="Coming next" className="flex max-h-[45%] shrink-0 flex-col rounded-card border border-line bg-chrome p-4 short:p-3">
      <h2 className="flex items-center gap-2.5 font-title text-xl">
        <HourglassIcon aria-hidden="true" size={20} className="shrink-0 text-fg-3" />
        Coming next
        <span className="ml-auto tabular-nums text-fg-3">{coming.length + comingMore}</span>
      </h2>
      <ComingRows coming={coming} comingMore={comingMore} className="mt-3 overflow-y-auto short:mt-2" />
    </section>
  );
}

interface ComingSheetProps extends ComingListProps {
  open: boolean;
  onClose: () => void;
}

/** Coming next, opened from its count in the head while a narrow board pages (ADR-586). */
export function ComingSheet({ open, onClose, coming, comingMore }: ComingSheetProps) {
  return (
    <Sheet open={open} onClose={onClose} title="Coming next">
      {/* Fired while it was open, the last course leaves the list: it says so rather than closing under a finger. */}
      {coming.length === 0 ? <p className="text-lg text-fg-3">Nothing is held back now.</p> : <ComingRows coming={coming} comingMore={comingMore} />}
    </Sheet>
  );
}

/** The rows: where, the course as a chip, the dishes; then how many more wait behind them. */
function ComingRows({ coming, comingMore, className }: ComingListProps & { className?: string }) {
  return (
    <>
      <ul className={cx("grid min-h-0 content-start gap-2", className)}>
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
