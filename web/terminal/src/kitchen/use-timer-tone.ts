// A ticket's timer tone, calm, Waiting or Late, read again only when it may
// have changed (Phase 19 Task 13a): the tone changes the whole card, so the
// card is drawn again then, and not every second with its digits (TECH-19).
// The digits and the bar keep their own one-second clocks.
//
// It reads again just past the next change, at least every 15 seconds
// (toneCheckIn), and when the screen is shown again: a tablet that slept, or
// a clock set right, moves the time with no timer firing, and a card must not
// say New while its digits say it is late. An unchanged tone draws nothing.

import { useEffect, useState } from "react";
import { timerTone, toneCheckIn, type TimerTone } from "./kitchen-logic";

/** The tone of a ticket sent at sentAt, by its station's two times (ADR-447). */
export function useTimerTone(sentAt: string, warnMinutes: number, lateMinutes: number): TimerTone {
  const [tone, setTone] = useState<TimerTone>(() => timerTone(Date.now() - Date.parse(sentAt), { warn: warnMinutes, late: lateMinutes }));
  useEffect(() => {
    const sent = Date.parse(sentAt);
    const timing = { warn: warnMinutes, late: lateMinutes };
    let timer: ReturnType<typeof setTimeout> | undefined;
    const check = () => {
      clearTimeout(timer);
      const elapsed = Date.now() - sent;
      setTone(timerTone(elapsed, timing));
      const wait = toneCheckIn(elapsed, timing);
      if (wait !== null) timer = setTimeout(check, wait);
    };
    const shown = () => {
      if (document.visibilityState === "visible") check();
    };
    // Read now, not from the first render: the ticket or the late time may have changed since.
    timer = setTimeout(check, 0);
    document.addEventListener("visibilitychange", shown);
    return () => {
      clearTimeout(timer);
      document.removeEventListener("visibilitychange", shown);
    };
  }, [sentAt, warnMinutes, lateMinutes]);
  return tone;
}
