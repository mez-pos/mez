// "Not taken" (ADR-763): a tap the board did not take says so, over the
// finger, for a second. It came within 700 ms of the board moving (KDS-3), or
// on a ticket already on its way. Not "Tap again": most are the second half of
// a double tap, on a ticket the cook did not choose. It lies over the board
// and moves nothing. A sheet lies over everything, so the done drawer draws
// its own.

import { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState, type ReactNode } from "react";
import { signPlace, type SignPlace } from "./sign-place";

const SHOWN_MS = 1000;

/** Says a tap was not taken: over the last click, or over the element a key would have moved (null: it is not in view). */
export type SayNotTaken = (at?: Element | null) => void;

const NotTakenContext = createContext<SayNotTaken>(() => {});

/** For a part of a card that holds a tap by itself: a counted row's minus. */
export const useSayNotTaken = (): SayNotTaken => useContext(NotTakenContext);

export const NotTakenProvider = NotTakenContext.Provider;

/** The sign, to be drawn once on the screen, and what shows it. */
export function useNotTaken(): { say: SayNotTaken; sign: ReactNode } {
  const [shown, setShown] = useState<{ place: SignPlace } | null>(null);
  // Where the last click was: the handlers are the cards' own, and say only which ticket.
  const last = useRef<{ x: number; y: number } | null>(null);
  useEffect(() => {
    const note = (e: MouseEvent) => {
      // A key's click on a focused button has no place of its own: it is the button's.
      last.current = e.detail === 0 && e.target instanceof Element ? middleOf(e.target) : { x: e.clientX, y: e.clientY };
    };
    window.addEventListener("click", note, { capture: true });
    return () => window.removeEventListener("click", note, { capture: true });
  }, []);
  useEffect(() => {
    if (!shown) return;
    const timer = setTimeout(() => setShown(null), SHOWN_MS);
    return () => clearTimeout(timer);
  }, [shown]);
  const say = useCallback<SayNotTaken>((at) => {
    const point = at === undefined ? last.current : at && middleOf(at);
    setShown({ place: signPlace(point, { width: window.innerWidth, height: window.innerHeight }) });
  }, []);
  const sign = useMemo(
    () => (
      // Always there, so a screen reader hears what comes into it.
      <div role="status" className="pointer-events-none fixed inset-0 z-50">
        {shown && (
          <p
            className="absolute -translate-x-1/2 -translate-y-1/2 whitespace-nowrap rounded-button bg-fg px-3.5 py-2 text-xl font-bold text-canvas"
            style={{ left: shown.place.x, top: shown.place.y }}
          >
            Not taken
          </p>
        )}
      </div>
    ),
    [shown],
  );
  return { say, sign };
}

/** The middle of an element's first part: a ticket may go on into the next column. */
function middleOf(el: Element): { x: number; y: number } | null {
  const box = el.getClientRects()[0];
  return box ? { x: box.left + box.width / 2, y: box.top + box.height / 2 } : null;
}
