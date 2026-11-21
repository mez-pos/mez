// The expo's board (Phase 19 Task 14b2b2, ADR-453): a display chosen for an
// expo station. Every order with a ticket in the kitchen or on the pass, a
// card each, oldest first, in the station's flow (TicketFlow.tsx); each dish
// by its station and where it is; one Served per order that takes what is on
// the pass to the table, from every station's pass at once (ADR-452), with
// Undo for five seconds (ADR-450's toast).
//
// It chimes when something reaches the pass, the expo's cue, and keeps the
// station's late reminder by the expo's own minutes. It listens to the whole
// venue (main.tsx, topicsFor): an expo hears every station.

import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import type { ExpoOrderResponse, StationResponse } from "../../../shared/api-types";
import { browserStorage } from "../../../shared/auth/storage";
import { useToast } from "../../../shared/ui";
import { useClock } from "../../../shared/use-clock";
import { paintSurface } from "../shell/home-screen";
import { useQuietHold } from "../shell/quiet";
import { BoardFoot, type SignedIn } from "./BoardFoot";
import { SoundBlockedBand, StaleBand, useStale } from "./BoardBands";
import { BoardHeader } from "./BoardHead";
import { readPrefs, surfaceOf, writePrefs, type BoardPrefs } from "./board-prefs";
import { ExpoCard } from "./ExpoCard";
import { lateOrders, leadOf, onPass, orderKey, passTickets, servedText, stationNames } from "./expo-logic";
import { moveFailure, readFailure, tapHeld, whereText } from "./kitchen-logic";
import { BoardPager, TicketFlow, type Paging } from "./TicketFlow";
import { useChime, useLateReminder } from "./use-chime";
import { useExpoBoard } from "./use-expo-board";

/** How long a Served's Undo is offered (ADR-450). */
const UNDO_MS = 5000;

/** How long a board left on a later page waits, untouched, before it shows the oldest again. */
const BACK_TO_OLDEST_MS = 60_000;

interface ExpoBoardProps {
  station: StationResponse;
  onChangeStation: () => void;
  /** Who is signed in, on a terminal; the wall display has nobody. */
  signedIn?: SignedIn | undefined;
}

export function ExpoBoard({ station, onChangeStation, signedIn }: ExpoBoardProps) {
  const board = useExpoBoard(station.code);
  // Between services, with nothing on the board, the tablet app may update (ADR-422).
  useQuietHold(board.data === undefined || board.data.orders.length > 0);
  const now = useClock(1000);
  const [busy, setBusy] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [prefs, setPrefs] = useState<BoardPrefs>(() => readPrefs(browserStorage("local")));
  // Kept while the stations are: the query shares what did not change, so a card is drawn again only when it changes.
  const stations = board.data?.stations;
  const names = useMemo(() => stationNames(stations ? { stations } : undefined), [stations]);
  const orders = useMemo(() => board.data?.orders ?? [], [board.data]);
  const byOrder = useMemo(() => new Map(orders.map((o) => [o.order_id, o])), [orders]);
  const leads = useMemo(() => orders.flatMap((o) => leadOf(o) ?? []), [orders]);
  const warnAfter = board.data?.warn_after_minutes ?? 8;
  const lateAfter = board.data?.late_after_minutes ?? 15;
  // Something reaching the pass is the expo's cue: it chimes as a new ticket does at a station.
  const pass = useMemo(() => passTickets(board.data), [board.data]);
  const chime = useChime(prefs.sound, pass);
  useLateReminder(prefs.sound && prefs.lateReminder, lateOrders(board.data, now, { warn: warnAfter, late: lateAfter }), now);
  const { stale, reconnectNow } = useStale(now);
  // A wall display serves; a person needs kitchen.work (ADR-180).
  const canWork = signedIn?.canWork ?? true;

  // When the board last moved: a tap within 700 ms of it is a double tap landing on the card that slid under
  // the finger, and is not taken (KDS-3).
  const movedAt = useRef(0);
  const markMoved = useCallback(() => {
    movedAt.current = Date.now();
  }, []);

  // A failed Served says so, then goes (KDS-14).
  useEffect(() => {
    if (!error) return;
    const timer = setTimeout(() => setError(null), 8000);
    return () => clearTimeout(timer);
  }, [error]);

  // Night is the page's surface, set before the screen is drawn (KDS-18).
  useLayoutEffect(() => {
    paintSurface(document, surfaceOf(prefs));
  }, [prefs]);
  const keep = (next: BoardPrefs) => {
    setPrefs(next);
    writePrefs(browserStorage("local"), next);
  };

  // The page in view, as a station's board pages (TicketFlow measures how many there are).
  const [page, setPage] = useState(0);
  const [paging, setPaging] = useState<Paging>({ pages: 1, pageOf: new Map(), room: 0 });
  const shown = Math.min(page, paging.pages - 1);
  if (page > shown) setPage(shown);
  const touchedAt = useRef(0);
  useEffect(() => {
    if (shown === 0) return;
    let timer: ReturnType<typeof setTimeout>;
    const check = () => {
      const idle = Date.now() - touchedAt.current;
      if (idle >= BACK_TO_OLDEST_MS) setPage(0);
      else timer = setTimeout(check, BACK_TO_OLDEST_MS - idle);
    };
    timer = setTimeout(check, BACK_TO_OLDEST_MS);
    return () => clearTimeout(timer);
  }, [shown]);

  // Served, and its Undo: what it took, named, back on the pass (ADR-452).
  const toast = useToast();
  // An Undo is offered once, so it goes whatever else is on its way: the server puts back only what is served.
  const undo = (seqs: readonly number[], o: ExpoOrderResponse, where: string) => {
    if (!canWork) return;
    setError(null);
    board.unserve(o, seqs).catch((err: unknown) => setError(moveFailure(err, where)));
  };
  const runServe = (o: ExpoOrderResponse) => {
    if (tapHeld(movedAt.current)) return;
    const lead = o.tickets[0];
    if (!lead) return;
    const seqs = onPass(o).map((t) => t.ticket_seq);
    if (seqs.length === 0) return;
    const where = whereText(lead);
    setBusy(o.order_id);
    setError(null);
    board
      .serve(o, seqs)
      .then(() => toast(servedText(where, o, names), { tone: "success", durationMs: UNDO_MS, button: { label: "Undo", run: () => undo(seqs, o, where) } }))
      .catch((err: unknown) => setError(moveFailure(err, where)))
      .finally(() => setBusy(null));
  };
  // One function for every card, so a card is drawn again only when it changes (TECH-19).
  const latestServe = useRef(runServe);
  useEffect(() => {
    latestServe.current = runServe;
  });
  const serve = useCallback((o: ExpoOrderResponse) => latestServe.current(o), []);

  const beyond = leads.filter((t) => (paging.pageOf.get(orderKey(t)) ?? 0) > shown);
  const pager =
    paging.pages > 1
      ? {
          pages: paging.pages,
          shown,
          beyond: beyond.length,
          newBeyond: 0,
          onOldest: () => setPage(0),
          onBack: () => setPage(Math.max(0, shown - 1)),
          onNext: () => setPage(shown + 1),
        }
      : null;

  return (
    <main
      className="flex h-screen flex-col overflow-hidden bg-canvas text-fg"
      onPointerDownCapture={() => {
        touchedAt.current = Date.now();
      }}
    >
      <BoardHeader stationName={station.name} now={now} counts={[]} sound={prefs.sound} stale={stale !== null} />
      {chime.blocked && <SoundBlockedBand onTap={chime.unblock} what="food reaching the pass chimes" />}
      {stale && <StaleBand text={stale} onRetry={reconnectNow} />}
      {!canWork && (
        <p className="shrink-0 border-b border-line bg-chrome px-4 py-1.5 text-base text-fg-3 short:py-1 xl:px-5">
          You can see the board. Serving is the kitchen&apos;s.
        </p>
      )}
      {error && (
        <p role="alert" className="shrink-0 px-4 pt-2 text-xl text-danger xl:px-5">
          {error}
        </p>
      )}
      {board.loading && <p className="px-4 pt-2 text-xl text-fg-3 xl:px-5">Loading the tickets</p>}
      {!board.loading && board.error !== null && !board.data && (
        <p role="alert" className="px-4 pt-2 text-xl text-danger xl:px-5">
          {readFailure(board.error)}
        </p>
      )}

      <div className="flex min-h-0 flex-1 flex-col px-4 py-3 short:py-2 xl:px-5">
        <TicketFlow
          label="Orders to call"
          keyOf={orderKey}
          tickets={leads}
          shown={shown}
          empty={board.data ? "Nothing in the kitchen or on the pass." : ""}
          onPaging={setPaging}
          onMoved={markMoved}
          render={(t) => {
            const o = byOrder.get(t.order_id);
            if (!o) return null;
            return (
              <ExpoCard
                order={o}
                names={names}
                warnAfter={warnAfter}
                lateAfter={lateAfter}
                busy={busy === o.order_id}
                disabled={busy !== null}
                onServe={canWork ? serve : null}
              />
            );
          }}
        />
        {(pager || board.data?.more) && (
          <div className="flex shrink-0 items-center justify-end gap-3 pt-2">
            {board.data?.more && <p className="mr-auto text-base text-fg-3">More orders wait: serve the oldest to see them.</p>}
            {pager && <BoardPager {...pager} layout="strip" />}
          </div>
        )}
      </div>

      <BoardFoot prefs={prefs} onPrefs={keep} onChangeStation={onChangeStation} signedIn={signedIn} groupable={false} />
    </main>
  );
}
