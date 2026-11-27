// The venue was restored from its backup (Phase 20 Task 42a2b, ADR-690): at
// the top of Tax and numbering, in full, until someone who may change the
// settings has read it. One notice for each restore not yet read, the latest
// first. "I have read this" is the only thing it asks.

import { useId, useState } from "react";
import { Button } from "../../../shared/ui";
import { useOnMirror } from "../../../shared/use-mirror";
import { useVenueClock } from "../../../shared/use-venue";
import { venueDate, venueDateTime } from "../../../shared/venue-clock";
import type { RestoreResponse } from "../../../shared/api-types";
import { restoreNotice, unreadRestores } from "./restore-words";
import { problemOf } from "./settings-logic";
import { useMarkRestoreRead, useRestores } from "./use-restores";

export function RestoreNotices() {
  const restores = useRestores(true);
  const unread = unreadRestores(restores.data?.restores);
  // Not read is not "nothing to read": said, with a way to ask again.
  if (restores.isError && !restores.data) {
    return (
      <div role="alert" className="flex flex-wrap items-center gap-3">
        <p className="text-base text-fg-2">Could not check whether the venue was restored from its backup.</p>
        <Button size="tap" onClick={() => void restores.refetch()}>
          Try again
        </Button>
      </div>
    );
  }
  if (unread.length === 0) return null;
  return (
    <div className="flex flex-col gap-3">
      {unread.map((r) => (
        <Notice key={r.id} restore={r} />
      ))}
    </div>
  );
}

function Notice({ restore }: { restore: RestoreResponse }) {
  const clock = useVenueClock();
  const mirror = useOnMirror();
  const markRead = useMarkRestoreRead();
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<string | null>(null);
  const titleId = useId();
  const notice = restoreNotice(
    restore,
    (iso) => venueDateTime(iso, clock.timezone),
    (iso) => venueDate(iso, clock.timezone),
  );
  const read = () => {
    setBusy(true);
    setProblem(null);
    markRead(restore.id)
      .catch((err: unknown) => setProblem(problemOf(err).message))
      .finally(() => setBusy(false));
  };
  return (
    <section aria-labelledby={titleId} className="flex flex-col gap-3 rounded border border-chip-warning-border bg-chip-warning-bg p-4 text-chip-warning-fg">
      <h2 id={titleId} className="text-lg font-semibold">
        {notice.title}
      </h2>
      {notice.lines.map((line) => (
        <p key={line} className="max-w-prose text-base">
          {line}
        </p>
      ))}
      {problem && (
        <p role="alert" className="text-base font-semibold">
          {problem}
        </p>
      )}
      {/* A mirror changes nothing (ADR-330): it is read at the venue. */}
      {!mirror && (
        <Button className="self-start" disabled={busy} onClick={read}>
          I have read this
        </Button>
      )}
    </section>
  );
}
