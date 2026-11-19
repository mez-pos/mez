// A keyboard keys the pad wherever the focus is on a sheet, while this is
// on the screen (ADR-569): the discount and a refund by amount, whose pad is
// the one thing typed there, as the approval's PIN and the pay screen do
// (ADR-568). Without it a key reached the pad only while one of its own
// keys had the focus. Rendered inside the step that has the pad, so it goes
// with that step; what a press means is padPress's (numpad-keys.ts).

import { useEffect, useRef } from "react";
import { padPress, type NumKey } from "./numpad-keys";

export interface PadKeysProps {
  onKey: (key: NumKey) => void;
}

export function PadKeys({ onKey }: PadKeysProps): null {
  // The listener is added once; it reads the latest callback through a ref.
  const latest = useRef(onKey);
  useEffect(() => {
    latest.current = onKey;
  });
  useEffect(() => {
    const listen = (event: KeyboardEvent) => {
      const press = padPress(event);
      if (press === null) return;
      event.preventDefault();
      if (press !== "hold") latest.current(press);
    };
    window.addEventListener("keydown", listen);
    return () => window.removeEventListener("keydown", listen);
  }, []);
  return null;
}
