// What the Inventory screen's table works out (D19): where each ingredient
// stands, how full its bar is, and the line under the title. On hand is the
// server's sum of the ledger; this only reads it.

import type { StockItem } from "../../../shared/api-types";
import { formatQty } from "../../../shared/stock-qty";
import type { StockLevel } from "../../../shared/ui/status";

/**
 * An ingredient's low level as words, where a narrow card puts it under the
 * name (ADR-485): "Low at 2 kg", or that none is set.
 */
export function lowAtText(item: Pick<StockItem, "low_level" | "unit">): string {
  return item.low_level === 0 ? "No low level set" : `Low at ${formatQty(item.low_level, item.unit)}`;
}

/**
 * Where an active ingredient stands: below zero, none left, at or under its
 * low level, or neither. Below zero is none left as a sale sees it (ADR-618),
 * but it is not an empty shelf: more was sold than the ledger was told came
 * in, and a count is what puts it right (EB-17, Phase 20 Task 49a).
 */
export function levelOf(item: Pick<StockItem, "on_hand" | "low">): StockLevel {
  if (item.on_hand < 0) return "below";
  if (item.on_hand === 0) return "out";
  return item.low ? "low" : "ok";
}

/** Said under the name of an ingredient below zero, beside its chip. */
export const belowZeroText = "Sold more than was received. A count puts it right.";

/**
 * An active ingredient that is low or out: what the line under the title,
 * the sidebar's chip, the dashboard and the list to reorder all count. A
 * retired one is in none of them, however little it has.
 */
export function isShort(it: Pick<StockItem, "active" | "low" | "on_hand">): boolean {
  return it.active && levelOf(it) !== "ok";
}

/** How many times its low level a full bar is: an ingredient at three times its level reads as full. */
const fullAt = 3;

/**
 * How full an ingredient's bar is, 0 to 100, against three times its low
 * level; null when it has no low level, so there is nothing to measure it
 * against. A width on screen, not a figure.
 */
export function levelPercent(item: Pick<StockItem, "on_hand" | "low_level">): number | null {
  if (item.low_level <= 0) return null;
  if (item.on_hand <= 0) return 0;
  return Math.min(100, Math.max(2, Math.round((item.on_hand * 100) / (item.low_level * fullAt))));
}

export interface StockSummary {
  tracked: number;
  /** Some left, at or under its level. */
  low: number;
  /** None left, those below zero among them. */
  out: number;
  /** Of those out, the ones the ledger has below zero. */
  below: number;
}

/**
 * The active ingredients, and how many are low, out and below zero: the one
 * count the page's line, the sidebar's chip and the dashboard give, so none
 * can call seven out "low" (EB-17, Phase 20 Task 49a).
 */
export function summary(items: readonly Pick<StockItem, "active" | "low" | "on_hand">[]): StockSummary {
  const levels = items.filter((it) => it.active).map(levelOf);
  const count = (l: StockLevel) => levels.filter((x) => x === l).length;
  return { tracked: levels.length, low: count("low"), out: count("out") + count("below"), below: count("below") };
}

/**
 * The line under the title: "55 tracked ingredients · 6 low · 1 out of
 * stock", and ", 2 below zero" after it when some are. With none, only that:
 * what to add, and the button, are the empty card's (BO-15), and the page
 * does not say it twice; the same on a mirror.
 */
export function summaryText(s: StockSummary): string {
  if (s.tracked === 0) return "No ingredients yet.";
  const tracked = s.tracked === 1 ? "1 tracked ingredient" : `${s.tracked} tracked ingredients`;
  return `${tracked} · ${s.low} low · ${s.out} out of stock${s.below > 0 ? `, ${s.below} below zero` : ""}`;
}

/**
 * What to reorder (EB-17, Phase 20 Task 49a): the active ingredients that
 * are short, those with none left first and then the low, each group in the
 * server's order (by name). Nothing is ordered from here; it is the list an
 * owner reads before calling a supplier, with Receive on each row.
 */
export function reorderRows(items: readonly StockItem[]): StockItem[] {
  const short = items.filter(isShort);
  return [...short.filter((it) => it.on_hand <= 0), ...short.filter((it) => it.on_hand > 0)];
}

/**
 * The table's rows: active ingredients first, in the server's order (by
 * name), then the retired ones.
 */
export function tableRows(items: readonly StockItem[], showRetired: boolean): StockItem[] {
  const active = items.filter((it) => it.active);
  return showRetired ? [...active, ...items.filter((it) => !it.active)] : active;
}

/** How many ingredients are retired, for the switch that shows them. */
export function retiredCount(items: readonly StockItem[]): number {
  return items.filter((it) => !it.active).length;
}
