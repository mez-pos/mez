// The last question before the day is closed (Phase 20 Task 45a, ADR-662;
// ET-18): what is still open, by where it is, joined tables named with
// their party, and what is paid and not yet closed. Nothing is closed by the
// close: open orders carry into the next shift (ADR-384), and a table paid
// and not closed carries too. No React here.

import type { DayOrderResponse, ExpectedPartsResponse, LiveTableResponse } from "../../../shared/api-types";
import { tableText } from "../bills/orders-logic";

/** How many places are named before the rest are only counted. */
const namedPlaces = 4;

type Place = Pick<DayOrderResponse, "table_id" | "pickup_code">;

/**
 * Where an order is: its table with the tables joined to it ("T4 + T3"), an
 * order to collect by its code, or null at the counter.
 */
export function placeOf(o: Place, floor: readonly Pick<LiveTableResponse, "id" | "joined_to">[], names: ReadonlyMap<number, string>): string | null {
  if (!o.table_id) return o.pickup_code ? tableText(undefined, names, o.pickup_code) : null;
  const joined = floor.filter((t) => t.joined_to === o.table_id).map((t) => tableText(t.id, names));
  return [tableText(o.table_id, names), ...joined].join(" + ");
}

/** "T4 + T3, T7 and 1 at the counter": the places named, the rest counted. */
export function placesText(
  orders: readonly Place[],
  floor: readonly Pick<LiveTableResponse, "id" | "joined_to">[],
  names: ReadonlyMap<number, string>,
): string {
  const named = orders.map((o) => placeOf(o, floor, names)).filter((p): p is string => p !== null);
  const counter = orders.length - named.length;
  const parts = named.slice(0, namedPlaces);
  if (named.length > namedPlaces) parts.push(`${named.length - namedPlaces} more`);
  if (counter > 0) parts.push(`${counter} at the counter`);
  return listText(parts);
}

export interface CloseQuestion {
  /** What is still open and carries over, or null with none. */
  readonly open: string | null;
  /** What is paid and not yet closed, or null with none. */
  readonly paid: string | null;
  /** What closing does, always said. */
  readonly then: string;
}

/**
 * The question's words from the day's orders and the floor. Orders that
 * joined another's bill are on that bill, and are not named apart.
 */
export function closeQuestion(
  orders: readonly Pick<DayOrderResponse, "status" | "closed_at" | "table_id" | "pickup_code">[],
  floor: readonly Pick<LiveTableResponse, "id" | "joined_to">[],
  names: ReadonlyMap<number, string>,
): CloseQuestion {
  const open = orders.filter((o) => o.status === "open");
  const paid = orders.filter((o) => o.status === "paid" && !o.closed_at);
  return {
    open: open.length === 0 ? null : `Still open: ${placesText(open, floor, names)}. ${open.length === 1 ? "It carries" : "They carry"} into the next shift.`,
    paid:
      paid.length === 0
        ? null
        : `Paid and not yet closed: ${placesText(paid, floor, names)}. ${paid.length === 1 ? "It carries over too: close it" : "They carry over too: close them"} on Tables when the guests leave.`,
    then: "The Z-report is issued now, and nothing more goes through the till until a shift is opened.",
  };
}

/** "a", "a and b", "a, b and c". */
function listText(parts: readonly string[]): string {
  if (parts.length <= 1) return parts.join("");
  return `${parts.slice(0, -1).join(", ")} and ${parts[parts.length - 1]}`;
}

/** One line of how the expected figure was reached (ADR-662): its words and its sign. */
export interface PartLine {
  readonly label: string;
  readonly sign: "+" | "−" | "";
  readonly amount: ExpectedPartsResponse["float"];
}

/**
 * The parts as the reconcile card lists them over Expected: the float
 * always, then each of the rest that moved the drawer; nothing where the
 * server gave no parts (a shift from before they were kept).
 */
export function partLines(parts: ExpectedPartsResponse | undefined): PartLine[] {
  if (!parts) return [];
  const lines: PartLine[] = [{ label: "Opening float", sign: "", amount: parts.float }];
  if (parts.cash_in.minor !== 0) lines.push({ label: "Cash in", sign: "+", amount: parts.cash_in });
  if (parts.cash_out.minor !== 0) lines.push({ label: "Cash out", sign: "−", amount: parts.cash_out });
  if (parts.taken.minor !== 0) lines.push({ label: "Cash taken for bills and tips", sign: "+", amount: parts.taken });
  if (parts.handed_back.minor !== 0) lines.push({ label: "Handed back: voids and refunds", sign: "−", amount: parts.handed_back });
  return lines;
}
