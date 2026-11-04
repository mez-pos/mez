// What the table's panel says (T12, Phase 19 Task 11b, ADR-441): where each
// line stands with the kitchen, the three figures under the table's name
// (how long the party has sat, the bill, the kitchen), the line under the
// name, and which action the table's state makes the panel's one primary.
// "Where is our food?" is answered from data the order already has: each
// line's `sent`, the tickets the kitchen bumped, and the courses held back.

import type { LineResponse, LiveTableResponse, Money, OrderResponse, TicketResponse, TicketStatus } from "../../../shared/api-types";
import { venueTime } from "../../../shared/venue-clock";
import { guestsText } from "../register/rail-logic";
import { sendPlan } from "../register/send-logic";
import { elapsed } from "../register/ticket-time";
import { lateOf } from "./floor-logic";
import { chargeBlock, chargeLabel } from "../tender/tender-logic";

/** How a line's kitchen word is coloured: on the pass and served are done, not sent asks. */
export type KitchenTone = "ready" | "preparing" | "waiting" | "held" | "served";

export interface KitchenState {
  readonly word: string;
  readonly tone: KitchenTone;
}

/**
 * A line the kitchen makes: not voided, and with a station to go to. A comped
 * line is still made, as the server sends it: the birthday dessert is comped
 * before it goes.
 */
const made = (l: LineResponse) => l.status !== "voided" && (l.station ?? "") !== "";

/** How far along a ticket is, so a line in two tickets is read by the further one. */
const progress: Readonly<Record<TicketStatus, number>> = { queued: 0, fired: 1, in_progress: 2, ready: 3, collected: 4 };

/** The furthest ticket a line is on, if any. */
function ticketOf(order: OrderResponse, lineId: number): TicketResponse | undefined {
  return order.tickets
    .filter((t) => t.line_ids.includes(lineId))
    .reduce<TicketResponse | undefined>((best, t) => (!best || progress[t.status] > progress[best.status] ? t : best), undefined);
}

/**
 * Where a line stands with the kitchen: Served once taken from the pass,
 * Ready on it, Preparing once sent, Not sent, or "Waits for Mains" when its
 * course is held back (Send does not take it, ADR-433). Null for a voided
 * line, whose own chip says what happened to it, and for a line no station
 * makes (a bottled drink), which never goes to a kitchen. A comped line has
 * both: it is still made.
 */
export function kitchenState(
  line: LineResponse,
  order: OrderResponse,
  held: ReadonlySet<number>,
  courseName: (course: number | undefined) => string | null,
): KitchenState | null {
  if (!made(line)) return null;
  const ticket = ticketOf(order, line.id);
  if (ticket?.status === "collected") return { word: "Served", tone: "served" };
  if (ticket?.status === "ready") return { word: "Ready", tone: "ready" };
  // The dish done ahead of its ticket (ADR-449): ready to take, while the rest are made.
  if (line.done && (ticket?.status === "fired" || ticket?.status === "in_progress")) return { word: "Ready", tone: "ready" };
  if (!line.sent) {
    return held.has(line.id) ? { word: `Waits for ${courseName(line.course) ?? "the next course"}`, tone: "held" } : { word: "Not sent", tone: "waiting" };
  }
  // Sent to a station whose ticket this till has not read: it went, and that is all it knows.
  return ticket ? { word: "Preparing", tone: "preparing" } : { word: "Sent", tone: "preparing" };
}

/** A figure under the table's name: a label, and what it comes to. */
export type FigureTone = "plain" | "warning" | "info" | "success" | "danger";

export interface Figure {
  readonly label: string;
  readonly value: string;
  readonly tone: FigureTone;
}

const items = (n: number) => `${n} ${n === 1 ? "item" : "items"}`;

/**
 * The kitchen's figure: what most needs saying, in that order. What Send
 * would take ("Not sent", the count Send's button says), what the kitchen
 * is making, what is on the pass, a course held back, then nothing left.
 */
export function kitchenFigure(order: OrderResponse, held: ReadonlySet<number>): Figure {
  const waiting = sendPlan(order).waiting;
  if (waiting > 0) return { label: "Not sent", value: items(waiting), tone: "warning" };
  const lines = order.lines.filter(made);
  const status = (l: LineResponse) => ticketOf(order, l.id)?.status;
  const preparing = lines.filter((l) => l.sent && status(l) !== "ready" && status(l) !== "collected").length;
  if (preparing > 0) return { label: "Preparing", value: items(preparing), tone: "info" };
  const ready = lines.filter((l) => status(l) === "ready").length;
  if (ready > 0) return { label: "Ready", value: items(ready), tone: "success" };
  const waits = lines.filter((l) => held.has(l.id)).length;
  if (waits > 0) return { label: "Held back", value: items(waits), tone: "plain" };
  // Short words: a figure is a third of a 320px panel at 1024.
  if (!order.lines.some((l) => l.status === "active")) return { label: "Kitchen", value: "None yet", tone: "plain" };
  return { label: "Kitchen", value: lines.length === 0 ? "None" : "Served", tone: "plain" };
}

/** The bill's figure: the bill, what is still owed once some is paid, or Paid. */
export function billFigure(order: OrderResponse): { readonly label: string; readonly amount: Money; readonly tone: FigureTone } {
  const { total, paid, balance_due } = order.totals;
  if (paid.minor > 0 && balance_due.minor === 0) return { label: "Paid", amount: paid, tone: "success" };
  if (paid.minor > 0) return { label: "Still owed", amount: balance_due, tone: "plain" };
  return { label: "Bill", amount: total, tone: "plain" };
}

/**
 * How long the party has sat, and Late in red once the venue's limit has
 * passed: the tile's rule (`lateOf`), so a table paid in full is never late
 * here either. A word, never colour alone (tokens.md).
 */
export function seatedFigure(t: LiveTableResponse, now: number, lateAfterMinutes: number): Figure {
  if (!t.since) return { label: "Seated", value: "Just now", tone: "plain" };
  const late = lateOf(t, now, lateAfterMinutes) !== null;
  return { label: late ? "Late" : "Seated", value: elapsed(t.since, now, 0).text, tone: late ? "danger" : "plain" };
}

/** The line under the table's name: "6 guests · seated 1:32 PM", a free table's seats, when a table to clear was left. */
export function panelSubline(t: LiveTableResponse, timezone: string | null): string {
  const seats = `${t.seats} ${t.seats === 1 ? "seat" : "seats"}`;
  const at = t.since ? venueTime(t.since, timezone) : "";
  switch (t.status) {
    case "free":
      return seats;
    case "dirty":
      return at ? `${seats} · left ${at}` : seats;
    default:
      return [guestsText(t.covers) ?? "No guest count", at && `seated ${at}`].filter(Boolean).join(" · ");
  }
}

/**
 * The panel's one primary, by what the order needs next (T12): adding to it
 * while the party eats, the payment once it is being paid (a live tender on
 * it: the order's own state, not its table's, which another order at the
 * same table can make Ordered), and finishing it once paid and still open.
 * An order with nothing on it, or one saved, is added to: Add brings it back.
 */
export function panelPrimary(order: OrderResponse): "add" | "pay" | "finish" {
  if (!order.lines.some((l) => l.status === "active") || order.status === "held") return "add";
  if (chargeBlock(order, 0) === null && chargeLabel(order) !== "Pay") return "finish";
  if (order.status === "settling" && order.totals.balance_due.minor > 0) return "pay";
  return "add";
}
