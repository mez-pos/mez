// The expo's board (Phase 19 Task 14b2b2, ADR-453): read again on any event in
// the venue (an expo listens to every station), a burst at once, on a resync,
// and every 20 seconds. A Served whose answer was lost goes out again under
// its key while its tickets are on the pass, so a tap through a wifi blip is
// one Served (ADR-452).

import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef } from "react";
import type { ExpoBoardResponse, ExpoOrderResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { useRealtimeNotices } from "../../../shared/use-realtime";
import { newKey } from "../register/ticket-key";
import { tenderFailure } from "../tender/tender-logic";
import { stillToServe } from "./expo-logic";

// Its own first key: a prep station coded "expo" has ["kitchen", "expo"] (boardKey).
export const expoKey = (station: string) => ["kitchen-expo", station] as const;

/** How long a burst of the venue's events waits to be one read: every station's, and the till's too. */
const settleMs = 600;

/** How often the board is read without being told to. */
const backstopMs = 20_000;

export interface ExpoBoardApi {
  data: ExpoBoardResponse | undefined;
  loading: boolean;
  error: unknown;
  /** Takes these tickets of the order from the pass to the table, and reads the board again. */
  serve: (o: ExpoOrderResponse, seqs: readonly number[]) => Promise<void>;
  /** Puts them back on the pass: a Served undone. */
  unserve: (o: ExpoOrderResponse, seqs: readonly number[]) => Promise<void>;
}

export function useExpoBoard(station: string): ExpoBoardApi {
  const store = useAuthStore();
  const queryClient = useQueryClient();
  const key = expoKey(station);
  const query = useQuery({
    queryKey: key,
    queryFn: ({ signal }) => store.api.get<ExpoBoardResponse>(`/api/v1/kitchen/${encodeURIComponent(station)}/expo`, { signal }),
    staleTime: Infinity,
    refetchInterval: backstopMs,
  });
  // The venue's stream carries every event, the till's too: a burst is one read, once it settles.
  const settle = useRef<ReturnType<typeof setTimeout> | null>(null);
  useEffect(() => () => clearTimeout(settle.current ?? undefined), []);
  useRealtimeNotices((notice) => {
    if (notice.kind !== "event" && notice.kind !== "resync") return;
    if (settle.current) return;
    settle.current = setTimeout(() => {
      settle.current = null;
      void queryClient.invalidateQueries({ queryKey: key });
    }, settleMs);
  });

  // A Served whose answer was lost goes out again under the same key, so a tap through a wifi blip is one
  // Served; but only while its tickets are still on the pass: once the board shows them gone it went
  // through, and a later Served of the same tickets is a new one (ADR-452).
  const lostKeys = useRef(new Map<string, { orderId: string; seqs: readonly number[]; key: string }>());
  useEffect(() => {
    for (const [slot, lost] of lostKeys.current) if (!stillToServe(query.data, lost.orderId, lost.seqs)) lostKeys.current.delete(slot);
  }, [query.data]);
  const post = (verb: "served" | "unserved", o: ExpoOrderResponse, seqs: readonly number[]) => {
    const slot = `${o.order_id}|${seqs.join(",")}`;
    // An Undo keeps no key: it is offered once, and a key kept would only be sent by a later, other Undo.
    const sent = (verb === "served" ? lostKeys.current.get(slot)?.key : undefined) ?? newKey();
    const reread = () => queryClient.invalidateQueries({ queryKey: key });
    return store.api
      .post(`/api/v1/kitchen/orders/${encodeURIComponent(o.order_id)}/${verb}`, { ticket_seqs: seqs }, { idempotencyKey: sent })
      .then(() => {
        if (verb === "served") lostKeys.current.delete(slot);
        // The answer is the order, not the board: read the board again, so the card moves now.
        return reread();
      })
      .catch((err: unknown) => {
        if (verb === "served" && tenderFailure(err) === "uncertain") lostKeys.current.set(slot, { orderId: o.order_id, seqs, key: sent });
        else if (verb === "served") lostKeys.current.delete(slot);
        // Refused, the card was out of date (another screen moved it): read it again now.
        void reread();
        throw err;
      });
  };

  return {
    data: query.data,
    loading: query.isPending,
    error: query.error,
    serve: (o, seqs) => post("served", o, seqs),
    unserve: (o, seqs) => post("unserved", o, seqs),
  };
}
