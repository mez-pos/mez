// A table wider than its card (Phase 19 Task 18c4a, ADR-484;
// components.md). It scrolls sideways inside this box, and the box says so:
// a shade on each edge with more of the table beyond it, the column that
// names a row held in place as the rest scroll under it, and, while it
// scrolls, a region under the table's name that a keyboard can reach and
// move with the arrow keys. scroll-box.css draws the held column and the
// near shade; this draws the far one.
//
// Back office and the Z-report only, like DataTable, so not in ui/index.ts.

import { useLayoutEffect, useRef, useState, type CSSProperties, type ReactNode, type RefObject } from "react";
import { cx } from "./cx";
import { focusButton } from "./focus";
import { depthOf, edgesOf, sameView, scrollsDown, still, type View } from "./scroll-cue";

export interface ScrollBoxProps {
  /** The table's name, which the box takes as a region while it scrolls. */
  label: string;
  /** One table, the box's for as long as the box is drawn. */
  children: ReactNode;
  /** Columns held in place: 2 where a rank comes before the row's name. No row's first cell may span columns then. */
  hold?: 1 | 2;
  /** What is behind the table, which a held cell shows once the rest scrolls under it: a card's ground, or the page's. */
  ground?: "card" | "page";
  /** The look around the table: a card's border and ground. */
  className?: string;
  /** The scrolling box's own: a height a row's menu opens in, a limit with its border. */
  boxClassName?: string;
}

export function ScrollBox({ label, children, hold = 1, ground = "card", className, boxClassName }: ScrollBoxProps) {
  const box = useRef<HTMLDivElement>(null);
  const view = useView(box);
  const [focused, setFocused] = useState(false);
  // Kept while it has the focus, so a box that comes to fit as the screen turns does not drop it.
  const reachable = view.start || view.end || view.down || focused;
  return (
    <div
      data-scroll-cue={hold}
      data-ground={ground}
      data-scrolled={view.start ? "" : undefined}
      style={hold === 2 ? ({ "--held-first": `${view.first}px` } as CSSProperties) : undefined}
      className={cx("relative min-w-0", className)}
    >
      <div
        ref={box}
        role={reachable ? "region" : undefined}
        aria-label={reachable ? label : undefined}
        // A tab stop only while there is somewhere to scroll: a table that fits is not one.
        tabIndex={reachable ? 0 : undefined}
        onFocus={(e) => setFocused(e.target === e.currentTarget)}
        onBlur={() => setFocused(false)}
        // Positioned, so what only a screen reader hears, which is absolute, is clipped with the table.
        className={cx("relative overflow-x-auto", focusButton, boxClassName)}
      >
        {children}
      </div>
      {view.end && <div aria-hidden="true" data-scroll-shade="" style={{ top: view.top, right: view.right, height: view.height }} />}
    </div>
  );
}

/** Reads the box as it scrolls and as it, its table or the table's first column changes size. */
function useView(ref: RefObject<HTMLDivElement | null>): View {
  const [view, setView] = useState(still);
  useLayoutEffect(() => {
    const el = ref.current;
    if (!el) return undefined;
    const look = () => {
      const next = read(el);
      setView((was) => (sameView(was, next) ? was : next));
    };
    look();
    el.addEventListener("scroll", look, { passive: true });
    const sizes = new ResizeObserver(look);
    sizes.observe(el);
    const table = el.firstElementChild;
    if (table) sizes.observe(table);
    // The first column can change width inside a table that does not: the second held column follows it.
    const first = table instanceof HTMLTableElement ? table.rows[0]?.cells[0] : undefined;
    if (first) sizes.observe(first);
    return () => {
      el.removeEventListener("scroll", look);
      sizes.disconnect();
    };
  }, [ref]);
  return view;
}

function read(el: HTMLDivElement): View {
  // A box that does not clip scrolls nowhere: the five whose rows have a menu, at 1280 and over, let it hang out.
  if (getComputedStyle(el).overflowX === "visible") return still;
  const table = el.firstElementChild;
  const foot = table instanceof HTMLElement ? table.offsetTop + table.offsetHeight : el.scrollHeight;
  // The frame holds the box and its shade, nothing else; it is the box's offset parent.
  const frame = el.parentElement;
  return {
    ...edgesOf(el.scrollLeft, el.scrollWidth, el.clientWidth),
    down: scrollsDown(el.scrollHeight, el.clientHeight),
    top: el.offsetTop + el.clientTop,
    right: Math.max(0, (frame?.clientWidth ?? 0) - (el.offsetLeft + el.clientLeft + el.clientWidth)),
    height: depthOf(foot, el.scrollTop, el.clientHeight),
    first: table instanceof HTMLTableElement ? (table.rows[0]?.cells[0]?.getBoundingClientRect().width ?? 0) : 0,
  };
}
