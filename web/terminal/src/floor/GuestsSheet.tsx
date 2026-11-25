// "Guests at Table T4" (Phase 20 Task 37b2, ADR-644, 3; ADR-646): the order's
// guests counted again, after it was seated. The stepper Seat uses, opening
// on the order's count, and Save. A friend who arrives, a count keyed wrong,
// and a table a phone opened with none are put right here.
//
// The sheet remembers the count it showed. If the order's count moves while
// it is open (another tablet counted the table), it says so and starts again
// from the new number, so nobody saves over a count they never saw; the
// server refuses that too (covers_mismatch). What it holds and when is
// guests-logic's, tested there.

import { useState } from "react";
import type { ChangeCovers } from "../../../shared/api-types";
import { Button, Qty, Sheet } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import {
  guestsBounds,
  guestsChange,
  guestsFailure,
  guestsNow,
  guestsStart,
  guestsTitle,
  sheetMoved,
  sheetOpened,
  sheetRefused,
  sheetSaving,
  sheetStepped,
} from "./guests-logic";

interface GuestsSheetProps {
  /** "Table T4 + T7": the party, as its screen names it. */
  party: string;
  /** The order's count as it stands now, kept current by its screen. */
  covers: number;
  /** The table's seats, where the stepper opens for an order nobody counted. */
  seats: number;
  /** Why the order takes no count any more (saved, invoiced or closed under the open sheet), or null. */
  shut: string | null;
  /** Sends the count. Rejects with the server's refusal as its cause. */
  onSave: (change: ChangeCovers) => Promise<void>;
  /** The order is not as the sheet saw it: read it again. */
  onStale: () => void;
  onClose: () => void;
}

const stay = () => {};

export function GuestsSheet({ party, covers, seats, shut, onSave, onStale, onClose }: GuestsSheetProps) {
  const [state, setState] = useState(() => sheetOpened(covers, seats));
  const [busy, setBusy] = useState(false);

  // The order's count moved under the sheet: start again from it, and say so.
  // Not while a Save is on its way, whose own answer moves the count too.
  if (!busy && covers !== state.seen) setState(sheetMoved(state, covers, seats));

  const change = shut ? null : guestsChange(state.seen, state.value);

  const save = async () => {
    if (!change) return;
    setBusy(true);
    setState(sheetSaving);
    try {
      await onSave(change);
      onClose();
    } catch (err) {
      const failure = guestsFailure(err);
      setState((s) => sheetRefused(s, failure));
      if (failure.stale) onStale();
      setBusy(false);
    }
  };

  // Why Save is shut for good comes first; then what the foot has to say.
  const said = shut ?? state.notice?.text;
  const footer = (
    <div className="flex flex-col gap-2">
      <p className={cx("min-h-6 text-sm", shut ? "text-fg-2" : state.notice?.failed ? "text-danger" : "text-highlight-text")} role="status">
        {said}
      </p>
      <Button variant="primary" size="charge" className="w-full" disabled={!change || busy} onClick={() => void save()}>
        {busy ? "Saving" : "Save"}
      </Button>
    </div>
  );

  return (
    // While a Save is on its way the sheet stays: closed then, a refusal would be said to nobody.
    <Sheet open onClose={busy ? stay : onClose} title={guestsTitle(party)} footer={footer} holdsForm={busy || state.value !== guestsStart(state.seen, seats)}>
      <p className="text-base text-fg-2">{guestsNow(state.seen)}</p>
      <div className="mt-4 flex items-center justify-between gap-4">
        <span className="text-base font-semibold">Guests</span>
        <Qty
          value={state.value}
          onChange={(value) => setState((s) => sheetStepped(s, value))}
          label="Guests"
          bounds={guestsBounds}
          disabled={busy || shut !== null}
        />
      </div>
    </Sheet>
  );
}
