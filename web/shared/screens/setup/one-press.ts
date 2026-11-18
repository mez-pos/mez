// A press of a step's button, and not the second click of a double click
// (ADR-559). The steps after Create put their buttons in one place, so a
// double click on one step's Skip landed its second click on the button that
// took its place in the next step, and passed that step by unread: the
// backup's Skip anyway skipped mez Cloud too. A key press counts no clicks
// (its detail is 0) and is always a press.

import type { MouseEvent } from "react";

/** A click handler that acts on a single click or a key, and lets a double click's later clicks go. */
export function onePress(act: () => void): (event: Pick<MouseEvent, "detail">) => void {
  return (event) => {
    if (event.detail > 1) return;
    act();
  };
}
