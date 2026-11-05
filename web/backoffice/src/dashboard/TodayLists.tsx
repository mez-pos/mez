// The dashboard's two lists under the chart (Phase 19 Task 17b, B1): the
// dishes that took the most today, each with a bar against the best, and
// how guests paid, as one stacked bar and a line for each way.

import type { Group, Payment } from "../../../shared/api-types";
import { Money } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { Nothing } from "./Panel";
import { paidBy, topDishes } from "./today-logic";

/** How many dishes the card has room for; Sales reports has them all. */
const dishRows = 5;

export function TopDishes({ items }: { items: readonly Group[] }) {
  const rows = topDishes(items, dishRows);
  if (rows.length === 0) return <Nothing>Nothing has sold yet today.</Nothing>;
  return (
    <ol className="grid gap-3">
      {rows.map((d) => (
        <li key={d.key} className="grid grid-cols-[minmax(0,1fr)_auto_auto] items-start gap-x-4">
          <div className="min-w-0">
            <p className="truncate text-base font-semibold">{d.name}</p>
            <span aria-hidden="true" className="mt-1 block h-1 rounded-pill bg-series-2" style={{ width: `${d.percent}%` }} />
          </div>
          <span className="text-sm text-fg-2">{d.qty} sold</span>
          <Money amount={d.net} className="text-base font-semibold" />
        </li>
      ))}
    </ol>
  );
}

// The chart's series in their order (tokens.md, Charts), whose neighbours
// part for a reader without colour vision: the most paid is ink.
const fills = ["bg-series-1", "bg-series-2", "bg-series-3", "bg-series-4", "bg-series-5", "bg-series-6"] as const;
const fillOf = (i: number) => fills[Math.min(i, fills.length - 1)];

export function HowPaid({ payments }: { payments: readonly Payment[] }) {
  const rows = paidBy(payments);
  if (rows.length === 0) return <Nothing>Nothing has been paid yet today.</Nothing>;
  const stacked = rows.some((r) => r.width > 0);
  return (
    <div className="grid gap-3">
      {stacked && (
        <span aria-hidden="true" className="flex h-3 gap-0.5 overflow-hidden rounded-pill">
          {rows.map((r, i) => (
            <span key={r.method} className={cx("block h-full", fillOf(i))} style={{ width: `${r.width}%` }} />
          ))}
        </span>
      )}
      <ul className="grid gap-1.5">
        {rows.map((r, i) => (
          <li key={r.method} className="grid grid-cols-[auto_minmax(0,1fr)_auto_auto] items-center gap-x-3 text-base">
            <span aria-hidden="true" className={cx("size-2.5 rounded-tight", fillOf(i))} />
            <span>{r.name}</span>
            <span className="text-right text-fg-2">{r.percent === null ? "" : `${r.percent}%`}</span>
            <Money amount={r.net} className="min-w-24 text-right font-semibold" />
          </li>
        ))}
      </ul>
    </div>
  );
}
