// The head of the kitchen's board (K1, K2; Phase 19 Task 12b, ADR-443): one
// row, 56px (48 on a screen 820px tall or less): the mark, the station's name,
// the all-day counts, the sound as a state, the connection, the clock and, for
// a cook signed in on a terminal, Lock. Coming next is in the dock (Dock.tsx,
// ADR-752).
//
// The station is the title because it is what a cook checks from across the
// pass: which board this is. The all-day counts sit in the head, not under it,
// so they cost the tickets no height. No stats: prep times are the owner's
// (the plan), and a cook reads tickets, not averages.
//
// All day holds to one line and ends "+3 more" when its dishes do not fit, so
// a busy hour never pushes the tickets down a 768 screen (ADR-381).

import { ChefHatIcon, LockIcon, Volume2Icon, VolumeXIcon } from "lucide-react";
import { useLayoutEffect, useRef, useState, type ReactNode, type RefObject } from "react";
import { ConnectionIndicator } from "../../../shared/ConnectionIndicator";
import { Logo } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { clockText } from "../../../shared/venue-text";
import type { AllDay } from "./kitchen-logic";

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
  /** How many of each dish are still to make, most first. */
  counts: readonly AllDay[];
  /** The chime is on: said in the head, so a quiet board is not taken for a broken one. */
  sound: boolean;
  /** The stale band is up under the head, with its own Retry: the head's indicator steps aside. */
  stale: boolean;
  /** Who is signed in, and Lock for them; absent on the wall display, which nobody signs in on. */
  signedIn?: SignedIn | undefined;
}

export function BoardHeader({ stationName, now, counts, sound, stale, signedIn }: BoardHeaderProps) {
  const time = clockText(new Date(now), null).split(" · ")[1] ?? "";
  return (
    // A minimum, not a height: the connection's 48px pill and the 1px edge are 49.
    <header className="flex min-h-14 shrink-0 items-center gap-2 border-b border-line bg-chrome px-4 short:min-h-12 xl:gap-5 xl:px-5">
      <Logo className="h-7 shrink-0 short:h-6" />
      <span aria-hidden="true" className="h-8 w-px shrink-0 bg-line" />
      {/* A long name gives way, after All day, before the time and the connection a cook needs. */}
      <h1 className="flex min-w-0 max-w-64 items-center gap-2 font-title text-total leading-none">
        <ChefHatIcon aria-hidden="true" size={26} className="shrink-0 text-fg-3" />
        <span className="truncate">{stationName}</span>
      </h1>
      {counts.length > 0 ? <AllDayCounts counts={counts} /> : <span className="flex-1" />}
      {/* A glyph: the words are in the dock's Display, where it is switched (ADR-752, 8). Off is in mustard, so a
          quiet board is not taken for a quiet kitchen. */}
      <span role="img" aria-label={sound ? "Sound on" : "Sound off"} className={cx("shrink-0", sound ? "text-fg-2" : "text-highlight-text")}>
        {sound ? <Volume2Icon aria-hidden="true" size={20} /> : <VolumeXIcon aria-hidden="true" size={20} />}
      </span>
      {!stale && (
        <span className="shrink-0">
          <ConnectionIndicator />
        </span>
      )}
      <time className="shrink-0 font-title text-xl tabular-nums">{time}</time>
      {signedIn && (
        // Its word and whose board it is, a long name cut short: their moves carry it (ADR-179).
        <button
          type="button"
          onClick={signedIn.onLock}
          aria-label={`Lock, ${signedIn.name}`}
          className={cx(
            "flex min-h-tap max-w-36 shrink-0 items-center gap-2 rounded-button px-2 text-base font-semibold hover:bg-raised-high xl:max-w-56",
            focusButton,
          )}
        >
          <LockIcon aria-hidden="true" size={18} className="shrink-0" />
          <span className="truncate">Lock · {signedIn.name}</span>
        </button>
      )}
    </header>
  );
}

/** How many of each dish are still to make, most first, in the head's one line. */
function AllDayCounts({ counts }: { counts: readonly AllDay[] }) {
  const items = counts.map((c) => ({
    key: c.name,
    node: (
      <>
        <span className="font-bold tabular-nums text-highlight-text">{c.qty}</span> {c.name}
      </>
    ),
  }));
  return <Strip label="All day" items={items} measure={counts.map((c) => `${c.qty} ${c.name}`).join("\n")} />;
}

interface StripProps {
  label: string;
  items: readonly { key: string; node: ReactNode }[];
  /** Changes when the items' words do, so the line is measured again. */
  measure: string;
}

function Strip({ label, items, measure }: StripProps) {
  const list = useRef<HTMLUListElement>(null);
  const cut = useOverflowCount(list, measure);
  return (
    <section aria-label={label} className="flex min-w-0 flex-1 items-baseline gap-x-4 text-lg">
      <h2 className="shrink-0 text-meta font-semibold uppercase text-fg-3">{label}</h2>
      {/* One row that never wraps: an item past its end is hidden whole and counted, not cut in half. */}
      <ul ref={list} className="relative flex min-w-0 flex-1 gap-x-5 overflow-hidden short:gap-x-4">
        {items.map((item, i) => (
          // The first is always shown: on a crowded head it ends in "…" at the row's end, never cut mid-letter.
          <li key={item.key} className={cx("shrink-0 whitespace-nowrap", i === 0 && "max-w-full truncate", i > 0 && i >= items.length - cut && "invisible")}>
            {item.node}
          </li>
        ))}
      </ul>
      {cut > 0 && <span className="shrink-0 font-semibold whitespace-nowrap text-fg-3">+{cut} more</span>}
    </section>
  );
}

/**
 * How many of a row's items, after the first, run past its end. Measured
 * before the paint, when the fonts arrive and when the row's width changes. A
 * hidden item keeps its place, so hiding one moves nothing; a "+N more" that
 * appears narrows the row, which can only hide more, so it settles.
 */
function useOverflowCount(list: RefObject<HTMLElement | null>, measure: string): number {
  const [cut, setCut] = useState(0);
  useLayoutEffect(() => {
    const el = list.current;
    if (!el) return;
    let live = true;
    const count = () => {
      if (!live) return;
      const items = Array.from(el.children).slice(1) as HTMLElement[];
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
