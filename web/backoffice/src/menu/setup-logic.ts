// The Stations and courses view of the menu editor (docs/design/screens/backoffice-menu.md):
// the rows each list shows, what retiring one asks and says, and how a refusal
// reads. A station is where an item is made, a course when it is fired.
// The server checks everything again (ADR-134); what is checked here costs
// nothing. No React in this file, so all of it is tested directly.

import type { CourseRetiredResponse, MenuEditor, StationRetiredResponse } from "../../../shared/api-types";
import { problemWith, type Problem } from "../settings/problem";

/** A station or a course as a row of its list. */
export interface SetupRow {
  id: number;
  name: string;
  /** What names it beside the name: a station's code, a course's number. */
  tag: string;
  active: boolean;
  /** How many items name it, retired items included: what retiring it moves. */
  items: number;
  /** A station's two times on its board, in minutes (ADR-447); a course has none. */
  timing?: StationTiming;
}

/** When a station's tickets are Waiting and Late on its board, in minutes since sent (ADR-447). */
export interface StationTiming {
  warn: number;
  late: number;
}

/** The latest a station may call a ticket late, as the server keeps it (internal/domain/kitchen). */
export const MAX_LATE_MINUTES = 240;

/** "Waiting at 8 min, late at 15": a station's times, beside its code. */
export function timingText(t: StationTiming): string {
  return `Waiting at ${t.warn} min, late at ${t.late}`;
}

const wholeMinutes = /^\d{1,3}$/;

/**
 * A station's two times as typed, or what is wrong with them, by the
 * server's rules (kitchen.Timing.Check): Waiting from a minute on, Late after
 * Waiting, and Late within four hours. A new station may leave both empty
 * (`optional`): the server gives it its code's, a bar's 3 and 6 for "bar", a
 * kitchen's 8 and 15 for any other.
 */
export function readTiming(
  warn: string,
  late: string,
  optional = false,
): { timing: StationTiming | null } | { problem: Problem<"warn_minutes" | "late_minutes"> } {
  if (optional && warn.trim() === "" && late.trim() === "") return { timing: null };
  if (!wholeMinutes.test(warn.trim()) || Number(warn) < 1) return { problem: { field: "warn_minutes", message: "Type whole minutes, 1 or more." } };
  if (!wholeMinutes.test(late.trim())) return { problem: { field: "late_minutes", message: "Type whole minutes." } };
  const t = { warn: Number(warn), late: Number(late) };
  if (t.late <= t.warn) return { problem: { field: "late_minutes", message: `Late comes after Waiting: more than ${t.warn} minutes.` } };
  if (t.late > MAX_LATE_MINUTES) return { problem: { field: "late_minutes", message: `Late is ${MAX_LATE_MINUTES} minutes at most.` } };
  return { timing: t };
}

export type SetupKind = "station" | "course";

export function stationRows(menu: MenuEditor): SetupRow[] {
  return menu.stations.map((s) => ({
    id: s.id,
    name: s.name,
    tag: s.code,
    active: s.active,
    items: menu.items.filter((i) => i.station_id === s.id).length,
    timing: { warn: s.warn_minutes, late: s.late_minutes },
  }));
}

export function courseRows(menu: MenuEditor): SetupRow[] {
  return menu.courses.map((c) => ({
    id: c.id,
    name: c.name,
    tag: `Course ${c.number}`,
    active: c.active,
    items: menu.items.filter((i) => i.course_id === c.id).length,
  }));
}

/** The rows an item can move to when one retires: in service, and not itself. */
export function destinations(rows: readonly SetupRow[], leaving: number): SetupRow[] {
  return rows.filter((r) => r.active && r.id !== leaving);
}

/** "no items", "1 item", "7 items". */
export function itemsText(n: number): string {
  return n === 0 ? "No items" : n === 1 ? "1 item" : `${n} items`;
}

/** What can be refused before asking the server: items with nowhere to go. */
export function retireProblem(row: SetupRow, moveTo: number, kind: SetupKind): Problem<"move_to"> | null {
  if (row.items > 0 && moveTo === 0) {
    return { field: "move_to", message: `Choose the ${kind} its ${row.items === 1 ? "item goes" : "items go"} to.` };
  }
  return null;
}

/** What retiring a station did, in a sentence for a toast. */
export function stationRetiredText(name: string, to: { name: string } | null, r: StationRetiredResponse): string {
  const parts = [`${name} retired.`];
  if (to && r.items_moved > 0) parts.push(`${itemsText(r.items_moved)} moved to ${to.name}.`);
  if (to && r.printer_moved) parts.push(`Its printer now serves ${to.name}.`);
  return parts.join(" ");
}

export function courseRetiredText(name: string, to: { name: string } | null, r: CourseRetiredResponse): string {
  const parts = [`${name} retired.`];
  if (to && r.items_moved > 0) parts.push(`${itemsText(r.items_moved)} moved to ${to.name}.`);
  return parts.join(" ");
}

export type SetupField = "name" | "code" | "move_to" | "warn_minutes" | "late_minutes";
const setupFields: readonly SetupField[] = ["name", "code", "move_to", "warn_minutes", "late_minutes"];

/** A failed request as words, under the field of the form it is about. */
export const setupProblemOf = (err: unknown): Problem<SetupField> => problemWith(err, setupFields);

export const MAX_NAME = 60;

/** What can be refused in a name before asking: none given, or too long. */
export function nameProblem(name: string): Problem<"name"> | null {
  const n = name.trim();
  if (n === "") return { field: "name", message: "Give it a name." };
  if ([...n].length > MAX_NAME) return { field: "name", message: `Keep the name to ${MAX_NAME} characters.` };
  return null;
}
