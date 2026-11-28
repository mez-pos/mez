// The order at the table picked on the tables screen (D05). It is read beside
// the order in front, not in place of it: looking at a table must not take the
// cashier's own order out of their hands. Both read the same cache, by order id,
// and the cache only moves forward (ADR-074).

import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef } from "react";
import type { AddNote, Buyer, ChangeCovers, CommandResponse, OrderResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { useRealtimeNotices } from "../../../shared/use-realtime";
import { failureOf } from "../register/order-messages";
import { newKey } from "../register/ticket-key";
import { newer, openTicketsKey, orderQueryKey, resetOrders } from "../register/use-ticket";
import { liveFloorKey } from "./use-live-floor";

export interface TableOrder {
  order: OrderResponse | undefined;
  loading: boolean;
  error: unknown;
  refetch: () => void;
  /** Sends what is waiting to its stations (ADR-089). Rejects with the words to show. */
  send: () => Promise<void>;
  /** Fires a course held back. Rejects with the words to show. */
  fire: (course: number) => Promise<void>;
  /** Writes a note on the order. Rejects with the words to show. */
  addNote: (note: AddNote) => Promise<void>;
  /** Prints the bill before payment (ADR-434). Rejects with the words to show. */
  printBill: () => Promise<void>;
  /** Names who the bill is to, or replaces who it named (ADR-633). Rejects as the rest, the server's refusal its cause. */
  setBuyer: (buyer: Buyer) => Promise<void>;
  /** Takes the buyer off the bill. */
  clearBuyer: () => Promise<void>;
  /** Counts the order's guests again (ADR-644): from the count the screen saw. Rejects as the rest. */
  changeCovers: (change: ChangeCovers) => Promise<void>;
}

/**
 * `onPass` is the table's food on the pass as the live floor last read it
 * (`passMark`). When it changes for the same order, the order is read again:
 * the floor is read on an event at any table and this order only on its own,
 * so without it a dish the boards let go would leave the pass card while its
 * lines still said Ready (Phase 20 Task 53).
 */
export function useTableOrder(orderId: string, onPass = ""): TableOrder {
  const store = useAuthStore();
  const queryClient = useQueryClient();
  const seen = useRef({ orderId, onPass });
  useEffect(() => {
    const was = seen.current;
    seen.current = { orderId, onPass };
    // Another order picked is read as it mounts; only the same order's pass moving is read again here.
    if (was.orderId === orderId && was.onPass !== onPass) void queryClient.invalidateQueries({ queryKey: orderQueryKey(orderId) });
  }, [orderId, onPass, queryClient]);
  const url = (suffix = "") => `/api/v1/orders/${encodeURIComponent(orderId)}${suffix}`;

  const query = useQuery({
    queryKey: orderQueryKey(orderId),
    queryFn: async ({ signal }) => {
      const read = await store.api.get<OrderResponse>(url(), { signal });
      return newer(queryClient.getQueryData<OrderResponse>(orderQueryKey(read.id)), read);
    },
    // Fresh until a command answers or the stream says it moved, while this
    // table is picked. Nobody listens for it once another is, so it is read
    // again each time it is picked: another till may have added to it since.
    staleTime: Infinity,
    refetchOnMount: "always",
  });

  useRealtimeNotices((notice) => {
    if (notice.kind === "menu" || notice.kind === "print" || notice.kind === "floor") return;
    if (notice.kind === "resync") void resetOrders(queryClient);
    else if (notice.message.order_id === orderId) void queryClient.invalidateQueries({ queryKey: orderQueryKey(orderId) });
  });

  const post = async (suffix: string, body?: unknown): Promise<void> => {
    try {
      const res = await store.api.post<CommandResponse>(url(suffix), body, { idempotencyKey: newKey() });
      queryClient.setQueryData<OrderResponse>(orderQueryKey(res.order.id), (cached) => newer(cached, res.order));
      void queryClient.invalidateQueries({ queryKey: openTicketsKey });
      void queryClient.invalidateQueries({ queryKey: liveFloorKey });
    } catch (err) {
      throw new Error(failureOf(err), { cause: err });
    }
  };

  return {
    order: query.data,
    loading: query.isPending,
    error: query.error,
    refetch: () => void query.refetch(),
    send: () => post("/send"),
    fire: (course) => post(`/courses/${course}/fire`),
    addNote: (note) => post("/notes", note),
    printBill: () => post("/bill"),
    // A new key each time, as every command here: no kept key can replay an earlier buyer (use-ticket's withoutLost).
    setBuyer: (buyer) => post("/buyer", buyer),
    clearBuyer: () => post("/buyer/remove"),
    changeCovers: (change) => post("/covers", change),
  };
}
