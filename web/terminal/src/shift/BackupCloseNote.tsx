// The backup, named once at the close of day (terminal-close.md, ADR-557
// point 4, ADR-561): on the second step, where the day is checked and
// closed, while the backup is off or failing. Never at the register, never
// a dialog: a note in the warning tint, as the open orders are on the first
// step, with nothing to press. A cashier cannot set a backup; it asks them
// to tell the owner. While it is read, or where it could not be, nothing is
// said: the close does not wait on it.

import { useQuery } from "@tanstack/react-query";
import { DatabaseBackupIcon } from "lucide-react";
import type { BackupRiskResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { closeBackupWords } from "./backup-close-logic";

/**
 * What no backup holds (`GET /api/v1/backup/risk`), for any signed-in device:
 * read as the step arrives, and not again while it is open, since one close
 * names it once. Nothing is kept once the step is left, so a later close
 * never shows an earlier one's answer while its own is read.
 */
function useBackupRisk() {
  const store = useAuthStore();
  return useQuery({
    queryKey: ["backup", "risk", "close"],
    queryFn: ({ signal }) => store.api.get<BackupRiskResponse>("/api/v1/backup/risk", { signal }),
    staleTime: Infinity,
    gcTime: 0,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
  });
}

export function BackupCloseNote() {
  const risk = useBackupRisk();
  // A read that failed says nothing, whatever an earlier one said.
  const words = closeBackupWords(risk.isError ? undefined : risk.data);
  if (!words) return null;
  return (
    <div role="status" className="flex items-start gap-3 rounded-card border border-chip-warning-border bg-chip-warning-bg py-3 pl-4 pr-4 short:py-2">
      <DatabaseBackupIcon aria-hidden="true" size={20} className="mt-0.5 shrink-0 text-chip-warning-fg" />
      <div className="min-w-0">
        <p className="text-base font-semibold text-chip-warning-fg">{words.title}</p>
        <p className="text-sm text-fg">{words.line}</p>
      </div>
    </div>
  );
}
