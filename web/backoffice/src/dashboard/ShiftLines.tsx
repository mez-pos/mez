// The shift under the dashboard's title (Phase 20 Task 30e, EB-6, ADR-612),
// where B1 drew "trading since 8:02 AM": whether a shift is open, who
// opened it and when, or that none is; then how the last one closed, as its
// Z-report has it, with the way to that report. It comes with today's
// figures (`reports.view`), so it is for whoever may read them, and from
// mez Cloud too. Nothing of the open shift's cash: the drawer is counted
// blind (ADR-095).

import { Link } from "wouter";
import type { ShiftStanding } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { shiftWords, type CloseWords } from "./shift-logic";

interface ShiftLinesProps {
  shift: ShiftStanding;
  /** The moment the figures were read at: a time on another day than its own carries the day. */
  at: string;
  timezone: string | null;
}

const toneInk: Record<CloseWords["difference"]["tone"], string> = {
  success: "text-success",
  warning: "text-warning",
  danger: "text-danger",
};

export function ShiftLines({ shift, at, timezone }: ShiftLinesProps) {
  const w = shiftWords(shift, at, timezone);
  return (
    <div className="mt-2 flex max-w-prose flex-col gap-1 text-base text-fg-2">
      <p className="text-fg">{w.open}</p>
      {/* The difference's words say its direction; the ink only repeats it. */}
      {w.last && (
        <p>
          {w.last.text} <span className={cx("font-semibold", toneInk[w.last.difference.tone])}>{w.last.difference.text}</span>
          {w.last.reason && <>, &ldquo;{w.last.reason}&rdquo;</>}
          {w.last.stop}{" "}
          <Link href={`/reports/${w.last.zReport}`} className={cx("font-semibold text-accent-text underline", focusButton)}>
            {w.last.zLabel}
          </Link>
        </p>
      )}
    </div>
  );
}
