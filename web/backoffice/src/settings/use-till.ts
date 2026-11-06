// How the till draws the menu (ADR-430): read once, and replaced by what the
// server answers a save with. A save moves the menu's version, so every open
// till redraws at once; the menu editor's read, which says whether the till
// shows photos (Phase 19 Task 18a1), is marked stale, since its notice is
// heard only while Menu is open.

import { useQuery, useQueryClient } from "@tanstack/react-query";
import type { TillSettingsRequest, TillSettingsResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { menuEditorKey } from "../menu/use-menu-editor";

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
        void queryClient.invalidateQueries({ queryKey: menuEditorKey });
        return next;
      }),
  };
}
