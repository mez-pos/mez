// What the order rail says about the order in front, without React: how it is
// served, where, and who is at it (D03).

import type { LineResponse, Money, OpenOrder, OrderResponse, ServiceType, TicketStatus, TotalsResponse } from "../../../shared/api-types";
import { venueTime } from "../../../shared/venue-clock";
import { rateText } from "../tender/invoice-format";
import { closesWhenPaid, unsentWords } from "../tender/tender-logic";

/** One row of tax in the totals: "CGST 2.5%" and what it comes to. */
export interface TaxRow {
  readonly label: string;
  readonly amount: Money;
}

/**
 * The row above the tax rows: the subtotal, which with the tax added makes
 * the total, or holds the tax already where prices include it. Where a
 * line's price holds its tax on a bill that adds tax to the rest (goods at a
 * printed MRP, ADR-686), the subtotal holds some of the tax and not the
 * rest, and no row of words could add it up: the taxable value, as the
 * paper prints it, does, with the tax rows, to the total.
 */
export function subtotalRow(order: Pick<OrderResponse, "lines" | "totals"> | undefined, currency: string): TaxRow {
  const zero = { minor: 0, currency };
  if (order?.lines.some((l) => l.price_includes_tax)) return { label: "Taxable value", amount: order.totals.taxable };
  return { label: "Subtotal", amount: order?.totals.subtotal ?? zero };
}

/**
 * The tax rows of an order's totals: each component the server worked out
 * ("CGST 2.5%", "SGST 2.5%"), or one row, "Tax", when it names none (an order
 * with nothing on it yet, a profile with a single tax). The amounts are the
 * server's.
 *
 * Where prices include their tax, each row says so: "incl. CGST 2.5%". The
 * subtotal above already holds that tax and the total below is the same
 * figure, and rows with no word read as if they should add up (ADR-342).
 */
export function taxRows(order: Pick<OrderResponse, "tax" | "totals"> | undefined, currency: string): TaxRow[] {
  const within = order?.tax?.pricing === "inclusive" ? "incl. " : "";
  const components = order?.tax?.components ?? [];
  if (components.length === 0) return [{ label: `${within}Tax`, amount: order?.totals.tax ?? { minor: 0, currency } }];
  return components.map((c) => ({ label: `${within}${c.name} ${rateText(c.rate)}`, amount: c.amount }));
}

/**
 * The tax rows as one, for the rail's summary (TILL-2, ADR-432): "incl. GST"
 * and the order's tax, which opens out into the rows on a tap. GST when every
 * component is a part of it (CGST, SGST, IGST), else Tax. Null when there is
 * only one row, so nothing to fold. The amount is the server's.
 */
export function foldedTax(order: Pick<OrderResponse, "tax" | "totals"> | undefined, currency: string): TaxRow | null {
  const components = order?.tax?.components ?? [];
  if (components.length < 2) return null;
  const within = order?.tax?.pricing === "inclusive" ? "incl. " : "";
  const name = components.every((c) => /GST$/.test(c.name)) ? "GST" : "Tax";
  return { label: `${within}${name}`, amount: order?.totals.tax ?? { minor: 0, currency } };
}

/**
 * The tax the rail's summary names beside the item count (T04): "incl. GST"
 * for GST's parts as one, the single tax by its rate where there is one, a
 * tax the server names no parts of as "Tax", and nothing for a venue that
 * charges none. A tap on the summary opens the rows.
 */
export function summaryTax(order: Pick<OrderResponse, "tax" | "totals"> | undefined, currency: string): TaxRow | null {
  const folded = foldedTax(order, currency);
  if (folded) return folded;
  const [only] = taxRows(order, currency);
  if (order?.tax?.components?.length === 1) return only ?? null;
  // Tax with no parts named is still tax: it is never left out of the line.
  return only && only.amount.minor !== 0 ? only : null;
}

/**
 * What the order still asks for: its total, or the balance once any of it is
 * paid. Zero in the venue's currency before there is an order.
 */
export function amountOwed(totals: Pick<TotalsResponse, "total" | "paid" | "balance_due"> | undefined, currency: string): Money {
  if (!totals) return { minor: 0, currency };
  return totals.paid.minor > 0 ? totals.balance_due : totals.total;
}

/**
 * How the order in front is served. An order says so itself; a ticket not yet
 * opened says what it will open as, which is what the server would make of it
 * (ADR-146): dine-in with a table, takeaway without.
 */
export function serviceOf(order: { readonly service: ServiceType } | undefined, opening: OpenOrder): ServiceType {
  return order?.service ?? opening.service ?? (opening.table_id ? "dine_in" : "takeaway");
}

export const serviceLabels: Readonly<Record<ServiceType, string>> = {
  dine_in: "Dine-in",
  takeaway: "Takeaway",
  delivery: "Delivery",
};

/**
 * The rail's heading: the table by its name from the floor ("Table T4", or
 * "Table T4 + T7" for a joined party), else how the order is served.
 */
export function railTitle(
  where: { readonly table_id?: number; readonly joined?: readonly number[] },
  service: ServiceType,
  names: ReadonlyMap<number, string> = new Map(),
): string {
  if (!where.table_id) return serviceLabels[service];
  const name = (id: number) => names.get(id) ?? String(id);
  return `Table ${[where.table_id, ...(where.joined ?? [])].map(name).join(" + ")}`;
}

/** "4 guests", "1 guest", or null when nobody was counted (a counter sale). */
export function guestsText(covers: number): string | null {
  if (covers <= 0) return null;
  return `${covers} ${covers === 1 ? "guest" : "guests"}`;
}

/**
 * Whether the rail asks for a table: a dine-in order not yet at one. Takeaway
 * and delivery have none to pick, and a seated order is moved from the floor.
 */
export function needsTable(order: { readonly table_id?: number } | undefined, opening: OpenOrder, service: ServiceType): boolean {
  return service === "dine_in" && !(order?.table_id ?? opening.table_id);
}

/**
 * The service can be chosen only before the order is opened: it is written on
 * the opening event and changes only by seating (ADR-146).
 */
export function serviceLocked(orderId: string | null): boolean {
  return orderId !== null;
}

/**
 * A line's course in words, for its small print (T02): the menu's name for the
 * number, "Course 5" for one the menu no longer has, nothing for a line with no
 * course.
 */
export function courseNamer(courses: readonly { readonly number: number; readonly name: string }[]): (course: number | undefined) => string | null {
  const names = new Map(courses.map((c) => [c.number, c.name]));
  return (course) => (course ? (names.get(course) ?? `Course ${course}`) : null);
}

/**
 * How a counter sale with nothing to pay ends, where Pay is shut on it
 * (TILL-12): "remove" when every line was taken off, "close" when what is on
 * it was given away (a staff meal, every line comped). Before ADR-532 neither
 * had a way out: it sat under Open orders and was carried at every close. It
 * is the counter's Guests left (the server's `table.Leavable`). Removed, it
 * lists as Voided; closed, as Paid, and its close sends what waits, as a
 * payment would. Null for anything else: a table's order has Guests left, a
 * saved one is resumed first (picking it from Open orders does), a line still
 * being added may yet land, and money taken and not voided is settled by Pay.
 */
export function endWithoutPay(order: OrderResponse | undefined, pending: number): "remove" | "close" | null {
  if (!order || pending > 0) return null;
  if (order.status !== "open" || !closesWhenPaid(order) || order.invoiced) return null;
  // Money taken and kept settles by Pay; a payment voided or given back in full keeps none (TILL-53).
  if (order.tenders.some((t) => t.status !== "voided" && t.status !== "refunded") || order.totals.net_paid.minor !== 0 || order.totals.total.minor !== 0)
    return null;
  if (order.lines.some((l) => l.status === "active")) return null;
  return order.lines.some((l) => l.status === "comped") ? "close" : "remove";
}

/** What the till says of an order that ends without Pay (ADR-532): its button, its menu item, the sentence in the foot. */
export interface EndWords {
  readonly button: string;
  readonly menu: string;
  readonly sentence: string;
  readonly done: string;
}

/**
 * The words for endWithoutPay's ending. A staff meal's close sends what waits
 * to the kitchen (`toSend`, the lines still to go), and the sentence says so,
 * as the pay note says what a payment sends (ADR-509).
 */
export function endWords(ending: "remove" | "close", toSend: number): EndWords {
  if (ending === "remove") {
    return { button: "Remove order", menu: "Remove this order", sentence: "Nothing is left on this order.", done: "removed" };
  }
  const sentence =
    toSend > 0 ? `Nothing to pay. Closing sends ${toSend === 1 ? "1 item" : `${toSend} items`} to the kitchen.` : "Nothing to pay: it is all given away.";
  return { button: "Close order", menu: "Close this order", sentence, done: "closed" };
}

/**
 * Whether Save parks the order (hold). A waiter's order at a table is kept at
 * that table as it stands, so Save only leaves it; holding it would shut it to
 * new items until someone resumed it. Any other order is parked, which is how
 * it is found again (ADR-168).
 */
export function saveParks(waiter: boolean, where: { readonly table_id?: number }): boolean {
  return !(waiter && Boolean(where.table_id));
}

/**
 * The line under the rail's title (T04): when it was opened and how many
 * guests, whichever there is: "1:32 PM · 2 guests". Not how it is served: the
 * title says that already, a table's name for a dine-in order (one at a table
 * always is, ADR-146) and "Takeaway" or "Delivery" for the rest, and on the
 * 355px rail at 1366 "Dine-in" again cut the line short. Empty before a
 * counter ticket opens.
 */
export function railDetails(covers: number, openedAt: string | undefined, timezone: string | null): string {
  return [openedAt ? venueTime(openedAt, timezone) : null, guestsText(covers)].filter(Boolean).join(" · ");
}

/**
 * "5 items" on the bill: every line but a voided one (a comped dish is still on
 * the table). Lines, not their quantities: Send's count, the sentence under
 * Pay and the payment screen count lines, and the rail says one thing.
 */
export function itemsText(lines: readonly Pick<LineResponse, "status">[] | undefined): string {
  const n = (lines ?? []).filter((l) => l.status !== "voided").length;
  if (n === 0) return "No items";
  return n === 1 ? "1 item" : `${n} items`;
}

/**
 * The one sentence under Pay (T04): why it is shut, or that a counter sale's
 * payment sends what is waiting (ADR-383), every course of it, a later one
 * named (ADR-509), in the payment screen's own words. `waiting` is what the
 * payment sends (settlePlan), not what Send would. Null when there is
 * nothing to say: a table's order is sent from Send.
 */
export function payNote(
  order: Pick<OrderResponse, "channel" | "table_id"> | undefined,
  waiting: number,
  block: string | null,
  held: readonly string[] = [],
): string | null {
  if (block) return block;
  if (!order || !closesWhenPaid(order)) return null;
  return unsentWords(waiting, true, held);
}

/** What a collapsed line says under its price (T04): "Sent 1:34 PM" quietly, "Not sent" in mustard, or "Ready" on the pass. */
export interface LineState {
  readonly word: string;
  readonly tone: "quiet" | "waiting" | "ready";
}

/**
 * Where an active line stands with the kitchen: on the pass, served from it
 * (its ticket taken to the guest, ADR-452), being made (a cook has started its
 * ticket: quiet, since mustard asks the till for something), sent (with when
 * the ticket that took it went, from the order's tickets), held for a course
 * still to be fired ("Waits for Dessert": Send does not take it, ADR-433), or
 * not sent yet. Null for a voided or comped line, whose chip says what
 * happened to it, and for a line no station makes (a bottled drink): it never
 * goes to a kitchen, and Send never takes it.
 */
export function lineState(
  line: Pick<LineResponse, "id" | "sent" | "status" | "station">,
  tickets: readonly { readonly line_ids: readonly number[]; readonly at: string; readonly status?: TicketStatus }[],
  ready: boolean,
  timezone: string | null,
  /** The course it waits for, when it is held back; null when Send would take it. */
  heldFor: string | null = null,
  /** Its ticket was taken from the pass to the guest (servedLines). */
  served = false,
): LineState | null {
  if (line.status !== "active" || !line.station) return null;
  if (ready) return { word: "Ready", tone: "ready" };
  if (served) return { word: "Served", tone: "quiet" };
  if (!line.sent && heldFor) return { word: `Waits for ${heldFor}`, tone: "quiet" };
  if (!line.sent) return { word: "Not sent", tone: "waiting" };
  const ticket = tickets.find((t) => t.line_ids.includes(line.id));
  if (ticket?.status === "in_progress") return { word: "Preparing", tone: "quiet" };
  return { word: ticket ? `Sent ${venueTime(ticket.at, timezone)}` : "Sent", tone: "quiet" };
}

/**
 * Why the bill cannot be printed (ADR-434), in the till's words, or null
 * when it can: an order with something on it, open or part paid. Once paid
 * and invoiced the invoice is the paper, reprinted from Bills. While one
 * print is out, Print waits for it.
 */
export function billBlock(
  order: { readonly status: OrderResponse["status"]; readonly invoiced: boolean; readonly lines: readonly Pick<LineResponse, "status">[] } | undefined,
  pending: number,
  printing = false,
): string | null {
  if (printing) return "Printing the bill.";
  if (!order || !order.lines.some((l) => l.status === "active")) return "Nothing to print yet.";
  if (order.status === "closed") return "This order is closed.";
  if (order.invoiced) return "Paid: reprint the invoice from Bills.";
  if (order.status === "held") return "Resume this order to print its bill.";
  if (pending > 0) return "Wait for every item to be added.";
  return null;
}
