// The till's clock (T04): the time over the date, at the right of the header,
// where the status bar's clock was (Phase 19 Task 3). The venue's clock, not
// the device's, so a tablet set wrong still shows the trading day right;
// between midnight and the day start the date line names the trading day
// still running (BO-3, ADR-385).

import { useClock } from "../../../shared/use-clock";
import { cx } from "../../../shared/ui/cx";
import type { VenueClock } from "../../../shared/venue-clock";
import { headClock } from "../../../shared/venue-text";

export function HeaderClock({ clock, className }: { clock: VenueClock; className?: string }) {
  const now = useClock(1000);
  const shown = headClock(new Date(now), clock);
  return (
    <p className={cx("flex flex-col items-end leading-tight tabular-nums", className)}>
      <span className="sr-only">{shown.label}</span>
      <span aria-hidden="true" className="text-base font-semibold">
        {shown.time}
      </span>
      <span aria-hidden="true" className="text-sm text-fg-3">
        {shown.date}
      </span>
    </p>
  );
}
