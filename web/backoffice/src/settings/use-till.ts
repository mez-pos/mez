// How the till draws the menu (ADR-430): read once, and replaced by what the
// server answers a save with. A save moves the menu's version, so every open
// till redraws at once.

import { useQuery, useQueryClient } from "@tanstack/react-query";
import type { TillSettingsRequest, TillSettingsResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";

const tillKey = ["settings", "till"] as const;

export interface TillApi {
  data: TillSettingsResponse | undefined;
  loading: boolean;
  error: unknown;
  refetch: () => void;
  save: (input: TillSettingsRequest) => Promise<TillSettingsResponse>;
}

export function useTill(): TillApi {
  const store = useAuthStore();
  const queryClient = useQueryClient();
  const query = useQuery({
    queryKey: tillKey,
    queryFn: ({ signal }) => store.api.get<TillSettingsResponse>("/api/v1/settings/till", { signal }),
    staleTime: Infinity,
  });
  return {
    data: query.data,
    loading: query.isPending,
    error: query.error,
    refetch: () => void query.refetch(),
    save: (input) =>
      store.api.put<TillSettingsResponse>("/api/v1/settings/till", input).then((next) => {
        queryClient.setQueryData(tillKey, next);
        return next;
      }),
  };
}
