// The bands under a board's head that ask to be read (K2): the browser holding
// the sound back, and the server gone quiet. A station's board and the expo's
// (ADR-453) both draw them.

import { WifiOffIcon } from "lucide-react";
import { useState } from "react";
import { useRealtime } from "../../../shared/use-realtime";
import { staleText } from "./kitchen-logic";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";

/** Sound is on and the browser holds it back: a tap anywhere unblocks it; this says so, and is itself that tap. */
export function SoundBlockedBand({ onTap, what }: { onTap: () => void; what: string }) {
  return (
    <button
      type="button"
      onClick={onTap}
      // Mustard: it asks for a tap (tokens.md).
      className="shrink-0 bg-highlight px-4 py-2 text-left text-lg font-semibold text-highlight-fg outline-offset-[-4px] outline-current focus-visible:outline-2 short:py-1.5 xl:px-5"
    >
      Sound is blocked by the browser. Tap here to turn it on, so {what}.
    </button>
  );
}

/** The stale band (K2): mustard, since it asks to be read, not red, which is Late; and a way to try now. */
export function StaleBand({ text, onRetry }: { text: string; onRetry: () => void }) {
  return (
    <div role="alert" className="flex shrink-0 items-center gap-3 border-b border-highlight bg-highlight-tint px-4 py-1.5 text-lg text-fg short:py-1 xl:px-5">
      <WifiOffIcon aria-hidden="true" size={20} className="shrink-0 text-highlight-text" />
      <p className="min-w-0 flex-1 font-semibold">{text}</p>
      <button
        type="button"
        onClick={onRetry}
        className={cx("min-h-tap shrink-0 rounded-button border border-line-strong bg-raised px-4 text-base font-semibold hover:bg-raised-high", focusButton)}
      >
        Retry now
      </button>
    </div>
  );
}

/**
 * Since when the server has been silent: after ten seconds a board says it
 * may be out of date, where a live-looking board loses tickets (KDS-2). Null
 * while it is live. `now` ticks with the board's clock.
 */
export function useStale(now: number): { stale: string | null; reconnectNow: () => void } {
  const { status, reconnectNow } = useRealtime();
  const live = status.state === "live" || status.state === "away";
  const [wasLive, setWasLive] = useState(true);
  const [downSince, setDownSince] = useState<number | null>(null);
  if (live !== wasLive) {
    setWasLive(live);
    setDownSince(live ? null : now);
  }
  return { stale: staleText(downSince === null ? null : now - downSince), reconnectNow };
}
