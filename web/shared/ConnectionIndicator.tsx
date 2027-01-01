// Whether this screen is talking to the server, at a glance. Colour and word,
// and a "retry now" control while it is down: a full tap target, because the
// person who wants it has a tray in the other hand.

import { describeConnection, type Tone } from "./connection-status";
import { cx } from "./ui/cx";
import { focusButton } from "./ui/focus";
import { useClock } from "./use-clock";
import { useRealtime } from "./use-realtime";

const toneClass: Record<Tone, string> = {
  success: "text-success",
  warning: "text-warning",
  danger: "text-danger",
  muted: "text-fg-muted",
};

interface ConnectionIndicatorProps {
  /** In a row with no room to spare under 1280px, the kitchen's head: the countdown is not drawn there, and the word and Retry now keep theirs. */
  tight?: boolean;
}

export function ConnectionIndicator({ tight = false }: ConnectionIndicatorProps) {
  const { status, reconnectNow } = useRealtime();
  // Once a second while a countdown is showing, and not otherwise.
  const now = useClock(1000, status.state === "reconnecting");
  const { tone, word, detail, retryable } = describeConnection(status, now);

  const body = (
    <>
      <span aria-hidden="true" className={`size-2 shrink-0 rounded-round bg-current ${toneClass[tone]}`} />
      <span className={`font-semibold ${toneClass[tone]}`}>{word}</span>
      {detail && <span className={cx("text-fg-muted", tight && "max-xl:hidden")}>{detail}</span>}
    </>
  );
  const shape = cx("inline-flex min-h-tap items-center gap-2 rounded-pill border border-line bg-raised px-4 text-base", tight && "upright:px-2");

  return (
    <div className="inline-flex items-center gap-tap-gap">
      {/* Heard: the word alone, as it changes. The countdown beside it is seen and
          not read out, where a live region round it said it again each second (TECH-11). */}
      <span role="status" className="sr-only">
        {word}
      </span>
      {retryable ? (
        <button type="button" onClick={reconnectNow} className={`${shape} hover:bg-raised-high ${focusButton}`}>
          {body}
          <span className="font-semibold text-fg">Retry now</span>
        </button>
      ) : (
        <span aria-hidden="true" className={shape}>
          {body}
        </span>
      )}
    </div>
  );
}
