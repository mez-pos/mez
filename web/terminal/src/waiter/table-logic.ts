// What the table's own screen works out (W3, Phase 19 Task 19b, ADR-488):
// whether a table has one order to show, where each of its courses stands
// with the kitchen, and when the party sat down. Read from the order's lines
// and kitchen tickets, as the server projects them (ADR-089, ADR-090).

import type { LiveFloorResponse, LiveTableResponse, OrderResponse } from "../../../shared/api-types";
import type { ChipTone } from "../../../shared/ui";
import { clockText } from "../../../shared/venue-text";
import { guestsText } from "../register/rail-logic";
import type { CourseGroup } from "../register/send-logic";
import { route } from "../shell/routes";

/**
 * The order the table's screen shows: the one order of a table with guests.
 * None for a free table or one to clear (the floor seats and clears), nor for
 * a table with several orders (the floor asks which).
 */
export function detailOrder(t: LiveTableResponse): string | null {
  if (t.status === "free" || t.status === "dirty") return null;
  return t.orders.length === 1 ? (t.orders[0] ?? null) : null;
}

/** "7:14 PM", in the venue's zone. */
export function timeText(at: string, timezone: string | null): string {
  return clockText(new Date(at), timezone).split(" · ")[1] ?? "";
}

/** The table's line in its head (W3): "4 guests · seated 7:14 PM", either part left out with nothing to say. */
export function seatedText(covers: number, since: string | undefined, timezone: string | null): string {
  const guests = covers > 0 ? `${covers} ${covers === 1 ? "guest" : "guests"}` : null;
  return [guests, since ? `seated ${timeText(since, timezone)}` : null].filter(Boolean).join(" · ");
}

/** Where the dishes of bumped tickets are, as the server and the kitchen's boards have it. */
export interface PassLines {
  /** On the pass: a bumped ticket the boards still show. */
  readonly onPass: ReadonlySet<number>;
  /** Bumped and gone from the boards: on the pass longer than their recall window, so taken (the server's `offThePass`). */
  readonly gone: ReadonlySet<number>;
}

/**
 * The lines on the pass, and the lines gone from it. On the pass is a
 * ticket the kitchen has bumped, not a dish a cook has marked done on a
 * ticket still being made (ADR-449), and only while the boards show it: the
 * table's own `at_pass`, the server's word (ADR-487), is when the earliest
 * dish still there went up, so a bumped ticket from before it, or every one
 * when the table has none, is gone. No window is kept here to drift from
 * the server's.
 */
export function passLines(order: Pick<OrderResponse, "tickets">, atPass: { readonly since: string } | undefined): PassLines {
  const since = atPass ? Date.parse(atPass.since) : Number.POSITIVE_INFINITY;
  const onPass = new Set<number>();
  const gone = new Set<number>();
  for (const t of order.tickets) {
    if (t.status !== "ready") continue;
    const there = t.ready_at !== undefined && Date.parse(t.ready_at) >= since;
    for (const id of t.line_ids) (there ? onPass : gone).add(id);
  }
  return { onPass, gone };
}

/**
 * A course as the table says it (W3, ADR-488): the order's own groups
 * (`courseGroups`), with Ready at the pass once every dish of it a station
 * makes is on the pass or served, and one at least still on the pass; and
 * no state at all for a course nothing of which a station makes (a bottle
 * of water goes to no kitchen).
 */
export type CourseState = CourseGroup["state"] | "ready" | "none";

export function courseState(group: Pick<CourseGroup, "state" | "lines">, onPass: ReadonlySet<number>, served: ReadonlySet<number>): CourseState {
  const made = group.lines.filter((l) => (l.station ?? "") !== "");
  if (group.state !== "sent") return group.state;
  if (made.length === 0) return "none";
  // Served, or gone from the pass as the boards have it (passed in with the served).
  if (made.every((l) => served.has(l.id))) return "served";
  const up = made.some((l) => onPass.has(l.id));
  return up && made.every((l) => onPass.has(l.id) || served.has(l.id)) ? "ready" : "sent";
}

/**
 * A course's heading: "2 · Dessert"; the lines with no course are "No course"
 * beside courses, and plain "Items" on an order that has no courses at all
 * (a venue that does not use them).
 */
export function courseHeading(group: Pick<CourseGroup, "course" | "name">, groups: number): string {
  if (group.course > 0) return `${group.course} · ${group.name}`;
  return groups === 1 ? "Items" : group.name;
}

/** Each course state's word and tone: good news green, a course to send in the asking mustard (tokens.md). */
export const courseWords: Readonly<Record<Exclude<CourseState, "none">, { readonly word: string; readonly tone: ChipTone }>> = {
  waiting: { word: "To send", tone: "warning" },
  held: { word: "Held", tone: "info" },
  sent: { word: "With the kitchen", tone: "neutral" },
  ready: { word: "Ready at the pass", tone: "success" },
  served: { word: "Served", tone: "neutral" },
};

/**
 * A line's own word, where it is ahead of its course: a dish ready (on the
 * pass, or done ahead of its ticket), or served, in a course still with the
 * kitchen, still to send or held (a dish added to a course already out).
 * Where the course says Ready at the pass or Served, it says it for them.
 */
export function lineMark(state: CourseState, lineId: number, ready: ReadonlySet<number>, served: ReadonlySet<number>): "Ready" | "Served" | null {
  if (state === "ready" || state === "served") return null;
  if (ready.has(lineId)) return "Ready";
  return served.has(lineId) ? "Served" : null;
}

/** The pass card's line (W3): "Ready since 7:48 PM · 2 dishes". */
export function passText(pass: { readonly since: string; readonly dishes: number }, timezone: string | null): string {
  return `Ready since ${timeText(pass.since, timezone)} · ${pass.dishes} ${pass.dishes === 1 ? "dish" : "dishes"}`;
}

/**
 * What a tap on a table's card does on the waiter's home (ADR-171): a table with
 * one order opens its own screen, a free one is seated and one to clear is
 * cleared right there, and anything else (several orders at one table) is the
 * floor's, whose panel asks which.
 */
export type CardOpens = "detail" | "seat" | "clear" | "floor";

export function cardOpens(t: LiveTableResponse): CardOpens {
  if (t.status === "free") return "seat";
  if (t.status === "dirty") return "clear";
  return detailOrder(t) ? "detail" : "floor";
}

/** Where the order screen's back arrow leads a waiter: the order's table, or the tables. */
export function backFromOrder(where: { readonly table_id?: number }): { readonly href: string; readonly label: string } {
  return where.table_id ? { href: route.waiterTable(where.table_id), label: "Back to the table" } : { href: route.waiter, label: "Back to the tables" };
}

/**
 * The line under the table in the waiter's order bar (W4): the guests, the
 * table's area where the floor has more than one in use, and "New order"
 * before it opens. "4 guests · Terrace". The order's daily number is not said:
 * it leads the rail's head beside it.
 */
export function orderBarLine(
  where: { readonly table_id?: number; readonly covers: number },
  opened: boolean,
  floor: Pick<LiveFloorResponse, "areas" | "tables"> | undefined,
): string {
  const areas = (floor?.areas ?? []).filter((a) => a.active);
  const areaId = floor?.tables.find((t) => t.id === where.table_id)?.area_id;
  const area = areas.length > 1 ? areas.find((a) => a.id === areaId)?.name : undefined;
  return [guestsText(where.covers), area, opened ? null : "New order"].filter(Boolean).join(" · ");
}
