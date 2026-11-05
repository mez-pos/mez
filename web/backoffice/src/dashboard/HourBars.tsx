// Sales by hour (Phase 19 Task 17b, B1): today's bar beside last week's for
// every hour of the trading day, against one round axis. Last week's whole
// day is drawn, so the hours still to come show what last week held; the
// hour still running is a lighter ink, since its bar is still growing.

import type { SalesHour } from "../../../shared/api-types";
import { formatMoney, formatMoneyCompact } from "../../../shared/money";
import { cx } from "../../../shared/ui/cx";
import { axisTicks, hourLabel } from "./dashboard-logic";
import { hourPairs, type HourPair } from "./today-logic";

interface HourBarsProps {
  today: readonly SalesHour[];
  /** Last week's same weekday, whole; null where there is no such day yet. */
  before: readonly SalesHour[] | null;
  /** "last Thursday". */
  against: string;
  currency: string;
  startHour: number;
  /** The hour the figures were read in. */
  nowHour: number | null;
}

export function HourBars({ today, before, against, currency, startHour, nowHour }: HourBarsProps) {
  const chart = hourPairs(today, before ?? [], currency, startHour, nowHour);
  const sold = chart.pairs.some((p) => p.todayBills > 0);
  // With no bar on either day, a scale of ₹0 to ₹4 says nothing: the axis goes unlabelled.
  const scaled = sold || chart.pairs.some((p) => p.beforeBills > 0);
  // Every hour has its bars; every other one is named, so the names do not run together,
  // and on a phone every fourth.
  const named = (i: number) => chart.pairs.length <= 8 || i % 2 === 0;
  const phoneNamed = (i: number) => chart.pairs.length <= 8 || i % 4 === 0;

  return (
    <div>
      <div className="flex gap-3">
        <div aria-hidden="true" className="flex h-56 flex-col justify-between text-right text-meta tracking-normal text-fg-muted">
          {axisTicks(chart.top).map((minor) => (
            <span key={minor}>{scaled ? formatMoneyCompact({ minor, currency }) : ""}</span>
          ))}
        </div>
        <div className="min-w-0 flex-1">
          <ul aria-label="Sales by hour" className="flex h-56 items-end gap-1 border-b border-line xl:gap-2">
            {chart.pairs.map((p) => (
              <li key={p.hour} title={pairText(p, against, before !== null)} className="flex h-full min-w-0 flex-1 items-end justify-center gap-px">
                <span className="sr-only">{pairText(p, against, before !== null)}</span>
                {before && <span aria-hidden="true" className="block w-1/2 max-w-3 rounded-t-tight bg-series-4" style={{ height: `${p.beforePercent}%` }} />}
                <span
                  aria-hidden="true"
                  className={cx("block w-1/2 max-w-3 rounded-t-tight", p.now ? "bg-series-3" : "bg-series-1")}
                  style={{ height: `${p.todayPercent}%` }}
                />
              </li>
            ))}
          </ul>
          <div aria-hidden="true" className="mt-2 flex gap-1 text-meta tracking-normal text-fg-muted xl:gap-2">
            {chart.pairs.map((p, i) => (
              <span
                key={p.hour}
                className={cx("min-w-0 flex-1 whitespace-nowrap text-center", p.now && "font-bold text-fg", !phoneNamed(i) && "max-sm:invisible")}
              >
                {named(i) ? hourLabel(p.hour) : ""}
              </span>
            ))}
          </div>
        </div>
      </div>
      {!sold && <p className="mt-3 text-sm text-fg-2">No bill has been paid yet today.</p>}
    </div>
  );
}

/**
 * The chart's key, beside its title: a swatch and a word for each day, and
 * for the hour still running while it has a bar, so its lighter ink is
 * said and not left to be guessed.
 */
export function HourKey({ against, compared, running }: { against: string; compared: boolean; running: boolean }) {
  const days = [
    { label: "Today", fill: "bg-series-1" },
    ...(running ? [{ label: "This hour so far", fill: "bg-series-3" }] : []),
    ...(compared ? [{ label: capitalised(against), fill: "bg-series-4" }] : []),
  ];
  return (
    <ul aria-label="Key" className="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-fg-2">
      {days.map((d) => (
        <li key={d.label} className="flex items-center gap-1.5">
          <span aria-hidden="true" className={cx("size-2.5 rounded-tight", d.fill)} />
          {d.label}
        </li>
      ))}
    </ul>
  );
}

function capitalised(s: string): string {
  return s.charAt(0).toUpperCase() + s.slice(1);
}

/** An hour in words: "1 PM: today, 3 bills, ₹3,400.00; last Thursday, 2 bills, ₹2,100.00". */
function pairText(p: HourPair, against: string, compared: boolean): string {
  const day = (bills: number, total: HourPair["today"]) => (total ? `${bills} ${bills === 1 ? "bill" : "bills"}, ${formatMoney(total)}` : "no bills");
  const today = `${hourLabel(p.hour)}: today${p.now ? " so far" : ""}, ${day(p.todayBills, p.today)}`;
  return compared ? `${today}; ${against}, ${day(p.beforeBills, p.before)}` : today;
}
