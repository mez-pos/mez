// What the terminal says about guests' requests (terminal-requests.md,
// ADR-212). The requests are the server's; this words them, and says which
// are new since the terminal last looked.

import type {
  AcceptRequest,
  GuestRequestResponse,
  GuestRoundLineResponse,
  JoinableBillResponse,
  LiveTableResponse,
  PaidNoticeResponse,
} from "../../../shared/api-types";
import { formatMoney } from "../../../shared/money";
import { orderNumberText } from "../../../shared/order-number";
import { dayShort } from "../../../shared/venue-clock";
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
  newBill = false,
): number | null {
  // Joining a bill, the party's own count stands; a new bill is counted as a table's first request is (ADR-727).
  if (request.joins_open_ticket && !newBill) return null;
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
  return ago === "just now" ? "Said just now" : `Said ${ago} ago`;
}

/** How long a request has waited, after "Waiting": "just now", "4 min", "1 h 5 min". */
export function waited(placedAt: string, now: number): string {
  const minutes = Math.floor(Math.max(0, now - Date.parse(placedAt)) / 60_000);
  // After "Waiting": lower case (ADR-669).
  if (!Number.isFinite(minutes) || minutes < 1) return "just now";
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
 * A bill a request could join, as staff are told it (ADR-727): today's by
 * what is on it so far; one left open on an earlier day by that day and what
 * is still owed, so nobody puts a new party on it unknowingly. A bill from
 * before daily numbers is "the table's bill", and one from before trading
 * days "an earlier day".
 */
export function joinableBillText(bill: JoinableBillResponse): string {
  const name = orderNumberText(bill.number) || "the table's bill";
  if (bill.earlier_day) {
    const since = bill.trading_day ? `since ${dayShort(bill.trading_day)}` : "since an earlier day";
    // Paid and never closed is still a bill left open, but owes nothing: said so, not as "₹0.00 still owed".
    const owed = bill.balance_due.minor > 0 ? `${formatMoney(bill.balance_due)} still owed` : "paid in full";
    return `${name}, left open ${since}: ${formatMoney(bill.total)}, ${owed}`;
  }
  return bill.total.minor > 0 ? `${name}, ${formatMoney(bill.total)} so far` : `${name}, nothing on it yet`;
}

/**
 * A request's heading, and when the table already has a ticket open, why
 * staff are asked (ADR-262): a phone with no session for that sitting asks to
 * join it. The bills it could join are named, the oldest first, and staff
 * choose one, or a new bill (ADR-727, billOptions); caution is the oldest
 * being left open on an earlier day, which a new party at the table is very
 * likely not of.
 */
export function requestHeading(
  request: Pick<GuestRequestResponse, "table_name" | "joins_open_ticket" | "joins">,
  of: { readonly at: number; readonly count: number } = { at: 1, count: 1 },
  newBill = true,
): { title: string; note: string | null; caution: boolean } {
  // Two phones at one table, each waiting: told apart by their place, "Table 5, 1 of 2" (ET-23, ADR-669).
  const which = of.count > 1 ? `, ${of.at} of ${of.count}` : "";
  if (request.joins_open_ticket !== true) return { title: `Table ${request.table_name}${which}`, note: null, caution: false };
  const title = `New phone at Table ${request.table_name}${which}`;
  const [oldest, ...others] = request.joins ?? [];
  // A server from before, or a bill it could not read: the table's bill, unnamed.
  if (!oldest) return { title, note: "Asks to join the table's open bill. Accept if it is with the party there.", caution: false };
  const caution = oldest.earlier_day === true;
  if (others.length > 0) {
    const bills = [oldest, ...others].map(joinableBillText).join("; ");
    return { title, note: `Bills open here: ${bills}. ${newBill ? "Choose the party's bill, or a new one." : "Choose the party's bill."}`, caution };
  }
  const advice = !caution
    ? "Join it if it is with that party."
    : newBill
      ? "It is not today's bill: give a new bill unless it is that party's."
      : "It is not today's bill: join it only if it is that party's.";
  return { title, note: `Asks to join ${joinableBillText(oldest)}. ${advice}`, caution };
}

/** Which bill a request goes on, as staff answer it (ADR-727, 2). */
export type BillChoice = { readonly kind: "join"; readonly order: string } | { readonly kind: "new" };

/** One answer a request offers: "Join #0060" or "New bill". */
export interface BillOption {
  readonly key: string;
  readonly label: string;
  readonly choice: BillChoice;
}

/**
 * The answers a request at a table with bills open offers (ADR-727, 2):
 * joining each, the oldest first, and a bill of its own, except at a table
 * joined to a party's bill, which takes no second party (ADR-578). The one
 * chosen first is the oldest of today's bills, or a new bill where every bill
 * there is an earlier day's. Null for a request at a table with no bill, or a
 * server that names none: Accept then answers as it always has.
 */
export function billOptions(
  request: Pick<GuestRequestResponse, "table_id" | "joins">,
  tables: readonly Pick<LiveTableResponse, "id" | "joined_to">[],
): { options: BillOption[]; initial: string } | null {
  const joins = request.joins ?? [];
  if (joins.length === 0) return null;
  const options: BillOption[] = joins.map((b) => ({
    key: `join:${b.order_id}`,
    label: `Join ${orderNumberText(b.number) || "the table's bill"}${b.earlier_day ? ` (${b.trading_day ? dayShort(b.trading_day) : "an earlier day"})` : ""}`,
    choice: { kind: "join", order: b.order_id },
  }));
  const joined = (tables.find((t) => t.id === request.table_id)?.joined_to ?? 0) > 0;
  if (!joined) options.push({ key: "new", label: "New bill", choice: { kind: "new" } });
  const today = joins.find((b) => b.earlier_day !== true);
  const initial = today ? `join:${today.order_id}` : joined ? options[0]!.key : "new";
  return { options, initial };
}

/**
 * What an accept sends: the bill chosen (ADR-727, 2), and the guests counted
 * where the answer opens a bill, a table's first request or a new bill
 * (ADR-579). Nothing for a join, whose party's count stands.
 */
export function acceptBody(choice: BillChoice | null, covers: number | null): AcceptRequest | undefined {
  if (choice?.kind === "join") return { order: choice.order };
  const counted = covers === null ? {} : { covers };
  if (choice?.kind === "new") return { new_bill: true, ...counted };
  return covers === null ? undefined : counted;
}

/** Where a request stands among those waiting at its table, in the order listed: 1 of 1 alone. */
export function placeAtTable(
  requests: readonly Pick<GuestRequestResponse, "id" | "table_id">[],
  request: Pick<GuestRequestResponse, "id" | "table_id">,
): { at: number; count: number } {
  const same = requests.filter((r) => r.table_id === request.table_id);
  return { at: same.findIndex((r) => r.id === request.id) + 1 || 1, count: Math.max(1, same.length) };
}

/**
 * How long a two-tap answer stays armed: Decline, "No payment found". Long
 * enough to read "Tap again to decline" and press it; four seconds went
 * before a finger did (ET-23, ADR-669).
 */
export const ARMED_MS = 8_000;

/**
 * Whether something that happened to an order touches a "says paid" notice:
 * its bill paid or closed since, the notice goes from the server's list, so
 * the list is read again (ET-21, ADR-669). The pill stayed until a reload.
 */
export function touchesPaidNotice(paid: readonly Pick<PaidNoticeResponse, "order_id">[] | undefined, orderId: string): boolean {
  return paid !== undefined && paid.some((n) => n.order_id === orderId);
}
