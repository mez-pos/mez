// A board's kept taps (move-queue.ts, ADR-763) as React state: what waits, for
// the cards to show, and what failed, for the line above the board.

import { useCallback, useEffect, useMemo, useState } from "react";
import { useToast } from "../../../shared/ui";
import { createMoveQueue, pendingOn, type Pending, type Tap, type Taken } from "./move-queue";

/** How long a failure stays: a line that never clears stops being read (KDS-14). */
const FAILURE_MS = 8000;

interface Failure {
  readonly ticket: string;
  readonly text: string;
}

export interface Moves {
  /** Takes a tap, to be sent in its turn; whether it was taken is its answer. */
  readonly keep: (tap: Tap) => Taken;
  /** The taps waiting, the one that is out first. */
  readonly kept: readonly Tap[];
  /** What of each ticket waits. */
  readonly pending: ReadonlyMap<string, Pending>;
  /** What failed in the last seconds, in the kitchen's words; null when nothing did. */
  readonly error: string | null;
  /** Says a ticket's tap cannot be made. */
  readonly fail: (ticket: string, text: string) => void;
}

export function useMoves(): Moves {
  const [kept, setKept] = useState<readonly Tap[]>([]);
  const [failures, setFailures] = useState<readonly Failure[]>([]);
  // Each stays until its ticket is tapped again, or its seconds are up: another failure, or another ticket's tap, does
  // not take it away unread.
  const fail = useCallback((ticket: string, text: string) => setFailures((all) => [...all.filter((f) => f.text !== text), { ticket, text }]), []);
  const toast = useToast();
  const [queue] = useState(() => createMoveQueue({ onChange: setKept, onFailure: fail }));
  // The board left, what waits is let go: the next to sign in must not send it in their own name.
  useEffect(() => {
    queue.open();
    return queue.close;
  }, [queue]);
  useEffect(() => {
    if (failures.length === 0) return;
    const timer = setTimeout(() => setFailures([]), FAILURE_MS);
    return () => clearTimeout(timer);
  }, [failures]);
  const keep = useCallback(
    (tap: Tap) => {
      const taken = queue.keep(tap);
      // An Undo in a toast outlives the board: tapped after it was left, it goes by itself, and the toasts say if it failed.
      if (taken === "left" && tap.button === "undo") void tap.send().catch((err: unknown) => toast(tap.failed(err)));
      if (taken === "kept") setFailures((all) => (all.some((f) => f.ticket === tap.ticket) ? all.filter((f) => f.ticket !== tap.ticket) : all));
      return taken;
    },
    [queue, toast],
  );
  const pending = useMemo(() => pendingOn(kept), [kept]);
  return { keep, kept, pending, error: failures.length > 0 ? failures.map((f) => f.text).join(" ") : null, fail };
}
