// What the dashboard and Sales reports work out for themselves (D12). Every
// figure is the server's: this compares two figures, picks the rows a card
// has room for, and finds a round top for an axis. Today against last week
// is `today-logic.ts` (Phase 19 Task 17b).

import type { Group, StockItem } from "../../../shared/api-types";
import type { StockLevel } from "../../../shared/ui/status";
import { exponentOf } from "../../../shared/money";

export interface Change {
  direction: "up" | "down" | "same";
  /** A whole percentage of yesterday's figure, never negative. */
  percent: number;
}

/** Today beside yesterday; null when yesterday had nothing to compare with. */
export function change(today: number, yesterday: number): Change | null {
  if (yesterday <= 0) return null;
  const percent = Math.round((Math.abs(today - yesterday) * 100) / yesterday);
  if (percent === 0) return { direction: "same", percent: 0 };
  return { direction: today > yesterday ? "up" : "down", percent };
}

/** What the dashboard compares today so far with: the whole of the day before. */
export const yesterday = "all of yesterday";

/** A change in words: "Up 12% on all of yesterday", "Down 4% on the 7 days before". */
export function changeText(c: Change | null, against: string = yesterday): string {
  if (!c) return "Nothing before to compare";
  if (c.direction === "same") return `Same as ${against}`;
  return `${c.direction === "up" ? "Up" : "Down"} ${c.percent}% on ${against}`;
}

/** The items that sold most, by how many, then by what they took. The server's rows in another order. */
export function topItems(items: readonly Group[], limit: number): Group[] {
  return [...items]
    .filter((g) => g.qty > 0)
    .sort((a, b) => b.qty - a.qty || b.total.minor - a.total.minor || a.name.localeCompare(b.name))
    .slice(0, limit);
}

/**
 * The top of an axis with four even steps: the smallest of 1, 2, 2.5 and 5
 * times a power of ten, in whole major units, whose four steps reach `max`.
 * 3,400.00 gives 4,000.00 (steps of 1,000); nothing gives 4.00.
 */
export function axisTop(maxMinor: number, currency: string): number {
  const unit = 10 ** exponentOf(currency);
  const need = Math.ceil(Math.max(0, maxMinor) / unit);
  for (let power = 1; ; power *= 10) {
    for (const m of [1, 2, 2.5, 5]) {
      const step = m * power;
      if (Number.isInteger(step) && step * 4 >= need) return step * 4 * unit;
    }
  }
}

/** The axis's five ticks, top first, in minor units. */
export function axisTicks(top: number): number[] {
  return [4, 3, 2, 1, 0].map((n) => (top / 4) * n);
}

/** An hour of the clock as the chart labels it: "8 AM", "12 PM", "12 AM". */
export function hourLabel(hour: number): string {
  const h = hour % 12 === 0 ? 12 : hour % 12;
  return `${h} ${hour < 12 ? "AM" : "PM"}`;
}

export interface LowRow {
  item: StockItem;
  level: StockLevel;
}

/**
 * What the low-stock card says with nothing to list: that nothing is tracked,
 * where no ingredient is, rather than that nothing is low (BO-10).
 */
export function lowStockEmpty(items: readonly Pick<StockItem, "active">[]): string {
  return items.some((it) => it.active) ? "Nothing is low." : "No ingredients tracked.";
}

/**
 * What is at or under its level, or has none left whether or not it has a
 * level (as the Inventory screen counts "out"), anything with none left
 * first; the rest in the server's order.
 */
export function lowRows(items: readonly StockItem[], limit: number): { rows: LowRow[]; more: number } {
  const low = items
    .filter((it) => it.active && (it.low || it.on_hand <= 0))
    .map((item): LowRow => ({ item, level: item.on_hand <= 0 ? "out" : "low" }))
    .sort((a, b) => (a.level === "out" ? 0 : 1) - (b.level === "out" ? 0 : 1));
  const rows = low.slice(0, limit);
  return { rows, more: low.length - rows.length };
}
