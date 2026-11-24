// Reprint a kitchen ticket (Phase 19 Task 16a3, ADR-467): the order's sent
// tickets with something still to make, newest first. A tap prints that one
// again at its station, headed REPRINT so it is not made twice.

import { PrinterIcon } from "lucide-react";
import { useState } from "react";
import { Sheet } from "../../../shared/ui";
import { useVenueClock } from "../../../shared/use-venue";
import { timeText } from "./orders-logic";
import type { TicketChoice } from "./ticket-logic";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";

interface ReprintTicketSheetProps {
  choices: readonly TicketChoice[];
  /** Prints the ticket again; rejects with the words to show. */
  reprint: (ticketSeq: number) => Promise<void>;
  /** The ticket is printing: the panel says so and the sheet closes. */
  onPrinted: (choice: TicketChoice) => void;
  onClose: () => void;
}

export function ReprintTicketSheet({ choices, reprint, onPrinted, onClose }: ReprintTicketSheetProps) {
  const [busy, setBusy] = useState<number | null>(null);
  const [problem, setProblem] = useState<string | null>(null);
  const now = new Date();
  const { timezone } = useVenueClock();
  const pick = (choice: TicketChoice) => {
    setBusy(choice.seq);
    setProblem(null);
    reprint(choice.seq)
      .then(() => onPrinted(choice))
      .catch((err: unknown) => setProblem(err instanceof Error ? err.message : String(err)))
      .finally(() => setBusy(null));
  };
  return (
    <Sheet open onClose={onClose} title="Reprint a kitchen ticket">
      <div className="grid gap-3 px-6 py-4">
        <p className="text-base text-fg-2">It prints again at its station, headed REPRINT, so the dishes are not made twice.</p>
        {problem && (
          <p role="alert" className="text-base text-danger">
            {problem}
          </p>
        )}
        <ul className="grid gap-2.5">
          {choices.map((c) => (
            <li key={c.seq}>
              <button
                type="button"
                disabled={busy !== null}
                onClick={() => pick(c)}
                className={cx(
                  "flex min-h-charge w-full items-center justify-between gap-3 rounded border border-line-strong bg-raised px-4 py-2 text-left text-base hover:bg-raised-high disabled:opacity-40",
                  focusButton,
                )}
              >
                <span className="min-w-0">
                  <span className="block font-semibold">
                    {c.station} · {timeText(c.at, now, timezone)}
                  </span>
                  <span className="block truncate text-sm text-fg-muted">{c.items}</span>
                </span>
                <span className="flex shrink-0 items-center gap-2 text-sm font-semibold">
                  <PrinterIcon aria-hidden="true" size={18} />
                  {busy === c.seq ? "Printing" : "Print again"}
                </span>
              </button>
            </li>
          ))}
        </ul>
      </div>
    </Sheet>
  );
}
