// The buyers the till remembers, as "Bill to" offers them (Phase 20 Task
// 36f2, ADR-642, ADR-643): who an invoice was issued to before, asked for by
// the start of a name or a number as it is typed. What is offered is the
// server's answer; this decides when to ask, which of the answer is worth
// showing under what is typed now, and what a row says.

import type { Buyer } from "../../../shared/api-types";
import { buyerRegistration } from "../../../shared/buyer-lines";
import { buyerOf, sameBuyer, type BuyerDraft } from "./buyer-logic";

/** The least typed before the till asks: the server answers nobody for fewer (ADR-642, 6). */
export const MIN_OFFER_CHARS = 2;

/** The most that is asked about: no name is longer, and the server answers nobody past it. */
export const MAX_OFFER_CHARS = 100;

/**
 * What to ask the server for what is typed in a box, or null to ask
 * nothing: the text with its spaces tidied, once it is two characters and
 * while it could still be the start of a name. Characters are counted as a
 * person counts them, an emoji one and not two.
 */
export function offerQuery(typed: string): string | null {
  const words = typed.trim().replace(/\s+/g, " ");
  const n = [...words].length;
  return n >= MIN_OFFER_CHARS && n <= MAX_OFFER_CHARS ? words : null;
}

/**
 * Whether a buyer starts with what is typed, as the server judges it
 * (ADR-642, 6): the name in either case, or the number as it is kept, in
 * capitals with no spaces. The till holds an answer to this again because
 * an answer can be older than the box: the list for "acme" must not stand
 * under "zz" for the moment before the next one comes.
 */
export function startsWithTyped(buyer: Buyer, typed: string): boolean {
  const asked = offerQuery(typed);
  if (asked === null) return false;
  if (buyer.name.toLowerCase().startsWith(asked.toLowerCase())) return true;
  const number = asked.replace(/\s+/g, "").toUpperCase();
  return [...number].length >= MIN_OFFER_CHARS && (buyer.registration ?? "").startsWith(number);
}

/**
 * The buyers worth offering under what is typed: those the server gave
 * that start so, but not one the boxes already hold whole. Once a buyer is
 * picked there is nothing left to pick.
 */
export function offersShown(offers: readonly Buyer[], draft: BuyerDraft, typed: string): Buyer[] {
  const held = buyerOf(draft);
  return offers.filter((offer) => startsWithTyped(offer, typed) && !sameBuyer(offer, held));
}

/** The line under an offered buyer's name: their number under the order's word for it, then the first line of where they are. */
export function offerDetail(buyer: Buyer, label: string | undefined): string {
  return [buyerRegistration(buyer, label), buyer.address?.[0]?.trim() ?? ""].filter((part) => part !== null && part !== "").join(" · ");
}

/**
 * What a tap on an offer would take away: whether a box other than the one
 * being typed in holds something the picked buyer does not. The sheet then
 * offers to put it back, since a row can arrive under a finger.
 */
export function pickLoses(draft: BuyerDraft, typing: "name" | "registration", picked: Buyer): boolean {
  const next = { name: picked.name, registration: picked.registration ?? "", address: (picked.address ?? []).join("\n") };
  const same = (a: string, b: string) => a.trim().replace(/\s+/g, " ").toLowerCase() === b.trim().replace(/\s+/g, " ").toLowerCase();
  const boxes = ["name", "registration", "address"] as const;
  return boxes.some((box) => box !== typing && draft[box].trim() !== "" && !same(draft[box], next[box]));
}

/** What is asked before a buyer is forgotten: who, and what does not change. */
export function forgetWords(buyer: Pick<Buyer, "name">): string {
  return `Forget ${buyer.name}? The till stops offering them. Their invoices stay as they are.`;
}
