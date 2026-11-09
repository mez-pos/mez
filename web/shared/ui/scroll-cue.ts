// The scroll cue's arithmetic (Phase 19 Task 18c4a, ADR-484): what a box
// that scrolls its table has beyond each edge, and where its far shade
// lies. ScrollBox reads the box and draws from this.

/** Which edges of the box have more of the table beyond them. */
export interface Edges {
  /** Scrolled: some of the table is off the near edge. */
  start: boolean;
  /** Some of the table is beyond the far edge. */
  end: boolean;
}

/** What ScrollBox draws from: the edges, whether it scrolls down, and lengths it reads off the box and table. */
export interface View extends Edges {
  /** The box clips its table: always, unless it is one that lets a row's menu hang out while its table fits. */
  clips: boolean;
  /** It scrolls down: a box with a limit over a longer table (the two in a modal). */
  down: boolean;
  /** The far shade's place in the frame: below the box's top edge and in from its right one, past a border or a scrollbar. */
  top: number;
  right: number;
  /** The near shade's, where nothing is held to hang it from: in from the box's left edge, past a border. */
  left: number;
  /** How far down the far shade runs: to the table's foot, or the box's if the table is taller. */
  height: number;
  /** The first column's width: where the second starts when two are held. */
  first: number;
}

/** A table that fits, or a box not yet read: nothing to shade. */
export const still: View = { clips: false, start: false, end: false, down: false, top: 0, right: 0, left: 0, height: 0, first: 0 };

/**
 * A pixel's slack: on a zoomed or high-density screen the browser stops
 * `scrollLeft` a fraction short of either end, and the shade must not stay.
 */
export const slack = 1;

/** The edges with more beyond them, from the box's scroll position and its two widths. */
export function edgesOf(scrollLeft: number, scrollWidth: number, clientWidth: number): Edges {
  return {
    start: scrollLeft > slack,
    end: scrollWidth - clientWidth - scrollLeft > slack,
  };
}

/** A table wider than its box, by more than the slack: the box that let it hang out clips it and scrolls. */
export function widerThan(tableWidth: number, clientWidth: number): boolean {
  return tableWidth - clientWidth > slack;
}

/** Whether there is more of the box below what it shows. */
export function scrollsDown(scrollHeight: number, clientHeight: number): boolean {
  return scrollHeight - clientHeight > slack;
}

/**
 * How far down the far shade runs from the box's top: to the table's foot
 * as it is scrolled, never past the box's own (a box with a height for a
 * row's menu is taller than its table; a box with a limit, shorter).
 */
export function depthOf(tableBottom: number, scrollTop: number, clientHeight: number): number {
  return Math.max(0, Math.min(tableBottom - scrollTop, clientHeight));
}

/** The same view: drawing again would change nothing. */
export function sameView(a: View, b: View): boolean {
  return (
    a.clips === b.clips &&
    a.start === b.start &&
    a.end === b.end &&
    a.down === b.down &&
    a.top === b.top &&
    a.right === b.right &&
    a.left === b.left &&
    a.height === b.height &&
    a.first === b.first
  );
}
