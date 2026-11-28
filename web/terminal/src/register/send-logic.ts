// What Send and Fire would do for the ticket in front (ADR-089), so the
// buttons can say it before they are tapped. The server decides; this is
// order.ToSend and order.Fire read the same way from the lines.

import type { LineResponse, OrderResponse, TicketResponse, TicketStatus } from "../../../shared/api-types";

/** A line still to go: not sent, not voided, with a station to go to. */
function pending(l: LineResponse): boolean {
  return !l.sent && l.status !== "voided" && (l.station ?? "") !== "";
}

export interface SendPlan {
  /** Lines one tap of Send would send. */
  readonly waiting: number;
  /** The course Send would fire with them, while nothing has been fired. */
  readonly firing: number | null;
  /** The next course held back, once one has gone: what Fire would send. */
  readonly next: { readonly course: number; readonly lines: number } | null;
}

const course = (l: LineResponse) => l.course ?? 0;

/** The lines still to go, apart: those Send takes as they are, and those held by course. */
function waitingLines(order: OrderResponse | undefined) {
  const lines = (order?.lines ?? []).filter(pending);
  const fired = (order?.lines ?? []).some((l) => l.course_fired);
  const ready = lines.filter((l) => course(l) === 0 || l.course_fired);
  const held = lines.filter((l) => course(l) > 0 && !l.course_fired);
  const lowest = held.reduce<number | null>((min, l) => (min === null || course(l) < min ? course(l) : min), null);
  return { fired, ready, held, lowest };
}

export function sendPlan(order: OrderResponse | undefined): SendPlan {
  const { fired, ready, held, lowest } = waitingLines(order);

  if (!fired && lowest !== null) {
    const first = held.filter((l) => course(l) === lowest).length;
    return { waiting: ready.length + first, firing: lowest, next: null };
  }
  const next = lowest === null ? null : { course: lowest, lines: held.filter((l) => course(l) === lowest).length };
  return { waiting: ready.length, firing: null, next };
}

/**
 * The lines a Send leaves where they are: those in a course still to be fired,
 * apart from the first course while nothing has gone (Send fires that one).
 * The rail says "Waits for Dessert" on them, not "Not sent", which would ask
 * for a Send that does not take them (ADR-433).
 */
export function heldBack(order: OrderResponse | undefined): ReadonlySet<number> {
  const { fired, held, lowest } = waitingLines(order);
  return new Set(held.filter((l) => fired || course(l) !== lowest).map((l) => l.id));
}

/**
 * What closing a table's ticket would leave behind (TILL-52, ADR-533): dishes
 * on the bill held for a course nobody fired. Paid for and never made, so the
 * server refuses that close, and the till asks first. A comped dish is given
 * away, not waited on; a counter sale's close sends its own (ADR-532).
 */
export function waitsAtClose(order: OrderResponse | undefined): readonly LineResponse[] {
  if (!order?.table_id) return [];
  const held = heldBack(order);
  return order.lines.filter((l) => held.has(l.id) && l.status === "active");
}

/** The close's question, in the till's words. */
export interface WaitsWords {
  readonly title: string;
  readonly body: string;
  readonly confirm: string;
}

/**
 * The words for waitsAtClose's question: the course by name when the dishes
 * are one course's ("Dessert hasn't gone to the kitchen"), each dish named,
 * and what Cancel keeps: the bill open, to send them when they are asked for.
 */
export function waitsWords(lines: readonly LineResponse[], courseName: (course: number | undefined) => string | null): WaitsWords {
  if (lines.length === 0) {
    // The server found a dish waiting that this screen had not (another device, a race): it still asks.
    return {
      title: "A dish hasn't gone to the kitchen",
      body: "A dish on the bill was never sent. Send it now, or Cancel to keep the bill open and send it when asked.",
      confirm: "Send it and close",
    };
  }
  const courses = [...new Set(lines.map(course))];
  const named = courses.length === 1 ? courseName(courses[0]) : null;
  const one = lines.length === 1;
  const dishes = lines.map((l) => (l.qty > 1 ? `${l.qty} × ${l.name}` : l.name));
  const list = dishes.length > 1 ? `${dishes.slice(0, -1).join(", ")} and ${dishes[dishes.length - 1]}` : (dishes[0] ?? "");
  return {
    title: `${named ?? (one ? "A dish" : "Some dishes")} ${named || one ? "hasn't" : "haven't"} gone to the kitchen`,
    body: `${list} ${one ? "is" : "are"} on the bill and ${one ? "was" : "were"} never sent. Send ${one ? "it" : "them"} now, or Cancel to keep the bill open and send ${one ? "it" : "them"} when asked.`,
    confirm: one ? "Send it and close" : "Send them and close",
  };
}

/** What the payment that settles a counter sale sends (ADR-509). */
export interface SettlePlan {
  /** Every line still to go, every course: order.ToSettle. */
  readonly lines: number;
  /** The later courses among them, which a Send would leave for a fire, ascending. */
  readonly held: readonly number[];
}

/**
 * What the payment that settles a counter sale sends with it: every line
 * still to go, whatever its course. The order closes with that payment, so a
 * course left for a fire would never go (TILL-35); the till says so with
 * the course's name, "Dessert included", from this.
 */
export function settlePlan(order: OrderResponse | undefined): SettlePlan {
  const lines = (order?.lines ?? []).filter(pending);
  const left = heldBack(order);
  const held = [...new Set(lines.filter((l) => left.has(l.id)).map(course))].sort((a, b) => a - b);
  return { lines: lines.length, held };
}

/**
 * A ticket's status as the kitchen's boards show it: one they have let go
 * unserved, on the pass past their recall window, is served, as the server
 * marks it by its own clock (`off_pass`, Phase 20 Task 53). Every word of a
 * line's way through the kitchen reads this, not the status alone, so the
 * till's table, its order screen and the waiter's table say one word of one
 * dish (ET-15), and no screen keeps a window of its own to drift from the
 * server's (ADR-487).
 */
export function boardStatus(t: Pick<TicketResponse, "status" | "off_pass">): TicketStatus {
  return t.off_pass === true ? "collected" : t.status;
}

/**
 * What the live floor says of a table's food on the pass (`at_pass`,
 * ADR-487), as one word to compare. The floor is read again on an event at
 * any table, an order only on its own: when this changes, the table's order
 * is read again, so a dish the boards let go reads Served on its lines as
 * the pass card leaves (Task 53). Nothing on the pass is "".
 */
export function passMark(atPass: { readonly since: string; readonly dishes: number } | undefined): string {
  return atPass ? `${atPass.since} ${atPass.dishes}` : "";
}

/**
 * The lines ready to take: their ticket bumped, on the pass (ADR-090), or
 * the dish itself done while its ticket is still being made (ADR-449). A
 * dish on a ticket already served, or let go by the boards, is served, not
 * ready.
 */
export function readyLines(order: OrderResponse | undefined): ReadonlySet<number> {
  const ready = new Set<number>();
  const done = new Set((order?.lines ?? []).filter((l) => l.done && l.status !== "voided").map((l) => l.id));
  for (const t of order?.tickets ?? []) {
    const status = boardStatus(t);
    if (status === "ready") for (const id of t.line_ids) ready.add(id);
    if (status === "fired" || status === "in_progress") for (const id of t.line_ids) if (done.has(id)) ready.add(id);
  }
  return ready;
}

/**
 * The lines served: their ticket taken from the pass to the guest by the expo
 * (ADR-452), or let go by the boards (`boardStatus`). A line also on a ticket
 * still made or on the pass is that, not served: the newer ticket is what the
 * guest waits for.
 */
export function servedLines(order: OrderResponse | undefined): ReadonlySet<number> {
  const ready = readyLines(order);
  const waiting = new Set((order?.tickets ?? []).filter((t) => boardStatus(t) !== "collected").flatMap((t) => t.line_ids));
  const served = new Set<number>();
  for (const t of order?.tickets ?? []) {
    if (boardStatus(t) !== "collected") continue;
    for (const id of t.line_ids) if (!ready.has(id) && !waiting.has(id)) served.add(id);
  }
  return served;
}

/**
 * "Send to kitchen", or "Sent" once everything on the order has gone. An
 * order with nothing on it has sent nothing: it says Send to kitchen, shut
 * (TBS-10, ADR-393).
 */
export function sendLabel(plan: SendPlan, live = true): string {
  return plan.waiting > 0 || !live ? "Send to kitchen" : "Sent";
}

/** What one Send would do, line by line, for the waiter to read before it goes (T04). */
export interface SendPreview {
  /** The lines that go, in the order's order. */
  readonly going: readonly LineResponse[];
  /** Lines the kitchen already has, which are not sent again. */
  readonly gone: number;
  /** Lines of later courses, which stay until their course is fired. */
  readonly held: number;
}

export function sendPreview(order: OrderResponse | undefined): SendPreview {
  const { fired, ready, held, lowest } = waitingLines(order);
  const first = !fired && lowest !== null ? held.filter((l) => course(l) === lowest) : [];
  const going = new Set([...ready, ...first].map((l) => l.id));
  return {
    going: (order?.lines ?? []).filter((l) => going.has(l.id)),
    gone: (order?.lines ?? []).filter((l) => l.sent && l.status !== "voided").length,
    held: held.length - first.length,
  };
}

/**
 * One course of the order, for Course View (T02): its lines, and where it
 * stands. "sent" is all of it with the kitchen, "waiting" goes with the next
 * Send, "held" stays until its course is fired.
 */
export interface CourseGroup {
  readonly course: number;
  readonly name: string;
  readonly lines: readonly LineResponse[];
  /** Served once every dish of it a station makes has been taken to the table (ADR-452). */
  readonly state: "sent" | "served" | "waiting" | "held";
  /** This is the next course held back: Fire sends it. */
  readonly canFire: boolean;
}

export function courseGroups(order: OrderResponse | undefined, courseName: (course: number | undefined) => string | null): CourseGroup[] {
  const lines = (order?.lines ?? []).filter((l) => l.status !== "voided");
  const going = new Set(sendPreview(order).going.map((l) => l.id));
  const next = sendPlan(order).next?.course ?? null;
  const served = servedLines(order);
  const numbers = [...new Set(lines.map(course))].sort((a, b) => a - b);
  return numbers.map((number) => {
    const mine = lines.filter((l) => course(l) === number);
    const unsent = mine.filter(pending);
    const made = mine.filter((l) => (l.station ?? "") !== "");
    const allServed = made.length > 0 && made.every((l) => served.has(l.id));
    const state = unsent.length > 0 ? (unsent.some((l) => going.has(l.id)) ? "waiting" : "held") : allServed ? "served" : "sent";
    return { course: number, name: courseName(number) ?? "No course", lines: mine, state, canFire: number === next };
  });
}
