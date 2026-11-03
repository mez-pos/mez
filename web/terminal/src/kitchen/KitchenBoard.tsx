// A station's board (K1, K2; Phase 19 Task 12a, ADR-442): a header, the
// tickets to make in one flow, oldest first (TicketFlow.tsx), and the pass
// beside them (PassRail.tsx). A ticket is New until a cook starts it, then
// Preparing until it is marked ready, then on the pass for thirty minutes, to
// be recalled. ADR-175 gave the server the middle state; ADR-091's three
// columns retire: an empty Ready column was a third of the screen.
//
// Kept, where the design draws nothing (rule 4): the station's name as the
// title, the all-day counts in a strip under it, and Recall on each ready
// ticket. A new ticket is started before it is marked ready here; the server
// would take a bump from new too (ADR-175).
//
// The foot holds what the display is set to: its station, the chime, a
// table's tickets together, and espresso night (D11), the same board on the
// ink surface. Night is where a display starts (BoardFoot.tsx, ADR-381).
//
// From 1280px the pass is a rail with Coming next and the day's line under it;
// narrower, the pass is a strip above the foot and Coming next a strip under
// All day (tokens.md).

import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import type { KitchenTicketResponse, StationResponse } from "../../../shared/api-types";
import { browserStorage } from "../../../shared/auth/storage";
import { useClock } from "../../../shared/use-clock";
import { useMenu } from "../../../shared/use-menu";
import { useRealtime } from "../../../shared/use-realtime";
import { courseNamer } from "../register/rail-logic";
import { BoardFoot, type SignedIn } from "./BoardFoot";
import { AllDayStrip, BoardHeader, ComingStrip } from "./BoardHead";
import { ComingList, StatsLine } from "./BoardStats";
import { groupByTable, noArrivals, noteArrivals, readPrefs, surfaceOf, ticketId, writePrefs, type Arrived, type BoardPrefs } from "./board-prefs";
import { paintSurface } from "../shell/home-screen";
import { useQuietHold } from "../shell/quiet";
import {
  allDay,
  boardColumns,
  comingRows,
  holdsTickets,
  isNewTicket,
  moveFailure,
  readFailure,
  stageOf,
  staleText,
  statRows,
  tapHeld,
  ticketChip,
  toMake,
  whereText,
  type CardStage,
} from "./kitchen-logic";
import { PassRail, PassStrip } from "./PassRail";
import { TicketCard } from "./TicketCard";
import { TicketFlow } from "./TicketFlow";
import { useChime } from "./use-chime";
import { useKitchenBoard } from "./use-kitchen-board";

interface KitchenBoardProps {
  station: StationResponse;
  onChangeStation: () => void;
  /** Who is signed in, on a terminal; the wall display has nobody. */
  signedIn?: SignedIn | undefined;
}

export function KitchenBoard({ station, onChangeStation, signedIn }: KitchenBoardProps) {
  const board = useKitchenBoard(station.code);
  // Between services, with the board empty, the tablet app may update (ADR-422).
  useQuietHold(holdsTickets(board.data));
  // Timers move by the second.
  const now = useClock(1000);
  const [busy, setBusy] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [prefs, setPrefs] = useState<BoardPrefs>(() => readPrefs(browserStorage("local")));
  const cols = useMemo(() => boardColumns(board.data), [board.data]);
  const fresh = board.data ? cols.fresh : undefined;
  // The tickets still to make, where a void is heard (KDS-13).
  const working = useMemo(() => (board.data ? [...cols.fresh, ...cols.preparing] : undefined), [board.data, cols]);
  const chime = useChime(prefs.sound, fresh, working);

  // When each new ticket came, so it says New for a minute (KDS-1). Noted as
  // the board is read: React's way to keep state that follows a value.
  const [arrived, setArrived] = useState<Arrived>(noArrivals);
  const [noted, setNoted] = useState(fresh);
  if (fresh !== noted) {
    setNoted(fresh);
    if (fresh) setArrived((a) => noteArrivals(a, fresh, now));
  }

  // Since when the server has been silent: after ten seconds the board says
  // it may be out of date, where a live-looking board loses tickets (KDS-2).
  const { status } = useRealtime();
  const live = status.state === "live" || status.state === "away";
  const [wasLive, setWasLive] = useState(true);
  const [downSince, setDownSince] = useState<number | null>(null);
  if (live !== wasLive) {
    setWasLive(live);
    setDownSince(live ? null : now);
  }
  const stale = staleText(downSince === null ? null : now - downSince);

  // When the board last moved: a tap within 700 ms of it is a double tap
  // landing on the card that slid under the finger, and is not taken (KDS-3).
  const movedAt = useRef(0);
  const order = useMemo(() => [cols.fresh, cols.preparing, cols.ready].map((c) => c.map(ticketId).join(",")).join("|"), [cols]);
  useEffect(() => {
    movedAt.current = Date.now();
  }, [order]);

  // A failed move says so in the kitchen's words, then goes: a line that
  // never clears stops being read (KDS-14).
  useEffect(() => {
    if (!error) return;
    const timer = setTimeout(() => setError(null), 8000);
    return () => clearTimeout(timer);
  }, [error]);

  // Night is the page's surface, so every token under it turns (tokens.md),
  // set before the screen is drawn. Leaving the board does not give the page
  // back to paper: the choice of station keeps the board's surface, and
  // StationBoard gives it back when the kitchen is left (KDS-18).
  useLayoutEffect(() => {
    paintSurface(document, surfaceOf(prefs));
  }, [prefs]);
  const keep = (next: BoardPrefs) => {
    setPrefs(next);
    writePrefs(browserStorage("local"), next);
  };
  const counts = allDay([...cols.fresh, ...cols.preparing]);
  // One flow, oldest first, or an order's tickets together at the place of its first.
  const making = useMemo(() => {
    const all = toMake(board.data);
    return prefs.groupByTable ? groupByTable(all) : all;
  }, [board.data, prefs.groupByTable]);
  const newIds = useMemo(() => new Set(cols.fresh.map(ticketId).filter((id) => isNewTicket(arrived.at.get(id), now))), [cols.fresh, arrived, now]);
  const lateAfter = board.data?.late_after_minutes ?? 20;
  // A wall display moves its tickets; a person needs kitchen.work (ADR-180).
  const canWork = signedIn?.canWork ?? true;
  const stats = board.data ? statRows(board.data.stats) : null;
  const menu = useMenu();
  const courseName = useMemo(() => courseNamer(menu.data?.courses ?? []), [menu.data]);
  const coming = comingRows(board.data?.coming ?? [], courseName);
  const comingMore = board.data?.coming_more ?? 0;
  // With Skip preparing on, New Orders go straight to the pass: the server
  // takes a bump from new (ADR-175), for a drink made in thirty seconds (KDS-17).
  const acts: Readonly<Record<CardStage, (t: KitchenTicketResponse) => Promise<void>>> = {
    fresh: prefs.skipPreparing ? board.bump : board.start,
    preparing: board.bump,
    ready: board.recall,
  };

  const run = (t: KitchenTicketResponse, stage: CardStage) => {
    if (tapHeld(movedAt.current)) return;
    const id = ticketId(t);
    setBusy(id);
    setError(null);
    acts[stage](t)
      .catch((err: unknown) => setError(moveFailure(err, whereText(t))))
      .finally(() => setBusy(null));
  };
  // One function for every card, so a card is drawn again only when it
  // changes, and not every second with the clock (TECH-19).
  const latestRun = useRef(run);
  useEffect(() => {
    latestRun.current = run;
  });
  const act = useCallback((t: KitchenTicketResponse, stage: CardStage) => latestRun.current(t, stage), []);
  const recall = useCallback((t: KitchenTicketResponse) => latestRun.current(t, "ready"), []);
  // The flow says when any card moved (a ticket reflowed, a page turned): a tap then is held too (KDS-3).
  const markMoved = useCallback(() => {
    movedAt.current = Date.now();
  }, []);

  return (
    <main className="flex h-screen flex-col overflow-hidden bg-canvas text-fg">
      <BoardHeader stationName={station.name} now={now} />
      {counts.length > 0 && <AllDayStrip counts={counts} />}
      {coming.length > 0 && <ComingStrip coming={coming} comingMore={comingMore} />}

      {chime.blocked && (
        // A tap anywhere unblocks it; this says so, and is itself that tap.
        <button
          type="button"
          onClick={chime.unblock}
          className="shrink-0 bg-attention px-7 py-3 text-left text-xl font-semibold text-attention-fg outline-offset-[-4px] outline-current focus-visible:outline-2 short:px-5 short:py-2"
        >
          Sound is blocked by the browser. Tap here to turn it on, so new tickets chime.
        </button>
      )}
      {stale && (
        <p role="alert" className="shrink-0 bg-danger-fill px-7 py-3 text-xl font-semibold text-danger-fg short:px-5 short:py-2">
          {stale}
        </p>
      )}

      {!canWork && (
        <p className="shrink-0 border-b border-line bg-chrome px-7 py-2 text-lg text-fg-muted short:px-5 short:py-1">
          You can see the board. Starting and finishing tickets is the kitchen&apos;s.
        </p>
      )}

      {error && (
        <p role="alert" className="shrink-0 px-7 pt-3 text-xl text-danger">
          {error}
        </p>
      )}
      {board.loading && <p className="px-7 pt-3 text-xl text-fg-muted">Loading the tickets</p>}
      {!board.loading && board.error !== null && !board.data && (
        <p role="alert" className="px-7 pt-3 text-xl text-danger">
          {readFailure(board.error)}
        </p>
      )}

      <div className="flex min-h-0 flex-1 gap-3 px-4 py-3 short:py-2 xl:gap-4 xl:px-5 xl:py-4">
        <TicketFlow
          tickets={making}
          newIds={newIds}
          empty={board.data ? "Nothing to make." : ""}
          onMoved={markMoved}
          render={(t) => {
            const id = ticketId(t);
            const stage = stageOf(t);
            return (
              <TicketCard
                ticket={t}
                stage={stage}
                lateAfter={lateAfter}
                busy={busy === id}
                disabled={busy !== null}
                onAct={canWork ? act : null}
                isNew={newIds.has(id)}
                chip={ticketChip(t, (n) => courseName(n))}
                skipPreparing={prefs.skipPreparing}
              />
            );
          }}
        />
        <PassRail ready={cols.ready} busy={busy} disabled={busy !== null} onRecall={canWork ? recall : null}>
          {coming.length > 0 && <ComingList coming={coming} comingMore={comingMore} />}
          {stats && <StatsLine rows={stats} />}
        </PassRail>
      </div>

      <PassStrip ready={cols.ready} busy={busy} disabled={busy !== null} onRecall={canWork ? recall : null} />

      <BoardFoot prefs={prefs} onPrefs={keep} onChangeStation={onChangeStation} signedIn={signedIn} />
    </main>
  );
}
