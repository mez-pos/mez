// The expo's board (Phase 19 Task 14b2b2, ADR-453): read again on any event in
// the venue (an expo listens to every station), a burst at once, on a resync,
// and every 20 seconds. Served and its Undo are use-serve.ts's, shared with a
// station's own pass (ADR-452, ADR-580).

import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef } from "react";
import type { ExpoBoardResponse, ExpoOrderResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { useRealtimeNotices } from "../../../shared/use-realtime";
import { stillToServe } from "./expo-logic";
import { useServe } from "./use-serve";

// Its own first key: a prep station coded "expo" has ["kitchen", "expo"] (boardKey).
export const expoKey = (station: string) => ["kitchen-expo", station] as const;

/** How long a burst of the venue's events waits to be one read: every station's, and the dishes the tills add. */
const settleMs = 600;

/** How often the board is read without being told to. */
const backstopMs = 20_000;

export interface ExpoBoardApi {
  data: ExpoBoardResponse | undefined;
  loading: boolean;
  error: unknown;
  /** The board as last read, at this moment: a kept tap is looked at against it as its turn comes (ADR-763). */
  latest: () => ExpoBoardResponse | undefined;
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
  // The venue's stream carries every station's events and the dishes the tills add, never their money (ADR-726):
  // a burst is one read, once it settles.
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

  // Served and its Undo, with a lost answer's key kept while its tickets are on the pass (use-serve.ts).
  const served = useServe(key, query.data, stillToServe);

  return {
    data: query.data,
    loading: query.isPending,
    error: query.error,
    latest: () => queryClient.getQueryData<ExpoBoardResponse>(key),
    serve: (o, seqs) => served.serve(o.order_id, seqs),
    unserve: (o, seqs) => served.unserve(o.order_id, seqs),
  };
}
