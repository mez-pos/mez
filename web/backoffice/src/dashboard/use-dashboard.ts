// What the dashboard reads. Each read is for whoever may make it, and is
// asked again every minute: the dashboard is left open on a laptop in the
// office, and nothing here is worth a live stream of its own. A read that
// another screen makes too keeps that screen's key, so the two agree.

import { useQuery, useQueryClient } from "@tanstack/react-query";
import type {
  BackupResponse,
  BackupRiskResponse,
  DayOrdersResponse,
  MenuEditor,
  PrintersResponse,
  TodayReport,
  WaitingResponse,
} from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { useRealtimeNotices } from "../../../shared/use-realtime";
import { menuEditorKey } from "../query-keys";
import { printersKey } from "../printers/use-printers";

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

/**
 * The printers and each one's last job (`settings.edit`), for Needs
 * attention and the sidebar's count. A job's result is heard at once on the
 * stream; the minute's read is for a stream that dropped.
 */
export function usePrinterList(enabled: boolean) {
  const store = useAuthStore();
  const queryClient = useQueryClient();
  useRealtimeNotices((notice) => {
    if (enabled && (notice.kind === "print" || notice.kind === "resync")) void queryClient.invalidateQueries({ queryKey: printersKey });
  });
  return useQuery({
    queryKey: printersKey,
    queryFn: ({ signal }) => store.api.get<PrintersResponse>("/api/v1/printers", { signal }),
    enabled,
    refetchInterval: everyMinute,
  });
}

/**
 * The menu as the Menu screen reads it (`menu.edit`), for the dishes sold
 * out. A mark set or cleared changes the menu's version, heard on the
 * stream; one that runs out at the day's turn is read against the clock.
 */
export function useMenuMarks(enabled: boolean) {
  const store = useAuthStore();
  const queryClient = useQueryClient();
  useRealtimeNotices((notice) => {
    if (enabled && (notice.kind === "menu" || notice.kind === "resync")) void queryClient.invalidateQueries({ queryKey: menuEditorKey });
  });
  return useQuery({
    queryKey: menuEditorKey,
    queryFn: ({ signal }) => store.api.get<MenuEditor>("/api/v1/menu/editor", { signal }),
    enabled,
    staleTime: Infinity,
  });
}

/** The backup's state (`settings.edit`), under the key Settings reads, so a change made there is seen here at once. */
export function useBackupStatus(enabled: boolean) {
  const store = useAuthStore();
  return useQuery({
    queryKey: ["settings", "backup"],
    queryFn: ({ signal }) => store.api.get<BackupResponse>("/api/v1/settings/backup", { signal }),
    enabled,
    refetchInterval: everyMinute,
  });
}

/** Whether the backup is off or failing: the only times what it does not hold is counted, or said. */
export function backupNotWell(b: Pick<BackupResponse, "status"> | undefined): boolean {
  return b?.status.state === "off" || b?.status.state === "failing";
}

/**
 * What no backup holds (`GET /api/v1/backup/risk`, ADR-557 point 5): the
 * trading days with sales and the invoices since a backup last had
 * everything. Read every minute while the backup is not well, for whoever
 * may read the backup (`allowed`), under one key for the dashboard and the
 * sidebar. The key carries the status's moment, its state and when it last
 * reached its destination, so a count kept from an earlier time the backup
 * was off or failing is never shown against a later one (ADR-560): a new
 * moment is read afresh, and its words wait for the count as they did.
 */
export function useBackupRisk(backup: Pick<BackupResponse, "status"> | undefined, allowed: boolean) {
  const store = useAuthStore();
  return useQuery({
    queryKey: ["backup", "risk", backup?.status.state ?? null, backup?.status.last_synced_at ?? null],
    queryFn: ({ signal }) => store.api.get<BackupRiskResponse>("/api/v1/backup/risk", { signal }),
    enabled: allowed && backupNotWell(backup),
    refetchInterval: everyMinute,
  });
}

/** The day's orders, those still open from before it included (`order.open`), for "Right now". */
export function useDayOrders(enabled: boolean) {
  const store = useAuthStore();
  return useQuery({
    queryKey: ["dashboard", "orders-today"],
    queryFn: ({ signal }) => store.api.get<DayOrdersResponse>("/api/v1/orders/today", { signal }),
    enabled,
    refetchInterval: everyMinute,
  });
}

/**
 * The orders waiting too long now (`order.open`, Task 17c2, ADR-473): a
 * ticket late in the kitchen by its station's own minutes. Read every
 * minute, as a ticket turns late with nobody touching it.
 */
export function useWaiting(enabled: boolean) {
  const store = useAuthStore();
  return useQuery({
    queryKey: ["dashboard", "waiting"],
    queryFn: ({ signal }) => store.api.get<WaitingResponse>("/api/v1/orders/waiting", { signal }),
    enabled,
    refetchInterval: everyMinute,
  });
}
