// A station's board: its tickets to make in one flow, oldest first, which pages
// and never scrolls (TicketFlow.tsx, ADR-442). The one board there is: Lanes
// and Cards (ADR-743) are gone, and a display that kept either starts on this
// (ADR-752, 10; ADR-759).
//
// Kept, where the design draws nothing (rule 4): the station's name as the
// title, the all-day counts in the head, and Recall on each ready ticket. A new
// ticket is started before it is marked ready here; the server would take a
// bump from new too (ADR-175). Where the venue has no expo station, the pass
// serves its own tickets too (EK-1, ADR-580).
//
// Between the head and the dock there are the tickets (ADR-752) and, while it
// is open, All day's panel beside them, where what is coming next is listed
// (AllDayPanel.tsx, ADR-758). The pass and the pages are in the dock at the
// foot (Dock.tsx), and what the display is set to, its station, its sounds and
// night, on which it starts (D11), in the sheet Display opens there
// (DisplaySheet.tsx, ADR-381).

import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import type { KitchenTicketResponse, StationResponse } from "../../../shared/api-types";
import { browserStorage } from "../../../shared/auth/storage";
import { useToast } from "../../../shared/ui";
import { useClock } from "../../../shared/use-clock";
import { useMenu } from "../../../shared/use-menu";
import { courseNamer } from "../register/rail-logic";
import { AllDayPanel, useAllDay } from "./AllDayPanel";
import { DisplaySheet, useTicketSize } from "./DisplaySheet";
import { DoneDrawer } from "./DoneDrawer";
import { SoundBlockedBand, StaleBand, useStale } from "./BoardBands";
import { BoardHeader, type SignedIn } from "./BoardHead";
import { ComingCount } from "./ComingNext";
import { Dock } from "./Dock";
import { DockPass } from "./DockPass";
import { PassList } from "./PassList";
import { groupByTable, noArrivals, noteArrivals, readPrefs, surfaceOf, ticketId, writePrefs, type Arrived, type BoardPrefs, type Portion } from "./board-prefs";
import { paintSurface } from "../shell/home-screen";
import { useQuietHold } from "../shell/quiet";
import {
  allDay,
  allVoided,
  boardColumns,
  boardLoad,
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
  toMake,
  whereText,
  type CardStage,
} from "./kitchen-logic";
import { senderNames } from "./sender-names";
import { TicketCard } from "./TicketCard";
import { BoardPager, onePage, TicketFlow, type Paging } from "./TicketFlow";
import { useChime, useLateReminder } from "./use-chime";
import { changeState, readSeen, withSeen, writeSeen, type Seen } from "./seen-changes";
import { comingToPass, leavingOf, type Tap } from "./move-queue";
import { dishStanding, movedSinceText, ticketStanding, undoStanding, type TicketAsk } from "./move-standing";
import { NotTakenProvider, useNotTaken } from "./NotTaken";
import { boardTakes, keyMove, readKeyboard, SLOTS, writeKeyboard } from "./keys-logic";
import { backAsks, boardUndoAt, offeredAt, putBack, withOffer, withoutOffer, type UndoOffer, type UndoOffers } from "./undo-logic";
import { useKitchenBoard } from "./use-kitchen-board";
import { useMoves } from "./use-moves";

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
  // The taps taken and not yet answered, sent one after another; and what of them failed (ADR-763).
  const { keep: keepTap, kept, pending, failed, error, fail } = useMoves();
  const notTaken = useNotTaken();
  // The done drawer, opened from the dock (ADR-455).
  const [doneOpen, setDoneOpen] = useState(false);
  // The pass as a list, opened from a small ticket in the dock, and at which (ADR-767).
  const [passOpen, setPassOpen] = useState<{ at: string | null } | null>(null);
  // What this display is set to, opened from the dock (ADR-743, ADR-752).
  const [displayOpen, setDisplayOpen] = useState(false);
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
  // landing on the card that slid under the finger, and is not taken (KDS-3); it says so (ADR-763).
  const movedAt = useRef(0);
  const order = useMemo(() => [cols.fresh, cols.preparing, cols.ready].map((c) => c.map(ticketId).join(",")).join("|"), [cols]);
  useEffect(() => {
    movedAt.current = Date.now();
  }, [order]);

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
  const counts = working && allDay(working);
  // Everyone with a ticket here, those on the pass too, so a name on a card does not change as another is made.
  const senders = useMemo(() => senderNames(board.data?.tickets ?? []), [board.data]);
  // One flow, oldest first, or an order's tickets together at the place of its first.
  const making = useMemo(() => {
    const all = toMake(board.data);
    return prefs.groupByTable ? groupByTable(all) : all;
  }, [board.data, prefs.groupByTable]);
  // Which page of the board is in view (TicketFlow measures how many there are). A page that is
  // gone is gone: the board does not jump back to it when more tickets come.
  const [page, setPage] = useState(0);
  const [paging, setPaging] = useState<Paging>(onePage);
  const shown = Math.min(page, paging.pages - 1);
  if (page > shown) setPage(shown);
  // All day's panel, with Coming next under it, beside the board (ADR-752, 9).
  const day = useAllDay();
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
  // How many there are to make, late and waiting, by the station's times: said in the head (ADR-752, 9), and the
  // late reminder's count (ADR-448).
  const load = working ? boardLoad(working, now, { warn: warnAfter, late: lateAfter }) : null;
  useLateReminder(prefs.sound && prefs.lateReminder, load?.late ?? null, now);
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
  // Takes a ticket's tap (ADR-763). A second on the same button is the first's; one on a ticket already on its way
  // is not taken, and says so.
  const take = (tap: Tap): boolean => {
    const taken = keepTap(tap);
    if (taken === "closed") notTaken.say();
    return taken === "kept";
  };
  const held = (): boolean => {
    if (!tapHeld(movedAt.current)) return false;
    notTaken.say();
    return true;
  };
  // Each ticket's moves, counted: an Undo is for the move it was offered after, and not once the ticket has
  // moved again, here by another tap or a key (an older toast still showing), or on another screen.
  const moves = useRef(new Map<string, number>());
  // A ticket readied by its last dish (ADR-451) is undone with that dish: back as it was, the dish still to make.
  const undo = (t: KitchenTicketResponse, stage: CardStage, move: number, dish?: Portion) => {
    const id = ticketId(t);
    if (!canWork) return;
    const where = whereText(t);
    if (moves.current.get(id) !== move) {
      spendOffer(id);
      fail(id, movedSinceText(where));
      return;
    }
    const putItBack = () =>
      // Ready undone is the ticket back as it was: new, or picked up again; a recall undone is on the pass again.
      stage === "ready"
        ? board.bump(t)
        : // Not a recall, which sends it back to be made again with its dishes to make: the Ready undone (ADR-597).
          putBack({
            recall: () => board.unready(t),
            dish: dish ? { name: dish.name, takeBack: () => board.markLine(t, dish.id, false, dish.unit) } : null,
            start: stage === "preparing" ? () => board.start(t) : null,
          }).then((left) => {
            if (left.length > 0) fail(id, `${where} is back on the board, ${left.join(", ")}.`);
          });
    const taken = take({
      ticket: id,
      button: "undo",
      row: null,
      counts: false,
      goes: stage === "ready" ? "pass" : "off",
      what: `${where}'s Undo`,
      before: () => undoStanding(board.latest(), t, stage === "ready" ? "recall" : "ready", where),
      send: putItBack,
      failed: (err) => moveFailure(err, where),
      giveBack: () => {
        const again = { place: stage === "ready" ? "board" : "pass", move: move + 1, where, run: () => undo(t, stage, move + 1, dish) } as const;
        offerUndo(id, again, "");
      },
    });
    if (!taken) return;
    spendOffer(id);
    moves.current.set(id, move + 1);
  };
  // What a ticket's button asks, by where it was tapped: for the look it is given as its turn comes.
  const askOf = (stage: CardStage, clear: boolean, fromDrawer: boolean): TicketAsk => {
    if (clear) return "clear";
    if (stage === "ready") return fromDrawer ? "recallDone" : "recall";
    if (stage === "preparing") return "ready";
    return skipPreparing ? "readyNew" : "start";
  };
  // `clear`: every dish voided, so the ticket goes off the board (or the pass) and never onto it (KDS-43, ADR-533).
  const run = (t: KitchenTicketResponse, stage: CardStage, clear = stage !== "ready" && allVoided(t), fromDrawer = false) => {
    const id = ticketId(t);
    const where = whereText(t);
    const move = (moves.current.get(id) ?? 0) + 1;
    const send = acts[stage];
    const readied = readies(stage);
    const taken = take({
      ticket: id,
      button: stage === "ready" ? "recall" : clear ? "clear" : readied ? "ready" : "start",
      row: null,
      counts: false,
      goes: clear || stage === "ready" ? "off" : readied ? "pass" : null,
      what: where,
      before: () => ticketStanding(board.latest(), t, askOf(stage, clear, fromDrawer), where),
      send: () =>
        (clear ? board.clear(t) : send(t)).then(() => {
          // Nothing to undo (KDS-43, ADR-533).
          if (clear) {
            toast(`${where} cleared`);
            return;
          }
          // Its Undo where it went (ADR-587): on the pass after Ready, beside its card's button after a recall.
          const undoIt = () => undo(t, stage, move);
          if (readied) offerUndo(id, { place: "pass", move, where, run: undoIt }, `${where} marked ready`);
          else if (stage === "ready") offerUndo(id, { place: "board", move, where, run: undoIt }, `${where} back on the board`);
        }),
      failed: (err) => moveFailure(err, where),
    });
    if (!taken) return;
    moves.current.set(id, move);
    spendOffer(id);
  };
  // A tap is held just after the board moves, where a key, which names its ticket, is not.
  const tapped = (t: KitchenTicketResponse, stage: CardStage, clear?: boolean) => {
    if (!held()) run(t, stage, clear);
  };
  // One function for every card, so a card is drawn again only when it
  // changes, and not every second with the clock (TECH-19).
  const latestRun = useRef({ run, tapped, held });
  useEffect(() => {
    latestRun.current = { run, tapped, held };
  });
  const act = useCallback((t: KitchenTicketResponse, stage: CardStage) => latestRun.current.tapped(t, stage), []);
  // On the pass, a ticket voided since it was ready is cleared, not recalled: nothing to run (ADR-534).
  const recall = useCallback((t: KitchenTicketResponse) => latestRun.current.tapped(t, "ready", allVoided(t)), []);
  // From the done drawer (ADR-455): closed first, so the toast and its Undo, or an error, are in view. The
  // drawer holds a tap after its own list moves; the board's hold is for the board's.
  const recallFromDrawer = useCallback((t: KitchenTicketResponse) => {
    setDoneOpen(false);
    latestRun.current.run(t, "ready", false, true);
  }, []);
  // A dish done, or not after all (ADR-449): kept as a ticket's move is, and held after the board moves.
  // At a station that readies with the last dish, that dish's tap is the ticket's Ready, with its Undo (ADR-451).
  const runLine = (t: KitchenTicketResponse, line: Portion) => {
    if (held()) return;
    const id = ticketId(t);
    const stage = stageOf(t);
    const where = whereText(t);
    take({
      ticket: id,
      button: null,
      row: line.row,
      counts: line.count !== null,
      goes: null,
      what: `${line.name} on ${where}`,
      before: () => dishStanding(board.latest(), t, line, !line.done, where),
      send: () =>
        board.markLine(t, line.id, !line.done, line.unit).then((next) => {
          const readied = !line.done && next.tickets.some((n) => ticketId(n) === id && n.status === "ready");
          if (!readied) return;
          // Only a tap that moved the ticket is a move: one that left it on the board leaves an older Undo as it was.
          const move = (moves.current.get(id) ?? 0) + 1;
          moves.current.set(id, move);
          offerUndo(id, { place: "pass", move, where, run: () => undo(t, stage, move, line) }, `${where} marked ready`);
        }),
      failed: (err) => lineFailure(err, line.name, where),
    });
  };
  const latestLine = useRef(runLine);
  useEffect(() => {
    latestLine.current = runLine;
  });
  const markLine = useCallback((t: KitchenTicketResponse, line: Portion) => latestLine.current(t, line), []);
  // Served from the pass, where no expo serves (EK-1, ADR-580): off every screen's pass to the table, and
  // Undo for five seconds puts it back, as the expo's Served (ADR-452). Held after the board moves, as a tap.
  const offerUnserve = (t: KitchenTicketResponse, where: string, move: number) =>
    toast(`${where} served`, { tone: "success", durationMs: UNDO_MS, button: { label: "Undo", run: () => undoServe(t, move) } });
  const undoServe = (t: KitchenTicketResponse, move: number) => {
    const id = ticketId(t);
    if (!canWork) return;
    const where = whereText(t);
    // Moved since (back on the pass from another screen, or tapped again): the Undo is for the Served it followed.
    if (moves.current.get(id) !== move) {
      fail(id, movedSinceText(where));
      return;
    }
    const taken = take({
      ticket: id,
      button: "undo",
      row: null,
      counts: false,
      goes: "pass",
      what: `${where}'s Undo`,
      before: () => undoStanding(board.latest(), t, "serve", where),
      send: () => board.unserve(t),
      failed: (err) => moveFailure(err, where),
      giveBack: () => offerUnserve(t, where, move + 1),
    });
    if (taken) moves.current.set(id, move + 1);
  };
  const runServe = (t: KitchenTicketResponse) => {
    const id = ticketId(t);
    const where = whereText(t);
    const move = (moves.current.get(id) ?? 0) + 1;
    const taken = take({
      ticket: id,
      button: "serve",
      row: null,
      counts: false,
      goes: "off",
      what: where,
      before: () => ticketStanding(board.latest(), t, "serve", where),
      send: () => board.serve(t).then(() => offerUnserve(t, where, move)),
      failed: (err) => moveFailure(err, where),
    });
    if (!taken) return;
    moves.current.set(id, move);
    spendOffer(id);
  };
  const latestServe = useRef(runServe);
  useEffect(() => {
    latestServe.current = runServe;
  });
  const serve = useCallback((t: KitchenTicketResponse) => {
    if (!latestRun.current.held()) latestServe.current(t);
  }, []);
  // The pass as a list. Opening it is held as a tap is: a small ticket may have just taken a Recall's place. From it
  // a move is the pass's own, and it is closed first and holds by its own movement, as the done drawer is.
  const openPass = useCallback((at: string | null) => {
    if (!latestRun.current.held()) setPassOpen({ at });
  }, []);
  const recallFromList = useCallback((t: KitchenTicketResponse) => {
    setPassOpen(null);
    latestRun.current.run(t, "ready", allVoided(t));
  }, []);
  const serveFromList = useCallback((t: KitchenTicketResponse) => {
    setPassOpen(null);
    latestServe.current(t);
  }, []);
  // A change seen, by one function for every card (TECH-19); kept on the device as it changes.
  const markSeen = useCallback((t: KitchenTicketResponse) => setSeen((prev) => withSeen(prev, t)), []);
  useEffect(() => writeSeen(browserStorage("local"), seen), [seen]);
  // The flow says when any card moved (a ticket reflowed, a page turned): a tap then is held too (KDS-3).
  const markMoved = useCallback(() => {
    movedAt.current = Date.now();
  }, []);

  // All day opened or shut: the board is narrower or wider and its tickets move, so a tap just after is held (KDS-3).
  // A key that opened it from the dock has lost its button, and one that shut it from the panel too: the focus goes
  // to the panel, and to the head's All day.
  const allDayButton = useRef<HTMLButtonElement>(null);
  const [dayTakesFocus, setDayTakesFocus] = useState(false);
  const showDay = (open: boolean, takesFocus = false) => {
    setDayTakesFocus(takesFocus);
    day.setOpen(open);
    markMoved();
  };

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
  const selected = picked !== null && making.some((t) => ticketId(t) === picked) ? picked : null;
  // A pick whose ticket left the board is let go, so an Undo that brings it back does not bring the pick;
  // and the board remembers it let go, so the next Enter does not move the first ticket instead (KDS-38).
  if (picked !== null && selected === null && board.data) {
    setPicked(null);
    setLostPick(true);
  }
  const keyMovedAt = useRef(0);
  const onKey = (e: KeyboardEvent) => {
    // The drawer, the pass's list and Display are sheets over the board: its keys sleep under them, so Backspace does not recall a
    // ticket the cook cannot see (ADR-455), and Display's arrows choose a size, not a ticket. All day's panel is
    // beside it and covers nothing, so they stay awake.
    if (doneOpen || passOpen || displayOpen) return;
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
    // Backspace is not taken while a ticket is on its way to the pass: the last there is still the one before it, or
    // none (ADR-763). It says so over the ticket that is.
    const coming = comingToPass(kept);
    if (e.key === "Backspace" && canWork && coming) {
      e.preventDefault();
      notTaken.say(document.querySelector(`[data-ticket="${CSS.escape(coming.ticket)}"]`));
      return;
    }
    const leaving = leavingOf(kept);
    const lastOne = lastToPass(cols.ready.filter((t) => !leaving.has(ticketId(t))));
    const move = keyMove(e.key, {
      order: making.map(ticketId),
      slots,
      selected,
      leaving,
      // The one put on the pass last, not the pass's first: the pass is oldest first (EK-1).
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
      setLostPick(false);
      const page = paging.pageOf.get(move.id) ?? 0;
      if (page !== shown) setPage(page);
      return;
    }
    if (!canWork) return;
    // Two presses inside the hold are one: a double Enter does not take a ticket from New past Preparing.
    if (tapHeld(keyMovedAt.current)) {
      notTaken.say(document.querySelector(`[data-${move.kind === "recall" ? "pass" : "ticket"}="${CSS.escape(move.id)}"]`));
      return;
    }
    keyMovedAt.current = Date.now();
    if (move.kind === "recall") {
      const t = cols.ready.find((r) => ticketId(r) === move.id);
      if (!t) return;
      const asks = backAsks(offers, move.id, allVoided(t));
      if (typeof asks === "object") asks.undo();
      else run(t, "ready", asks === "clear");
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
    run(t, stageOf(t));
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
          rest: paging.goesOn.get(shown)?.where ?? null,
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
        by={senders.get(t.sent_by ?? "") ?? ""}
        warnAfter={warnAfter}
        lateAfter={lateAfter}
        busy={pending.get(id)?.button ?? null}
        rows={pending.get(id)?.rows ?? null}
        failed={failed.get(id) ?? null}
        onAct={canWork ? act : null}
        onLine={canWork ? markLine : null}
        slot={keyboard ? slots.indexOf(id) + 1 : null}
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
        load={load}
        allDay={{ counts, open: day.open, onToggle: () => showDay(!day.open), buttonRef: allDayButton }}
        sound={prefs.sound}
        stale={stale !== null}
        error={error}
        signedIn={signedIn}
      />

      {/* A move whose Undo is on its ticket, said as its toast said it (ADR-587). */}
      <p role="status" className="sr-only">
        {said}
      </p>
      {notTaken.sign}
      {chime.blocked && <SoundBlockedBand onTap={chime.unblock} what="new tickets chime" />}
      {stale && <StaleBand text={stale} onRetry={reconnectNow} />}

      {!canWork && (
        <p className="shrink-0 border-b border-line bg-chrome px-4 py-1.5 text-base text-fg-3 short:py-1 xl:px-5">
          You can see the board. Starting and finishing tickets is the kitchen&apos;s.
        </p>
      )}

      {board.loading && <p className="px-4 pt-2 text-xl text-fg-3 xl:px-5">Loading the tickets</p>}
      {!board.loading && board.error !== null && !board.data && (
        <p role="alert" className="px-4 pt-2 text-xl text-danger xl:px-5">
          {readFailure(board.error)}
        </p>
      )}

      <div className="flex min-h-0 flex-1">
        {/* 8px round the tickets, as between them, and none under them: each keeps 8 of its own but a column's last (ADR-757). */}
        <div className="flex min-h-0 min-w-0 flex-1 px-2 pt-2">
          <NotTakenProvider value={notTaken.say}>
            <TicketFlow
              tickets={making}
              shown={shown}
              // An empty board says why, when no orders can come: no shift is open, or the day is being closed (EK-8).
              empty={board.data ? emptyBoardText(board.data.shift, "Nothing to make.") : ""}
              onPaging={setPaging}
              onMoved={markMoved}
              render={renderTicket}
            />
          </NotTakenProvider>
        </div>
        {day.open && (
          <AllDayPanel
            counts={counts}
            coming={coming}
            comingMore={comingMore}
            takesFocus={dayTakesFocus}
            onClose={(byKey) => {
              showDay(false);
              if (byKey) allDayButton.current?.focus();
            }}
          />
        )}
      </div>
      <Dock pager={pager && <BoardPager {...pager} />} onDone={() => setDoneOpen(true)} onDisplay={() => setDisplayOpen(true)}>
        <DockPass
          ready={cols.ready}
          pending={pending}
          failed={failed}
          onRecall={canWork ? recall : null}
          onServe={canServe ? serve : null}
          onOpen={openPass}
          onMoved={markMoved}
          offers={offers}
        />
        {/* Listed in the panel while that is open: the pass has its room. */}
        {!day.open && <ComingCount coming={coming} comingMore={comingMore} onOpen={(byKey) => showDay(true, byKey)} />}
      </Dock>
      <DisplaySheet
        open={displayOpen}
        onClose={() => setDisplayOpen(false)}
        size={ticketSize.size}
        onSize={ticketSize.setSize}
        prefs={prefs}
        onPrefs={keep}
        board="station"
        canWork={canWork}
        onChangeStation={onChangeStation}
      />
      <PassList
        open={passOpen}
        onClose={() => setPassOpen(null)}
        ready={cols.ready}
        pending={pending}
        failed={failed}
        onRecall={canWork ? recallFromList : null}
        onServe={canServe ? serveFromList : null}
        offers={offers}
      />
      <DoneDrawer open={doneOpen} onClose={() => setDoneOpen(false)} station={station.code} pending={pending} onRecall={canWork ? recallFromDrawer : null} />
    </main>
  );
}
