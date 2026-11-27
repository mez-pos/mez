// The venue's restores (Phase 20 Task 42a2b, ADR-690), for whoever may
// change the settings: the dashboard's Needs attention and the notice on Tax
// and numbering read them under one key, so marking one read on either
// clears both. A restore happens only while mez is stopped, so a read when
// a screen opens is enough: nothing here changes under a running page.

import { useQuery, useQueryClient } from "@tanstack/react-query";
import type { RestoresResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { restoresKey } from "../query-keys";

export function useRestores(enabled: boolean) {
  const store = useAuthStore();
  return useQuery({
    queryKey: restoresKey,
    queryFn: ({ signal }) => store.api.get<RestoresResponse>("/api/v1/restores", { signal }),
    enabled,
  });
}

/** Marks one restore read: the answer, the list as it now stands, replaces the read. */
export function useMarkRestoreRead(): (id: number) => Promise<void> {
  const store = useAuthStore();
  const queryClient = useQueryClient();
  return (id) =>
    store.api.post<RestoresResponse>(`/api/v1/restores/${id}/read`).then((next) => {
      queryClient.setQueryData(restoresKey, next);
    });
}
