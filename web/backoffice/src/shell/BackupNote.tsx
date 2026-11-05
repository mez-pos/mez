// The backup's state at the foot of the sidebar (Phase 19 Task 17a), for
// whoever may change it, on every screen: in place of the dashboard's band,
// which only the dashboard showed. A tap opens Settings, Backup.

import { useQuery } from "@tanstack/react-query";
import { Link } from "wouter";
import type { BackupResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { cx } from "../../../shared/ui/cx";
import type { ChipTone } from "../../../shared/ui/status";
import { useVenueClock } from "../../../shared/use-venue";
import { clockText } from "../../../shared/venue-text";
import { backupNote } from "./backup-note";
import { useGuardedLink } from "./leave-guard";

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
  const store = useAuthStore();
  const clock = useVenueClock();
  const guarded = useGuardedLink();
  // The key Settings reads, so a change made there is seen here at once.
  const backup = useQuery({
    queryKey: ["settings", "backup"],
    queryFn: ({ signal }) => store.api.get<BackupResponse>("/api/v1/settings/backup", { signal }),
    refetchInterval: 60_000,
  });
  if (!backup.data) return null;
  const note = backupNote(backup.data, (at) => clockText(at, clock.timezone));
  // Written out whole, so Tailwind finds them: a class put together at run time is never built.
  const box = note.tone === "danger" ? alarmBoxes.danger : note.tone === "warning" ? alarmBoxes.warning : "border-line bg-raised";
  return (
    <Link
      href={path}
      onClick={(e) => {
        onPick();
        guarded(e, path);
      }}
      className={cx(
        "flex flex-col gap-0.5 rounded border px-3 py-2 text-sm outline-offset-2 outline-focus hover:bg-raised-high focus-visible:outline-2",
        box,
        className,
      )}
    >
      <span className="flex items-center gap-2 font-semibold">
        <span aria-hidden="true" className={cx("size-2 shrink-0 rounded-round bg-current", dots[note.tone])} />
        {note.title}
      </span>
      <span className="truncate text-fg-2">{note.line}</span>
    </Link>
  );
}
