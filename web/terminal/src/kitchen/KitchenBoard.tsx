// Station layouts share the same tickets, line actions, undo and permissions.
// Paged keeps the original flow and pass. Cards and Lanes scroll instead.
//
// Kept, where the design draws nothing (rule 4): the station's name as the
// title, the all-day counts in a strip under it, and Recall on each ready
// ticket. A new ticket is started before it is marked ready here; the server
// would take a bump from new too (ADR-175). Where the venue has no expo
// station, the pass serves its own tickets too (EK-1, ADR-580).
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
import { useToast } from "../../../shared/ui";
import { useClock } from "../../../shared/use-clock";
import { useMenu } from "../../../shared/use-menu";
import { courseNamer } from "../register/rail-logic";
import { BoardFoot, type SignedIn } from "./BoardFoot";
import { DisplaySheet, useTicketSize } from "./DisplaySheet";
import { DoneDrawer } from "./DoneDrawer";
import { SoundBlockedBand, StaleBand, useStale } from "./BoardBands";
import { BoardHeader, ComingStrip } from "./BoardHead";
import { ComingList, ComingSheet } from "./ComingNext";
import {
  groupByTable,
  noArrivals,
  noteArrivals,
  readLayout,
  readPrefs,
  surfaceOf,
  ticketId,
  writeLayout,
  writePrefs,
  type Arrived,
  type BoardLayout,
  type BoardPrefs,
  type Portion,
} from "./board-prefs";
import { paintSurface } from "../shell/home-screen";
import { useQuietHold } from "../shell/quiet";
import {
  allDay,
  allVoided,
  boardColumns,
  comingFolded,
  comingRows,
  emptyBoardText,
  holdsTickets,
  isLanding,
  isNewTicket,
  lastToPass,
  lineFailure,
  moveFailure,
  readFailure,
  servesOwnPass,
  stageOf,
  tapHeld,
  ticketChip,
  timerTone,
  toMake,
  whereText,
  type CardStage,
} from "./kitchen-logic";
import { PassCard, PassRail, PassStrip, type PassMove } from "./PassRail";
import { TicketCard } from "./TicketCard";
import { BoardPager, TicketFlow, type Paging } from "./TicketFlow";
import { useChime, useLateReminder } from "./use-chime";
import { changeState, readSeen, withSeen, writeSeen, type Seen } from "./seen-changes";
import { boardTakes, keyMove, readKeyboard, SLOTS, writeKeyboard } from "./keys-logic";
import { boardUndoAt, offeredAt, putBack, withOffer, withoutOffer, type UndoOffer, type UndoOffers } from "./undo-logic";
import { useKitchenBoard } from "./use-kitchen-board";

/** One dish on a ticket, as the board reads it. */

/** How long a move's Undo is offered (ADR-450). */
const UNDO_MS = 5000;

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
  // The move on its way, when it was tapped on the pass: its button says Serving or Recalling (PassRail.tsx).
  const [passMove, setPassMove] = useState<PassMove | null>(null);
  const [error, setError] = useState<string | null>(null);
  // The done drawer, opened from the foot (ADR-455).
  const [doneOpen, setDoneOpen] = useState(false);
  // How this display draws its board, opened from the foot (ADR-743).
  const [displayOpen, setDisplayOpen] = useState(false);
  const [layout, setLayout] = useState(() => readLayout(browserStorage("local")));
  const ticketSize = useTicketSize();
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
    if (fresh) setArrived((a) => noteArrivals(a, fresh, now, board.data?.tickets ?? fresh));
  }

  // Since when the server has been silent: after ten seconds the board says it may be out of date (KDS-2).
  const { stale, reconnectNow } = useStale(now);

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
  // back to the till's surface: the choice of station keeps the board's, and
  // StationBoard gives the till's back when the kitchen is left (KDS-18).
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
  const [paging, setPaging] = useState<Paging>({ pages: 1, pageOf: new Map(), room: 0 });
  const shown = Math.min(page, paging.pages - 1);
  if (page > shown) setPage(shown);
  // Below 1280 Coming next's strip folds to a count in the head while the board pages, and comes back when
  // the page has room for it (EK-3, ADR-586). Its height as drawn: 40 until it is, more than it ever is.
  const [stripHeight, setStripHeight] = useState(40);
  const stripWatch = useRef<ResizeObserver | null>(null);
  const comingStrip = useCallback((el: HTMLDivElement | null) => {
    stripWatch.current?.disconnect();
    stripWatch.current = null;
    if (!el || typeof ResizeObserver === "undefined") return;
    // From 1280 the strip is not drawn (the rail has the list): a height of 0 is not its height. Rounded up, as
    // the room is down, so a fraction of a pixel never brings it back to a board it would page (ADR-586).
    const watch = new ResizeObserver(() => {
      const height = Math.ceil(el.getBoundingClientRect().height);
      if (height > 0) setStripHeight(height);
    });
    watch.observe(el);
    stripWatch.current = watch;
  }, []);
  const [comingFold, setComingFold] = useState(false);
  const folded = layout === "Paged" && comingFolded(comingFold, paging.pages, paging.room, stripHeight);
  if (folded !== comingFold) setComingFold(folded);
  const [comingOpen, setComingOpen] = useState(false);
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
  // Those arriving now, seen to land once (EK-8, ADR-594): a reload's first read lands nothing, nor a ticket back
  // in New Orders from elsewhere on the board.
  const landingIds = useMemo(() => new Set(cols.fresh.map(ticketId).filter((id) => isLanding(arrived.landed.get(id), now))), [cols.fresh, arrived, now]);
  // The station's own times (ADR-447); a kitchen's until the board is read.
  const warnAfter = board.data?.warn_after_minutes ?? 8;
  const lateAfter = board.data?.late_after_minutes ?? 15;
  // How many to make are late now, by the station's times: the late reminder's count (ADR-448).
  // A ticket whose every dish was voided has nothing to make: never late (KDS-43, ADR-533).
  const lateNow = working
    ? working.filter((t) => !allVoided(t) && timerTone(now - Date.parse(t.sent_at), { warn: warnAfter, late: lateAfter }) === "late").length
    : null;
  useLateReminder(prefs.sound && prefs.lateReminder, lateNow, now);
  // A wall display moves its tickets; a person needs kitchen.work (ADR-180).
  const canWork = signedIn?.canWork ?? true;
  const menu = useMenu();
  const courseName = useMemo(() => courseNamer(menu.data?.courses ?? []), [menu.data]);
  // Nobody else serves where the venue has no expo station: the pass that made it does (EK-1, ADR-580).
  const canServe = canWork && servesOwnPass(menu.data?.stations);
  const coming = comingRows(board.data?.coming ?? [], courseName);
  const comingMore = board.data?.coming_more ?? 0;
  // With the station's Skip preparing on (ADR-451, KDS-20), New Orders go straight to the pass: the server
  // takes a bump from new (ADR-175), for a drink made in thirty seconds (KDS-17).
  const skipPreparing = board.data?.skip_preparing ?? false;
  const acts: Readonly<Record<CardStage, (t: KitchenTicketResponse) => Promise<void>>> = {
    fresh: skipPreparing ? board.bump : board.start,
    preparing: board.bump,
    ready: board.recall,
  };

  // A move that takes a cook's work back says so for five seconds, with Undo (ADR-450): a ticket marked
  // ready by a wet tap, or recalled by one, is put back as it was, in place of asking for a second tap.
  const toast = useToast();
  const readies = (stage: CardStage) => stage === "preparing" || (stage === "fresh" && skipPreparing);
  // That Undo is on the ticket, where it went (EK-4, ADR-587): on its place on the pass after Ready, beside
  // its card's button after a recall. One per ticket, gone after five seconds or at its ticket's next move.
  const [offers, setOffers] = useState<UndoOffers>(() => new Map());
  // Said to a screen reader as the toast said it, now that the Undo is on the ticket and no toast speaks.
  const [said, setSaid] = useState("");
  // The recalls' offers already placed, on their card or in the toast (below), by ticket and move: each key is
  // a move's own, so one placed is never placed again, and the set is a day's recalls at most.
  const placed = useRef(new Set<string>());
  const offerTimers = useRef(new Set<ReturnType<typeof setTimeout>>());
  useEffect(() => {
    const timers = offerTimers.current;
    return () => timers.forEach(clearTimeout);
  }, []);
  const offerUndo = (id: string, offer: UndoOffer, words: string) => {
    setOffers((m) => withOffer(m, id, offer));
    setSaid(words);
    const timer = setTimeout(() => {
      offerTimers.current.delete(timer);
      // Undo goes and Recall (or a widened Start) takes its place: a tap aimed at Undo as it goes is held, as
      // a tap is after the board moves (KDS-3).
      movedAt.current = Date.now();
      setOffers((m) => withoutOffer(m, id, offer.move));
    }, UNDO_MS);
    offerTimers.current.add(timer);
  };
  // A ticket moved again on this screen, or undone: its earlier Undo is spent. The status line is cleared too,
  // so "T6 marked ready" said again after an Undo is heard again, the region's words having changed.
  const spendOffer = (id: string) => {
    setOffers((m) => withoutOffer(m, id));
    setSaid("");
  };
  // What an Undo, offered by a toast made earlier, reads at the time it is tapped: the board as it is now.
  const busyRef = useRef(busy);
  const latestBoard = useRef({ making, ready: cols.ready });
  useEffect(() => {
    busyRef.current = busy;
    latestBoard.current = { making, ready: cols.ready };
  });
  // Each ticket's moves, counted: an Undo is for the move it was offered after, and not once the ticket has
  // moved again, here by another tap or a key (an older toast still showing), or on another screen.
  const moves = useRef(new Map<string, number>());
  // A ticket readied by its last dish (ADR-451) is undone with that dish: back as it was, the dish still to make.
  const undo = (t: KitchenTicketResponse, stage: CardStage, move: number, dish?: Portion) => {
    const id = ticketId(t);
    if (busyRef.current !== null || !canWork) return;
    spendOffer(id);
    const where = whereText(t);
    const now = latestBoard.current;
    const still = stage === "ready" ? now.making.some((m) => ticketId(m) === id) : now.ready.some((r) => ticketId(r) === id);
    if (moves.current.get(id) !== move || !still) {
      setError(`${where} has moved since: nothing to undo.`);
      return;
    }
    moves.current.set(id, move + 1);
    setBusy(id);
    setError(null);
    // Ready undone is the ticket back as it was: new, or picked up again; a recall undone is on the pass again.
    if (stage === "ready") {
      board
        .bump(t)
        .catch((err: unknown) => setError(moveFailure(err, where)))
        .finally(() => setBusy(null));
      return;
    }
    // Not a recall, which sends it back to be made again with its dishes to make: the Ready undone (ADR-597).
    putBack({
      recall: () => board.unready(t),
      dish: dish ? { name: dish.name, takeBack: () => board.markLine(t, dish.id, false, dish.unit) } : null,
      start: stage === "preparing" ? () => board.start(t) : null,
    })
      .then((left) => {
        if (left.length > 0) setError(`${where} is back on the board, ${left.join(", ")}.`);
      })
      .catch((err: unknown) => setError(moveFailure(err, where)))
      .finally(() => setBusy(null));
  };
  // `clear`: every dish voided, so the ticket goes off the board (or the pass) and never onto it (KDS-43, ADR-533).
  const run = (t: KitchenTicketResponse, stage: CardStage, held = true, clear = stage !== "ready" && allVoided(t)) => {
    if (held && tapHeld(movedAt.current)) return;
    const id = ticketId(t);
    const move = (moves.current.get(id) ?? 0) + 1;
    moves.current.set(id, move);
    spendOffer(id);
    setBusy(id);
    if (stage === "ready") setPassMove("recall");
    setError(null);
    // Every dish voided: Clear takes it off the board and never onto the pass; nothing to undo (KDS-43, ADR-533).
    const clearing = clear;
    (clearing ? board.clear(t) : acts[stage](t))
      .then(() => {
        if (clearing) {
          toast(`${whereText(t)} cleared`);
          return;
        }
        // Its Undo where it went (ADR-587): on the pass after Ready, beside its card's button after a recall.
        const where = whereText(t);
        const undoIt = () => undo(t, stage, move);
        if (readies(stage)) offerUndo(id, { place: "pass", move, where, run: undoIt }, `${where} marked ready`);
        else if (stage === "ready") offerUndo(id, { place: "board", move, where, run: undoIt }, `${where} back on the board`);
      })
      .catch((err: unknown) => setError(moveFailure(err, whereText(t))))
      .finally(() => {
        setBusy(null);
        setPassMove(null);
      });
  };
  // One function for every card, so a card is drawn again only when it
  // changes, and not every second with the clock (TECH-19).
  const latestRun = useRef(run);
  useEffect(() => {
    latestRun.current = run;
  });
  const act = useCallback((t: KitchenTicketResponse, stage: CardStage) => latestRun.current(t, stage), []);
  // On the pass, a ticket voided since it was ready is cleared, not recalled: nothing to run (ADR-534).
  const recall = useCallback((t: KitchenTicketResponse) => latestRun.current(t, "ready", true, allVoided(t)), []);
  // From the done drawer (ADR-455): closed first, so the toast and its Undo, or an error, are in view. The
  // drawer holds a tap after its own list moves; the board's hold is for the board's.
  const recallFromDrawer = useCallback((t: KitchenTicketResponse) => {
    setDoneOpen(false);
    latestRun.current(t, "ready", false, false);
  }, []);
  // A dish done, or not after all (ADR-449): one move at a time, held after the board moves, like a ticket's.
  // At a station that readies with the last dish, that dish's tap is the ticket's Ready, with its Undo (ADR-451).
  const runLine = (t: KitchenTicketResponse, line: Portion) => {
    if (tapHeld(movedAt.current)) return;
    const id = ticketId(t);
    const stage = stageOf(t);
    setBusy(id);
    setError(null);
    board
      .markLine(t, line.id, !line.done, line.unit)
      .then((next) => {
        const readied = !line.done && next.tickets.some((n) => ticketId(n) === id && n.status === "ready");
        if (!readied) return;
        // Only a tap that moved the ticket is a move: one that left it on the board leaves an older Undo as it was.
        const move = (moves.current.get(id) ?? 0) + 1;
        moves.current.set(id, move);
        const where = whereText(t);
        offerUndo(id, { place: "pass", move, where, run: () => undo(t, stage, move, line) }, `${where} marked ready`);
      })
      .catch((err: unknown) => setError(lineFailure(err, line.name, whereText(t))))
      .finally(() => setBusy(null));
  };
  const latestLine = useRef(runLine);
  useEffect(() => {
    latestLine.current = runLine;
  });
  const markLine = useCallback((t: KitchenTicketResponse, line: Portion) => latestLine.current(t, line), []);
  // Served from the pass, where no expo serves (EK-1, ADR-580): off every screen's pass to the table, and
  // Undo for five seconds puts it back, as the expo's Served (ADR-452). Held after the board moves, as a tap.
  const undoServe = (t: KitchenTicketResponse, move: number) => {
    const id = ticketId(t);
    if (busyRef.current !== null || !canWork) return;
    const where = whereText(t);
    // Moved since (back on the pass from another screen, or tapped again): the Undo is for the Served it followed.
    if (moves.current.get(id) !== move || latestBoard.current.ready.some((r) => ticketId(r) === id)) {
      setError(`${where} has moved since: nothing to undo.`);
      return;
    }
    moves.current.set(id, move + 1);
    setBusy(id);
    setError(null);
    board
      .unserve(t)
      .catch((err: unknown) => setError(moveFailure(err, where)))
      .finally(() => setBusy(null));
  };
  const runServe = (t: KitchenTicketResponse) => {
    if (tapHeld(movedAt.current)) return;
    const id = ticketId(t);
    const where = whereText(t);
    const move = (moves.current.get(id) ?? 0) + 1;
    moves.current.set(id, move);
    spendOffer(id);
    setBusy(id);
    setPassMove("serve");
    setError(null);
    board
      .serve(t)
      .then(() => toast(`${where} served`, { tone: "success", durationMs: UNDO_MS, button: { label: "Undo", run: () => undoServe(t, move) } }))
      .catch((err: unknown) => setError(moveFailure(err, where)))
      .finally(() => {
        setBusy(null);
        setPassMove(null);
      });
  };
  const latestServe = useRef(runServe);
  useEffect(() => {
    latestServe.current = runServe;
  });
  const serve = useCallback((t: KitchenTicketResponse) => latestServe.current(t), []);
  // A change seen, by one function for every card (TECH-19); kept on the device as it changes.
  const markSeen = useCallback((t: KitchenTicketResponse) => setSeen((prev) => withSeen(prev, t)), []);
  useEffect(() => writeSeen(browserStorage("local"), seen), [seen]);
  // The flow says when any card moved (a ticket reflowed, a page turned): a tap then is held too (KDS-3).
  const markMoved = useCallback(() => {
    movedAt.current = Date.now();
  }, []);

  const beyond = making.filter((t) => (paging.pageOf.get(ticketId(t)) ?? 0) > shown);

  // The keys (ADR-450): a keyboard or a bump bar picks a ticket by its slot, 1 to 9 and 0 on the page in view, or
  // steps to it, and moves it as its button would. The slots show once a key has been pressed, and stay on
  // a device that has a keyboard.
  const [keyboard, setKeyboard] = useState(() => readKeyboard(browserStorage("local")));
  const [picked, setPicked] = useState<string | null>(null);
  // A pick let go because its ticket left: Enter then moves nothing until a new pick or Escape (KDS-38).
  const [lostPick, setLostPick] = useState(false);
  const slots = making
    .filter((t) => (paging.pageOf.get(ticketId(t)) ?? 0) === shown)
    .slice(0, SLOTS)
    .map(ticketId);
  const scrollBoard = useRef<HTMLDivElement>(null);
  const selected = picked !== null && making.some((t) => ticketId(t) === picked) ? picked : null;
  // A pick whose ticket left the board is let go, so an Undo that brings it back does not bring the pick;
  // and the board remembers it let go, so the next Enter does not move the first ticket instead (KDS-38).
  if (picked !== null && selected === null && board.data) {
    setPicked(null);
    setLostPick(true);
  }
  const keyMovedAt = useRef(0);
  const onKey = (e: KeyboardEvent) => {
    // The drawer and Display are sheets over the board: its keys sleep under them, so Backspace does not recall
    // a ticket the cook cannot see (ADR-455), and Display's arrows choose a layout, not a ticket.
    if (doneOpen || displayOpen) return;
    const on = e.target instanceof HTMLElement ? e.target : null;
    const focus = {
      field: on !== null && (on.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(on.tagName)),
      button: on?.closest("button") != null,
      // Space and Enter on a dish must never trigger the picked ticket's bulk action.
      onTicket: on?.closest("[data-ticket]") != null && !on.closest("[data-dish]"),
    };
    if (!boardTakes(e.key, focus, selected !== null, { modifier: e.ctrlKey || e.metaKey || e.altKey, repeat: e.repeat })) return;
    // A key is a touch: the board left on a page by keys alone does not go back to the oldest under them.
    touchedAt.current = Date.now();
    if (!keyboard) {
      setKeyboard(true);
      writeKeyboard(browserStorage("local"));
    }
    const lastOne = lastToPass(cols.ready);
    const move = keyMove(e.key, {
      order: making.map(ticketId),
      slots,
      selected,
      // The one put on the pass last, not the rail's first: the rail is oldest first (EK-1).
      lastReady: lastOne ? ticketId(lastOne) : null,
      lost: lostPick,
    });
    if (!move) return;
    e.preventDefault();
    if (move.kind === "clear") {
      setPicked(null);
      setLostPick(false);
      return;
    }
    if (move.kind === "select") {
      setPicked(move.id);
      const target = Array.from(scrollBoard.current?.querySelectorAll<HTMLElement>("[data-ticket]") ?? []).find((el) => el.dataset.ticket === move.id);
      target?.scrollIntoView({ block: "nearest", inline: "nearest" });
      setLostPick(false);
      const page = paging.pageOf.get(move.id) ?? 0;
      if (page !== shown) setPage(page);
      return;
    }
    if (busy !== null || !canWork) return;
    // Two presses inside the hold are one: a double Enter does not take a ticket from New past Preparing.
    if (tapHeld(keyMovedAt.current)) return;
    keyMovedAt.current = Date.now();
    if (move.kind === "recall") {
      const t = cols.ready.find((r) => ticketId(r) === move.id);
      // Backspace on a ticket voided since it was ready clears it, as the pass's button does (ADR-534).
      if (t) run(t, "ready", false, allVoided(t));
      return;
    }
    const t = making.find((m) => ticketId(m) === move.id);
    if (!t) return;
    // A pick on a page not in view is shown first: Enter moves only what the cook can see.
    const page = paging.pageOf.get(move.id) ?? 0;
    if (page !== shown) {
      setPage(page);
      return;
    }
    run(t, stageOf(t), false);
  };
  const latestKey = useRef(onKey);
  useEffect(() => {
    latestKey.current = onKey;
  });
  useEffect(() => {
    const listen = (e: KeyboardEvent) => latestKey.current(e);
    window.addEventListener("keydown", listen);
    return () => window.removeEventListener("keydown", listen);
  }, []);
  // A recall's Undo is on its card when the card starts on the page in view; on another page the toast has
  // it, saying which (ADR-587). Placed once, when the board has measured where the ticket fell.
  useEffect(() => {
    for (const [id, offer] of offers) {
      const key = `${id}#${offer.move}`;
      if (offer.place !== "board" || placed.current.has(key)) continue;
      const page = paging.pageOf.get(id);
      const at = boardUndoAt(page, shown);
      if (at === "wait") continue;
      placed.current.add(key);
      if (at === "toast") {
        toast(`${offer.where} back on the board, page ${(page ?? 0) + 1}`, { durationMs: UNDO_MS, button: { label: "Undo", run: offer.run } });
      }
    }
  }, [offers, paging.pageOf, shown, toast]);

  const pager =
    paging.pages > 1
      ? {
          pages: paging.pages,
          shown,
          beyond: beyond.length,
          newBeyond: beyond.filter((t) => newIds.has(ticketId(t))).length,
          changedBeyond: beyond.filter((t) => changeState(t, seen) === "unseen").length,
          onOldest: () => setPage(0),
          onBack: () => setPage(Math.max(0, shown - 1)),
          onNext: () => setPage(shown + 1),
        }
      : null;

  const renderTicket = (t: KitchenTicketResponse) => {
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
        slot={keyboard ? slots.indexOf(id) + 1 || null : null}
        selected={selected === id}
        isNew={newIds.has(id)}
        landing={landingIds.has(id)}
        chip={ticketChip(t, (n) => courseName(n))}
        skipPreparing={skipPreparing}
        changed={changeState(t, seen)}
        onSeen={markSeen}
        onUndo={offeredAt(offers, id, "board")}
      />
    );
  };
  const workingCard = (t: KitchenTicketResponse) => (
    <div key={ticketId(t)} data-ticket={ticketId(t)} className="min-w-0">
      {renderTicket(t)}
    </div>
  );
  const readyCard = (t: KitchenTicketResponse) => {
    const id = ticketId(t);
    return (
      <PassCard
        key={id}
        detailed
        ticket={t}
        busy={busy === id ? passMove : null}
        disabled={busy !== null}
        onRecall={canWork ? recall : null}
        onServe={canServe ? serve : null}
        onUndo={offeredAt(offers, id, "pass")}
      />
    );
  };
  const empty = board.data ? emptyBoardText(board.data.shift, "Nothing to make.") : "";
  const lane = (title: string, tickets: readonly KitchenTicketResponse[], ready = false) => (
    <section aria-label={title} className="flex min-h-0 min-w-64 flex-1 flex-col rounded-card border border-line bg-chrome">
      <h2 className="flex justify-between px-3 py-2 font-title text-xl">
        {title}
        <span className="tabular-nums">{tickets.length}</span>
      </h2>
      <div className="grid min-h-0 content-start gap-3 overflow-y-auto px-2 pb-2">
        {tickets.map(ready ? readyCard : workingCard)}
        {!tickets.length && <p className="px-1 text-base text-fg-3">{ready ? "The pass is clear." : empty}</p>}
      </div>
    </section>
  );

  const chooseLayout = (next: BoardLayout) => {
    // The one already chosen, tapped again: the flow stays as it is and would not report its pages a second time.
    if (next === layout) return;
    setLayout(next);
    writeLayout(browserStorage("local"), next);
    setPage(0);
    setPaging({ pages: 1, pageOf: new Map(), room: 0 });
    setPicked(null);
    markMoved();
  };

  return (
    <main
      className="flex h-screen flex-col overflow-hidden bg-canvas text-fg"
      data-ticket-size={ticketSize.size}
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
      <BoardHeader
        stationName={station.name}
        now={now}
        counts={counts}
        sound={prefs.sound}
        stale={stale !== null}
        coming={folded && coming.length > 0 ? { count: coming.length + comingMore, onOpen: () => setComingOpen(true) } : null}
      />
      {coming.length > 0 && !folded && (
        <div ref={comingStrip} className="shrink-0">
          <ComingStrip wide={layout !== "Paged"} coming={coming} comingMore={comingMore} />
        </div>
      )}

      {/* A move whose Undo is on its ticket, said as its toast said it (ADR-587). */}
      <p role="status" className="sr-only">
        {said}
      </p>
      {chime.blocked && <SoundBlockedBand onTap={chime.unblock} what="new tickets chime" />}
      {stale && <StaleBand text={stale} onRetry={reconnectNow} />}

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

      {layout === "Cards" ? (
        <div
          ref={scrollBoard}
          key="cards"
          className="grid min-h-0 flex-1 grid-cols-[repeat(auto-fill,minmax(min(100%,var(--ticket)),1fr))] content-start items-start gap-3 overflow-y-auto p-3"
        >
          {making.map(workingCard)}
          {cols.ready.map(readyCard)}
          {!making.length && !cols.ready.length && <p className="col-span-full text-xl text-fg-3">{empty}</p>}
        </div>
      ) : layout === "Lanes" ? (
        <div ref={scrollBoard} key="lanes" className="flex min-h-0 flex-1 gap-3 overflow-x-auto p-3">
          {lane(
            "New",
            making.filter((t) => stageOf(t) === "fresh"),
          )}
          {(!skipPreparing || cols.preparing.length > 0) &&
            lane(
              "Preparing",
              making.filter((t) => stageOf(t) === "preparing"),
            )}
          {lane("Ready", cols.ready, true)}
        </div>
      ) : (
        <>
          <div className="flex min-h-0 flex-1 gap-3 px-4 py-3 short:py-2 xl:gap-4 xl:px-5">
            <TicketFlow
              tickets={making}
              shown={shown}
              // An empty board says why, when no orders can come: no shift is open, or the day is being closed (EK-8).
              empty={empty}
              onPaging={setPaging}
              onMoved={markMoved}
              render={renderTicket}
            />
            <PassRail
              ready={cols.ready}
              busy={busy}
              passMove={passMove}
              disabled={busy !== null}
              onRecall={canWork ? recall : null}
              onServe={canServe ? serve : null}
              offers={offers}
            >
              {coming.length > 0 && <ComingList coming={coming} comingMore={comingMore} />}
              {pager && <BoardPager {...pager} layout="rail" />}
            </PassRail>
          </div>
          <PassStrip
            ready={cols.ready}
            busy={busy}
            passMove={passMove}
            disabled={busy !== null}
            onRecall={canWork ? recall : null}
            onServe={canServe ? serve : null}
            offers={offers}
            trailing={pager && <BoardPager {...pager} layout="strip" />}
          />
        </>
      )}
      <BoardFoot
        prefs={prefs}
        onPrefs={keep}
        onChangeStation={onChangeStation}
        signedIn={signedIn}
        onDone={() => setDoneOpen(true)}
        onDisplay={() => setDisplayOpen(true)}
      />
      <DisplaySheet
        open={displayOpen}
        onClose={() => setDisplayOpen(false)}
        layout={{ chosen: layout, onChoose: chooseLayout }}
        size={ticketSize.size}
        onSize={ticketSize.setSize}
      />
      <ComingSheet open={comingOpen} onClose={() => setComingOpen(false)} coming={coming} comingMore={comingMore} />
      <DoneDrawer
        open={doneOpen}
        onClose={() => setDoneOpen(false)}
        station={station.code}
        busy={busy}
        disabled={busy !== null}
        onRecall={canWork ? recallFromDrawer : null}
      />
    </main>
  );
}
