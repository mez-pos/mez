// Where the close has got to (T16, T17): Count, Check, Z-report, named, so a
// manager always knows how far it has gone. A step done is green with a tick,
// the one in hand ink, the next sunken; each says so in words as well as
// colour (tokens.md). The Z-report is the screen after the close: it is
// named here so the second step is not mistaken for the last.

import { CheckIcon } from "lucide-react";
import { cx } from "../../../shared/ui/cx";
import { stroke } from "../../../shared/ui/stroke";

const names = ["Count", "Check", "Z-report"] as const;

/** `at` is the step in hand, from 0: the count, then the check. */
export function CloseSteps({ at }: { at: 0 | 1 }) {
  return (
    <ol role="list" aria-label="Closing the day" className="flex flex-wrap gap-2">
      {names.map((name, i) => {
        const done = i < at;
        const here = i === at;
        return (
          <li
            key={name}
            aria-current={here ? "step" : undefined}
            className={cx(
              "flex h-9 items-center gap-2 rounded-button pr-3.5 pl-1.5 text-sm font-semibold",
              done ? "bg-chip-success-bg text-chip-success-fg" : here ? "bg-accent text-accent-fg" : "bg-sunken text-fg-2",
            )}
          >
            <span
              aria-hidden="true"
              className={cx(
                "flex size-6 items-center justify-center rounded-round text-sm",
                done ? "bg-success text-success-fg" : here ? "bg-accent-fg text-accent" : "bg-raised text-fg-2",
              )}
            >
              {done ? <CheckIcon size={14} strokeWidth={stroke.bold} /> : i + 1}
            </span>
            <span className="sr-only">{done ? "Done: " : here ? "Now: " : ""}</span>
            {name}
          </li>
        );
      })}
    </ol>
  );
}
