// A station's board (kitchen-display.md). Read again on any event at the
// station (the stream is subscribed to it alone; a move or a note of an order
// it holds tickets of reaches it too, EC-17, ADR-589), on a resync, and every
// 20 seconds, for a nudge missed.
// Where no expo serves, its pass serves its own tickets (EK-1, ADR-580).

import { useQuery, useQueryClient } from "@tanstack/react-query";
import type { KitchenBoardResponse, KitchenTicketResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { replaceQuery } from "../../../shared/query";
import { useRealtimeNotices } from "../../../shared/use-realtime";
import { useRef } from "react";
import { newKey } from "../register/ticket-key";
import { tenderFailure } from "../tender/tender-logic";
import { stillOnPass } from "./kitchen-logic";
import { useServe } from "./use-serve";

export const boardKey = (station: string) => ["kitchen", station] as const;

/** How often the board is read without being told to. */
const backstopMs = 20_000;

export interface KitchenBoardApi {
  data: KitchenBoardResponse | undefined;
  loading: boolean;
  error: unknown;
  refetch: () => void;
  /** The board as last read, at this moment: a kept tap is looked at against it as its turn comes (ADR-763). */
  latest: () => KitchenBoardResponse | undefined;
  /** A cook has picked it up: in progress (ADR-175). */
  start: (t: KitchenTicketResponse) => Promise<void>;
  bump: (t: KitchenTicketResponse) => Promise<void>;
  /** Back from the pass to be made again: new, its dishes to make (EK-9, ADR-597). */
  recall: (t: KitchenTicketResponse) => Promise<void>;
  /** A Ready undone in its first seconds: back in the kitchen as it was, its dishes as they were (ADR-597). */
  unready: (t: KitchenTicketResponse) => Promise<void>;
  /** Every dish voided: off the board, never onto the pass (KDS-43, ADR-533). */
  clear: (t: KitchenTicketResponse) => Promise<void>;
  /**
   * One dish on a ticket done, or not after all (ADR-449). Answers with the board as it stands: at a station
   * that readies with the last dish, that dish's tap has put the ticket on the pass (ADR-451).
   */
  markLine: (t: KitchenTicketResponse, lineId: number, done: boolean, unit: number) => Promise<KitchenBoardResponse>;
  /** Off the pass to the table, where no expo serves (EK-1, ADR-580), and the board read again. */
  serve: (t: KitchenTicketResponse) => Promise<void>;
  /** A Served undone: back on the pass. */
  unserve: (t: KitchenTicketResponse) => Promise<void>;
}

export function useKitchenBoard(station: string): KitchenBoardApi {
  const store = useAuthStore();
  const queryClient = useQueryClient();
  const key = boardKey(station);
  const query = useQuery({
    queryKey: key,
    queryFn: ({ signal }) => store.api.get<KitchenBoardResponse>(`/api/v1/kitchen/${encodeURIComponent(station)}/tickets`, { signal }),
    staleTime: Infinity,
    refetchInterval: backstopMs,
  });
  useRealtimeNotices((notice) => {
    if (notice.kind === "event" || notice.kind === "resync") void queryClient.invalidateQueries({ queryKey: key });
  });

  // A move whose answer was lost goes out again under the same key on the
  // next tap, so a bump tapped twice through a wifi blip is one bump.
  const lostKeys = useRef(new Map<string, string>());
  const post = (slot: string, path: string) => {
    const sent = lostKeys.current.get(slot) ?? newKey();
    return store.api
      .post<KitchenBoardResponse>(path, undefined, {
        idempotencyKey: sent,
      })
      .then((next) => {
        lostKeys.current.delete(slot);
        // The answer is the board as it stands; a backstop read still in
        // flight is older, and is dropped rather than put back over it.
        return replaceQuery(queryClient, key, next).then(() => next);
      })
      .catch((err: unknown) => {
        if (tenderFailure(err) === "uncertain") lostKeys.current.set(slot, sent);
        else lostKeys.current.delete(slot);
        throw err;
      });
  };
  const ticketPath = (t: KitchenTicketResponse) => `/api/v1/kitchen/orders/${encodeURIComponent(t.order_id)}/tickets/${t.ticket_seq}`;
  const move = (verb: "start" | "bump" | "recall" | "unready" | "clear") => (t: KitchenTicketResponse) =>
    post(`${verb}|${t.order_id}|${t.ticket_seq}`, `${ticketPath(t)}/${verb}`).then(() => undefined);
  // One dish on a ticket done, or not after all (ADR-449): its own key, so a tap and its undo are two.
  const markLine = (t: KitchenTicketResponse, lineId: number, done: boolean, unit: number) => {
    const verb = done ? "done" : "undone";
    return post(`${verb}|${t.order_id}|${t.ticket_seq}|${lineId}|${unit}`, `${ticketPath(t)}/lines/${lineId}/${verb}?unit=${unit}`);
  };

  // Served and its Undo are the expo's (use-serve.ts), for this station's one ticket: Served answers with the order.
  const served = useServe(key, query.data, stillOnPass);

  return {
    data: query.data,
    loading: query.isPending,
    error: query.error,
    refetch: () => void query.refetch(),
    latest: () => queryClient.getQueryData<KitchenBoardResponse>(key),
    start: move("start"),
    bump: move("bump"),
    recall: move("recall"),
    unready: move("unready"),
    // A ticket whose every dish was voided: off the board, never onto the pass (KDS-43, ADR-533).
    clear: move("clear"),
    markLine,
    serve: (t) => served.serve(t.order_id, [t.ticket_seq]),
    unserve: (t) => served.unserve(t.order_id, [t.ticket_seq]),
  };
}
