// Placing an order, without React (docs/design/screens/guest-order.md,
// ADR-213): what the phone sends, the key that makes sending twice ordering
// once, what it remembers of the order it placed, and the words for each
// answer. The prices in the answer are the server's; nothing here adds up.

import { ApiError, isUnreachable } from "../../shared/api";
import type { GuestOrderRequest, GuestRoundProgress, GuestRoundResponse, GuestRoundStatus, Money } from "../../shared/api-types";
import { venueTime } from "../../shared/venue-clock";
import type { PricedLine } from "./cart-logic";
import { noteOf } from "./note-logic";

/** How often a waiting order asks whether it has been answered. */
export const ASK_AGAIN_MS = 8_000;

/** How often an order with the kitchen asks how far it has come. */
export const TRACK_MS = 10_000;

/** How often a ready order asks: only a recall moves it, and that is rare. */
export const TRACK_READY_MS = 30_000;

/** How long the phone remembers an order it placed: a meal, not a week. */
export const REMEMBER_MS = 3 * 60 * 60 * 1000;

/** What the server is sent: ids and counts, never a name or a price. */
export function toRequest(lines: readonly (Pick<PricedLine, "item" | "modifiers" | "qty"> & { readonly note?: string })[], note = ""): GuestOrderRequest {
  // A note only where there is one, so a cart with none is the order it was before notes, and its key with it.
  const order = noteOf(note);
  return {
    lines: lines.map((l) => ({ ...toPick(l), ...(l.note ? { note: l.note } : {}) })),
    ...(order ? { note: order } : {}),
  };
}

/** The cart as the venue prices it: ids and counts, and never a note, which costs nothing (ADR-600). */
export function toPricing(lines: readonly Pick<PricedLine, "item" | "modifiers" | "qty">[]): GuestOrderRequest {
  return { lines: lines.map(toPick) };
}

function toPick(l: Pick<PricedLine, "item" | "modifiers" | "qty">): GuestOrderRequest["lines"][number] {
  return { item_id: l.item.id, modifier_ids: l.modifiers.map((m) => m.modifier_id), qty: l.qty };
}

// The key. One is drawn for a cart the first time it is sent, and kept with
// what was sent. Sent again unchanged, a retry after a dropped connection,
// it goes with the same key and is the same order. Changed, it is another
// order and gets another key: the server refuses a key that comes back with
// something else in it.

export interface KeyRecord {
  readonly key: string;
  /** What the key was drawn for. */
  readonly body: string;
}

export function keyStorageKey(code: string): string {
  return `mez.order-key.${code}`;
}

export function keyFor(stored: KeyRecord | null, request: GuestOrderRequest, draw: () => string): KeyRecord {
  const body = JSON.stringify(request);
  return stored !== null && stored.body === body ? stored : { key: draw(), body };
}

export function parseKey(text: string | null): KeyRecord | null {
  const raw = jsonOf(text);
  if (!isRecord(raw) || typeof raw.key !== "string" || raw.key === "" || typeof raw.body !== "string") return null;
  return { key: raw.key, body: raw.body };
}

/** Thirty-two hex characters from the phone's own randomness. */
export function drawKey(): string {
  return Array.from(crypto.getRandomValues(new Uint8Array(16)), (b) => b.toString(16).padStart(2, "0")).join("");
}

// An order the phone placed. Each of the visit's is kept (visit-logic.ts),
// so a reload, or the phone coming back from a locked screen, still says
// what was ordered and how it stands.

export interface Placed {
  readonly key: string;
  readonly request: GuestOrderRequest;
  readonly round: GuestRoundResponse;
  /** When it was placed, by the phone's clock. */
  readonly at: number;
  /**
   * The venue held it until it was paid for (ADR-225). Kept once seen, so
   * an order that was paid first is not told it pays on leaving.
   */
  readonly paidFirst: boolean;
  /**
   * The order has been asked about at its own address since it was sent
   * (ADR-238), so what it says of the kitchen, or that it says nothing, is
   * the venue's answer and not a question still to ask.
   */
  readonly tracked: boolean;
  /**
   * Its dishes were put back in the cart (GST-37): an order turned down,
   * cancelled or lost is dealt with, and is not offered back a second time.
   */
  readonly back: boolean;
  /**
   * Its card was on screen while it needed seeing (GST-37): the strip over
   * the menu has said what it came to tell, and says it no more.
   */
  readonly seen: boolean;
}

type Marks = "paidFirst" | "tracked" | "back" | "seen";
type Before = Omit<Placed, "round" | Marks> & Partial<Pick<Placed, Marks>>;

/**
 * The order with the venue's newer answer in it. asked is true when the
 * answer came from the order's own address, which is the only one that
 * says how far the kitchen has come.
 */
export function withRound(placed: Before, round: GuestRoundResponse, asked = false): Placed {
  return {
    key: placed.key,
    request: placed.request,
    at: placed.at,
    round,
    paidFirst: placed.paidFirst === true || round.status === "unpaid",
    tracked: round.status === "sent" && (asked || placed.tracked === true),
    // The guest's own doing, which no answer from the venue undoes.
    back: placed.back === true,
    seen: placed.seen === true,
  };
}

/**
 * How long until an order is asked about again, or null when nothing more
 * is coming: it was declined or cancelled, or it was sent before orders
 * were tracked and the venue has said all it can.
 */
export function askAfterMs(placed: Placed | null): number | null {
  if (placed === null) return null;
  const { status, progress } = placed.round;
  if (status === "waiting" || status === "unpaid") return ASK_AGAIN_MS;
  if (status !== "sent") return null;
  // Not asked yet since it was sent: ask soon, to learn where it is.
  if (!placed.tracked) return ASK_AGAIN_MS;
  switch (progress) {
    case undefined:
    case "cancelled":
      return null;
    // Served, the kitchen has nothing more to say; its bill being paid is still to come.
    case "ready":
    case "served":
      return TRACK_READY_MS;
    default:
      return TRACK_MS;
  }
}

/**
 * A table's order whose bill was paid after it went (GST-18, ADR-511): the
 * table has paid, so nothing more is said of paying on leaving. An order
 * paid first was paid before it went, as every order to collect is
 * (ADR-248), so its bill being paid is no news: where guests pay first,
 * each order's bill is paid while it cooks.
 */
export function billSettled(placed: Pick<Placed, "round" | "paidFirst">): boolean {
  return placed.round.status === "sent" && placed.round.bill_paid === true && !placed.paidFirst;
}

/**
 * What a settled order says of its bill, after what the kitchen has done:
 * the bill it went onto, which once the table orders again is not the
 * table's bill now (GST-38).
 */
export const paidLine = "This order's bill is paid.";

/**
 * A settled order's words (GST-18): the kitchen's still, since a table that
 * paid early is still waiting for its food, with the bill said paid under
 * them and on the strip. A cancelled order is not on the bill.
 */
function settledWords(words: StatusWords, progress: GuestRoundProgress | undefined): StatusWords {
  if (progress === "cancelled") return words;
  // "It is on your table's bill" is what paid says now.
  const kitchen = progress === "accepted" ? "" : words.line;
  return { title: words.title, line: kitchen === "" ? paidLine : `${kitchen} ${paidLine}`, brief: `${words.brief} · Paid` };
}

/** What an unpaid order asks the guest to pay, as the server worked it out, or null. */
export function dueOf(round: GuestRoundResponse): Money | null {
  return round.status === "unpaid" && round.due !== undefined && round.due.minor > 0 ? round.due : null;
}

/** A pickup code as the venue gives one: three or four digits and capitals (ADR-249). */
const PICKUP_CODE = /^[0-9A-Z]{3,4}$/;

/**
 * The code an order to collect is called out by, once it is paid for and
 * sent, or null. Anything that is not the shape of one is not shown.
 */
export function pickupCodeOf(round: Pick<GuestRoundResponse, "pickup_code">): string | null {
  return round.pickup_code !== undefined && PICKUP_CODE.test(round.pickup_code) ? round.pickup_code : null;
}

/**
 * Whether asking about an order was answered "not found": the venue no
 * longer finds it under this code, and asking again will say the same. A
 * failure to reach the venue, or being told to wait, is not that.
 */
export function orderGone(error: unknown): boolean {
  return error instanceof ApiError && error.status === 404;
}

export function placedStorageKey(code: string): string {
  return `mez.placed.${code}`;
}

const statuses: readonly GuestRoundStatus[] = ["waiting", "sent", "declined", "unpaid"];
const steps: readonly GuestRoundProgress[] = ["accepted", "sent", "preparing", "ready", "served", "cancelled"];

/**
 * Reads a stored order. What is in storage is not trusted, and an order
 * from another day is not this sitting's: anything that is not one, or is
 * older than REMEMBER_MS, is nothing.
 */
export function parsePlaced(text: string | null, now: number): Placed | null {
  return placedOf(jsonOf(text), now);
}

/** parsePlaced for a value already read from JSON: one entry of the visit's list (visit-logic.ts). */
export function placedOf(raw: unknown, now: number): Placed | null {
  if (!isRecord(raw) || typeof raw.key !== "string" || typeof raw.at !== "number") return null;
  if (!Number.isFinite(raw.at) || now - raw.at > REMEMBER_MS || raw.at - now > REMEMBER_MS) return null;
  const { request, round } = raw;
  if (!isRecord(request) || !Array.isArray(request.lines)) return null;
  if (!isRecord(round) || typeof round.id !== "string" || !statuses.includes(round.status as GuestRoundStatus)) return null;
  if (!Array.isArray(round.lines) || !round.lines.every(isLine) || !isMoney(round.subtotal)) return null;
  if (round.due !== undefined && !isMoney(round.due)) return null;
  if (round.progress !== undefined && !steps.includes(round.progress as GuestRoundProgress)) return null;
  if (round.pickup_code !== undefined && (typeof round.pickup_code !== "string" || !PICKUP_CODE.test(round.pickup_code))) return null;
  return withRound(
    {
      key: raw.key,
      request: request as unknown as GuestOrderRequest,
      at: raw.at,
      paidFirst: raw.paidFirst === true,
      tracked: raw.tracked === true,
      back: raw.back === true,
      seen: raw.seen === true,
    },
    round as unknown as GuestRoundResponse,
  );
}

function isLine(value: unknown): boolean {
  return (
    isRecord(value) &&
    typeof value.name === "string" &&
    typeof value.qty === "number" &&
    Array.isArray(value.choices) &&
    value.choices.every((c) => typeof c === "string") &&
    isMoney(value.total)
  );
}

function isMoney(value: unknown): boolean {
  return isRecord(value) && Number.isSafeInteger(value.minor) && typeof value.currency === "string";
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

/** What storage held, as JSON, or null for nothing or for anything that is not JSON. */
export function jsonOf(text: string | null): unknown {
  if (!text) return null;
  try {
    return JSON.parse(text) as unknown;
  } catch {
    return null;
  }
}

// Words.

export interface StatusWords {
  readonly title: string;
  readonly line: string;
  /** One or two words for the strip over the menu. */
  readonly brief: string;
}

/**
 * What a sent order says of the kitchen (ADR-236). Each is something a
 * person in the kitchen did, read from the venue: never a guess at how long.
 * An order to collect is at no table: it is paid for, and fetched from the
 * counter.
 */
export function progressWords(progress: GuestRoundProgress, collect = false): StatusWords {
  switch (progress) {
    case "accepted":
      return { title: "Your order is accepted", line: collect ? "It is paid for." : "It is on your table's bill.", brief: "Accepted" };
    case "sent":
      return { title: "Your order is with the kitchen", line: "Nobody has started on it yet.", brief: "Sent to the kitchen" };
    case "preparing":
      return { title: "Your order is being made", line: "The kitchen has started on it.", brief: "Being made" };
    case "ready":
      return {
        title: "Your order is ready",
        line: collect ? "Collect it at the counter with your code." : "A member of staff will bring it to your table.",
        brief: "Ready",
      };
    // Every ticket of it taken from the pass (Phase 20 Task 47a, ADR-667). To collect, the pass
    // hands it to the counter, not to the guest: it is ready until the counter calls the code.
    case "served":
      return collect ? progressWords("ready", true) : { title: "Your order is at your table", line: "Enjoy it.", brief: "Served" };
    case "cancelled":
      return {
        title: "This order was cancelled",
        line: collect ? "Nothing in it is being made. Please ask at the counter." : "Nothing in it is being made. Please ask a member of staff.",
        brief: "Cancelled",
      };
  }
}

/** The tones an order takes: the kit's, less neutral and ink, which no order is. */
export type OrderTone = "warning" | "info" | "success" | "danger";

/**
 * The colour an order's state is drawn in, always beside its words
 * (tokens.md): mustard while it waits on someone (staff to accept it, the
 * guest to pay), blue while it is with the kitchen, green once it is ready or
 * done, red when it was turned down or cancelled, or its payment is stuck.
 */
export function orderTone(status: GuestRoundStatus, progress: GuestRoundProgress | undefined, stuck: boolean): OrderTone {
  if (stuck || status === "declined") return "danger";
  if (status === "waiting" || status === "unpaid") return "warning";
  switch (progress) {
    case "ready":
    case "served":
    case "accepted":
      return "success";
    case "cancelled":
      return "danger";
    default:
      return "info";
  }
}

/** The steps a sent order passes through, in order, for the row under its words. */
export const kitchenSteps: readonly { step: GuestRoundProgress; label: string }[] = [
  { step: "sent", label: "With the kitchen" },
  { step: "preparing", label: "Being made" },
  { step: "ready", label: "Ready" },
];

/**
 * How far along the row an order is: the index of its step, past the last
 * once served at a table (every step done, none current), or -1 when it is
 * on none. To collect, served is ready: it waits at the counter.
 */
export function stepIndex(progress: GuestRoundProgress | undefined, collect = false): number {
  if (progress === "served") return collect ? kitchenSteps.length - 1 : kitchenSteps.length;
  return kitchenSteps.findIndex((s) => s.step === progress);
}

/**
 * What a sent order is told under how it stands: ordering more, and when it
 * pays. To collect, what its code is for. Once its table's bill is paid
 * (GST-18), not that it pays on leaving: what this phone orders next starts
 * a new bill (ADR-372, ADR-513; ADR-511 had it that a paid bill takes none).
 */
export function sentNote(paidFirst: boolean, collect = false, billPaid = false): string {
  if (collect) return "Your code is called at the counter when your order is ready.";
  if (billPaid) return "You can order more from the menu at any time. It goes on a new bill.";
  return paidFirst ? "You can order more from the menu at any time." : "You can order more from the menu at any time. You pay when you are ready to leave.";
}

/** The words for an order as it stands: its status, once sent and tracked the kitchen's step, and once its table has paid, that (GST-18). */
export function orderWords(placed: Pick<Placed, "round" | "paidFirst">, venue: string, collect = false): StatusWords {
  const { status, progress } = placed.round;
  if (status !== "sent") return statusWords(status, venue, placed.paidFirst);
  const settled = !collect && billSettled(placed);
  const paid = placed.paidFirst || settled;
  // Sent, and nothing known of the kitchen: the note under the card says
  // the rest, so the card has no second line to repeat it.
  const kitchen = progress === undefined ? { ...statusWords(status, venue, paid), line: "" } : progressWords(progress, collect);
  const words = paid && progress === "sent" ? { ...kitchen, title: "Paid, and with the kitchen" } : kitchen;
  return settled ? settledWords(words, progress) : words;
}

export function statusWords(status: GuestRoundStatus, venue: string, paidFirst = false): StatusWords {
  switch (status) {
    case "waiting":
      return {
        title: `Waiting for ${venue} to accept your order`,
        line: "A member of staff will confirm it in a moment. Nothing is being made yet.",
        brief: "Waiting to be accepted",
      };
    case "sent":
      return {
        title: paidFirst ? "Paid, and with the kitchen" : "Your order is with the kitchen",
        line: paidFirst
          ? "You can order more from the menu at any time."
          : "You can order more from the menu at any time. You pay when you are ready to leave.",
        brief: "Sent to the kitchen",
      };
    case "unpaid":
      return {
        title: "Pay to send your order",
        line: "Nothing is sent to the kitchen until this order is paid for.",
        brief: "Waiting for payment",
      };
    case "declined":
      return {
        title: "This order was not accepted",
        line: "Nothing was sent to the kitchen. Please ask a member of staff.",
        brief: "Not accepted",
      };
  }
}

export interface Refusal {
  /** What to tell the guest. */
  readonly text: string;
  /** The venue could not be reached: the words go once it answers again (EG-8, ADR-668). */
  readonly unreachable?: boolean;
  /** The menu has moved: read it again, and the cart will follow it. */
  readonly readMenu: boolean;
}

/**
 * Why an order was not placed, in words a guest can act on. The server's
 * own message is used where it wrote one for a guest; a failure to reach it
 * is said here.
 */
export function refusalOf(error: unknown): Refusal {
  if (!(error instanceof ApiError)) return { text: "Something went wrong and your order was not placed. Try again, or order at the counter.", readMenu: false };
  if (isUnreachable(error)) {
    return { text: "Can't reach the venue, so your order was not placed. Check your connection and try again.", readMenu: false, unreachable: true };
  }
  if (error.status === 429) return { text: "Too many orders at once. Wait a moment and try again.", readMenu: false };
  switch (error.code) {
    case "dish_unavailable":
    case "choices_invalid":
    case "line_below_zero":
      return { text: error.message, readMenu: true };
    case "no_open_shift":
    case "table_not_ordering":
    case "requests_waiting":
    case "table_code_unknown":
    case "pickup_code_unknown":
    case "pickup_off":
    case "guest_session_required":
    // A note the kitchen cannot take (ADR-600): the phone checks it first, so this is a phone
    // behind the venue's rule, and the venue's words say which note and why.
    case "note_invalid":
      return { text: error.message, readMenu: false };
    case "idempotency_key_reused":
      return { text: "Your cart changed while the order was being placed. Check it and place the order again.", readMenu: false };
    default:
      return { text: "Something went wrong and your order was not placed. Try again, or order at the counter.", readMenu: false };
  }
}

/**
 * Whether an order was refused because the table takes none now: the venue
 * closed, or the table's bill being settled (GST-16, ADR-513). The table's
 * answer is read again, so the landing and the menu say so.
 */
export function closesOrdering(error: unknown): boolean {
  return error instanceof ApiError && (error.code === "no_open_shift" || error.code === "table_not_ordering");
}

/**
 * How long asking may fail before the screen says it cannot reach the venue
 * (GST-3, ADR-395): one ask failed and the next, a few seconds on, too
 * (ASK_AGAIN_MS). Twenty seconds, on a slow clock, made it about half a
 * minute (EG-8, ADR-668).
 */
export const UNREACHED_AFTER_MS = 8_000;

/** How long an order may wait to be accepted before the guest is told to ask (GST-3). */
export const ASK_STAFF_AFTER_MS = 5 * 60_000;

/**
 * What the order screen says of its own knowledge, or null when it has
 * nothing to add (GST-3, ADR-395): the venue has not been reached for twenty
 * seconds, so what it shows may be out of date. Said once, over every order:
 * it is the connection's, not one order's. A screen that kept saying
 * "Waiting" could not tell a slow venue from a lost connection.
 */
export function checkNote(failingSince: number | null, now: number, offline = false): string | null {
  // A phone that says it is offline cannot reach the venue: said at once (EG-8, ADR-668).
  if (offline || (failingSince !== null && now - failingSince >= UNREACHED_AFTER_MS)) {
    return "Can't reach the venue right now, so this may be out of date. Trying again.";
  }
  return null;
}

/**
 * An order the venue answered "not found" for (GST-3, GST-30): what the
 * phone last knew of it is no longer the venue's word, so it is not shown
 * ("Waiting to be accepted" for an order nobody can accept), and nothing
 * here can say whether it is coming.
 */
export const lostWords: StatusWords = {
  title: "The venue no longer has this order",
  line: "Please ask a member of staff whether it is coming.",
  brief: "Not found",
};

/** "Placed at 6:42 PM · 3 minutes ago", by the phone's clock (GST-3). */
export function placedText(at: number, now: number): string {
  const minutes = Math.max(0, Math.floor((now - at) / 60_000));
  const ago = minutes === 0 ? "just now" : minutes === 1 ? "1 minute ago" : `${minutes} minutes ago`;
  return `Placed at ${venueTime(new Date(at), null)} · ${ago}`;
}

/** After five minutes waiting to be accepted, the guest is told to ask; null before, and for any other status. */
export function waitingNudge(placed: Pick<Placed, "round" | "at">, now: number): string | null {
  if (placed.round.status !== "waiting" || now - placed.at < ASK_STAFF_AFTER_MS) return null;
  return "No answer yet? Please ask a member of staff: they may not have seen it.";
}
