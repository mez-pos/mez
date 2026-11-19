// The ticket another person left in front when this one signed in (ET-11,
// ADR-573), in words: who left which order open. The till starts on a blank
// ticket; the order stays open on the server, in Open orders and at its
// table, and these words name it once, with a way to it.

import type { OrderResponse } from "../../../shared/api-types";
import { orderNumberText } from "../../../shared/order-number";
import type { Remembered } from "../register/ticket-key";

/**
 * What to say of the ticket left, or null when there is nothing to say: the
 * order closed since, or nothing ever rung up on it.
 */
export function leftWords(left: Remembered, order: Pick<OrderResponse, "status" | "number" | "lines">, tableName: string | null): string | null {
  if (order.status === "closed" || order.lines.length === 0) return null;
  const which = tableName ? `${tableName}'s order` : `order ${orderNumberText(order.number)}`.trim();
  const name = left.by?.name.trim();
  return name ? `${name} left ${which} open.` : `${which[0]!.toUpperCase()}${which.slice(1)} was left open.`;
}
