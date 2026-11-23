// The done drawer (Phase 19 Task 14b3, ADR-455): opened from the board's foot,
// a station's tickets made today and gone from its pass, served or past the
// recall window, the newest first. It answers "did table 4's dosa go?", and
// brings back one that was not served, as Recall on the pass does, with its
// Undo (ADR-450). A ticket served went to the table, and stays.

import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Undo2Icon } from "lucide-react";
import { useEffect, useMemo, useRef } from "react";
import type { KitchenDoneResponse, KitchenTicketResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { Sheet } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { stroke } from "../../../shared/ui/stroke";
import { useRealtimeNotices } from "../../../shared/use-realtime";
import { ticketId } from "./board-prefs";
import { PassAllergies } from "./card-parts";
import { doneWhen, recallable } from "./done-logic";
import { hasAllergy, passLines, readFailure, tapHeld, whereParts, whereText } from "./kitchen-logic";

const doneKey = (station: string) => ["kitchen-done", station] as const;

interface DoneDrawerProps {
  open: boolean;
  onClose: () => void;
  station: string;
  /** The ticket whose move is on its way. */
  busy: string | null;
  /** Any move is on its way: one at a time. */
  disabled: boolean;
  /**
   * The board's Recall, with its Undo; null for someone who may only look
   * (ADR-180). The board closes the drawer first: its toast, its Undo and an
   * error are the board's, and a modal sheet would hide them.
   */
  onRecall: ((t: KitchenTicketResponse) => void) | null;
}

export function DoneDrawer({ open, onClose, station, busy, disabled, onRecall }: DoneDrawerProps) {
  return (
    <Sheet open={open} onClose={onClose} title="Done today">
      {/* Drawn only while the sheet is open, so its read goes when it closes: opened again, it reads the day as
          it is and says so, never showing first a row recalled since (EK-9, ADR-598; the expo's, ADR-593). */}
      <DoneList station={station} busy={busy} disabled={disabled} onRecall={onRecall} />
    </Sheet>
  );
}

/** The station's tickets off the pass today, read while the sheet is open. */
function DoneList({ station, busy, disabled, onRecall }: Omit<DoneDrawerProps, "open" | "onClose">) {
  const store = useAuthStore();
  const queryClient = useQueryClient();
  const key = doneKey(station);
  // Read again on the station's events (a recall from it, a ticket served elsewhere), and every 20 seconds.
  const done = useQuery({
    queryKey: key,
    queryFn: ({ signal }) => store.api.get<KitchenDoneResponse>(`/api/v1/kitchen/${encodeURIComponent(station)}/done`, { signal }),
    staleTime: 0,
    gcTime: 0,
    refetchInterval: 20_000,
  });
  useRealtimeNotices((notice) => {
    if (notice.kind === "event" || notice.kind === "resync") void queryClient.invalidateQueries({ queryKey: key });
  });
  const tickets = useMemo(() => done.data?.tickets ?? [], [done.data]);
  const serves = tickets.some((t) => t.served_at);
  // A ticket passing the window, or served elsewhere, comes in at the top and moves every row under a
  // finger: a tap inside 700 ms of it is not taken (KDS-3), and the next one is.
  const movedAt = useRef(0);
  const ids = tickets.map(ticketId).join(",");
  useEffect(() => {
    movedAt.current = Date.now();
  }, [ids]);

  return (
    <>
      {done.isPending && (
        <p role="status" className="text-lg text-fg-3">
          Reading the day
        </p>
      )}
      {done.error !== null && (
        <p role="alert" className={cx("text-lg", done.data ? "mb-3 text-fg-3" : "text-danger")}>
          {done.data ? "It could not be read again: this is the last read." : readFailure(done.error)}
        </p>
      )}
      {done.data && tickets.length === 0 && <p className="text-lg text-fg-3">Nothing has left the pass today yet.</p>}
      {tickets.length > 0 && (
        <ul className="grid gap-2">
          {tickets.map((t) => {
            const id = ticketId(t);
            const where = whereParts(t);
            return (
              <li key={id}>
                <article
                  aria-label={`${whereText(t)}, ${doneWhen(t, serves).toLowerCase()}${hasAllergy(t) ? ", allergy" : ""}`}
                  className="rounded-card border border-line bg-raised p-3"
                >
                  <h3 className="font-title text-title leading-tight">
                    {where.lead && <span className="text-lg text-fg-2">{where.lead} · </span>}
                    {where.main}
                  </h3>
                  <p className="mt-1 text-lg leading-snug text-fg-2">{passLines(t)}</p>
                  {/* Asked at nine whether table 4's dosa went, the allergy is part of the answer (EK-2, ADR-581). */}
                  <PassAllergies ticket={t} className="mt-1.5" />
                  <p className={cx("mt-1 text-base font-semibold", t.served_at ? "text-fg-3" : "text-success")}>{doneWhen(t, serves)}</p>
                  {onRecall && recallable(t) && (
                    <button
                      type="button"
                      aria-label={`Recall ${whereText(t)}`}
                      disabled={disabled}
                      onClick={() => {
                        if (tapHeld(movedAt.current)) return;
                        onRecall(t);
                      }}
                      className={cx(
                        "mt-2.5 flex min-h-tap w-full items-center justify-center gap-2 rounded-button border border-line-strong bg-raised text-lg font-semibold hover:bg-raised-high disabled:opacity-50",
                        focusButton,
                      )}
                    >
                      <Undo2Icon aria-hidden="true" size={20} strokeWidth={stroke.bold} />
                      {busy === id ? "Recalling" : "Recall"}
                    </button>
                  )}
                </article>
              </li>
            );
          })}
        </ul>
      )}
      {done.data?.more && <p className="mt-3 text-base text-fg-3">The drawer holds the newest hundred; earlier ones are in the day&apos;s orders.</p>}
    </>
  );
}
