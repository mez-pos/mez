// The head of the kitchen's board (K1, K2; Phase 19 Task 12b, ADR-443): one
// row, 56px (48 on a screen 820px tall or less): the mark, the station's name,
// the all-day counts, the sound as a state, the connection, and the clock. Then,
// under 1280px and only when a later course is held back, Coming next as a
// strip (from 1280 it is in the pass rail); while that board pages, the strip
// folds to a count in the head that opens its list (EK-3, ADR-586).
//
// The station is the title because it is what a cook checks from across the
// pass: which board this is. The all-day counts sit in the head, not under it,
// so they cost the tickets no height. No stats: prep times are the owner's
// (the plan), and a cook reads tickets, not averages.
//
// A strip holds to one line and ends "+3 more" when its items do not fit, so
// a busy hour never pushes the tickets down a 768 screen (ADR-381).

import { ChefHatIcon, Volume2Icon, VolumeXIcon } from "lucide-react";
import { browserStorage } from "../../../shared/auth/storage";
import { useLayoutEffect, useRef, useState, type ReactNode, type RefObject } from "react";
import { ConnectionIndicator } from "../../../shared/ConnectionIndicator";
import { Logo } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { clockText } from "../../../shared/venue-text";
import { clickedByPointer } from "./keys-logic";
import type { AllDay, ComingRow } from "./kitchen-logic";

const dishSizes = [75, 90, 100, 115, 130, 150];
interface BoardHeaderProps {
  layoutPicker?: ReactNode;
  stationName: string;
  now: number;
  /** How many of each dish are still to make, most first. */
  counts: readonly AllDay[];
  /** The chime is on: said in the head, so a quiet board is not taken for a broken one. */
  sound: boolean;
  /** The stale band is up under the head, with its own Retry: the head's indicator steps aside. */
  stale: boolean;
  /**
   * Coming next folded to its count under 1280px, while the board pages (ADR-586): how many courses wait,
   * and what opens their list. Null where its strip or the rail shows it.
   */
  coming?: { count: number; onOpen: () => void } | null;
}

export function BoardHeader({ layoutPicker, stationName, now, counts, sound, stale, coming = null }: BoardHeaderProps) {
  const header = useRef<HTMLElement>(null);
  const [size, setSize] = useState(() => {
    try {
      const stored = Number(browserStorage("local")?.getItem("mez.kitchen.font"));
      return dishSizes.includes(stored) ? stored : 100;
    } catch {
      return 100;
    }
  });
  useLayoutEffect(() => {
    const board = header.current?.closest("main");
    if (!board) return;
    board.style.setProperty("--text-kitchen", "calc(clamp(24px, 0.5rem + 2vmin, 30px) * var(--text-scale) * " + size / 100 + ")");
    try {
      browserStorage("local")?.setItem("mez.kitchen.font", String(size));
    } catch {
      /* Session only */
    }
  }, [size]);
  const time = clockText(new Date(now), null).split(" · ")[1] ?? "";
  return (
    // A minimum, not a height: the connection's 48px pill and the 1px edge are 49.
    <header ref={header} className="flex min-h-14 shrink-0 flex-wrap items-center gap-2 border-b border-line bg-chrome px-4 short:min-h-12 xl:gap-5 xl:px-5">
      <Logo className="h-7 shrink-0 short:h-6" />
      <span aria-hidden="true" className="h-8 w-px shrink-0 bg-line" />
      {/* A long name gives way, after All day, before the time and the connection a cook needs. */}
      <h1 className="flex min-w-0 max-w-64 items-center gap-2 font-title text-total leading-none">
        <ChefHatIcon aria-hidden="true" size={26} className="shrink-0 text-fg-3" />
        <span className="truncate">{stationName}</span>
      </h1>
      {counts.length > 0 ? <AllDayCounts counts={counts} /> : <span className="flex-1" />}
      {layoutPicker}
      <select
        aria-label="Dish text size"
        className="min-h-tap rounded-button border border-line-strong bg-raised px-2 font-semibold text-fg"
        value={size}
        onChange={(e) => setSize(Number(e.target.value))}
      >
        {dishSizes.map((n) => (
          <option key={n} value={n}>
            Aa {n}%
          </option>
        ))}
      </select>
      {coming && (
        // After All day, what is still to come: the count, its list a tap away. Only where the strip would be.
        // Words and a count, no glyph: at 1024 the 26px are All day's first dish, whole.
        <button
          type="button"
          onClick={(e) => {
            // Opened by a tap, its sheet gives the focus back to the page, so a bump bar's Enter after is the
            // board's, not the sheet again (EK-9, ADR-598).
            if (clickedByPointer(e)) e.currentTarget.blur();
            coming.onOpen();
          }}
          aria-haspopup="dialog"
          aria-label={`Coming next, ${coming.count} ${coming.count === 1 ? "course" : "courses"}`}
          className={cx(
            "flex min-h-tap shrink-0 items-center gap-2 rounded-button border border-line-strong bg-raised px-3 text-base font-semibold hover:bg-raised-high ink:border-fg-muted xl:hidden",
            focusButton,
          )}
        >
          Coming next
          <span className="tabular-nums text-fg-3">{coming.count}</span>
        </button>
      )}
      <span className={cx("flex shrink-0 items-center gap-1.5 text-base font-semibold", sound ? "text-fg-2" : "text-fg-3")}>
        {sound ? <Volume2Icon aria-hidden="true" size={18} /> : <VolumeXIcon aria-hidden="true" size={18} />}
        {/* With the count beside All day, the glyph says it below 1280 (the foot's Sound says it in words): the
            70px keeps All day's first dish whole at 1024. */}
        <span className={cx(coming && "max-xl:sr-only")}>{sound ? "Sound on" : "Sound off"}</span>
      </span>
      {!stale && (
        <span className="shrink-0">
          <ConnectionIndicator />
        </span>
      )}
      <time className="shrink-0 font-title text-xl tabular-nums">{time}</time>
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
  return <Strip label="All day" items={items} measure={counts.map((c) => `${c.qty} ${c.name}`).join("\n")} inline className="text-lg" />;
}

interface ComingStripProps {
  wide?: boolean;
  coming: readonly ComingRow[];
  /** How many more courses wait behind the ones listed. */
  comingMore: number;
}

/** Coming next under 1280px wide, where there is no pass rail for it. Only drawn with rows. */
export function ComingStrip({ coming, comingMore, wide }: ComingStripProps) {
  const items = coming.map((c) => ({
    key: c.id,
    node: (
      // Inline, not a flex row: the strip's first item ends in "…" on a narrow head, as All day's does.
      <>
        <span className="font-bold">{c.where}</span>{" "}
        <span className="ml-1 rounded-tight bg-chip-neutral-bg px-2 text-sm font-bold text-chip-neutral-fg">{c.course}</span>{" "}
        <span className="ml-1 text-fg-2">{c.items}</span>
      </>
    ),
  }));
  const measure = coming.map((c) => `${c.id} ${c.course} ${c.items}`).join("\n");
  // From 1280px Coming next is in the pass rail (PassRail.tsx): the strip is for a narrower board.
  return <Strip label="Coming next" items={items} more={comingMore} measure={measure} className={wide ? "text-base" : "text-base xl:hidden"} />;
}

interface StripProps {
  label: string;
  items: readonly { key: string; node: ReactNode }[];
  /** Items the server holds back beyond the list: added to the count the line ends with. */
  more?: number;
  /** Changes when the items' words do, so the line is measured again. */
  measure: string;
  /** In a row of its own, or inside the head. */
  inline?: boolean;
  /** The strip's type size, and where it shows. */
  className: string;
}

function Strip({ label, items, more = 0, measure, inline = false, className }: StripProps) {
  const list = useRef<HTMLUListElement>(null);
  const cut = useOverflowCount(list, measure);
  const count = cut + more;
  return (
    <section
      aria-label={label}
      className={cx(
        "flex items-baseline gap-x-4",
        inline ? "min-w-0 flex-1" : "shrink-0 border-b border-line bg-chrome px-4 py-1.5 short:py-1 xl:px-5",
        className,
      )}
    >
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
      {count > 0 && <span className="shrink-0 font-semibold whitespace-nowrap text-fg-3">+{count} more</span>}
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
