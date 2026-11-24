// The shift under the dashboard's title (Phase 20 Task 30e, EB-6, ADR-612):
// whether one is open, who opened it and when, or that none is; and how the
// last one closed, as its Z-report has it. Every figure is the server's.

import type { ShiftLastClose, ShiftOpenNow, ShiftStanding } from "../../../shared/api-types";
import { formatMoney } from "../../../shared/money";
import { addDays, dayText, venueDay, venueTime } from "../../../shared/venue-clock";
import { differenceWords } from "../../../shared/zreport/zreport-logic";

/**
 * When, for a sentence about the shift: "9:02 AM" on the venue's today,
 * "9:02 AM yesterday", and "9:02 AM on 21 Nov 2026" before that, so a
 * shift left open since Saturday does not read as since this morning.
 * `now` is the moment the report was read at.
 */
export function shiftWhen(iso: string, now: string, timezone: string | null): string {
  const time = venueTime(iso, timezone);
  const on = venueDay(iso, timezone);
  const today = venueDay(now, timezone);
  if (!time || on === "" || on === today) return time;
  return on === addDays(today, -1) ? `${time} yesterday` : `${time} on ${dayText(on)}`;
}

/** The shift open now, or that none is. */
export function openText(open: ShiftOpenNow | null, now: string, timezone: string | null): string {
  if (!open) return "No shift is open.";
  const since = `Shift open since ${shiftWhen(open.opened_at, now, timezone)}, opened by ${open.opened_by_name}`;
  // Counted, it takes no more orders (ADR-095): said, so an empty hour is not read as a quiet one.
  return open.counted ? `${since}: its drawer is counted, and it waits to be closed.` : `${since}.`;
}

/** How the last shift closed, as its Z-report has it: the sentence, the difference in its tone, and why. */
export interface CloseWords {
  text: string;
  difference: { text: string; tone: "success" | "danger" | "warning" };
  reason: string | null;
  /** What ends the sentence: a full stop, or nothing where the reason quoted ends in its own. */
  stop: "." | "";
  zReport: number;
  /** The link's words: "Z-report 14", or "Z-report 16, correcting 14", as the slip printed at the close was 14. */
  zLabel: string;
}

export function closeWords(last: ShiftLastClose, now: string, timezone: string | null): CloseWords {
  const counted = `${formatMoney(last.counted)} counted against ${formatMoney(last.expected)} expected`;
  const reason = last.reason?.trim() || null;
  const corrects = last.corrects ?? 0;
  return {
    text: `The last shift closed at ${shiftWhen(last.closed_at, now, timezone)}, by ${last.closed_by_name}: ${counted}.`,
    difference: differenceWords(last.variance),
    reason,
    stop: reason && /[.!?]$/.test(reason) ? "" : ".",
    zReport: last.z_report,
    zLabel: corrects > 0 ? `Z-report ${last.z_report}, correcting ${corrects}` : `Z-report ${last.z_report}`,
  };
}

/** Both, for the header: the open shift always, the last close where there has been one. */
export function shiftWords(s: ShiftStanding, now: string, timezone: string | null): { open: string; last: CloseWords | null } {
  return { open: openText(s.open, now, timezone), last: s.last ? closeWords(s.last, now, timezone) : null };
}
