// The backup's state at the foot of the sidebar (Phase 19 Task 17a), for
// whoever may change it, on every screen: in place of the dashboard's band,
// which only the dashboard showed. A tap opens Settings, Backup.

import { Link } from "wouter";
import { cx } from "../../../shared/ui/cx";
import type { ChipTone } from "../../../shared/ui/status";
import { useVenueClock } from "../../../shared/use-venue";
import { clockText } from "../../../shared/venue-text";
import { atRisk } from "../../../shared/backup-words";
import { useBackupRisk, useBackupStatus } from "../dashboard/use-dashboard";
import { backupNote } from "./backup-note";
import { useGuardedLink } from "./leave-guard";
import { focusButton } from "../../../shared/ui/focus";

const dots: Record<ChipTone, string> = {
  neutral: "text-chip-neutral-fg",
  success: "text-chip-success-fg",
  warning: "text-chip-warning-fg",
  danger: "text-chip-danger-fg",
  info: "text-chip-info-fg",
  ink: "text-fg",
};

const alarmBoxes = {
  warning: "border-chip-warning-border bg-chip-warning-bg",
  danger: "border-chip-danger-border bg-chip-danger-bg",
} as const;

const path = "/settings/backup";

export function BackupNote({ onPick, className }: { onPick: () => void; className?: string }) {
  const clock = useVenueClock();
  const guarded = useGuardedLink();
  // The key Settings reads, so a change made there is seen here at once; the dashboard's Needs attention shares it.
  const backup = useBackupStatus(true);
  // What no backup holds, while it is not well, under the key the dashboard reads too (ADR-560).
  const risk = useBackupRisk(backup.data, true);
  if (!backup.data) return null;
  const note = backupNote(backup.data, atRisk(risk.data), (at) => clockText(at, clock.timezone));
  // Written out whole, so Tailwind finds them: a class put together at run time is never built.
  const box = note.tone === "danger" ? alarmBoxes.danger : note.tone === "warning" ? alarmBoxes.warning : "border-line bg-raised";
  return (
    <Link
      href={path}
      onClick={(e) => {
        onPick();
        guarded(e, path);
      }}
      className={cx(cx("flex flex-col gap-0.5 rounded border px-3 py-2 text-sm hover:bg-raised-high", focusButton), box, className)}
    >
      <span className="flex items-center gap-2 font-semibold">
        <span aria-hidden="true" className={cx("size-2 shrink-0 rounded-round bg-current", dots[note.tone])} />
        {note.title}
      </span>
      <span className="truncate text-fg-2">{note.line}</span>
    </Link>
  );
}
