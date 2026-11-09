// The dashboard's figures (Phase 19 Task 17b, B1): today so far beside the
// same weekday last week at the same time of day. Every figure is the
// server's (`GET /api/v1/reports/today`); this sets two side by side, says
// the difference in words, and turns totals into the lengths of bars.

import type { Group, Money, Payment, PaymentMethod, SalesHour, TodayReport } from "../../../shared/api-types";
import { averageMoney, formatMoney } from "../../../shared/money";
import { methodName } from "../../../shared/zreport/zreport-logic";
import { shares, slotOf, weekdayName } from "../sales/sales-logic";
import { axisTop, change } from "./dashboard-logic";

/** The weekday of a trading day: "Thursday" for "2026-10-01"; "" for what is not a day. */
export function weekdayOf(day: string): string {
  const d = new Date(`${day}T12:00:00Z`);
  if (!/^\d{4}-\d{2}-\d{2}$/.test(day) || Number.isNaN(d.getTime())) return "";
  return weekdayName(d.getUTCDay() === 0 ? 7 : d.getUTCDay());
}

/** What today is set beside, "last Thursday". */
export function lastWeekday(t: Pick<TodayReport, "before">): string {
  return `last ${weekdayOf(t.before.day)}`;
}

export type Direction = "up" | "down" | "same";

/** A figure beside last week's, in words; the arrow is drawn from the direction. */
export interface Note {
  /** Null where there is no way it went: nothing to compare with. */
  direction: Direction | null;
  text: string;
}

/**
 * Net sales so far beside last week's: "21% up on last Thursday, ₹16,890.00".
 * A difference too small to be a whole percent is "Under 1% up", not "Same":
 * the same is kept for the same amount.
 */
export function salesNote(today: Money, before: Money, against: string): Note {
  const c = change(today.minor, before.minor);
  if (!c) return { direction: null, text: `Nothing sold by this time ${against}${today.minor > 0 ? "" : " either"}` };
  if (today.minor === before.minor) return { direction: "same", text: `Same as ${against}, ${formatMoney(before)}` };
  const direction = today.minor > before.minor ? "up" : "down";
  const percent = c.percent === 0 ? "Under 1%" : `${c.percent}%`;
  return { direction, text: `${percent} ${direction} on ${against}, ${formatMoney(before)}` };
}

/** Bills so far beside last week's: "4 more than last Thursday". */
export function billsNote(today: number, before: number, against: string): Note {
  const d = today - before;
  if (d === 0) return { direction: "same", text: `Same as ${against}` };
  return { direction: d > 0 ? "up" : "down", text: `${Math.abs(d)} ${d > 0 ? "more" : "fewer"} than ${against}` };
}

/** The average bill beside last week's: "₹12.00 down on last Thursday". Null before today's first bill. */
export function averageNote(today: Money | null, before: Money | null, against: string): Note | null {
  if (!today) return null;
  if (!before) return { direction: null, text: `No bill by this time ${against}` };
  const d = today.minor - before.minor;
  if (d === 0) return { direction: "same", text: `Same as ${against}` };
  return { direction: d > 0 ? "up" : "down", text: `${formatMoney({ ...today, minor: Math.abs(d) })} ${d > 0 ? "up" : "down"} on ${against}` };
}

/** An hour of the clock as a span: "1 to 2 PM", "11 AM to 12 PM", "11 PM to 12 AM". */
export function hourSpan(hour: number): string {
  const end = (hour + 1) % 24;
  const twelve = (h: number) => h % 12 || 12;
  const half = (h: number) => (h < 12 ? "AM" : "PM");
  if (half(hour) === half(end)) return `${twelve(hour)} to ${twelve(end)} ${half(end)}`;
  return `${twelve(hour)} ${half(hour)} to ${twelve(end)} ${half(end)}`;
}

/** The hour that took the most in net sales so far, the earlier in the trading day on a tie; null before the first bill. */
export function busiestHour(hours: readonly SalesHour[], startHour: number): number | null {
  let best: SalesHour | null = null;
  for (const h of hours) {
    if (h.bills <= 0) continue;
    const better = !best || h.net.minor > best.net.minor || (h.net.minor === best.net.minor && slotOf(h.hour, startHour) < slotOf(best.hour, startHour));
    if (better) best = h;
  }
  return best ? best.hour : null;
}

/** The four figures along the top. */
export interface Figures {
  /** Net sales so far: after discounts, as Sales reports count them, with the tax in them where the menu's prices include it. */
  net: Money;
  netNote: Note | null;
  bills: number;
  billsNote: Note | null;
  /** Net sales over the bills; null before the first bill. */
  average: Money | null;
  averageNote: Note | null;
  guests: number;
  /** The busiest hour so far, "1 to 2 PM"; null before the first bill. */
  busiest: string | null;
}

/**
 * Today's figures and how each stands against last week. Where the venue
 * was not yet trading on last week's day, nothing is compared: the page's
 * subtitle says so once, rather than every figure saying it.
 */
export function figures(t: TodayReport, startHour: number): Figures {
  const against = lastWeekday(t);
  const compared = t.before.traded;
  const average = averageMoney(t.sales.net, t.sales.bills);
  const busiest = busiestHour(t.hours, startHour);
  return {
    net: t.sales.net,
    netNote: compared ? salesNote(t.sales.net, t.before.sales.net, against) : null,
    bills: t.sales.bills,
    billsNote: compared ? billsNote(t.sales.bills, t.before.sales.bills, against) : null,
    average,
    averageNote: compared ? averageNote(average, averageMoney(t.before.sales.net, t.before.sales.bills), against) : null,
    guests: t.sales.covers,
    busiest: busiest === null ? null : hourSpan(busiest),
  };
}

/** The hours the chart always shows, so a quiet morning is not one wide bar: 8 AM to 10 PM. */
const chartOpens = 8;
const chartCloses = 22;

/**
 * Those hours as places in the trading day, first and last. A day that
 * starts after 8 AM shows from its start, and one that starts after 10 PM
 * the whole day: 8 AM would otherwise fall at the end of the day, after
 * 10 PM.
 */
export function chartWindow(startHour: number): { first: number; last: number } {
  const first = startHour <= chartOpens ? slotOf(chartOpens, startHour) : 0;
  const last = startHour <= chartCloses ? slotOf(chartCloses, startHour) : 23;
  return { first, last };
}

/** One hour of the chart: today's bar beside last week's, each the hour's net sales. */
export interface HourPair {
  /** The hour of the clock, 0 to 23. */
  hour: number;
  today: Money | null;
  todayBills: number;
  /** The bar's height against the axis, 0 to 100. A height on screen, not money. */
  todayPercent: number;
  before: Money | null;
  beforeBills: number;
  beforePercent: number;
  /** The hour the figures were read in: today's bar is still growing. */
  now: boolean;
}

export interface PairChart {
  pairs: HourPair[];
  /** The top of the axis, in minor units: a round figure at or above the best hour of either day. */
  top: number;
}

/**
 * Today's net sales and last week's by the hour, from 8 AM to 10 PM or
 * wider where either day had a bill outside that, in the trading day's
 * order: 1 AM comes after the evening it belongs to. Net, as the headline
 * figure is, so the bars add up to it. Last week's are the whole day, so
 * the hours still to come show what last week held.
 */
export function hourPairs(today: readonly SalesHour[], before: readonly SalesHour[], currency: string, startHour: number, nowHour: number | null): PairChart {
  const live = [...today, ...before].filter((c) => c.bills > 0);
  const slots = live.map((c) => slotOf(c.hour, startHour));
  const window = chartWindow(startHour);
  const first = Math.min(window.first, ...slots);
  const last = Math.max(window.last, ...slots);
  const top = axisTop(Math.max(0, ...live.map((c) => c.net.minor)), currency);
  const height = (minor: number) => (minor > 0 ? Math.max(1, Math.round((minor * 100) / top)) : 0);
  const pairs = Array.from({ length: last - first + 1 }, (_, i): HourPair => {
    const hour = (first + i + startHour) % 24;
    const t = today.find((c) => c.hour === hour && c.bills > 0);
    const b = before.find((c) => c.hour === hour && c.bills > 0);
    return {
      hour,
      today: t?.net ?? null,
      todayBills: t?.bills ?? 0,
      todayPercent: height(t?.net.minor ?? 0),
      before: b?.net ?? null,
      beforeBills: b?.bills ?? 0,
      beforePercent: height(b?.net.minor ?? 0),
      now: hour === nowHour,
    };
  });
  return { pairs, top };
}

/** One dish of the top dishes. */
export interface DishRow {
  key: string;
  name: string;
  qty: number;
  /** After discounts, as the headline figure. */
  net: Money;
  /** The bar under its name against the best dish's, 0 to 100. */
  percent: number;
}

/** The dishes that took the most in net sales so far, then by how many sold. The server's rows in another order. */
export function topDishes(items: readonly Group[], limit: number): DishRow[] {
  const sold = [...items]
    .filter((g) => g.qty > 0 && g.net.minor > 0)
    .sort((a, b) => b.net.minor - a.net.minor || b.qty - a.qty || a.name.localeCompare(b.name))
    .slice(0, limit);
  const best = sold[0]?.net.minor ?? 0;
  return sold.map((g) => ({
    key: g.key,
    name: g.name,
    qty: g.qty,
    net: g.net,
    percent: best > 0 ? Math.max(1, Math.round((g.net.minor * 100) / best)) : 0,
  }));
}

/** One way guests paid. */
export interface PaidRow {
  method: PaymentMethod;
  name: string;
  net: Money;
  /** A whole percentage of what was paid, for the words; null when a refund left a method below nothing. */
  percent: number | null;
  /** Its part of the stacked bar, exact, 0 to 100; 0 when nothing can be stacked. */
  width: number;
}

/** What was paid by each method, the most first, net of voids and refunds. A method that came to nothing is left out. */
export function paidBy(payments: readonly Payment[]): PaidRow[] {
  const kept = payments.filter((p) => p.net.minor !== 0).sort((a, b) => b.net.minor - a.net.minor);
  const percents = shares(kept.map((p) => p.net.minor));
  const sum = kept.reduce((s, p) => s + p.net.minor, 0);
  return kept.map((p, i) => ({
    method: p.method,
    name: methodName(p.method),
    net: p.net,
    percent: percents ? (percents[i] ?? 0) : null,
    width: percents && sum > 0 ? (p.net.minor * 100) / sum : 0,
  }));
}
