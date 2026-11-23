// The expo's Done today (Phase 20 Task 25d2, EK-6, ADR-593): opened from the
// board's foot as a station's drawer is (ADR-455), the orders served today,
// the one served last first. Each says what went and when, a Served at a
// time: "Served 7:40 PM · Bar", its dishes, an allergy boxed as on the pass
// (ADR-581). It answers "did table 4's food go?". Read-only: a served order
// went to the table, and a Served's Undo is the toast's, for five seconds.
//
// An order whose coffee went and whose dosa is still made says so: the
// server sends its tickets still on the board with the ones served.

import { useQuery, useQueryClient } from "@tanstack/react-query";
import type { ExpoDoneResponse, ExpoOrderResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { Sheet } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { useRealtimeNotices } from "../../../shared/use-realtime";
import { PassAllergies } from "./card-parts";
import { rereadsExpoDone, servingLine, servings, stillOnBoard, timeOf } from "./done-logic";
import { hasAllergy, passLines, readFailure, whereParts, whereText } from "./kitchen-logic";

interface ExpoDoneDrawerProps {
  open: boolean;
  onClose: () => void;
  /** The expo station's code. */
  station: string;
  /** Each station's name, by its code: the board's. */
  names: ReadonlyMap<string, string>;
}

export function ExpoDoneDrawer({ open, onClose, station, names }: ExpoDoneDrawerProps) {
  return (
    <Sheet open={open} onClose={onClose} title="Done today">
      {/* Drawn only while the sheet is open, so its read goes when it closes: opened again, it reads the day
          as it is and says so, never showing first a Served undone since. */}
      <ServedToday station={station} names={names} />
    </Sheet>
  );
}

/** The day's served orders, read while the sheet is open. */
function ServedToday({ station, names }: { station: string; names: ReadonlyMap<string, string> }) {
  const store = useAuthStore();
  const queryClient = useQueryClient();
  const key = ["kitchen-expo-done", station] as const;
  // Read again on a Served or its Undo from any screen, and what else changes the drawer (not on every
  // event the venue's tills make, which the expo hears too), and every 20 seconds, as a station's drawer is.
  const done = useQuery({
    queryKey: key,
    queryFn: ({ signal }) => store.api.get<ExpoDoneResponse>(`/api/v1/kitchen/${encodeURIComponent(station)}/expo/done`, { signal }),
    staleTime: 0,
    gcTime: 0,
    refetchInterval: 20_000,
  });
  useRealtimeNotices((notice) => {
    if (rereadsExpoDone(notice)) void queryClient.invalidateQueries({ queryKey: key });
  });
  // The server sends only orders with something served; one with nothing is not drawn as an empty row.
  const orders = (done.data?.orders ?? []).filter((o) => o.tickets.some((t) => t.served_at));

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
      {done.data && orders.length === 0 && <p className="text-lg text-fg-3">Nothing has been served today yet.</p>}
      {orders.length > 0 && (
        <ul className="grid gap-2">
          {orders.map((o) => (
            <li key={o.order_id}>
              <ServedOrder order={o} names={names} />
            </li>
          ))}
        </ul>
      )}
      {done.data?.more && <p className="mt-3 text-base text-fg-3">The drawer holds a hundred orders; earlier ones are in the day&apos;s orders.</p>}
    </>
  );
}

/** One order in the drawer: where it went, then each Served, its time and its dishes, then what is still made. */
function ServedOrder({ order: o, names }: { order: ExpoOrderResponse; names: ReadonlyMap<string, string> }) {
  const went = servings(o);
  const lead = went[0]?.tickets[0];
  const last = went.at(-1);
  if (!lead || !last) return null;
  const where = whereParts(lead);
  const rest = stillOnBoard(o, names);
  return (
    <article
      aria-label={`${whereText(lead)}, served ${timeOf(last.at)}${went.some((s) => s.tickets.some(hasAllergy)) ? ", allergy" : ""}${rest ? `, ${rest.charAt(0).toLowerCase()}${rest.slice(1)}` : ""}`}
      className="rounded-card border border-line bg-raised p-3"
    >
      <h3 className="font-title text-title leading-tight">
        {where.lead && <span className="text-lg text-fg-2">{where.lead} · </span>}
        {where.main}
      </h3>
      {went.map((s) => (
        <section key={s.at} className="mt-1.5">
          <h4 className="text-base font-semibold text-fg-3">{servingLine(s, names)}</h4>
          {s.tickets.map((t) => (
            <div key={t.ticket_seq}>
              <p className="text-lg leading-snug text-fg-2">{passLines(t)}</p>
              {/* Asked whether table 4's food went, the allergy is part of the answer (EK-2, ADR-581). */}
              <PassAllergies ticket={t} className="mt-1" />
            </div>
          ))}
        </section>
      ))}
      {rest && <p className="mt-1.5 text-base font-semibold text-highlight-text">{rest}</p>}
    </article>
  );
}
