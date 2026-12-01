// What the register says when the server refuses an order command. The API's
// `message` is for developers ("db: in transaction: projecting ..."); its
// `code` is the contract, so the till's words come from the code.

import { ApiError } from "../../../shared/api";
import type { ErrorCode } from "../../../shared/api-types";

const words: Partial<Record<ErrorCode, string>> = {
  forbidden: "You don't have permission to do that. Ask a manager.",
  no_open_shift: "The shift isn't open. Someone who can open it needs to count the drawer first.",
  shift_open: "The shift is already open.",
  shift_closed: "This shift is already closed.",
  shift_not_found: "That shift isn't on the server.",
  invalid_count: "The notes and coins don't add up. Count them again.",
  already_counted: "The drawer has already been counted.",
  not_counted: "Count the drawer first.",
  // A sale, a payment, a refund or a cash move after the count (EC-4, ADR-571); the server says the same.
  drawer_counted: "The drawer has been counted. A manager is closing the day: nothing more goes through the till on this shift.",
  // A cash-out over what the drawer should hold, the server's own words (ADR-621, ADR-663).
  over_drawer: "That is more than the drawer should hold. Check the amount, and confirm it if it is meant.",
  invalid_cash_movement: "That cash can't be moved: it needs an amount, a reason and who allowed it.",
  variance_unexplained: "Say why the drawer is over or short before closing.",
  already_explained: "A reason has already been given.",
  order_not_found: "This order isn't on the server any more.",
  order_closed: "This order is closed.",
  line_not_found: "That line isn't on this order.",
  line_not_active: "That line has been voided or comped.",
  modifiers_mismatch: "This line was changed on another screen. Close this and look again.",
  // A choice may take money off; the line may not come below zero (EC-3, ADR-546).
  line_below_zero: "These choices take the dish below nothing. Choose others.",
  qty_mismatch: "This line was changed on another screen. Look again and retry.",
  // The guests counted at another till or tablet since this screen looked (ADR-644).
  covers_mismatch: "The guests were counted on another screen. Look at the number again.",
  line_in_kitchen: "This has gone to the kitchen. Void it and add it again.",
  needs_approval: "This needs a manager now. Use Void.",
  tip_needs_approval: "A tip this large needs a manager's approval.",
  order_held: "This order is saved. Resume it to carry on.",
  order_not_held: "This order isn't saved.",
  // RS-9 (ADR-722): where they are put right, and by whom (a manager may not
  // open Settings); no tab named, as the tax, the numbering and the venue's
  // clock each give this code.
  venue_not_configured: "This venue's settings can't price a sale yet. The owner puts them right in the back office, under Settings.",
  over_tender: "That's more than is owed now. Look at the amount due again.",
  order_invoiced: "This bill is invoiced. Close it and start a new order.",
  invoice_not_found: "That invoice isn't on this order.",
  no_ebill: "There is no e-bill to show for this bill. Print the receipt instead.",
  print_job_not_found: "That print job isn't on this venue's queue.",
  print_job_state: "That job has moved on. Look at the queue again.",
  no_printer: "There is no printer set up for this. A manager adds one in the back office, under Printers.",
  ticket_not_found: "That ticket isn't on this order. Close this and look again.",
  not_invoiced: "This bill has no invoice yet. Void or comp the item instead.",
  over_credit: "That's more than is left to credit on this bill.",
  over_refund: "That payment has less left to refund than this. Choose another payment, or refund less.",
  refunds_mismatch: "The refunds must add up to the credit exactly.",
  // A part of a bill rounded down in cash, credited past what was paid (EC-1, ET-17, ADR-544); the
  // whole bill goes through, its round off booked back (ADR-695).
  credit_over_paid: "That is more than the guest paid: the bill's cash was rounded down. Refund less, or choose Full refund.",
  split_invalid: "That split doesn't work. Check the number of payers.",
  split_over_allocated: "Those amounts come to more than is owed.",
  split_unassigned: "Every item needs someone to pay for it.",
  split_mismatch: "The split doesn't add up to the bill. Split it again.",
  split_after_payment: "Money has been taken, so split what's left evenly or by amount.",
  nothing_to_send: "Nothing is waiting to go to the kitchen or the bar.",
  course_already_fired: "That course has already been fired.",
  table_not_found: "That table isn't on the floor any more. Look at the floor again.",
  table_occupied: "Guests are still at this table: settle or move their order first.",
  // Two parties, one bill (ADR-644). An order that went onto another table's bill; the screen that held it turns to that bill.
  order_joined: "This order is on another table's bill now. Look there.",
  // Why another table's order may not join this bill, each said of that order (ADR-644, 9).
  join_paid: "Something is paid on that table's bill. Finish it on its own, or take the payment back first.",
  join_discount: "That table's order has a discount. Take it off, join, and give it again on the one bill.",
  join_buyer: "That table's bill is to a named buyer. Take the buyer off first, or bill it on its own.",
  join_taxes: "These two orders were opened under different tax settings. Bill each on its own.",
  join_paying: "A guest at that table is paying online. Wait for it to finish, or ask them to choose another way to pay.",
  join_said_paid: "A guest at that table says they have paid. Answer that first.",
  join_order_not_found: "That table's order isn't on the server any more. Look at the floor again.",
  join_order_joined: "That table's order is on another bill already. Look at the floor again.",
  join_order_closed: "That table's order is closed. Look at the floor again.",
  join_order_held: "That table's order is put aside. Bring it back first.",
  join_order_invoiced: "That table's bill is invoiced. Finish it on its own.",
  join_order_no_table: "That order is not at a table. Seat it first.",
  // Seated, joined or waiting to be cleared, at another till since this screen looked (EC-10, ADR-578).
  table_taken: "That table isn't free any more. Look at the floor again.",
  table_not_empty: "Something is on this table's order: void it or take the payment first.",
  charge_not_found: "That payment isn't on this venue's list any more. Look at the list again.",
  charge_not_waiting: "Someone has already dealt with that payment.",
  notice_not_found: "That notice isn't there any more. Look at the list again.",
  request_not_found: "That request isn't there any more. Look at the requests again.",
  request_decided: "Someone has already answered this request.",
  request_lapsed: "This request is from an earlier shift. Decline it.",
  bill_not_open: "That bill is not open at the table any more. The request shows the bills open now: choose again.",
  table_not_ordering: "This table's ticket is on hold or already invoiced. Resume it, or decline the request.",
  rate_limited: "Too many requests. Wait a moment and retry.",
  internal: "The server hit a problem. Try again.",
};

/** One line for the till: what went wrong, never the server's internals. */
export function failureOf(err: unknown): string {
  if (err instanceof ApiError) {
    if (err.unreachable) return "Not sent: the server can't be reached.";
    const said = (words as Partial<Record<string, string>>)[err.code];
    if (said) return said;
    return "The server refused this. Check the order and try again.";
  }
  return "Not sent: something went wrong.";
}

/**
 * The words for a failure that may already be in words: a server refusal by
 * its code, or the words the order queue chose (it rejects with an Error in
 * those words).
 */
export function wordsOf(err: unknown): string {
  if (err instanceof ApiError || !(err instanceof Error)) return failureOf(err);
  return err.message;
}

/**
 * Words for a refused manager approval. `err` is what TicketQueue.run
 * rejected with; the server's error is its cause. `who` is the name chosen.
 */
export function approvalFailure(err: unknown, who: string): string {
  const cause = err instanceof Error && err.cause instanceof ApiError ? err.cause : err;
  if (cause instanceof ApiError) {
    if (cause.code === "invalid_pin") return "That PIN isn't right. Try again.";
    if (cause.code === "forbidden") return `${who} can't approve this. Choose a manager.`;
    if (cause.code === "locked_out") return "Too many wrong PINs. Try again in a few minutes.";
    return failureOf(cause);
  }
  return err instanceof Error ? err.message : failureOf(err);
}

/**
 * What the till says once a course is fired (ET-16, ADR-577): it went, on
 * one tap, and nothing on the screen moved to say so. Named as its button
 * names it, "Dessert", or by its number.
 */
export function firedWords(name: string | null, course: number): string {
  return `${name?.trim() || `Course ${course}`} fired: the kitchen has it.`;
}
