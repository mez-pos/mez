// The menu's keys on a PC (Phase 19 Task 8, ADR-436): "/" goes to the search,
// and digits typed with nothing focused are the quantity the next dish rings
// up with ("3", then a tap). Backspace takes a digit off, Escape drops it.
// None of it while typing in a field or with a dialog or sheet open.
import { useCallback, useEffect, useRef, useState } from "react";
import { menuTakesKey, nextTypedQty } from "./find-logic";

export interface MenuKeys {
  /** The quantity waiting for the next dish, or null. */
  readonly typedQty: number | null;
  readonly clearTypedQty: () => void;
}

export function useMenuKeys(focusSearch: () => void): MenuKeys {
  const [typed, setTyped] = useState<string | null>(null);
  // The listener is added once; it reads these through refs.
  const typedNow = useRef(typed);
  const focus = useRef(focusSearch);
  useEffect(() => {
    typedNow.current = typed;
    focus.current = focusSearch;
  });

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey) return;
      if (!menuTakesKey(e.target, document.querySelector("dialog[open]") !== null)) return;
      if (e.key === "/") {
        e.preventDefault();
        focus.current();
        return;
      }
      const waiting = typedNow.current !== null;
      if (e.key === "Escape" && waiting) {
        setTyped(null);
        return;
      }
      if (/^\d$/.test(e.key) || (e.key === "Backspace" && waiting)) {
        e.preventDefault();
        // A held key repeats: "1" held would be 11, then nothing. One press, one digit.
        if (e.repeat) return;
        setTyped(nextTypedQty(typedNow.current, e.key));
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  // Stable, so a screen can clear it from an effect when the order in front changes.
  const clearTypedQty = useCallback(() => setTyped(null), []);
  return { typedQty: typed === null ? null : Number(typed), clearTypedQty };
}
