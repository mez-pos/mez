// Two parties, one bill, as the floor asks it (terminal-floor.md, "Joining a
// table with guests"; ADR-644, 14): what the question says before anything is
// sent, and what a refusal says, with the table's name in it. The server has
// the codes and decides; these are the words.

import { ApiError } from "../../../shared/api";
import type { LiveTableResponse, OrderResponse } from "../../../shared/api-types";
import { formatMoney } from "../../../shared/money";
import { orderNumberText } from "../../../shared/order-number";
import { wordsOf } from "../register/order-messages";

/** Two tables in Join: the party whose bill stays, and the table whose order would go onto it. */
export interface JoinAsk {
  readonly bill: LiveTableResponse;
  readonly goes: LiveTableResponse;
}

type Read = Pick<OrderResponse, "number" | "lines" | "covers" | "totals" | "bills_printed" | "joined" | "table_id">;

export interface JoinQuestion {
  /** "Join T7's order to T4's bill?" */
  readonly title: string;
  /** "3 dishes, ₹540.00 and 2 guests go onto #0142." Null until the order that goes is read. */
  readonly goes: string | null;
  /** "T7's order #0143 ends." */
  readonly ends: string;
  readonly undone: string;
  /** "A bill was printed for T7. Take it back.", when one was. */
  readonly printed: string | null;
  /** The one button: "Join to T4's bill". */
  readonly confirm: string;
}

const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

/**
 * What the floor asks before two parties become one bill. The order that
 * goes is read first: what it holds is what the cashier is agreeing to move,
 * and the join cannot be undone.
 */
export function joinQuestion(ask: JoinAsk, bill: Read | undefined, goes: Read | undefined, names: ReadonlyMap<number, string> = new Map()): JoinQuestion {
  // The party that goes may hold more than its own table: every one of them goes, and is named.
  // Named from the order where it is read: the floor's row may be a moment behind a move.
  const own = (goes?.table_id ? names.get(goes.table_id) : undefined) ?? ask.goes.name;
  const at = [own, ...(goes?.joined ?? []).map((id) => names.get(id) ?? `table ${id}`)].join(" + ");
  const onto = orderNumberText(bill?.number ?? 0) || `${ask.bill.name}'s bill`;
  const number = orderNumberText(goes?.number ?? 0);
  return {
    title: `Join ${at}'s order to ${ask.bill.name}'s bill?`,
    goes: goes ? whatGoes(at, goes, onto) : null,
    ends: `${at}'s order${number ? ` ${number}` : ""} ends.`,
    undone: "This cannot be undone: to pay apart, split the bill when it is paid.",
    printed: (goes?.bills_printed ?? 0) > 0 ? `A bill was printed for ${at}. Take it back.` : null,
    confirm: `Join to ${ask.bill.name}'s bill`,
  };
}

/** The dishes, what they come to, and the guests: whatever the order has of them. With nothing ordered, the table and its guests. */
function whatGoes(at: string, goes: Read, onto: string): string {
  const dishes = goes.lines.filter((l) => l.status !== "voided").reduce((n, l) => n + l.qty, 0);
  const guests = goes.covers > 0 ? plural(goes.covers, "guest", "guests") : null;
  if (dishes === 0) {
    return guests
      ? `Nothing is ordered at ${at} yet. Its ${guests} and its table go onto ${onto}.`
      : `Nothing is ordered at ${at} yet. Its table goes onto ${onto}.`;
  }
  const food = `${plural(dishes, "dish", "dishes")}, ${formatMoney(goes.totals.total)}`;
  return guests ? `${food} and ${guests} go onto ${onto}.` : `${food} in all, ${dishes === 1 ? "goes" : "go"} onto ${onto}.`;
}

/** What the sheet says where the order that would go cannot be read: there is nothing to agree to. */
export function joinUnread(at: string): string {
  return `${at}'s order could not be read. Try again, or look at the floor again.`;
}

export interface JoinRefusal {
  readonly text: string;
  /** One of the two orders is not as the floor showed it: read the floor again, and close the question. */
  readonly stale: boolean;
}

/**
 * A refused join, in words that say whose order it is about and what to do
 * (ADR-644, 9). `goes` and `bill` are the tables' names. Anything the till
 * has no words for here is said as every other refusal is.
 */
export function joinRefusal(err: unknown, goes: string, bill: string): JoinRefusal {
  const said = (text: string, stale = false): JoinRefusal => ({ text, stale });
  if (!(err instanceof ApiError)) return said(wordsOf(err));
  switch (err.code) {
    case "join_paid":
      return said(`Something is paid on ${goes}'s bill. Finish it on its own, or take the payment back first.`);
    case "join_discount":
      return said(`${goes}'s order has a discount. Take it off, join, and give it again on the one bill.`);
    case "join_buyer":
      return said(`${goes}'s bill is to a named buyer. Take the buyer off first, or bill it on its own.`);
    case "join_taxes":
      return said("These two orders were opened under different tax settings. Bill each on its own.");
    case "join_paying":
      return said(`A guest at ${goes} is paying online. Wait for it to finish, or ask them to choose another way to pay.`);
    case "join_said_paid":
      return said(`A guest at ${goes} says they have paid. Answer that first.`);
    case "join_order_held":
      return said(`${goes}'s order is put aside. Bring it back first.`);
    case "join_order_invoiced":
      return said(`${goes}'s bill is invoiced. Finish it on its own.`);
    case "join_order_no_table":
    case "join_order_closed":
    case "join_order_joined":
    case "join_order_not_found":
      return said(`${goes}'s order is not there to join any more. Look at the floor again.`, true);
    case "order_held":
      return said(`${bill}'s order is put aside. Bring it back first.`);
    case "order_invoiced":
      return said(`${bill}'s bill is invoiced: nothing more goes onto it.`);
    case "order_closed":
    case "order_joined":
    case "order_not_found":
    case "no_table":
      return said(`${bill}'s bill is not there any more. Look at the floor again.`, true);
    default:
      return said(wordsOf(err));
  }
}
