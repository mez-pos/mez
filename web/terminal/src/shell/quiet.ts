// A quiet moment, for the mez app for Android tablets (ADR-422). The app
// updates itself only when this page says nothing would be lost by its
// restart: it runs `window.mezQuiet()` in the page now and then, and takes
// anything but `true` as no. The page offers the app nothing else, and in a
// browser nothing asks.
//
// Quiet is: nobody has touched the screen for a while, and nothing on the
// page holds what a restart would lose. A screen that holds such a thing
// says so while it does (useQuietHold, or Quiet.hold): an order in front or
// a line on its way, a payment, a drawer being counted, a kitchen's tickets.
// A restart also ends the person's session (it is in sessionStorage), which
// the app's offer says before it is taken (8b).

import { useEffect } from "react";

/** Whether something on the page would be lost by a restart, asked when the app asks. */
export type Busy = () => boolean;

/** How long the screen is left untouched before a moment can be quiet: two minutes. */
export const QUIET_AFTER_MS = 120_000;

/** What the page's quiet listens to and answers on: the window, in the page. */
export interface QuietTarget {
  addEventListener(type: string, listener: () => void, options: AddEventListenerOptions): void;
  mezQuiet?: () => boolean;
}

/** The touches and keys that say the person is at the screen. */
const touches = ["pointerdown", "keydown", "wheel"] as const;

/** The page's holds, and when it was last touched. */
export class Quiet {
  private readonly holds = new Set<Busy>();
  private last: number;

  /** [startedAt] counts as a touch: a page just loaded is not yet a quiet moment. */
  constructor(
    startedAt: number,
    private readonly after: number = QUIET_AFTER_MS,
  ) {
    this.last = startedAt;
  }

  /**
   * Holds the page busy whenever [busy] says so, until the function this
   * returns is called. The same check held twice is two holds, each let go
   * by its own release.
   */
  hold(busy: Busy): () => void {
    const mine: Busy = () => busy();
    this.holds.add(mine);
    return () => {
      this.holds.delete(mine);
    };
  }

  /** The screen was touched at [at]. */
  touched(at: number): void {
    this.last = Math.max(this.last, at);
  }

  /** Whether [now] is a quiet moment. A hold that throws is taken as busy. */
  quiet(now: number): boolean {
    if (now - this.last < this.after) return false;
    for (const busy of this.holds) {
      try {
        if (busy()) return false;
      } catch {
        return false;
      }
    }
    return true;
  }
}

/**
 * The page's clock for it: one that only moves forward. A tablet's wall
 * clock set right while it runs (a venue offline at boot) would make a
 * moment just touched look untouched.
 */
const monotonic = (): number => performance.now();

/** The page's one, made as the page loads. */
export const pageQuiet = new Quiet(monotonic());

/**
 * Listens for touches on [target], and answers the app there as
 * `mezQuiet()`. Called once, at boot.
 */
export function installQuiet(target: QuietTarget, quiet: Quiet = pageQuiet, now: () => number = monotonic): void {
  const touched = () => quiet.touched(now());
  for (const type of touches) target.addEventListener(type, touched, { capture: true, passive: true });
  target.mezQuiet = () => quiet.quiet(now());
}

/** Holds the page busy while [busy] is true and the screen is up. */
export function useQuietHold(busy: boolean, quiet: Quiet = pageQuiet): void {
  useEffect(() => (busy ? quiet.hold(() => true) : undefined), [busy, quiet]);
}
