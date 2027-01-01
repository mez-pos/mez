// A board's kept taps (move-queue.ts, ADR-763) as React state: what waits, for
// the cards to show, and what failed, for the head and the cards (ADR-764).

import { useCallback, useEffect, useMemo, useState } from "react";
import { useToast } from "../../../shared/ui";
import { failedOn, failureText, noFailures, withFailure, withoutTicket, withUnsent, type Failures } from "./failures";
import { createMoveQueue, pendingOn, type Pending, type Tap, type Taken } from "./move-queue";

/** How long a failure stays: a line that never clears stops being read (KDS-14). */
const FAILURE_MS = 8000;

export interface Moves {
  /** Takes a tap, to be sent in its turn; whether it was taken is its answer. */
  readonly keep: (tap: Tap) => Taken;
  /** The taps waiting, the one that is out first. */
  readonly kept: readonly Tap[];
  /** What of each ticket waits. */
  readonly pending: ReadonlyMap<string, Pending>;
  /** What of each ticket failed in the last seconds. */
  readonly failed: ReadonlyMap<string, Pending>;
  /** That, in the kitchen's words; null when nothing did. */
  readonly error: string | null;
  /** Says a ticket's tap cannot be made. */
  readonly fail: (ticket: string, text: string) => void;
}

export function useMoves(): Moves {
  const [kept, setKept] = useState<readonly Tap[]>([]);
  // Each stays until its ticket is tapped again, or its seconds are up: another failure, or another ticket's tap, does
  // not take it away unread.
  const [failures, setFailures] = useState<Failures>(noFailures);
  const fail = useCallback((ticket: string, text: string) => setFailures((all) => withFailure(all, ticket, text)), []);
  const toast = useToast();
  const [queue] = useState(() =>
    createMoveQueue({
      onChange: setKept,
      onFailure: (tap, text, unsent) => setFailures((all) => withUnsent(withFailure(all, tap.ticket, text, tap), unsent)),
    }),
  );
  // The board left, what waits is let go: the next to sign in must not send it in their own name.
  useEffect(() => {
    queue.open();
    return queue.close;
  }, [queue]);
  useEffect(() => {
    if (failures.length === 0) return;
    const timer = setTimeout(() => setFailures(noFailures), FAILURE_MS);
    return () => clearTimeout(timer);
  }, [failures]);
  const keep = useCallback(
    (tap: Tap) => {
      const taken = queue.keep(tap);
      // An Undo in a toast outlives the board: tapped after it was left, it goes by itself, and the toasts say if it failed.
      if (taken === "left" && tap.button === "undo") void tap.send().catch((err: unknown) => toast(tap.failed(err)));
      if (taken === "kept") setFailures((all) => withoutTicket(all, tap.ticket));
      return taken;
    },
    [queue, toast],
  );
  const pending = useMemo(() => pendingOn(kept), [kept]);
  const failed = useMemo(() => failedOn(failures), [failures]);
  return { keep, kept, pending, failed, error: failureText(failures), fail };
}
