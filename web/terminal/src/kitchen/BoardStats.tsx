// What the pass rail holds under the tickets on the pass (Phase 19 Task 12a,
// ADR-442): Coming next, and today's stats in one line. The figures are the
// server's (ADR-178); kitchen-logic.ts only words them.
//
// Coming next is where the design draws "Upcoming (next 5)" (ADR-181). The
// design lists orders about to arrive, each with minutes to go; nothing knows
// when an order will be sent. What is known is what a station will be sent
// when a later course is fired: the mains behind the starters that have gone.
// So the list is that, with the course where the design has minutes. It shows
// only when it has rows (ADR-381); without the rail it is a strip
// (BoardHead.tsx).
//
// The stats fold into one line from 1536px, where they cost no ticket; Task
// 12b takes them off the board (the plan: prep times are the owner's).

import { HourglassIcon } from "lucide-react";
import type { ComingRow, StatRow } from "./kitchen-logic";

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
      <ul className="mt-3 grid min-h-0 content-start gap-2 overflow-y-auto short:mt-2">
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
    </section>
  );
}

/** Today's stats in one line, from 1536px wide. */
export function StatsLine({ rows }: { rows: readonly StatRow[] }) {
  return (
    <section
      aria-label="Today's stats"
      className="hidden shrink-0 flex-wrap items-baseline gap-x-4 gap-y-1 rounded-card border border-line bg-chrome px-4 py-3 text-base 2xl:flex"
    >
      <h2 className="text-fg-3">Today</h2>
      <dl className="contents">
        {rows.map((row) => (
          <div key={row.label} className="flex gap-2">
            <dt className="text-fg-2">{row.label}</dt>
            <dd className="font-bold tabular-nums">{row.value}</dd>
          </div>
        ))}
      </dl>
    </section>
  );
}
