// What the waiter's home works out (W1, Phase 19 Task 19a, ADR-487): the
// groups its tables fall in, the count on each, the tables a group and the
// search leave, and what needs a waiter now. The tables and their states are
// the server's (ADR-086); the floor's own logic lists and names them, and
// draws them (floor-logic.ts, FloorPlan.tsx), so a table is one thing on the
// till and the tablet.

import type { GuestRequestResponse, LiveFloorResponse, LiveTableResponse, TableStatus } from "../../../shared/api-types";
import type { ChipTone } from "../../../shared/ui";
import { tableChip, tablePaid, tableStatuses } from "../../../shared/ui/status";
import { listRows } from "../floor/floor-logic";

/**
 * A table as a waiter sorts it, in the till's own words, so the tablet and
 * the till say the same of a table (TBS-11, ADR-381, ADR-394). Seated and
 * Ordered are apart: "Occupied" hid a table that had not ordered.
 */
export type TableGroup = "seated" | "ordered" | "paying" | "clear" | "free";

/** A pill of the home: every table, or one group. */
export type TableFilter = "all" | TableGroup;

const groupByStatus: Readonly<Record<TableStatus, TableGroup>> = {
  free: "free",
  seated: "seated",
  ordered: "ordered",
  settling: "paying",
  dirty: "clear",
};

export function groupOf(status: TableStatus): TableGroup {
  return groupByStatus[status];
}

const words = (status: TableStatus) => ({ label: tableStatuses[status].word, tone: tableStatuses[status].tone });

/** A group's words and tone: the till's for the same turn. Reserved is not a state here. */
export const tableGroups: Readonly<Record<TableGroup, { readonly label: string; readonly tone: ChipTone }>> = {
  seated: words("seated"),
  ordered: words("ordered"),
  paying: words("settling"),
  clear: words("dirty"),
  free: words("free"),
};

/**
 * A table's group, by its turn and what it owes: one settling with nothing
 * owed is paid, and the party may still be at it (ADR-372). It is with the
 * tables that have ordered, never Paying, which would have the bill asked
 * for twice (ADR-383); its card says Paid.
 */
export function tableGroupOf(t: Pick<LiveTableResponse, "status" | "balance">): TableGroup {
  return tablePaid(t) ? "ordered" : groupOf(t.status);
}

/** A card's word and tone: the till's chip, Paid for a table paid in full. */
export function cardWords(t: Pick<LiveTableResponse, "status" | "balance">): { readonly label: string; readonly tone: ChipTone } {
  const chip = tableChip(t.status, tablePaid(t));
  return { label: chip.word, tone: chip.tone };
}

/** The groups in the order of the till's counts: a table's turn, from free to cleared (W1). */
export const groupOrder: readonly TableGroup[] = ["free", "seated", "ordered", "paying", "clear"];

export function filterCounts(tables: readonly LiveTableResponse[]): Record<TableFilter, number> {
  const count = (group: TableGroup) => tables.filter((t) => tableGroupOf(t) === group).length;
  return {
    all: tables.length,
    seated: count("seated"),
    ordered: count("ordered"),
    paying: count("paying"),
    clear: count("clear"),
    free: count("free"),
  };
}

/** "t 10" finds "T10": a table is asked for by its number, in a hurry. */
const squash = (text: string) => text.toLowerCase().replace(/\s+/g, "");

/** The cards to draw: every area's tables in the floor's order, less what the pill and the search leave out. */
export function tablesShown(floor: LiveFloorResponse, filter: TableFilter, query: string): LiveTableResponse[] {
  const wanted = squash(query);
  return listRows(floor, floor.areas)
    .filter((t) => filter === "all" || tableGroupOf(t) === filter)
    .filter((t) => wanted === "" || squash(t.name).includes(wanted));
}

/**
 * What needs a waiter, above the floor (W1): food on the pass for a table,
 * a guest's phone asking to order, a table the guests have left.
 */
export type NeedKind = "pass" | "phone" | "clear";

export interface Need {
  readonly kind: NeedKind;
  readonly table: LiveTableResponse;
  /** Since when it has waited: the food put on the pass, the phone's first ask, the guests gone. */
  readonly since: string;
  /** How many dishes wait on the pass; 0 for the other two. */
  readonly dishes: number;
}

/** The most the home shows: three cards above the floor, never a list to scroll. */
export const needsShown = 3;

const oldestFirst = (a: Need, b: Need) => Date.parse(a.since) - Date.parse(b.since);

/**
 * What needs a waiter now, at most three: food on the pass first, since it
 * goes cold, then a phone asking to order, then a table to clear; the
 * longest waiting first within each. Each kind has a card before any has a
 * second, so food left on the pass (nobody marked it served: it stays there
 * the boards' 30 minutes) never hides a guest asking to order. Every
 * table, whatever the floor below is showing.
 */
export function needsYou(tables: readonly LiveTableResponse[], requests: readonly Pick<GuestRequestResponse, "table_id" | "placed_at">[]): Need[] {
  const asked = new Map<number, string>();
  for (const r of requests) {
    const first = asked.get(r.table_id);
    if (first === undefined || Date.parse(r.placed_at) < Date.parse(first)) asked.set(r.table_id, r.placed_at);
  }
  const pass: Need[] = tables.flatMap((t) =>
    t.at_pass && t.at_pass.dishes > 0 ? [{ kind: "pass", table: t, since: t.at_pass.since, dishes: t.at_pass.dishes }] : [],
  );
  const phone: Need[] = tables.flatMap((t) => {
    const since = asked.get(t.id);
    return since === undefined ? [] : [{ kind: "phone", table: t, since, dishes: 0 }];
  });
  const clear: Need[] = tables.flatMap((t) => (t.status === "dirty" && t.since ? [{ kind: "clear", table: t, since: t.since, dishes: 0 }] : []));
  const queues = [pass.sort(oldestFirst), phone.sort(oldestFirst), clear.sort(oldestFirst)];
  const out: Need[] = [];
  for (let round = 0; out.length < needsShown && queues.some((q) => q.length > round); round++) {
    for (const q of queues) {
      const need = q[round];
      if (need && out.length < needsShown) out.push(need);
    }
  }
  return out;
}

/** How long ago, as a waiter says it: "just now", "4 min ago", "2 h ago". */
export function agoWords(iso: string, now: number): string {
  const minutes = Math.max(0, Math.floor((now - Date.parse(iso)) / 60_000));
  if (minutes < 1) return "just now";
  if (minutes < 60) return `${minutes} min ago`;
  return `${Math.floor(minutes / 60)} h ago`;
}

/** A need's card: the table and what it wants, then since when. */
export function needWords(need: Need, now: number): { readonly title: string; readonly line: string } {
  const ago = agoWords(need.since, now);
  switch (need.kind) {
    case "pass":
      return { title: `${need.table.name} · At the pass`, line: `Ready ${ago} · ${need.dishes} ${need.dishes === 1 ? "dish" : "dishes"}` };
    case "phone":
      return { title: `${need.table.name} · A phone wants to order`, line: `Asked ${ago}` };
    case "clear":
      return { title: `${need.table.name} · Ready to clear`, line: `Guests left ${ago}` };
  }
}
