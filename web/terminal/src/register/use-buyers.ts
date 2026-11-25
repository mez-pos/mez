// The buyers the till remembers, read for "Bill to" (Phase 20 Task 36f2,
// ADR-642, ADR-643): who starts with what is typed, asked after the typing
// pauses, and the forgetting of one by someone who keeps the venue's
// settings. The sheet works with none of it: offline, refused or slow, it is
// the sheet it was, with no list.

import { keepPreviousData, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
import type { Buyer, BuyersResponse, ForgetBuyerResponse } from "../../../shared/api-types";
import { useAuth, useAuthStore } from "../../../shared/auth/use-auth";

const buyersKey = ["buyers"] as const;

/** How long the typing must pause before the till asks: a key a moment, not a request a key. */
const PAUSE_MS = 250;

/** A value once it has stood still for ms. */
function useSettled<T>(value: T, ms: number): T {
  const [settled, setSettled] = useState(value);
  useEffect(() => {
    const timer = setTimeout(() => setSettled(value), ms);
    return () => clearTimeout(timer);
  }, [value, ms]);
  return settled;
}

export interface BuyerOffers {
  /** Who the server answered for what was typed; nobody while nothing is asked, and nobody if it could not be asked. */
  readonly offers: readonly Buyer[];
  /** Whether the person signed in may forget a buyer (settings.edit): the control is drawn for them alone. */
  readonly mayForget: boolean;
  /** Forgets a buyer by their number: resolved once the server has, the row gone from the list at once. Rejects as the API client does. */
  readonly forget: (registration: string) => Promise<void>;
}

/**
 * The offers for query (offerQuery's answer: the typed text, or null to ask
 * nothing). The last answer stays while the next comes, so the list does
 * not blink away between keys; it is dropped at once when nothing is asked.
 */
export function useBuyerOffers(query: string | null): BuyerOffers {
  const store = useAuthStore();
  const auth = useAuth();
  const queryClient = useQueryClient();
  const settled = useSettled(query, PAUSE_MS);
  const asked = query === null ? null : settled;
  const found = useQuery({
    queryKey: [...buyersKey, asked ?? ""],
    queryFn: ({ signal }) => store.api.get<BuyersResponse>(`/api/v1/buyers?q=${encodeURIComponent(asked ?? "")}`, { signal }),
    enabled: asked !== null,
    staleTime: 30_000,
    // Who a venue has sold to is not kept past the sheet: the till is one screen for many people.
    gcTime: 0,
    // The last answer while the next comes, so the list does not blink between keys. The sheet
    // holds it to what is typed now (offersShown), so an older answer never stands under other text.
    placeholderData: keepPreviousData,
    // A list that is only a help is not worth a retry storm on a bad line.
    retry: false,
  });
  return {
    offers: asked === null || found.isError ? [] : (found.data?.buyers ?? []),
    mayForget: auth.kind === "signed_in" && auth.permissions.includes("settings.edit"),
    forget: async (registration) => {
      await store.api.post<ForgetBuyerResponse>("/api/v1/buyers/forget", { registration });
      // Gone from what is in hand at once. What is typed is asked for again behind it, and
      // nothing waits on that answer: the sheet is not held busy by a slow line.
      queryClient.setQueriesData<BuyersResponse>(
        { queryKey: buyersKey },
        (held) => held && { ...held, buyers: held.buyers.filter((b) => b.registration !== registration) },
      );
      void queryClient.invalidateQueries({ queryKey: buyersKey });
    },
  };
}
