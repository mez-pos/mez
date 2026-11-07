// A top bar that gives way when what it holds is wider than it (Phase 19
// Task 22b1). A guest asking, a print that failed, the server gone and Large
// text each widen the terminal's bar, and together they ran it past the
// screen's edge at 1024 as on a tablet held upright, taking the profile, and
// Lock with it. So the bar steps down, least needed first, until it fits.
//
// It is measured, not set by breakpoints: what the bar holds changes while
// the width does not. Each step taken is a word on the bar's `data-fit`
// ("logo detail profile"), and a part that gives way carries a class under
// that step's variant (`fit-logo:hidden`, tokens.css; `folded` here), so the
// steps live in CSS and the code only counts them.

import { useLayoutEffect, type RefObject } from "react";

/** What gives way, in order: the first is the one missed least. */
export const barSteps = [
  // The wordmark gives way to the mark.
  "logo",
  // The navigation's icons: below xl they are gone already.
  "icons",
  // The connection's "retrying in 4s".
  "detail",
  // The parts close up: the navigation's segments and the gaps at the right. Every word stays.
  "room",
  // The name and role, to the initials: they are in the menu it opens.
  "profile",
  // A pill's words, to its icon and count: its label says the rest.
  "pills",
  "clock",
  // The connection's word, to its icon in the word's colour.
  "connection",
  // "Retry now", to its icon: last, as what to do about the icon beside it.
  "retry",
] as const;

export type BarStep = (typeof barSteps)[number];

/**
 * The classes a part carries to give way at its step and every step after:
 * most are hidden, the navigation's segments close up (its gaps too, in the
 * shell), and the connection is cut to its icon. Written out whole, so Tailwind finds them.
 */
export const folded = {
  logo: "fit-logo:hidden",
  detail: "fit-detail:hidden",
  icons: "fit-icons:hidden",
  room: "fit-room:px-3",
  profile: "fit-profile:hidden",
  pills: "fit-pills:hidden",
  clock: "fit-clock:hidden",
  connection: "fit-connection:w-4 fit-connection:overflow-hidden",
  retry: "fit-retry:hidden",
} as const satisfies Record<BarStep, string>;

/** What the fit reads and writes: the bar (`measured`), or a test's stand-in. */
export interface Fittable {
  dataset: DOMStringMap;
  /** The bar's width. */
  readonly width: number;
  /** The width its contents take with the steps taken now, none of them squeezed. */
  need(): number;
}

/**
 * The bar as the fit sees it. What it needs is its width sized to its
 * contents: an element's scrollWidth is never less than its own width, so it
 * says when the bar overflows and never how much room is left.
 */
export function measured(el: HTMLElement): Fittable {
  return {
    dataset: el.dataset,
    get width() {
      return el.getBoundingClientRect().width;
    },
    // Rounded up: a fraction of a pixel over is still over.
    need() {
      el.style.width = "max-content";
      const need = Math.ceil(el.getBoundingClientRect().width);
      el.style.removeProperty("width");
      return need;
    },
  };
}

/**
 * Room a fuller step must leave before the bar takes it back, so a countdown
 * whose digits narrow and widen by turns never flickers between two steps.
 */
export const spare = 16;

/** How many steps the bar has taken. */
export function stepsTaken(bar: Fittable): number {
  return bar.dataset.fit ? bar.dataset.fit.split(" ").length : 0;
}

/**
 * Steps the bar down until it fits, or back up while a fuller step fits with
 * room to spare; returns the steps taken. Every step written is measured, and
 * the browser paints only the last.
 */
export function fitBar(bar: Fittable): number {
  const take = (n: number) => {
    bar.dataset.fit = barSteps.slice(0, n).join(" ");
    return n;
  };
  const over = (room = 0) => bar.need() + room > bar.width;
  let n = take(Math.min(stepsTaken(bar), barSteps.length));
  if (over()) {
    while (n < barSteps.length && over()) n = take(n + 1);
    return n;
  }
  while (n > 0) {
    take(n - 1);
    if (over(spare)) return take(n);
    n -= 1;
  }
  return n;
}

/**
 * Keeps a bar fitted: when it is drawn, when a face loads, when its words
 * change (a pill, the connection, the clock's minute), when the device's
 * text size does (Task 22a), and when its width does (a window, a tablet
 * turned). Each fit runs before the paint, so no step is ever seen.
 */
export function useBarFit(bar: RefObject<HTMLElement | null>): void {
  useLayoutEffect(() => {
    const el = bar.current;
    if (!el) return;
    const fitted = measured(el);
    let live = true;
    const fit = () => {
      if (live) fitBar(fitted);
    };
    fit();
    // The faces: Geist as the page loads, and a venue's script later, in a name.
    void document.fonts?.ready.then(fit);
    document.fonts?.addEventListener("loadingdone", fit);
    // Only its words and parts: `data-fit` and the measure's width are attributes, so a fit never wakes this.
    const words = new MutationObserver(fit);
    words.observe(el, { subtree: true, childList: true, characterData: true });
    const size = new MutationObserver(fit);
    size.observe(document.documentElement, { attributeFilter: ["data-text-size"] });
    // The bar's own box: a step changes what is in it, never its size, and the measure puts its width back before the paint.
    const width = typeof ResizeObserver === "undefined" ? null : new ResizeObserver(fit);
    width?.observe(el);
    return () => {
      live = false;
      document.fonts?.removeEventListener("loadingdone", fit);
      words.disconnect();
      size.disconnect();
      width?.disconnect();
    };
  }, [bar]);
}
