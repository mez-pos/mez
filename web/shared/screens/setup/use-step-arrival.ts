// A new step arrives at the top of the page with its heading focused (SET-3).
// Continue sits at the foot of the step before it: the page stayed scrolled
// where it was, and a keyboard or a screen reader was left on a button whose
// step had gone. A step that puts the focus in a field of its own (the first
// field of "Your venue" and "You", the phone number of "I had mez before")
// keeps it there, brought into view where the page's top would leave it
// under the row (SET-34).
//
// The heading is the card's first h1 or h2: a step's and Create's notices'
// are h2, and a notice with no welcome over it (Already set up) has the
// page's one, an h1. The page's own welcome is above the card, never in it.
// Drawn without a tabindex, it is given -1 here: focusable by script, never
// by Tab.
//
// An arrival is a change of the frame's key while it is drawn. A frame that
// is itself an arrival, drawn afresh where another screen was (Already set
// up, reached by Create or by Check again, SET-43), arrives as it is first
// drawn, too: otherwise the focus stays on the page and nothing is said.

import { useEffect, useRef, type RefObject } from "react";
import { askFoot } from "./reveal";

/** The heading an arrival focuses: the card's first h1 or h2. */
export const arrivalHeading = "h1, h2";

/** The key taken as already shown when the frame is first drawn: none, where its first drawing is an arrival. */
export function firstShown(step: string | null, onMount: boolean): string | null {
  return onMount ? null : step;
}

/** Whether the frame's key, drawn now, is an arrival after the one last shown. */
export function arrives(shown: string | null, step: string | null): boolean {
  return step !== null && step !== shown;
}

/**
 * Focuses the card's heading as a step arrives. onMount is read as the frame is
 * first drawn, and only then: a frame is an arrival of its own from the start or
 * never.
 */
export function useStepArrival(step: string | null, page: RefObject<HTMLElement>, card: RefObject<HTMLElement>, onMount = false): void {
  const shown = useRef(firstShown(step, onMount));

  useEffect(() => {
    const now = arrives(shown.current, step);
    shown.current = step;
    const here = card.current;
    if (!now || !here) return;
    page.current?.scrollTo({ top: 0 });
    const active = document.activeElement;
    if (active instanceof HTMLElement && here.contains(active) && active.matches("input, select, textarea")) {
      // Kept, and in view: on a short screen the page's top can leave it under the row (SET-34).
      const field = active.closest<HTMLElement>("[data-field]") ?? active;
      askFoot(field);
      field.scrollIntoView({ block: "nearest" });
      return;
    }
    const heading = here.querySelector<HTMLElement>(arrivalHeading);
    if (!heading) return;
    if (!heading.hasAttribute("tabindex")) heading.tabIndex = -1;
    heading.focus({ preventScroll: true });
  }, [step, page, card]);
}
