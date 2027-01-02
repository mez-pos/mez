// The expo's board (Phase 19 Task 14b2b2, ADR-453): a display chosen for an
// expo station. Every order with a ticket in the kitchen or on the pass, a
// card each, oldest first, in the station's flow (TicketFlow.tsx); each dish
// by its station and where it is; one Served per order that takes what is on
// the pass to the table, from every station's pass at once (ADR-452), with
// Undo for five seconds (ADR-450's toast). Done today, from the dock, is the
// orders served today, what went and when (ExpoDoneDrawer.tsx, ADR-593).
//
// It chimes when something reaches the pass, the expo's cue, and keeps the
// station's late reminder by the expo's own minutes. It listens to the whole
// venue (main.tsx, topicsFor): an expo hears every station.

import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import type { ExpoOrderResponse, KitchenTicketResponse, StationResponse } from "../../../shared/api-types";
import { browserStorage } from "../../../shared/auth/storage";
import { useToast } from "../../../shared/ui";
import { useClock } from "../../../shared/use-clock";
import { useMenu } from "../../../shared/use-menu";
import { courseNamer } from "../register/rail-logic";
import { paintSurface } from "../shell/home-screen";
import { useQuietHold } from "../shell/quiet";
import { SoundBlockedBand, StaleBand, useStale } from "./BoardBands";
import { BoardHeader, type SignedIn } from "./BoardHead";
import { readPrefs, surfaceOf, writePrefs, type BoardPrefs } from "./board-prefs";
import { DisplaySheet, useTicketSize } from "./DisplaySheet";
import { Dock } from "./Dock";
import { ExpoCard } from "./ExpoCard";
import { ExpoDoneDrawer } from "./ExpoDoneDrawer";
import { allUp, expoKeyMove, expoLoad, leadOf, onPass, orderHasAllergy, orderKey, passTickets, servedText, stationNames, upElsewhere } from "./expo-logic";
import { boardTakes, readKeyboard, SLOTS, writeKeyboard } from "./keys-logic";
import { emptyBoardText, moveFailure, readFailure, tapHeld, whereText } from "./kitchen-logic";
import { servedStanding } from "./move-standing";
import { useNotTaken } from "./NotTaken";
import { senderNames } from "./sender-names";
import { BoardPager, onePage, TicketFlow, type Paging } from "./TicketFlow";
import { useChime, useLateReminder } from "./use-chime";
import { useExpoBoard } from "./use-expo-board";
import { useMoves } from "./use-moves";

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

/** A Served whose Undo is offered: what it took, for Backspace to put back (ADR-592). */
interface ServedOffer {
  order: ExpoOrderResponse;
  seqs: readonly number[];
  where: string;
}

export function ExpoBoard({ station, onChangeStation, signedIn }: ExpoBoardProps) {
  const board = useExpoBoard(station.code);
  // A later course by the menu's name for it, on each ticket's chip, as a station's board names it (EK-6).
  const menu = useMenu();
  const courseName = useMemo(() => courseNamer(menu.data?.courses ?? []), [menu.data]);
  // Between services, with nothing on the board, the tablet app may update (ADR-422).
  useQuietHold(board.data === undefined || board.data.orders.length > 0);
  const now = useClock(1000);
  // The taps taken and not yet answered, sent one after another; and what of them failed (ADR-763).
  const { keep: keepTap, kept, pending, failed, error, fail } = useMoves();
  const notTaken = useNotTaken();
  // Done today, opened from the dock (ADR-593).
  const [doneOpen, setDoneOpen] = useState(false);
  const [displayOpen, setDisplayOpen] = useState(false);
  const ticketSize = useTicketSize();
  const [prefs, setPrefs] = useState<BoardPrefs>(() => readPrefs(browserStorage("local")));
  // Kept while the stations are: the query shares what did not change, so a card is drawn again only when it changes.
  const stations = board.data?.stations;
  const names = useMemo(() => stationNames(stations ? { stations } : undefined), [stations]);
  const orders = useMemo(() => board.data?.orders ?? [], [board.data]);
  const byOrder = useMemo(() => new Map(orders.map((o) => [o.order_id, o])), [orders]);
  // The card is the whole order's: an allergy on any of its tickets is the card's.
  const orderAllergy = (t: KitchenTicketResponse): boolean => {
    const o = byOrder.get(t.order_id);
    return o !== undefined && orderHasAllergy(o);
  };
  const leads = useMemo(() => orders.flatMap((o) => leadOf(o) ?? []), [orders]);
  // Every ticket's, not each order's first alone, so a name is told apart here where the stations tell it apart.
  const senders = useMemo(() => senderNames(orders.flatMap((o) => o.tickets)), [orders]);
  const warnAfter = board.data?.warn_after_minutes ?? 8;
  const lateAfter = board.data?.late_after_minutes ?? 15;
  // Something reaching the pass is the expo's cue: it chimes as a new ticket does at a station.
  const pass = useMemo(() => passTickets(board.data), [board.data]);
  const chime = useChime(prefs.sound, pass);
  // How many orders there are to serve, all up, late and waiting: said in the head, and the late reminder's count (ADR-759).
  const load = expoLoad(board.data, now, { warn: warnAfter, late: lateAfter });
  useLateReminder(prefs.sound && prefs.lateReminder, load?.late ?? null, now);
  const { stale, reconnectNow } = useStale(now);
  // A wall display serves; a person needs kitchen.work (ADR-180).
  const canWork = signedIn?.canWork ?? true;

  // When the board last moved: a tap within 700 ms of it is a double tap landing on the card that slid under
  // the finger, and is not taken (KDS-3); it says so (ADR-763).
  const movedAt = useRef(0);
  const markMoved = useCallback(() => {
    movedAt.current = Date.now();
  }, []);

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
  const [paging, setPaging] = useState<Paging>(onePage);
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

  // Served, and its Undo: what it took, named, back on the pass (ADR-452). The last Served's Undo is kept as
  // long as its toast offers it, for Backspace (ADR-592); spent once used, by key or by the toast.
  const toast = useToast();
  const [offer, setOffer] = useState<ServedOffer | null>(null);
  useEffect(() => {
    if (!offer) return;
    const spent = () => setOffer((cur) => (cur === offer ? null : cur));
    const timer = setTimeout(spent, UNDO_MS);
    // A touch anywhere spends it too: a toast closed by hand is gone, and Backspace must not undo it unseen.
    // The toast's own Undo still runs, with what it was given.
    window.addEventListener("pointerdown", spent, { capture: true, once: true });
    return () => {
      clearTimeout(timer);
      window.removeEventListener("pointerdown", spent, { capture: true });
    };
  }, [offer]);
  const offerUndo = (seqs: readonly number[], o: ExpoOrderResponse, where: string) => {
    setOffer({ order: o, seqs, where });
    toast(servedText(where, o, names), { tone: "success", durationMs: UNDO_MS, button: { label: "Undo", run: () => undo(seqs, o, where) } });
  };
  // An Undo is offered once, so it is kept by itself and not under its order, which may have a Served on its way
  // (ADR-763): the server puts back only what is served.
  const undo = (seqs: readonly number[], o: ExpoOrderResponse, where: string) => {
    if (!canWork) return;
    // Its own Served's offer, and no other: an earlier Served of the same order is not the one Backspace holds.
    setOffer((cur) => (cur?.seqs === seqs ? null : cur));
    keepTap({
      ticket: `${o.order_id}|undo|${seqs.join(",")}`,
      button: "undo",
      row: null,
      counts: false,
      goes: "pass",
      what: `${where}'s Undo`,
      before: () => "send",
      send: () => board.unserve(o, seqs),
      failed: (err) => moveFailure(err, where),
      giveBack: () => offerUndo(seqs, o, where),
    });
  };
  // A key's Served names its order, so it is not held after the board moves; a tap is (KDS-3, ADR-450).
  const runServe = (o: ExpoOrderResponse, byKey = false) => {
    if (!byKey && tapHeld(movedAt.current)) {
      notTaken.say();
      return;
    }
    const lead = o.tickets[0];
    if (!lead) return;
    const seqs = onPass(o).map((t) => t.ticket_seq);
    if (seqs.length === 0) return;
    const where = whereText(lead);
    keepTap({
      ticket: o.order_id,
      button: "serve",
      row: null,
      counts: false,
      goes: "off",
      what: where,
      before: () => servedStanding(board.latest(), o.order_id, seqs, where),
      send: () => board.serve(o, seqs).then(() => offerUndo(seqs, o, where)),
      failed: (err) => moveFailure(err, where),
    });
  };
  // One function for every card, so a card is drawn again only when it changes (TECH-19).
  const latestServe = useRef(runServe);
  useEffect(() => {
    latestServe.current = runServe;
  });
  const serve = useCallback((o: ExpoOrderResponse) => latestServe.current(o), []);

  const beyond = leads.filter((t) => (paging.pageOf.get(orderKey(t)) ?? 0) > shown);

  // The keys (EK-6, ADR-592), a station's (ADR-450) turned to the expo: 1 to 9, and 0, pick an order on the page in
  // view, the arrows step, Enter serves, Backspace is the last Served's Undo, Escape lets go. The slots show
  // once a key has been pressed, and stay on a device that has a keyboard.
  const [keyboard, setKeyboard] = useState(() => readKeyboard(browserStorage("local")));
  const [picked, setPicked] = useState<string | null>(null);
  // A pick let go because its order left: Enter then serves nothing until a new pick or Escape (KDS-38).
  const [lostPick, setLostPick] = useState(false);
  const order = leads.map(orderKey);
  const slots = leads
    .filter((t) => (paging.pageOf.get(orderKey(t)) ?? 0) === shown)
    .slice(0, SLOTS)
    .map(orderKey);
  const selected = picked !== null && order.includes(picked) ? picked : null;
  if (picked !== null && selected === null && board.data) {
    setPicked(null);
    setLostPick(true);
  }
  const keyMovedAt = useRef(0);
  const onKey = (e: KeyboardEvent) => {
    // Done today and Display are sheets over the board: its keys sleep under them, so Enter does not serve an order
    // the expo cannot see, nor Backspace undo one (ADR-455, ADR-593).
    if (doneOpen || displayOpen) return;
    const on = e.target instanceof HTMLElement ? e.target : null;
    const focus = {
      field: on !== null && (on.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(on.tagName)),
      button: on?.closest("button") != null,
      onTicket: on?.closest("[data-ticket]") != null,
    };
    if (!boardTakes(e.key, focus, selected !== null, { modifier: e.ctrlKey || e.metaKey || e.altKey, repeat: e.repeat })) return;
    // A key is a touch: the board left on a page by keys alone does not go back to the oldest under them.
    touchedAt.current = Date.now();
    if (!keyboard) {
      setKeyboard(true);
      writeKeyboard(browserStorage("local"));
    }
    // Backspace is not taken while a Served is on its way: the Undo it has is still the one before, or none (ADR-763).
    const going = kept.filter((k) => k.button === "serve").at(-1);
    if (e.key === "Backspace" && canWork && going) {
      e.preventDefault();
      notTaken.say(document.querySelector(`[data-ticket="${CSS.escape(going.ticket)}"]`));
      return;
    }
    const up = new Set(orders.filter((o) => onPass(o).length > 0).map((o) => o.order_id));
    const move = expoKeyMove(e.key, {
      order,
      slots,
      selected,
      up,
      leaving: new Set(kept.map((k) => k.ticket)),
      undo: offer?.order.order_id ?? null,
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
      const at = paging.pageOf.get(move.id) ?? 0;
      if (at !== shown) setPage(at);
      return;
    }
    if (!canWork) return;
    const sayHeld = () => notTaken.say(document.querySelector(`[data-ticket="${CSS.escape(move.id)}"]`));
    // Two presses inside the hold are one: a double Enter does not serve one order and then the next.
    if (tapHeld(keyMovedAt.current)) {
      sayHeld();
      return;
    }
    if (move.kind === "recall") {
      keyMovedAt.current = Date.now();
      if (offer) undo(offer.seqs, offer.order, offer.where);
      return;
    }
    // A bare Enter chose its order as it was pressed: just after the board moved, the first with food up may
    // be one the expo has not looked at, so it is held as a tap is (KDS-3). A named pick is not.
    const named = selected === move.id;
    if (!named && tapHeld(movedAt.current)) {
      sayHeld();
      return;
    }
    const o = byOrder.get(move.id);
    const lead = o?.tickets[0];
    if (!o || !lead) return;
    // A pick on a page not in view is shown first: Enter serves only what the expo can see.
    const at = paging.pageOf.get(move.id) ?? 0;
    if (at !== shown) {
      setPage(at);
      return;
    }
    // A picked order still cooking: Enter says so, rather than nothing.
    if (onPass(o).length === 0) {
      fail(o.order_id, `Nothing of ${whereText(lead)} is on the pass yet.`);
      return;
    }
    keyMovedAt.current = Date.now();
    // Served, the order leaves the board: the pick goes with it, and is not a pick lost to another screen
    // (KDS-38), so a bump bar's next Bump serves the next.
    if (named) {
      setPicked(null);
      setLostPick(false);
    }
    runServe(o, true);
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
  const pager =
    paging.pages > 1
      ? {
          pages: paging.pages,
          shown,
          rest: paging.goesOn.get(shown)?.where ?? null,
          beyond: beyond.length,
          newBeyond: 0,
          // Food going cold where the expo cannot see it (KDS-45, ADR-762).
          up: upElsewhere(
            orders.filter(allUp).map((o) => o.order_id),
            paging.pagesOf,
            shown,
          ),
          onOldest: () => setPage(0),
          onBack: () => setPage(Math.max(0, shown - 1)),
          onNext: () => setPage(shown + 1),
        }
      : null;

  return (
    <main
      className="flex h-screen flex-col overflow-hidden bg-canvas text-fg"
      data-ticket-size={ticketSize.size}
      onPointerDownCapture={() => {
        touchedAt.current = Date.now();
      }}
    >
      <BoardHeader stationName={station.name} now={now} load={load} sound={prefs.sound} stale={stale !== null} error={error} signedIn={signedIn} />
      {notTaken.sign}
      {chime.blocked && <SoundBlockedBand onTap={chime.unblock} what="food reaching the pass chimes" />}
      {stale && <StaleBand text={stale} onRetry={reconnectNow} />}
      {!canWork && (
        <p className="shrink-0 border-b border-line bg-chrome px-4 py-1.5 text-base text-fg-3 short:py-1 xl:px-5">
          You can see the board. Serving is the kitchen&apos;s.
        </p>
      )}
      {board.loading && <p className="px-4 pt-2 text-xl text-fg-3 xl:px-5">Loading the tickets</p>}
      {!board.loading && board.error !== null && !board.data && (
        <p role="alert" className="px-4 pt-2 text-xl text-danger xl:px-5">
          {readFailure(board.error)}
        </p>
      )}

      <div className="flex min-h-0 flex-1 px-2 pt-2">
        <TicketFlow
          label="Orders to call"
          keyOf={orderKey}
          tickets={leads}
          allergyOf={orderAllergy}
          shown={shown}
          // An empty board says why, when no orders can come: no shift is open, or the day is being closed (EK-8).
          empty={board.data ? emptyBoardText(board.data.shift, "Nothing in the kitchen or on the pass.") : ""}
          onPaging={setPaging}
          onMoved={markMoved}
          render={(t) => {
            const o = byOrder.get(t.order_id);
            if (!o) return null;
            const id = orderKey(t);
            const at = slots.indexOf(id);
            return (
              <ExpoCard
                order={o}
                names={names}
                by={senders.get(t.sent_by ?? "") ?? ""}
                warnAfter={warnAfter}
                lateAfter={lateAfter}
                busy={pending.has(o.order_id)}
                failed={failed.has(o.order_id)}
                onServe={canWork ? serve : null}
                courseName={courseName}
                slot={keyboard ? at + 1 : null}
                selected={selected === id}
              />
            );
          }}
        />
      </div>

      <Dock pager={pager && <BoardPager {...pager} />} onDone={() => setDoneOpen(true)} onDisplay={() => setDisplayOpen(true)}>
        {board.data?.more && <p className="truncate text-base text-fg-3">More orders wait: serve the oldest to see them.</p>}
      </Dock>
      <DisplaySheet
        open={displayOpen}
        onClose={() => setDisplayOpen(false)}
        size={ticketSize.size}
        onSize={ticketSize.setSize}
        prefs={prefs}
        onPrefs={keep}
        board="expo"
        canWork={canWork}
        onChangeStation={onChangeStation}
      />
      <ExpoDoneDrawer open={doneOpen} onClose={() => setDoneOpen(false)} station={station.code} names={names} />
    </main>
  );
}
