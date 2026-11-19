// What the terminal says about guests' requests (terminal-requests.md,
// ADR-212). The requests are the server's; this words them, and says which
// are new since the terminal last looked.

import type { GuestRequestResponse, GuestRoundLineResponse, LiveTableResponse, PaidNoticeResponse } from "../../../shared/api-types";
import { startingCovers } from "../floor/floor-logic";

/** How often the chime repeats while a request waits unanswered. */
export const remindEveryMs = 30_000;

/**
 * The requests that were not there at the last look. Nothing seen yet is
 * nothing known: a terminal opened onto a request already waiting is told of
 * it, because a request nobody notices is a guest waiting on nobody.
 */
export function arrived(seen: ReadonlySet<string> | null, requests: readonly Pick<GuestRequestResponse, "id">[]): string[] {
  return requests.filter((r) => !seen?.has(r.id)).map((r) => r.id);
}

/**
 * How many are sitting down, as Accept asks it of a request that opens the
 * table's ticket (EC-11, ADR-579): null for one onto a ticket already open,
 * whose party is counted; else the count starts where Seat starts, at the
 * table's seats (two while the floor has not been read).
 */
export function coversToAsk(
  request: Pick<GuestRequestResponse, "table_id" | "joins_open_ticket">,
  tables: readonly Pick<LiveTableResponse, "id" | "seats">[],
): number | null {
  if (request.joins_open_ticket) return null;
  return startingCovers(tables.find((t) => t.id === request.table_id)?.seats ?? 2);
}

/** The tables with a request waiting, for the floor's marker. */
export function wantingTables(requests: readonly Pick<GuestRequestResponse, "table_id">[]): ReadonlySet<number> {
  return new Set(requests.map((r) => r.table_id));
}

/**
 * The pill's words after its count: "table request(s)" when tables are only
 * asking to order, "says paid" or "say paid" when they only say they have
 * paid (ADR-218), and "from tables" for some of each.
 */
export function pillLabel(requests: number, paid = 0, unapplied = 0): string {
  if (unapplied > 0 && requests === 0 && paid === 0) return unapplied === 1 ? "payment to sort out" : "payments to sort out";
  if (unapplied > 0) return "from tables";
  if (paid === 0) return requests === 1 ? "table request" : "table requests";
  if (requests === 0) return paid === 1 ? "table says paid" : "tables say paid";
  return "from tables";
}

/**
 * How a guest paid online, as a word for staff. The gateway's own word for
 * a method the bill has no name for is not kept, so that is "online".
 */
export function methodWord(method: string): string {
  if (method === "upi") return "UPI";
  if (method === "card") return "card";
  return "online";
}

/** A gateway by the name staff know it by. */
export function gatewayName(gateway: string): string {
  return gateway === "razorpay" ? "Razorpay" : gateway;
}

/** A notice's amount differs from what the table owes now: a round was added, or part was paid. */
export function owesOtherwise(notice: Pick<PaidNoticeResponse, "amount" | "due">): boolean {
  return notice.amount.minor !== notice.due.minor;
}

/** When a guest said they had paid: "Said just now", "Said 4 min ago". */
export function saidAgo(toldAt: string, now: number): string {
  const ago = waited(toldAt, now);
  return ago === "Just now" ? "Said just now" : `Said ${ago} ago`;
}

/** How long a request has waited: "Just now", "4 min", "1 h 5 min". */
export function waited(placedAt: string, now: number): string {
  const minutes = Math.floor(Math.max(0, now - Date.parse(placedAt)) / 60_000);
  if (!Number.isFinite(minutes) || minutes < 1) return "Just now";
  if (minutes < 60) return `${minutes} min`;
  const rest = minutes % 60;
  return rest === 0 ? `${Math.floor(minutes / 60)} h` : `${Math.floor(minutes / 60)} h ${rest} min`;
}

/** A line's choices in words, or nothing: "Oat, Extra shot". */
export function choicesOf(line: Pick<GuestRoundLineResponse, "choices">): string {
  return (line.choices ?? []).join(", ");
}

/** How many dishes a request asks for, counting each one. */
export function dishCount(request: Pick<GuestRequestResponse, "lines">): number {
  return request.lines.reduce((sum, l) => sum + l.qty, 0);
}

/**
 * The words by a request's subtotal (ADR-386, TILL-18): "3 dishes, before
 * tax" only where the venue's bills add tax to its prices. Where the prices
 * hold it, or the venue charges none, the subtotal is what the dishes cost.
 */
export function dishesText(dishes: number, taxAdded: boolean): string {
  const count = `${dishes} ${dishes === 1 ? "dish" : "dishes"}`;
  return taxAdded ? `${count}, before tax` : count;
}

/**
 * A request's heading, and when the table already has a ticket open, why
 * staff are asked (ADR-262): a phone with no session for that sitting asks to
 * join it, and accepting is saying it is with that party.
 */
export function requestHeading(request: Pick<GuestRequestResponse, "table_name" | "joins_open_ticket">): { title: string; note: string | null } {
  if (request.joins_open_ticket !== true) return { title: `Table ${request.table_name}`, note: null };
  return {
    title: `New phone at Table ${request.table_name}`,
    note: "Asks to join the table's open bill. Accept if it is with the party there.",
  };
}
