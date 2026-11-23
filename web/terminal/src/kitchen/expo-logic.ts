// The expo's board (Phase 19 Task 14b2b2, ADR-453): every order with a ticket
// in the kitchen or on the pass, a table's together, each dish by its station
// and where it is ("Kitchen · Ready", "Bar · Preparing"), and one Served that
// takes what is on the pass to the table (ADR-452). No React here, so all of
// it is tested directly.

import type { ExpoBoardResponse, ExpoOrderResponse, KitchenTicketResponse, StationKind } from "../../../shared/api-types";
import { keyMove, type KeyMove } from "./keys-logic";
import { timerTone, type KitchenTiming, type TimerTone } from "./kitchen-logic";

/** The expo's board as its keys read it: orders by their key (orderKey). */
export interface ExpoKeys {
  /** The orders, in the board's order. */
  readonly order: readonly string[];
  /** The first ten on the page in view, slot 1 first; the tenth is 0's. */
  readonly slots: readonly string[];
  /** The order picked, if any and still on the board. */
  readonly selected: string | null;
  /** The orders with something on the pass: what Enter can serve. */
  readonly up: ReadonlySet<string>;
  /** The order whose Served's Undo is offered now, if any. */
  readonly undo: string | null;
  /** A pick let go because its order left the board (KDS-38). */
  readonly lost?: boolean;
}

/**
 * What a key asks of the expo's board (EK-6, ADR-592): a station's keys
 * (keyMove, ADR-450), turned to the expo's one move. 1 to 9, and 0, pick an order on
 * the page in view, the arrows step, Escape lets go; Enter or Space serves
 * the picked order, and with none picked the first in view with something
 * on the pass, the board's first with something on it where the page has
 * none, so a bump bar's one Bump key runs the oldest food up; Backspace is
 * the last Served's Undo while it is offered, and nothing after: a served
 * order went to the table (ADR-455).
 */
export function expoKeyMove(key: string, b: ExpoKeys): KeyMove | null {
  if (key === "Backspace") return b.undo ? { kind: "recall", id: b.undo } : null;
  const picked = b.selected !== null && b.order.includes(b.selected);
  if ((key === "Enter" || key === " ") && !picked) {
    if (b.selected !== null || b.lost) return null;
    const first = b.slots.find((id) => b.up.has(id)) ?? b.order.find((id) => b.up.has(id));
    return first ? { kind: "act", id: first } : null;
  }
  return keyMove(key, { order: b.order, slots: b.slots, selected: b.selected, lastReady: null, lost: b.lost === true });
}

/** Where a ticket is, as the expo reads it: new at its station, being made, or on the pass. */
export type ExpoStage = "new" | "preparing" | "ready";

export function expoStage(t: Pick<KitchenTicketResponse, "status">): ExpoStage {
  if (t.status === "ready") return "ready";
  return t.status === "in_progress" ? "preparing" : "new";
}

export const stageWords: Readonly<Record<ExpoStage, string>> = { new: "New", preparing: "Preparing", ready: "Ready" };

/** Each station's name by its code, as the board names them. */
export function stationNames(board: Pick<ExpoBoardResponse, "stations"> | undefined): ReadonlyMap<string, string> {
  return new Map((board?.stations ?? []).map((s) => [s.code, s.name]));
}

/** A station's name, or its code where the board names none. */
export function stationName(names: ReadonlyMap<string, string>, code: string): string {
  return names.get(code) ?? code;
}

/** "Kitchen · Ready": a ticket's station and where it is there. */
export function stationLine(t: Pick<KitchenTicketResponse, "station" | "status">, names: ReadonlyMap<string, string>): string {
  return `${stationName(names, t.station)} · ${stageWords[expoStage(t)]}`;
}

/** An order's tickets on the pass: what its Served takes. */
export function onPass(o: ExpoOrderResponse): KitchenTicketResponse[] {
  return o.tickets.filter((t) => t.status === "ready");
}

/**
 * The words on an order's Served: "Served" when every ticket of it is on the
 * pass; "Served · Bar" when only some stations' are, the coffee run before
 * the dosa is made; null while nothing is on the pass.
 */
export function servedLabel(o: ExpoOrderResponse, names: ReadonlyMap<string, string>): string | null {
  const up = onPass(o);
  if (up.length === 0) return null;
  if (up.length === o.tickets.length) return "Served";
  return `Served · ${[...new Set(up.map((t) => stationName(names, t.station)))].join(" + ")}`;
}

/** What a Served toasts: "#0033 served", or "#0033: Bar served" when it took only some stations'. */
export function servedText(where: string, o: ExpoOrderResponse, names: ReadonlyMap<string, string>): string {
  const label = servedLabel(o, names);
  if (!label || label === "Served") return `${where} served`;
  return `${where}: ${label.slice("Served · ".length)} served`;
}

/** The card's tone from its time: everything on the pass says so first, whatever the time. */
export function toneOf(o: ExpoOrderResponse, time: TimerTone): ExpoTone {
  const up = onPass(o).length;
  return up > 0 && up === o.tickets.length ? "up" : time;
}

/** The order's chip: "All up" with everything on the pass, "1 of 2 up" with some, "Making" with none. */
export function upWord(o: ExpoOrderResponse): string {
  const up = onPass(o).length;
  if (up === 0) return "Making";
  return up === o.tickets.length ? "All up" : `${up} of ${o.tickets.length} up`;
}

/**
 * The order's chip, its state and its time: "All up", "1 of 2 up · Waiting"
 * reads as "Waiting · 1 of 2 up", time first while the table waits on the
 * kitchen; all up says so first, since running it is the expo's to do now,
 * and adds Late when the table has waited past it.
 */
export function chipWord(o: ExpoOrderResponse, time: TimerTone): string {
  const up = upWord(o);
  if (up === "All up") return time === "late" ? "All up · Late" : up;
  if (time === "calm") return up;
  return `${time === "late" ? "Late" : "Waiting"} · ${up}`;
}

/** Since when the table has waited: the first of its tickets on the board to be sent. */
export function firstSent(o: ExpoOrderResponse): string {
  return o.tickets.reduce((first, t) => (Date.parse(t.sent_at) < Date.parse(first) ? t.sent_at : first), o.tickets[0]?.sent_at ?? "");
}

/**
 * How the expo's card looks: everything on the pass is the expo's to run now,
 * so it says so first; else its time, by the expo station's own minutes
 * (ADR-447), from its first ticket.
 */
export type ExpoTone = "up" | TimerTone;

export function expoTone(o: ExpoOrderResponse, now: number, timing: KitchenTiming): ExpoTone {
  return toneOf(o, timerTone(now - Date.parse(firstSent(o)), timing));
}

/** The ticket a card is laid out by on the board (TicketFlow names a card by a ticket): the order's first. */
export function leadOf(o: ExpoOrderResponse): KitchenTicketResponse | undefined {
  return o.tickets[0];
}

/** A card's key on the board: its order, so serving its first ticket does not make it another card. */
export function orderKey(t: Pick<KitchenTicketResponse, "order_id">): string {
  return t.order_id;
}

/**
 * Whether a Served kept to send again (its answer lost) is still to do: its
 * tickets are all still on the pass. Once the board shows any of them gone,
 * it went through, or another screen moved them, and its key must not be
 * sent again for a later Served of the same tickets.
 */
export function stillToServe(board: ExpoBoardResponse | undefined, orderId: string, seqs: readonly number[]): boolean {
  const o = board?.orders.find((x) => x.order_id === orderId);
  if (!o) return false;
  const up = new Set(onPass(o).map((t) => t.ticket_seq));
  return seqs.every((s) => up.has(s));
}

/** Every ticket on the pass on the board, undefined until it is read: one coming is something to run, and chimes. */
export function passTickets(board: ExpoBoardResponse | undefined): KitchenTicketResponse[] | undefined {
  return board?.orders.flatMap(onPass);
}

/** How many orders are late by the expo's minutes and not yet all up: the late reminder's count (ADR-448). */
export function lateOrders(board: ExpoBoardResponse | undefined, now: number, timing: KitchenTiming): number | null {
  if (!board) return null;
  return board.orders.filter((o) => expoTone(o, now, timing) === "late").length;
}

/** Where a display listens (ADR-453): an expo hears every station, the venue's stream; any other station its own. */
export function topicsFor(station: string | null, kind: StationKind | null): string[] {
  if (!station) return [];
  return kind === "expo" ? ["venue"] : [`station:${station}`];
}

/** Where a display keeps the kind of the station it shows, to listen right from its first load. */
export const stationKindKey = "mez.kitchen.station_kind";

export function readStationKind(storage: Pick<Storage, "getItem"> | null): StationKind | null {
  try {
    const v = storage?.getItem(stationKindKey) ?? null;
    return v === "prep" || v === "expo" ? v : null;
  } catch {
    return null;
  }
}

export function writeStationKind(storage: Pick<Storage, "setItem" | "removeItem"> | null, kind: StationKind | null): void {
  try {
    if (kind) storage?.setItem(stationKindKey, kind);
    else storage?.removeItem(stationKindKey);
  } catch {
    // Storage blocked: the display listens to its station until it is told otherwise.
  }
}
