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
// From 1280px the pass is a rail with Coming next under it; narrower, the pass
// is a strip above the foot and Coming next a strip under the head (tokens.md).
// The head is one row with the all-day counts in it, and the foot one row
// (Task 12b, ADR-443), so the tickets keep the height.

import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import type { KitchenTicketResponse, StationResponse } from "../../../shared/api-types";
import { browserStorage } from "../../../shared/auth/storage";
import { useClock } from "../../../shared/use-clock";
import { useMenu } from "../../../shared/use-menu";
import { useRealtime } from "../../../shared/use-realtime";
import { courseNamer } from "../register/rail-logic";
import { BoardFoot, type SignedIn } from "./BoardFoot";
import { WifiOffIcon } from "lucide-react";
import { BoardHeader, ComingStrip } from "./BoardHead";
import { ComingList } from "./ComingNext";
import { groupByTable, noArrivals, noteArrivals, readPrefs, surfaceOf, ticketId, writePrefs, type Arrived, type BoardPrefs } from "./board-prefs";
import { paintSurface } from "../shell/home-screen";
import { useQuietHold } from "../shell/quiet";
import {
  allDay,
  boardColumns,
  comingRows,
  holdsTickets,
  isNewTicket,
  lineFailure,
  moveFailure,
  readFailure,
  stageOf,
  staleText,
  tapHeld,
  ticketChip,
  timerTone,
  toMake,
  whereText,
  type CardStage,
} from "./kitchen-logic";
import { PassRail, PassStrip } from "./PassRail";
import { TicketCard } from "./TicketCard";
import { BoardPager, TicketFlow, type Paging } from "./TicketFlow";
import { useChime, useLateReminder } from "./use-chime";
import { changeState, readSeen, withSeen, writeSeen, type Seen } from "./seen-changes";
import { useKitchenBoard } from "./use-kitchen-board";

/** How long a board left on a later page waits, untouched, before it shows the oldest again. */
const BACK_TO_OLDEST_MS = 60_000;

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
  // The changes this display has seen: kept on the device, so a reload does not flash them again (ADR-446).
  const [seen, setSeen] = useState<Seen>(() => readSeen(browserStorage("local")));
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
  const { status, reconnectNow } = useRealtime();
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
  // Which page of the board is in view (TicketFlow measures how many there are). A page that is
  // gone is gone: the board does not jump back to it when more tickets come.
  const [page, setPage] = useState(0);
  const [paging, setPaging] = useState<Paging>({ pages: 1, pageOf: new Map() });
  const shown = Math.min(page, paging.pages - 1);
  if (page > shown) setPage(shown);
  // Left on a later page and untouched for a minute, the board shows the oldest again. The last
  // touch is a ref, not state: a tap does not draw the whole board again to say it happened.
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
  const newIds = useMemo(() => new Set(cols.fresh.map(ticketId).filter((id) => isNewTicket(arrived.at.get(id), now))), [cols.fresh, arrived, now]);
  // The station's own times (ADR-447); a kitchen's until the board is read.
  const warnAfter = board.data?.warn_after_minutes ?? 8;
  const lateAfter = board.data?.late_after_minutes ?? 15;
  // How many to make are late now, by the station's times: the late reminder's count (ADR-448).
  const lateNow = working ? working.filter((t) => timerTone(now - Date.parse(t.sent_at), { warn: warnAfter, late: lateAfter }) === "late").length : null;
  useLateReminder(prefs.sound && prefs.lateReminder, lateNow, now);
  // A wall display moves its tickets; a person needs kitchen.work (ADR-180).
  const canWork = signedIn?.canWork ?? true;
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
  // A dish done, or not after all (ADR-449): one move at a time, held after the board moves, like a ticket's.
  const runLine = (t: KitchenTicketResponse, line: KitchenTicketResponse["lines"][number]) => {
    if (tapHeld(movedAt.current)) return;
    setBusy(ticketId(t));
    setError(null);
    board
      .markLine(t, line.id, !line.done)
      .catch((err: unknown) => setError(lineFailure(err, line.name, whereText(t))))
      .finally(() => setBusy(null));
  };
  const latestLine = useRef(runLine);
  useEffect(() => {
    latestLine.current = runLine;
  });
  const markLine = useCallback((t: KitchenTicketResponse, line: KitchenTicketResponse["lines"][number]) => latestLine.current(t, line), []);
  // A change seen, by one function for every card (TECH-19); kept on the device as it changes.
  const markSeen = useCallback((t: KitchenTicketResponse) => setSeen((prev) => withSeen(prev, t)), []);
  useEffect(() => writeSeen(browserStorage("local"), seen), [seen]);
  // The flow says when any card moved (a ticket reflowed, a page turned): a tap then is held too (KDS-3).
  const markMoved = useCallback(() => {
    movedAt.current = Date.now();
  }, []);

  const beyond = making.filter((t) => (paging.pageOf.get(ticketId(t)) ?? 0) > shown);
  const pager =
    paging.pages > 1
      ? {
          pages: paging.pages,
          shown,
          beyond: beyond.length,
          newBeyond: beyond.filter((t) => newIds.has(ticketId(t))).length,
          changedBeyond: beyond.filter((t) => changeState(t, seen) === "unseen").length,
          onOldest: () => setPage(0),
          onNext: () => setPage(shown + 1),
        }
      : null;

  return (
    <main
      className="flex h-screen flex-col overflow-hidden bg-canvas text-fg"
      onPointerDownCapture={(e) => {
        touchedAt.current = Date.now();
        // A tap on a card whose change is not yet seen is seeing it (ADR-446), but not one on a button: its Start
        // or Ready, or a dish tapped done (ADR-449), since a cook may do either before reading what changed. The
        // CHANGED chip says so itself.
        const on = e.target instanceof Element ? e.target : null;
        const id = on && !on.closest("button") ? on.closest<HTMLElement>("[data-ticket]")?.dataset.ticket : undefined;
        const t = id ? making.find((m) => ticketId(m) === id) : undefined;
        if (t && changeState(t, seen) === "unseen") markSeen(t);
      }}
    >
      <BoardHeader stationName={station.name} now={now} counts={counts} sound={prefs.sound} stale={stale !== null} />
      {coming.length > 0 && <ComingStrip coming={coming} comingMore={comingMore} />}

      {chime.blocked && (
        // A tap anywhere unblocks it; this says so, and is itself that tap.
        <button
          type="button"
          onClick={chime.unblock}
          // Mustard: it asks for a tap (tokens.md).
          className="shrink-0 bg-highlight px-4 py-2 text-left text-lg font-semibold text-highlight-fg outline-offset-[-4px] outline-current focus-visible:outline-2 short:py-1.5 xl:px-5"
        >
          Sound is blocked by the browser. Tap here to turn it on, so new tickets chime.
        </button>
      )}
      {stale && (
        // The stale band (K2): mustard, since it asks to be read, not red, which is Late; and a way to try now.
        <div
          role="alert"
          className="flex shrink-0 items-center gap-3 border-b border-highlight bg-highlight-tint px-4 py-1.5 text-lg text-fg short:py-1 xl:px-5"
        >
          <WifiOffIcon aria-hidden="true" size={20} className="shrink-0 text-highlight-text" />
          <p className="min-w-0 flex-1 font-semibold">{stale}</p>
          <button
            type="button"
            onClick={reconnectNow}
            className="min-h-tap shrink-0 rounded-button border border-line-strong bg-raised px-4 text-base font-semibold outline-offset-2 outline-focus hover:bg-raised-high focus-visible:outline-2"
          >
            Retry now
          </button>
        </div>
      )}

      {!canWork && (
        <p className="shrink-0 border-b border-line bg-chrome px-4 py-1.5 text-base text-fg-3 short:py-1 xl:px-5">
          You can see the board. Starting and finishing tickets is the kitchen&apos;s.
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

      <div className="flex min-h-0 flex-1 gap-3 px-4 py-3 short:py-2 xl:gap-4 xl:px-5">
        <TicketFlow
          tickets={making}
          shown={shown}
          empty={board.data ? "Nothing to make." : ""}
          onPaging={setPaging}
          onMoved={markMoved}
          render={(t) => {
            const id = ticketId(t);
            const stage = stageOf(t);
            return (
              <TicketCard
                ticket={t}
                stage={stage}
                warnAfter={warnAfter}
                lateAfter={lateAfter}
                busy={busy === id}
                disabled={busy !== null}
                onAct={canWork ? act : null}
                onLine={canWork ? markLine : null}
                isNew={newIds.has(id)}
                chip={ticketChip(t, (n) => courseName(n))}
                skipPreparing={prefs.skipPreparing}
                changed={changeState(t, seen)}
                onSeen={markSeen}
              />
            );
          }}
        />
        <PassRail ready={cols.ready} busy={busy} disabled={busy !== null} onRecall={canWork ? recall : null}>
          {coming.length > 0 && <ComingList coming={coming} comingMore={comingMore} />}
          {pager && <BoardPager {...pager} layout="rail" />}
        </PassRail>
      </div>

      <PassStrip
        ready={cols.ready}
        busy={busy}
        disabled={busy !== null}
        onRecall={canWork ? recall : null}
        trailing={pager && <BoardPager {...pager} layout="strip" />}
      />

      <BoardFoot prefs={prefs} onPrefs={keep} onChangeStation={onChangeStation} signedIn={signedIn} />
    </main>
  );
}
