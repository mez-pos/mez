// What the dashboard reads. Each read is for whoever may make it, and is
// asked again every minute: the dashboard is left open on a laptop in the
// office, and nothing here is worth a live stream of its own.

import { useQuery } from "@tanstack/react-query";
import type { TodayReport } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";

const everyMinute = 60_000;

/**
 * Today so far beside the same weekday last week at the same time of day
 * (Phase 19 Task 17b, ADR-471). The server decides the day and the moment,
 * so the figures turn over with its trading day, not this laptop's clock.
 */
export function useToday(enabled: boolean) {
  const store = useAuthStore();
  return useQuery({
    queryKey: ["dashboard", "today"],
    queryFn: ({ signal }) => store.api.get<TodayReport>("/api/v1/reports/today", { signal }),
    enabled,
    refetchInterval: everyMinute,
  });
}
