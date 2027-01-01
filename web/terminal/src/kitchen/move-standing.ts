// A kept tap against the board as its turn comes (ADR-763). It was made on a
// board some seconds old: another screen may have done the same since, or
// something else. The server refuses most of what no longer fits, but not all:
// it takes a Ready from New, so a Ready kept over another screen's Recall would
// put unmade food on the pass. No React here, so each case is tested directly.

import type { ExpoBoardResponse, KitchenBoardResponse, KitchenTicketResponse } from "../../../shared/api-types";
import { ticketId, type Portion } from "./board-prefs";
import { stillToServe } from "./expo-logic";
import { allVoided } from "./kitchen-logic";
import type { Standing } from "./move-queue";

/**
 * What a tap asked of its ticket. `readyNew` is a New ticket's Ready, where the station skips Preparing (ADR-451);
 * `recallDone` is the done drawer's, of a ticket the board no longer lists (ADR-455).
 */
export type TicketAsk = "start" | "ready" | "readyNew" | "clear" | "recall" | "recallDone" | "serve";

type Place = "new" | "making" | "pass" | "gone";

function find(board: KitchenBoardResponse, t: KitchenTicketResponse): KitchenTicketResponse | undefined {
  const id = ticketId(t);
  return board.tickets.find((x) => ticketId(x) === id);
}

function placeOf(t: KitchenTicketResponse | undefined): Place {
  if (!t) return "gone";
  if (t.status === "ready") return "pass";
  return t.status === "in_progress" ? "making" : "new";
}

const movedText = (where: string) => `${where} has already moved on another screen.`;
const goneText = (what: string) => `${what} is no longer on the board.`;

// For each ask, by where its ticket is now. Done is where it was asked to go, or past it.
const asks: Readonly<Record<TicketAsk, Readonly<Record<Place, "send" | "done" | "moved" | "goneSince">>>> = {
  start: { new: "send", making: "done", pass: "done", gone: "goneSince" },
  ready: { new: "moved", making: "send", pass: "done", gone: "goneSince" },
  readyNew: { new: "send", making: "send", pass: "done", gone: "goneSince" },
  clear: { new: "send", making: "send", pass: "send", gone: "done" },
  recall: { new: "done", making: "done", pass: "send", gone: "goneSince" },
  recallDone: { new: "done", making: "done", pass: "send", gone: "send" },
  serve: { new: "moved", making: "moved", pass: "send", gone: "done" },
};

/** A ticket's button. `where` is the ticket as said. */
export function ticketStanding(board: KitchenBoardResponse | undefined, t: KitchenTicketResponse, ask: TicketAsk, where: string): Standing {
  if (!board) return "send";
  const now = find(board, t);
  const standing = asks[ask][placeOf(now)];
  switch (standing) {
    case "done":
      return "done";
    case "moved":
      return { said: movedText(where) };
    case "goneSince":
      return { said: goneText(where) };
    case "send":
      // Its button is Clear by now (ADR-533): nothing of it is to be started, run or made again.
      return now && ask !== "clear" && allVoided(now) ? { said: `Every dish on ${where} was voided since: it did not move.` } : "send";
  }
}

/** A dish's tap: `done` is what it asked for. */
export function dishStanding(
  board: KitchenBoardResponse | undefined,
  t: KitchenTicketResponse,
  dish: Pick<Portion, "id" | "unit" | "name">,
  done: boolean,
  where: string,
): Standing {
  if (!board) return "send";
  const now = find(board, t);
  const line = now?.lines.find((l) => l.id === dish.id);
  const what = `${dish.name} on ${where}`;
  if (!now || !line || line.status === "voided") return { said: goneText(what) };
  // On the pass the ticket is made, and its dishes with it.
  if (placeOf(now) === "pass") return done ? "done" : { said: `${what} changed on another screen.` };
  const made = line.done || (line.done_units ?? []).includes(dish.unit);
  return made === done ? "done" : "send";
}

/** An Undo's: of a Ready, a Recall or a Served. It is for a ticket still where that move put it. */
export function undoStanding(board: KitchenBoardResponse | undefined, t: KitchenTicketResponse, of: "ready" | "recall" | "serve", where: string): Standing {
  if (!board) return "send";
  const place = placeOf(find(board, t));
  const still = of === "ready" ? place === "pass" : of === "recall" ? place === "new" || place === "making" : place !== "pass";
  return still ? "send" : { said: movedSinceText(where) };
}

/** An Undo whose ticket has moved again. */
export function movedSinceText(where: string): string {
  return `${where} has moved since: nothing to undo.`;
}

/** The expo's Served, of these tickets of the order: what the expo saw on the pass, and not what came up since. */
export function servedStanding(board: ExpoBoardResponse | undefined, orderId: string, seqs: readonly number[], where: string): Standing {
  if (!board || stillToServe(board, orderId, seqs)) return "send";
  const left = board.orders.find((o) => o.order_id === orderId)?.tickets.filter((t) => seqs.includes(t.ticket_seq)) ?? [];
  return left.length === 0 ? "done" : { said: movedText(where) };
}
