// The backup's state at the foot of the back office's sidebar (Phase 19
// Task 17a), for whoever may change it: one line of how it stands and one
// of where it goes, always a word beside the colour. No React in this file.

import type { BackupResponse } from "../../../shared/api-types";
import { atRiskShort, type AtRisk } from "../../../shared/backup-words";
import type { ChipTone } from "../../../shared/ui/status";

export interface BackupNote {
  readonly tone: ChipTone;
  /** How it stands: "Backed up at 9:56 PM", "Not backed up". */
  readonly title: string;
  /** Where it goes, or what to do: "To D:\mez-backups", "Set it up in Settings". */
  readonly line: string;
}

/**
 * The note for a backup as the server reports it. `when` turns the time it
 * last had everything into the venue's words, "9:56 PM". While it is off or
 * failing, the line says what no backup holds where the server could count
 * it, "4 days at risk" (ADR-557 point 3, ADR-560).
 */
export function backupNote(
  backup: Pick<BackupResponse, "kind" | "folder" | "s3" | "status">,
  risk: AtRisk | null | undefined,
  when: (at: Date) => string,
): BackupNote {
  const { status } = backup;
  const at = status.last_synced_at === undefined ? null : new Date(status.last_synced_at);
  const last = at !== null && !Number.isNaN(at.getTime()) ? when(at) : null;
  const to = destination(backup);
  switch (status.state) {
    case "off":
      return { tone: "warning", title: "Not backed up", line: risk ? atRiskShort(risk) : "Set it up in Settings" };
    case "starting":
      return { tone: "info", title: "Starting the backup", line: to };
    case "ok":
      return { tone: "success", title: last ? `Backed up at ${last}` : "Backed up", line: to };
    case "failing":
      return { tone: "danger", title: "Not backing up", line: risk ? atRiskShort(risk) : last ? `Last had everything at ${last}` : "See why in Settings" };
  }
  // A state from a newer server is said as it came, in the colour of something to look at.
  return { tone: "warning", title: `Backup: ${String(status.state)}`, line: "See Settings" };
}

/** Where the copies go, as the sidebar has room for it. */
function destination(backup: Pick<BackupResponse, "kind" | "folder" | "s3">): string {
  switch (backup.kind) {
    case "folder":
      return backup.folder ? `To ${backup.folder}` : "To a folder";
    case "s3":
      return backup.s3.bucket ? `To S3, ${backup.s3.bucket}` : "To S3";
  }
  return "To its destination";
}
