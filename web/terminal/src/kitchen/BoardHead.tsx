// The head of the kitchen's board (K1, K2; Phase 19 Task 12b, ADR-443; Phase
// 21 Task 21, ADR-758): one row, 56px (48 on a screen 820px tall or less): the
// mark, the station's name, the load, All day, the sound as a state, the
// connection, the clock and, for a cook signed in on a terminal, Lock. Coming
// next is in the dock (Dock.tsx) and in All day's panel (AllDayPanel.tsx).
//
// The station is the title because it is what a cook checks from across the
// pass: which board this is. The load is the board's state ("13 to make", "2
// late", "3 waiting"; on the expo's "20 to serve", "2 all up", ADR-759), and no
// stats: prep times are the owner's (the plan), and a cook reads tickets, not
// averages. All day is a station's alone: the expo makes nothing.
//
// All day is a button. Its line says what fits and ends "+3 more", so a busy
// hour never pushes the tickets down a 768 screen (ADR-381); opened, the whole
// list is beside the board and the line gives way to it.

import { ChefHatIcon, ListIcon, LockIcon, TriangleAlertIcon, Volume2Icon, VolumeXIcon } from "lucide-react";
import { useLayoutEffect, useRef, useState, type RefObject } from "react";
import { ConnectionIndicator } from "../../../shared/ConnectionIndicator";
import { Logo } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { clockText } from "../../../shared/venue-text";
import { allDayPanelId } from "./AllDayPanel";
import { opens } from "./Dock";
import type { ExpoLoad } from "./expo-logic";
import { allDayPortions, type AllDay, type BoardLoad } from "./kitchen-logic";

/** Who is at the board, on a terminal they signed in on (ADR-179). */
export interface SignedIn {
  name: string;
  /** Signs them out: the terminal goes back to the sign-in screen. */
  onLock: () => void;
  /** They may move tickets (kitchen.work, ADR-180); without it the board is to look at. */
  canWork: boolean;
}

interface BoardHeaderProps {
  stationName: string;
  now: number;
  /** How many tickets there are to make, or orders to serve, and how late they are (ADR-752, 9; ADR-759). Null before the board is read. */
  load: BoardLoad | ExpoLoad | null;
  /** How many of each dish are still to make, and the panel that lists them: a station's too. */
  allDay?: AllDayButtonProps;
  /** The chime is on: said in the head, so a quiet board is not taken for a broken one. */
  sound: boolean;
  /** The stale band is up under the head, with its own Retry: the head's indicator steps aside. */
  stale: boolean;
  /**
   * What failed in the last seconds, in the kitchen's words (KDS-14): here, over the station's name, the load and All
   * day, where it hides no ticket and moves none (KDS-47, ADR-764).
   */
  error: string | null;
  /** Who is signed in, and Lock for them; absent on the wall display, which nobody signs in on. */
  signedIn?: SignedIn | undefined;
}

export function BoardHeader({ stationName, now, load, allDay, sound, stale, error, signedIn }: BoardHeaderProps) {
  const time = clockText(new Date(now), null).split(" · ")[1] ?? "";
  return (
    // A minimum, not a height: the connection's 48px pill and the 1px edge are 49.
    <header className="flex min-h-14 shrink-0 items-center gap-2 border-b border-line bg-chrome px-4 max-[44rem]:px-2 short:min-h-12 xl:gap-5 xl:px-5">
      <div className="relative flex min-w-0 flex-1 items-center gap-2 self-stretch xl:gap-5">
        {/* Held upright the mark gives way first: All day and the load are what is read here. */}
        <Logo className="h-7 shrink-0 short:h-6 upright:hidden" />
        <span aria-hidden="true" className="h-8 w-px shrink-0 bg-line upright:hidden" />
        {/* A long name gives way, after All day, before the time and the connection a cook needs. */}
        <h1 className="flex min-w-0 max-w-64 items-center gap-2 font-title text-title leading-none upright:text-xl xl:text-total">
          <ChefHatIcon aria-hidden="true" size={26} className="shrink-0 text-fg-3 max-xl:hidden" />
          <span className="truncate">{stationName}</span>
        </h1>
        {load && <Load load={load} />}
        {allDay ? <AllDayButton {...allDay} covered={error !== null} /> : <span className="flex-1" />}
        {error && <FailurePlate text={error} />}
      </div>
      {/* A glyph: the words are in the dock's Display, where it is switched (ADR-752, 8). Off is in mustard, so a
          quiet board is not taken for a quiet kitchen. */}
      <span role="img" aria-label={sound ? "Sound on" : "Sound off"} className={cx("shrink-0", sound ? "text-fg-2" : "text-highlight-text")}>
        {sound ? <Volume2Icon aria-hidden="true" size={20} /> : <VolumeXIcon aria-hidden="true" size={20} />}
      </span>
      {!stale && (
        <span className="shrink-0">
          <ConnectionIndicator tight />
        </span>
      )}
      <time className="shrink-0 font-title text-xl tabular-nums">{time}</time>
      {signedIn && (
        // Its word and whose board it is, a long name cut short: their moves carry it (ADR-179). Upright, the padlock.
        <button
          type="button"
          onClick={signedIn.onLock}
          aria-label={`Lock, ${signedIn.name}`}
          className={cx(
            "flex min-h-tap min-w-tap max-w-36 shrink-0 items-center justify-center gap-2 rounded-button px-2 text-base font-semibold hover:bg-raised-high xl:max-w-56",
            focusButton,
          )}
        >
          <LockIcon aria-hidden="true" size={18} className="shrink-0" />
          <span className="truncate upright:sr-only">Lock · {signedIn.name}</span>
        </button>
      )}
    </header>
  );
}

/**
 * A failure, laid over the head's left part for its seconds. Two lines at the most, three on a narrow screen; past them the red buttons on the
 * tickets say the rest. It takes the taps it lies over, so a tap on it does not open All day unseen.
 */
function FailurePlate({ text }: { text: string }) {
  return (
    <p
      role="alert"
      className="absolute inset-x-0 inset-y-1 z-10 flex items-center gap-2 rounded-button bg-danger-fill px-3 text-base font-semibold leading-tight text-danger-fg"
    >
      <TriangleAlertIcon aria-hidden="true" size={20} className="shrink-0" />
      <span className="line-clamp-2 min-w-0 max-[44rem]:line-clamp-3 max-[44rem]:text-sm max-[44rem]:leading-[1.15]">{text}</span>
    </p>
  );
}

/** A load's first words: "13 to make" in tickets at a station, "20 to serve" in orders at the expo, "60+" past what the server sends. */
function loadWords(load: BoardLoad | ExpoLoad): { count: number; more: string; of: string; act: string } {
  if ("toServe" in load) return { count: load.toServe, more: load.more ? "+" : "", of: load.toServe === 1 ? "order" : "orders", act: "to serve" };
  return { count: load.toMake, more: "", of: load.toMake === 1 ? "ticket" : "tickets", act: "to make" };
}

/**
 * "13 to make", and of them "2 late" and "3 waiting", each in its colour and with its word, when there are any; at
 * the expo what is all up first, its own to run. Nothing with nothing to do: the board says so. From 1280px wide it is
 * the size of the clock, to be read from across the kitchen (KDS-54, ADR-767); under that the room is All day's.
 */
function Load({ load }: { load: BoardLoad | ExpoLoad }) {
  const { count, more, of, act } = loadWords(load);
  const allUp = "allUp" in load ? load.allUp : 0;
  if (count === 0) return null;
  return (
    <p className="ml-1 flex shrink-0 items-center gap-1.5 whitespace-nowrap text-base font-semibold tabular-nums xl:gap-2 xl:text-xl">
      <span>
        {count}
        {more}
        <span className="sr-only"> {of}</span>
        {/* At the narrowest the board is drawn, the number is its word's room; the two beside it keep theirs. */}
        <span className="max-[44rem]:sr-only"> {act}</span>
      </span>
      {allUp > 0 && <span className={cx(loadChip, "bg-chip-success-bg text-chip-success-fg")}>{allUp} all up</span>}
      {load.late > 0 && <span className={cx(loadChip, "bg-chip-danger-bg text-chip-danger-fg")}>{load.late} late</span>}
      {load.waiting > 0 && <span className={cx(loadChip, "bg-chip-warning-bg text-chip-warning-fg")}>{load.waiting} waiting</span>}
    </p>
  );
}

const loadChip = "rounded-tight px-1.5 py-0.5 font-bold xl:px-2";

interface AllDayButtonProps {
  /** Undefined until the board has been read: the button is its words. */
  counts: readonly AllDay[] | undefined;
  /** Its panel is open beside the board. */
  open: boolean;
  onToggle: (byKey: boolean) => void;
  /** The button, to take the focus back when the panel is shut by a key. */
  buttonRef: RefObject<HTMLButtonElement>;
}

/** All day, in the head's one line: how many of each dish are still to make, most first, as far as they fit. A tap opens the whole list. */
function AllDayButton({ counts, open, onToggle, buttonRef, covered }: AllDayButtonProps & { covered: boolean }) {
  const portions = allDayPortions(counts ?? []);
  return (
    <div className="@container min-w-18 flex-1">
      <button
        ref={buttonRef}
        type="button"
        // What fits is for the eye: a screen reader hears how many, and reads the list in the panel.
        aria-label={counts ? `All day, ${portions} ${portions === 1 ? "dish" : "dishes"} to make` : "All day"}
        // Under a failure's words Tab goes past it, and a focus already on it is not dropped.
        tabIndex={covered ? -1 : undefined}
        aria-expanded={open}
        aria-controls={open ? allDayPanelId : undefined}
        onClick={opens(onToggle)}
        className={cx(
          "flex min-h-tap min-w-tap max-w-full items-center gap-2 rounded-button px-2 text-base hover:bg-raised-high",
          focusButton,
          // Open, the list is beside the board: the button is its words alone, where they were.
          open ? "bg-selected" : "w-full",
        )}
      >
        <span className="flex shrink-0 items-center gap-1.5 text-meta font-semibold uppercase text-fg-3">
          <ListIcon aria-hidden="true" size={16} className="shrink-0" />
          <span className="whitespace-nowrap @max-[8rem]:hidden">All day</span>
        </span>
        {!open && counts && counts.length > 0 && <AllDayLine counts={counts} portions={portions} />}
      </button>
    </div>
  );
}

/** One row that never wraps: a dish past its end is hidden whole and counted, not cut in half. */
function AllDayLine({ counts, portions }: { counts: readonly AllDay[]; portions: number }) {
  const line = useRef<HTMLSpanElement>(null);
  const cut = useOverflowCount(line, counts.map((c) => `${c.qty} ${c.name}`).join("\n"));
  // No room for even the first: how many dishes there are to make, beside the words, and none named.
  const none = cut === counts.length;
  return (
    <>
      <span ref={line} className={cx("relative flex min-w-0 flex-1 gap-x-4 overflow-hidden", none && "order-last")}>
        {counts.map((c, i) => (
          <span key={c.name} className={cx("shrink-0 whitespace-nowrap text-fg-2", i >= counts.length - cut && "invisible")}>
            <span className="font-bold tabular-nums text-fg">{c.qty}</span> {c.name}
          </span>
        ))}
      </span>
      {/* One width whatever it says, so the row it leaves does not change as it does (useOverflowCount): a width of
          each one's own could fit a dish and not fit it, turn about, for ever. */}
      {cut > 0 && (
        <span className={cx("w-16 min-w-8 whitespace-nowrap tabular-nums", none ? "font-bold text-fg" : "text-right text-fg-3")}>
          {none ? portions : `+${cut} more`}
        </span>
      )}
    </>
  );
}

/**
 * How many of a row's items run past its end. Measured before the paint, when
 * the fonts arrive and when the row's width changes. A hidden item keeps its
 * place, so hiding one moves nothing; the count that appears narrows the row
 * by one width whatever it says, which can only hide more, so it settles.
 */
function useOverflowCount(list: RefObject<HTMLElement | null>, measure: string): number {
  const [cut, setCut] = useState(0);
  useLayoutEffect(() => {
    const el = list.current;
    if (!el) return;
    let live = true;
    const count = () => {
      if (!live) return;
      const items = Array.from(el.children) as HTMLElement[];
      setCut(items.filter((item) => item.offsetLeft + item.offsetWidth > el.clientWidth + 1).length);
    };
    count();
    void document.fonts?.ready.then(count);
    const watch = typeof ResizeObserver === "undefined" ? null : new ResizeObserver(count);
    watch?.observe(el);
    return () => {
      live = false;
      watch?.disconnect();
    };
  }, [list, measure]);
  return cut;
}
