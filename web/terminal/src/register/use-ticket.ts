// The register's tickets: the one in front, with the queue that sends its
// taps and the order as the server last described it, the others this till
// is working, and the venue's open-ticket list. The stream keeps all of it
// current (Task 5, ADR-074).

import { useQuery, useQueryClient, type QueryClient } from "@tanstack/react-query";
import { tenderFailure } from "../tender/tender-logic";
import { useCallback, useEffect, useLayoutEffect, useRef, useState, useSyncExternalStore } from "react";
import { ApiError, apiErrorOf } from "../../../shared/api";
import type {
  AddLine,
  AddNote,
  Buyer,
  CommandResponse,
  DiscountRequest,
  OpenOrder,
  OpenTicketsResponse,
  OrderResponse,
  Override,
  TenderRequest,
} from "../../../shared/api-types";
import { browserStorage } from "../../../shared/auth/storage";
import { useAuth, useAuthStore } from "../../../shared/auth/use-auth";
import { useToast } from "../../../shared/ui";
import { useRealtimeNotices } from "../../../shared/use-realtime";
import { pageQuiet } from "../shell/quiet";
import { holdsWork, TicketBook } from "./ticket-book";
import { carryOver, followedWords, followJoined } from "./follow-logic";
import { newKey, ticketMemory, ticketOnSignIn, type Holder, type Remembered } from "./ticket-key";
import { TicketQueue, type ModifyLine, type PendingLine } from "./ticket-queue";

/**
 * Whether the order in front has gone, so the till starts a counter ticket:
 * the server no longer has it, or it was closed. An order this till took the
 * payment for stays in front, closed or not, until Next order or until its
 * payment screen is left (ADR-383): the payment that settles a counter sale
 * closes it, and the paid panel, the change and the receipt must not vanish
 * with it.
 */
export function orderGone(
  read: { readonly missing: boolean; readonly status: OrderResponse["status"] | undefined; readonly joined?: boolean },
  orderId: string | null,
  paidHere: string | null,
): boolean {
  if (read.missing) return true;
  // An order that went onto another table's bill was never paid here: a payment tried on it and refused must not hold it in front.
  if (read.joined) return true;
  return read.status === "closed" && (orderId === null || orderId !== paidHere);
}

/** Every cached order, whichever id: the family orderQueryKey belongs to. */
export const orderFamilyKey = ["order"] as const;
export const orderQueryKey = (id: string) => ["order", id] as const;

/**
 * After a resync, what is cached is not a base the server's answer can be
 * held against: a restored backup has orders behind what this till saw,
 * and newer() would keep the till's copy over the truth for good. Every
 * cached order is forgotten: the ones on screen are read again and taken
 * as they come, the rest are read fresh when next looked at.
 */
export function resetOrders(queryClient: QueryClient): Promise<void> {
  return queryClient.resetQueries({ queryKey: orderFamilyKey });
}

/**
 * The newer of two copies of an order, by last_seq. The cache only moves
 * forward: a read that left before a command and lands after it must not
 * put the older order back (ADR-074).
 */
export function newer(cached: OrderResponse | undefined, incoming: OrderResponse): OrderResponse {
  return cached && cached.id === incoming.id && cached.last_seq > incoming.last_seq ? cached : incoming;
}

export const openTicketsKey = ["orders", "open"] as const;

/**
 * The keys kept for commands whose answer was lost, without those of one
 * order's commands under a path ("/buyer" is the set and the remove). Who a
 * bill is to is set, changed and set back: a key kept for "name Acme" whose
 * answer was lost would, after another buyer was named, make the next "name
 * Acme" a replay of the first, answered as done and changing nothing. So a
 * buyer command that lands lets the others' kept keys go.
 */
export function withoutLost(keys: ReadonlyMap<string, string>, orderId: string, path: string): Map<string, string> {
  const family = `${orderId}|${path}`;
  return new Map([...keys].filter(([slot]) => !slot.startsWith(family)));
}

export interface Ticket {
  order: OrderResponse | undefined;
  orderId: string | null;
  pending: readonly PendingLine[];
  loading: boolean;
  /** Why the order in front could not be read, or null. */
  error: unknown;
  /** Reads the order in front again. */
  refetch: () => void;
  /** Why the open tickets could not be read, or null. */
  openError: unknown;
  /** Reads the open tickets again. */
  refetchOpen: () => void;
  /** How the ticket in front opens, or opened: counter or table, covers. */
  opening: OpenOrder;
  /** Every unclosed ticket at the venue, oldest first; undefined until read. */
  open: OpenTicketsResponse | undefined;
  /** Rings a line up, with a kitchen note for it if one was written (ADR-153). */
  ringUp: (command: AddLine, note?: string) => void;
  retry: (key: string) => void;
  remove: (key: string) => void;
  startNew: (open: OpenOrder) => void;
  /** Seats a party: a ticket in front whose order opens now, at the table. */
  seat: (open: OpenOrder) => Promise<void>;
  switchTo: (orderId: string) => void;
  /**
   * The ticket another person left in front when this one signed in, which
   * the till did not take up (ET-11, ADR-573): theirs, open on the server,
   * to be named to whoever is here now. Null when there was none, or it was
   * this person's own.
   */
  left: Remembered | null;
  /** Parks the ticket in front and starts a counter ticket. */
  hold: () => Promise<void>;
  /** Brings a held ticket to the front and takes it off hold. */
  resume: (orderId: string) => Promise<void>;
  /** Rejects with the words to show when the server refuses. */
  modify: (lineId: number, change: ModifyLine) => Promise<void>;
  changeQty: (lineId: number, from: number, to: number) => Promise<void>;
  /**
   * The same dish tapped again (ET-5, ADR-574): its line raised by qty, in
   * turn behind what is on its way, from the quantity the line has then, so
   * taps quicker than the server each count once. Rejects with the till's
   * words.
   */
  ringAgain: (lineId: number, qty: number) => Promise<void>;
  addNote: (note: AddNote) => Promise<void>;
  /** Names who the bill is to, or replaces who it named (ADR-633): refused once the bill is invoiced. */
  setBuyer: (buyer: Buyer) => Promise<void>;
  /** Takes the buyer off the bill. */
  clearBuyer: () => Promise<void>;
  /** Sends what is waiting to its stations, firing the first course if none has gone (ADR-089). */
  send: () => Promise<void>;
  /** Prints the bill before payment on the receipt printer: another copy each time (ADR-434). */
  printBill: () => Promise<void>;
  /** Fires a course: its lines go to their stations. */
  fire: (course: number) => Promise<void>;
  /** Rung up by mistake, nothing done yet: no manager (ADR-073). */
  removeLine: (lineId: number) => Promise<void>;
  /** The approval is a manager's; the server checks their PIN and permission. */
  voidLine: (lineId: number, reasonCode: string, approval: Override) => Promise<void>;
  compLine: (lineId: number, reasonCode: string, approval: Override) => Promise<void>;
  discount: (request: DiscountRequest) => Promise<void>;
  /** Takes a discount off again, with a manager's approval (ADR-373). */
  removeDiscount: (seq: number, reason: string, approval: Override) => Promise<void>;
  /**
   * Takes a payment. The key is the caller's, kept across retries of the
   * same tender, so a lost answer cannot charge twice (terminal-tender.md).
   */
  tender: (payment: TenderRequest, key: string) => Promise<void>;
  /**
   * Reads the order again from the server, past the cache: after a payment
   * whose answer was lost, to see whether it was recorded. Rejects when the
   * server cannot be reached.
   */
  reread: () => Promise<OrderResponse>;
  /** Issues the invoice for a bill paid before invoices came with the payment. */
  issueInvoice: () => Promise<void>;
  /**
   * Next order: closes the ticket, unless the payment that settled it closed
   * it already (ADR-383); the register then starts a counter ticket. `send`
   * sends first what waits for a course nobody fired, which a table's close
   * is otherwise refused over (TILL-52, ADR-533).
   */
  close: (send?: boolean) => Promise<void>;
  /**
   * Lets the order this till just paid go, once its payment screen is left
   * by another way than Next order: closed, the register moves on from it.
   */
  release: () => void;
  /** Logs a copy of an invoice, with a manager's approval; no new number. */
  reprint: (invoiceSeq: number, reason: string, approval: Override) => Promise<void>;
  /** Prints an invoice's original receipt when the venue prints only on asking (Phase 19 Task 9b, ADR-438). Once. */
  printReceipt: (invoiceSeq: number) => Promise<void>;
}

const counterSale: OpenOrder = { channel: "counter", covers: 0 };

export function useTicket(): Ticket {
  const store = useAuthStore();
  const auth = useAuth();
  const queryClient = useQueryClient();
  const toast = useToast();
  // Who is signed in, for the ticket's memory: whose ticket it is decides
  // whether the next person to sign in has it in front (ADR-573).
  const me: Holder | null = auth.kind === "signed_in" ? { id: auth.staff.id, name: auth.staff.name } : null;
  // The book is made once; what it says when a note is lost follows the render.
  const noteLost = useRef<(name: string, why: string) => void>(() => undefined);
  useLayoutEffect(() => {
    noteLost.current = (name, why) => toast(`${name} is on the order, but its note is not. ${why}`, { tone: "warning" });
  });

  // Read once, as the till opens for the person signing in: theirs back, or a blank ticket and the one left named.
  const [start] = useState(() => ticketOnSignIn(ticketMemory(browserStorage("session")).read(), me?.id ?? null));
  const [book] = useState(() => {
    const memory = ticketMemory(browserStorage("session"));
    const url = (id: string, suffix = "") => `/api/v1/orders/${encodeURIComponent(id)}${suffix}`;
    return new TicketBook({
      makeQueue: (ticket) =>
        new TicketQueue({
          ...ticket,
          commands: {
            openOrder: (open, key) => store.api.post<CommandResponse>("/api/v1/orders", open, { idempotencyKey: key }),
            addLine: (id, command, key) => store.api.post<CommandResponse>(url(id, "/lines"), command, { idempotencyKey: key }),
            modifyLine: (id, lineId, change, key) => store.api.post<CommandResponse>(url(id, `/lines/${lineId}/modifiers`), change, { idempotencyKey: key }),
            addNote: (id, note, key) => store.api.post<CommandResponse>(url(id, "/notes"), note, { idempotencyKey: key }),
          },
          onNoteLost: (name, why) => noteLost.current(name, why),
          newKey: () => newKey(),
          onOrder: (order) => {
            queryClient.setQueryData<OrderResponse>(orderQueryKey(order.id), (cached) => newer(cached, order));
            void queryClient.invalidateQueries({ queryKey: openTicketsKey });
          },
        }),
      remember: (id) => memory.write(id, me),
      initialOrderId: start.front,
    });
  });
  // The tablet app updates only at a quiet moment (ADR-422): never over an
  // order in front, nor a line on its way.
  useEffect(() => pageQuiet.hold(() => holdsWork(book.current())), [book]);
  const { current: queue } = useSyncExternalStore(book.subscribe, book.current);
  const state = useSyncExternalStore(queue.subscribe, queue.current);
  const orderId = state.orderId;

  const order = useQuery({
    queryKey: orderQueryKey(orderId ?? ""),
    queryFn: async ({ signal }) => {
      const read = await store.api.get<OrderResponse>(`/api/v1/orders/${encodeURIComponent(orderId ?? "")}`, { signal });
      return newer(queryClient.getQueryData<OrderResponse>(orderQueryKey(read.id)), read);
    },
    enabled: orderId !== null,
    // Fresh until a command answers or the stream says it moved, while a
    // screen is listening; one coming back (from the lock screen, from
    // Tables) reads again, since the stream was heard by nobody meanwhile.
    staleTime: Infinity,
    refetchOnMount: "always",
  });

  const open = useQuery({
    queryKey: openTicketsKey,
    queryFn: ({ signal }) => store.api.get<OpenTicketsResponse>("/api/v1/orders", { signal }),
    staleTime: Infinity,
    refetchOnMount: "always",
  });

  // The order this till took a payment for, kept in front once it closes
  // until the cashier moves on (orderGone).
  const [paidHere, setPaidHere] = useState<string | null>(null);
  const release = useCallback(() => setPaidHere(null), []);

  // A remembered order the server no longer has (a fresh database, another
  // venue), or one closed elsewhere: start again rather than add to it. One
  // that went onto another table's bill is closed too, and is not done with:
  // the screen turns to that bill, and says so (ADR-644, 13; follow-logic).
  const missing = order.error instanceof ApiError && order.error.status === 404;
  const gone = orderGone({ missing, status: order.data?.status, joined: order.data?.joined_into !== undefined }, orderId, paidHere);
  const followed = gone ? followJoined(order.data) : null;
  const followTo = followed?.to ?? null;
  const followWords = followed?.words ?? null;
  useEffect(() => {
    if (!gone) return;
    if (followTo === null) {
      book.startNew(counterSale);
      return;
    }
    // Dishes rung up on the order that went and not yet taken go with the
    // party: once its queue has settled, each refused one is rung up on the
    // bill, and the screen says what it did (carryOver).
    const went = queue;
    const bill = book.switchTo(followTo);
    void went.settled().then(() => {
      const { again, unsure } = carryOver(went.current().pending);
      for (const line of again) {
        bill.ringUp(line.command, line.note?.text ?? "");
        went.remove(line.key);
      }
      if (followWords) toast(followedWords(followWords, again.length, unsure), { tone: "warning" });
    });
    // `queue` is the order that went only on the render that finds it gone; after the switch it is the bill's.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [gone, followTo, followWords, book, toast]);

  // A dish the server refused is a reason to read the order again: with the
  // stream down it is the only word that the order is over, or has joined a
  // bill (lines go by the queue, not by post, which reads again itself).
  const refusedLines = state.pending.filter((p) => p.status === "failed" && !p.uncertain).length;
  useEffect(() => {
    if (refusedLines > 0 && orderId) void queryClient.invalidateQueries({ queryKey: orderQueryKey(orderId) });
  }, [refusedLines, orderId, queryClient]);

  useRealtimeNotices((notice) => {
    if (notice.kind === "menu" || notice.kind === "print" || notice.kind === "floor") return;
    // Any order's event can change the list: a new ticket on another till.
    void queryClient.invalidateQueries({ queryKey: openTicketsKey });
    if (notice.kind === "resync") {
      void resetOrders(queryClient);
      return;
    }
    // A moved bill or a kitchen update may belong to a background tab.
    // Mark it stale now so switching back refreshes even with infinite staleTime.
    if (notice.message.order_id) void queryClient.invalidateQueries({ queryKey: orderQueryKey(notice.message.order_id) });
  });

  // A command whose answer was lost (no reach, a timeout, a relay's 502)
  // may have been applied. The next identical command, the same suffix and
  // body on the same order, goes out under the same key, so it is a replay
  // and never a second command; a refusal or a success lets the key go.
  const lostKeys = useRef(new Map<string, string>());
  const post = async (suffix: string, body: unknown, on = queue, key?: string): Promise<void> => {
    const slot = `${orderId ?? ""}|${suffix}|${JSON.stringify(body ?? null)}`;
    const sent = key ?? lostKeys.current.get(slot) ?? newKey();
    try {
      await on.run((id, k) => store.api.post<CommandResponse>(`/api/v1/orders/${encodeURIComponent(id)}${suffix}`, body, { idempotencyKey: k }), sent);
      lostKeys.current.delete(slot);
    } catch (err) {
      // Refused because the order went onto another table's bill while this
      // screen held it: read it again, and the read says where (followJoined).
      const refusedOn = on.current().orderId;
      if (apiErrorOf(err)?.code === "order_joined" && refusedOn) void queryClient.invalidateQueries({ queryKey: orderQueryKey(refusedOn) });
      if (tenderFailure(err) === "uncertain") lostKeys.current.set(slot, sent);
      else lostKeys.current.delete(slot);
      throw err;
    }
  };

  // A buyer command landed: no kept key of another may replay over it (withoutLost).
  const buyerLanded = () => {
    lostKeys.current = withoutLost(lostKeys.current, orderId ?? "", "/buyer");
  };

  return {
    order: orderId ? order.data : undefined,
    orderId,
    pending: state.pending,
    loading: orderId !== null && order.isPending,
    error: orderId !== null ? order.error : null,
    refetch: () => void order.refetch(),
    opening: queue.opening,
    open: open.data,
    openError: open.error,
    refetchOpen: () => void open.refetch(),
    ringUp: (command, note) => queue.ringUp(command, note),
    retry: (key) => queue.retry(key),
    remove: (key) => queue.remove(key),
    startNew: (opening) => book.startNew(opening),
    seat: (opening) => book.seat(opening).then(() => undefined),
    switchTo: (id) => void book.switchTo(id),
    left: start.left,
    hold: async () => {
      await post("/hold", undefined);
      book.startNew(counterSale);
    },
    resume: (id) => post("/resume", undefined, book.switchTo(id)),
    modify: (lineId, change) => queue.modify(lineId, change),
    changeQty: (lineId, from, to) => post(`/lines/${lineId}/qty`, { from, to }),
    ringAgain: (lineId, qty) =>
      queue.run((id, key) => {
        // Read as its turn comes: a tap before it has raised the line already.
        const now = queryClient.getQueryData<OrderResponse>(orderQueryKey(id))?.lines.find((l) => l.id === lineId);
        if (!now) throw new Error("That line isn't on this order.");
        return store.api.post<CommandResponse>(
          `/api/v1/orders/${encodeURIComponent(id)}/lines/${lineId}/qty`,
          { from: now.qty, to: now.qty + qty },
          { idempotencyKey: key },
        );
      }),
    addNote: (note) => post("/notes", note),
    setBuyer: (buyer) => post("/buyer", buyer).then(buyerLanded),
    clearBuyer: () => post("/buyer/remove", undefined).then(buyerLanded),
    send: () => post("/send", undefined),
    printBill: () => post("/bill", undefined),
    fire: (course) => post(`/courses/${course}/fire`, undefined),
    removeLine: (lineId) => post(`/lines/${lineId}/remove`, undefined),
    voidLine: (lineId, reasonCode, approval) => post(`/lines/${lineId}/void`, { ...approval, reason_code: reasonCode }),
    compLine: (lineId, reasonCode, approval) => post(`/lines/${lineId}/comp`, { ...approval, reason_code: reasonCode }),
    discount: (request) => post("/discounts", request),
    removeDiscount: (seq, reason, approval) => post(`/discounts/${seq}/remove`, { ...approval, reason }),
    tender: (payment, key) => {
      if (orderId) setPaidHere(orderId);
      return post("/payments", payment, queue, key);
    },
    reread: async () => {
      const read = await order.refetch({ throwOnError: true });
      if (!read.data) throw new Error("There is no order to read.");
      return read.data;
    },
    issueInvoice: () => post("/invoice", undefined),
    close: async (send = false) => {
      // A counter sale its payment closed is done: Next order only lets it go.
      if (order.data?.status !== "closed") await post("/close", send ? { send_waiting: true } : undefined);
      release();
    },
    release,
    reprint: (invoiceSeq, reason, approval) => post(`/invoices/${invoiceSeq}/reprint`, { ...approval, reason }),
    printReceipt: (invoiceSeq) => post(`/invoices/${invoiceSeq}/receipt`, undefined),
  };
}
