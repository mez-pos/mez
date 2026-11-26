// An order in front that has gone onto another table's bill (ADR-644, 13;
// ADR-654): the till, or a waiter's tablet, does not start a new order as it
// does for one closed elsewhere. It turns to the bill the dishes are on, and
// says so once.

import type { OrderResponse } from "../../../shared/api-types";
import { orderNumberText } from "../../../shared/order-number";
import type { PendingLine } from "./ticket-queue";

/** Where a screen goes from an order that has joined a bill, and what it says as it does. */
export interface Followed {
  /** The bill's id: the order to bring forward. */
  readonly to: string;
  readonly words: string;
}

/**
 * Where to go from the order in front, if it has joined another party's
 * bill; null for every other order, a closed one too. The words name both
 * by their daily numbers, as the screens and the paper do, and never by an
 * `ord_` id; an order from before numbers is "this order", its bill
 * "another table's bill".
 */
export function followJoined(order: Pick<OrderResponse, "number" | "joined_into"> | undefined): Followed | null {
  const into = order?.joined_into;
  if (!order || !into) return null;
  const was = orderNumberText(order.number);
  const bill = orderNumberText(into.number ?? 0);
  const subject = was ? `Order ${was}` : "This order";
  const where = bill ? `bill ${bill}` : "another table's bill";
  return { to: into.id, words: `${subject} is on ${where} now. This is that bill.` };
}

/**
 * What becomes of the dishes rung up on the order that went and never taken
 * by the server, once its queue has settled. One refused (the order was over
 * by then) is rung up again on the bill: it was meant for this party, and
 * the party's bill is that one now. One whose answer was lost may have
 * landed before the join, and gone to the bill with the rest: ringing it
 * again could be a second dish, so it is counted and left for a person.
 */
export function carryOver(pending: readonly PendingLine[]): { again: PendingLine[]; unsure: number } {
  const again = pending.filter((p) => p.status === "failed" && !p.uncertain);
  return { again, unsure: pending.length - again.length };
}

/** What the screen says as it turns to the bill: where the order went, and what it did with dishes not yet sent. */
export function followedWords(base: string, again: number, unsure: number): string {
  const dishes = (n: number) => `${n} ${n === 1 ? "dish" : "dishes"}`;
  const rung = again > 0 ? ` ${dishes(again)} not yet sent ${again === 1 ? "was" : "were"} rung up on it.` : "";
  const check = unsure > 0 ? ` ${dishes(unsure)} may not have gone: check the bill.` : "";
  return base + rung + check;
}
