// Who a bill is to, as the "Bill to" sheet keeps it while it is typed
// (Phase 20 Task 36d1, ADR-633, 8): a name, the buyer's tax number where the
// order has a word for one, an address of a few lines. Nothing here checks a
// number or counts a line: the server does, and says what is wrong in words
// this puts under the box they are about.

import { apiErrorOf } from "../../../shared/api";
import type { Buyer, OrderResponse } from "../../../shared/api-types";
import { wordsOf } from "./order-messages";

/** The sheet's three boxes as typed; the address is one box, a line to a line. */
export interface BuyerDraft {
  readonly name: string;
  readonly registration: string;
  readonly address: string;
}

export const noBuyer: BuyerDraft = { name: "", registration: "", address: "" };

/** What the sheet opens on: the buyer the order names, or nothing. */
export function draftOf(buyer: Buyer | undefined): BuyerDraft {
  if (!buyer) return noBuyer;
  return { name: buyer.name, registration: buyer.registration ?? "", address: (buyer.address ?? []).join("\n") };
}

/**
 * The buyer to send: the name without the spaces around it, the number where
 * the draft holds one, the address's lines with the empty ones left out.
 * Nothing is cut short here: a name or a line too long, or a fourth line, is
 * the server's to refuse, in its words. A number the sheet drew no box for
 * (an order with no word for one) is the order's own, and goes back as it
 * came, never dropped by a change to the name.
 */
export function buyerOf(draft: BuyerDraft): Buyer {
  const registration = draft.registration.trim();
  const address = draft.address
    .split("\n")
    .map((line) => line.trim())
    .filter((line) => line !== "");
  return { name: draft.name.trim(), ...(registration === "" ? {} : { registration }), ...(address.length === 0 ? {} : { address }) };
}

/** A buyer as the server would keep it, near enough to tell two apart: spaces, blank lines and the number's case are no difference. */
function kept(buyer: Buyer | undefined): string {
  if (!buyer) return "";
  const words = (text: string) => text.trim().replace(/\s+/g, " ");
  const name = words(buyer.name);
  const registration = (buyer.registration ?? "").replace(/\s+/g, "").toUpperCase();
  const address = (buyer.address ?? []).map(words).filter((line) => line !== "");
  return name === "" && registration === "" && address.length === 0 ? "" : JSON.stringify([name, registration, address]);
}

/** Whether two buyers are the same one, as kept: nobody is the same as nobody. */
export function sameBuyer(a: Buyer | undefined, b: Buyer | undefined): boolean {
  return kept(a) === kept(b);
}

/**
 * Whether saving would change who the bill is to. Spaces, a blank line and
 * the number typed in small letters are no change: the server keeps them
 * the same way (ADR-634).
 */
export function draftChanged(draft: BuyerDraft, buyer: Buyer | undefined): boolean {
  return !sameBuyer(buyerOf(draft), buyer);
}

/**
 * What the sheet may do with an order's buyer. A bill takes a buyer until
 * its invoice is issued, a reopened one included (ADR-633, 4); a saved order
 * is resumed first, as for anything but a note.
 */
export type BuyerAccess = "edit" | "invoiced" | "held" | "closed";

export function buyerAccess(order: Pick<OrderResponse, "status" | "invoiced">): BuyerAccess {
  if (order.invoiced) return "invoiced";
  if (order.status === "closed") return "closed";
  if (order.status === "held") return "held";
  return "edit";
}

/** Why an invoiced bill takes no buyer, and the way the law gives instead (ADR-633, 8). */
export const invoicedWords = "This bill is invoiced. To name a buyer on it, credit it in full and ring it again.";

/**
 * What the sheet says in place of its boxes when the bill cannot take a
 * buyer; null when it can. `named` is whether the bill names one already:
 * an invoiced bill is then asked to change who it is to, not to name one.
 */
export function accessWords(access: BuyerAccess, named = false): string | null {
  switch (access) {
    case "edit":
      return null;
    case "invoiced":
      return named ? "This bill is invoiced. To change who it is to, credit it in full and ring it again." : invoicedWords;
    case "held":
      // Neither "Resume" nor "Add to the order": the till and a waiter's table bring a saved order back by different buttons.
      return "This order is saved. Take it up again first, then name the buyer.";
    case "closed":
      return "This bill is closed. A buyer is named before a bill is paid.";
  }
}

/**
 * What the Billed to row is called for someone who hears the screen, or
 * speaks to it: the words it shows, in the order that reads, "Change" last.
 * The row's own order would be "Billed to Change Acme".
 */
export function billedToLabel(buyer: Pick<Buyer, "name">, number: string | null, edits: boolean): string {
  return `Billed to ${buyer.name}${number ? `, ${number}` : ""}${edits ? ". Change" : ""}`;
}

export type BuyerField = "name" | "registration" | "address";

/** The refusals the server writes for a cashier, each naming its box (ADR-635). No other message of the server's is shown. */
const worded: Readonly<Record<string, BuyerField>> = {
  buyer_name_invalid: "name",
  buyer_address_invalid: "address",
  buyer_registration_invalid: "registration",
  buyer_registration_not_taken: "registration",
  buyer_is_seller: "registration",
};

export interface BuyerFailure {
  /** The box the words go under; null for the sheet's foot. */
  readonly field: BuyerField | null;
  readonly text: string;
}

/**
 * A refused buyer, in words under the right box. The server writes a buyer's
 * refusals for a cashier (ADR-635): those five are shown as they come, under
 * the box each is about, or at the foot when the sheet drew no box for the
 * number. Anything else is in the till's own words, never the server's.
 */
export function buyerFailure(err: unknown, takesNumber: boolean): BuyerFailure {
  const refused = apiErrorOf(err);
  if (refused?.code === "order_invoiced") return { field: null, text: invoicedWords };
  if (refused?.code === "no_buyer") return { field: null, text: "Nobody is named on this bill any more." };
  if (refused?.code === "invalid_buyer") return { field: null, text: "The server refused this buyer. Check the name, the number and the address." };
  const box = refused ? worded[refused.code] : undefined;
  if (refused && box) return { field: box === "registration" && !takesNumber ? null : box, text: refused.message };
  return { field: null, text: wordsOf(err) };
}
