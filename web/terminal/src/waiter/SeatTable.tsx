// Seating a party from the waiter's home (W2, Phase 19 Task 19b, ADR-488): a
// sheet from the thumb's edge, how many are sitting down as ten big keys (a
// key beats a stepper tapped four times), and two buttons that say what
// happens: "Seat 4 and take the order" goes on to the menu with the table's
// order in front, "Seat only" stays on the floor (ADR-171). A party of more
// than nine takes 10+, and a stepper beside it from ten up.

import { ArrowRightIcon } from "lucide-react";
import { useState } from "react";
import type { LiveTableResponse } from "../../../shared/api-types";
import { Button, Qty, Sheet } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { radioGroup } from "../../../shared/ui/radio-group";
import { startingCovers } from "../floor/floor-logic";
import { wordsOf } from "../register/order-messages";

interface SeatTableProps {
  table: LiveTableResponse;
  /** Seats the party. With `thenOrder` it goes on to the menu. Rejects with the server's refusal. */
  onSeat: (covers: number, thenOrder: boolean) => Promise<void>;
  onClose: () => void;
}

/** The keys: one to nine, then 10+ for a bigger party. */
const keys = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10] as const;
const most = 99;

export function SeatTable({ table, onSeat, onClose }: SeatTableProps) {
  const [covers, setCovers] = useState(() => startingCovers(table.seats));
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<string | null>(null);

  const seat = (thenOrder: boolean) => {
    setBusy(true);
    setFailure(null);
    onSeat(covers, thenOrder).catch((err: unknown) => {
      setFailure(wordsOf(err));
      setBusy(false);
    });
  };

  return (
    <Sheet
      open
      onClose={onClose}
      title={`Seat Table ${table.name}`}
      holdsForm
      footer={
        <div className="flex w-full flex-wrap gap-3">
          <Button size="charge" disabled={busy} onClick={() => seat(false)}>
            Seat only
          </Button>
          <Button variant="primary" size="charge" className="grow" disabled={busy} onClick={() => seat(true)}>
            Seat {covers} and take the order
            <ArrowRightIcon aria-hidden="true" size={18} />
          </Button>
        </div>
      }
    >
      <p className="text-base text-fg-2">Seats {table.seats}. How many are sitting down?</p>
      {/* A keypad, so a fixed count of keys a row: five, as a hand reaches them. */}
      <div role="radiogroup" {...radioGroup} aria-label="Guests" className="mt-4 grid grid-cols-5 gap-2.5">
        {keys.map((n) => {
          const on = n === 10 ? covers >= 10 : covers === n;
          return (
            <button
              key={n}
              type="button"
              role="radio"
              aria-checked={on}
              onClick={() => setCovers(n === 10 ? Math.max(covers, 10) : n)}
              className={cx(
                "flex min-h-charge items-center justify-center rounded-button text-xl font-semibold tabular-nums",
                focusButton,
                on ? "bg-accent text-accent-fg" : "bg-sunken text-fg hover:bg-raised-high",
              )}
            >
              {n === 10 ? "10+" : n}
            </button>
          );
        })}
      </div>
      {covers >= 10 && (
        <div className="mt-4 flex items-center justify-between gap-4">
          <span className="text-base font-semibold text-fg">Guests</span>
          <Qty value={covers} onChange={setCovers} label="Guests, ten or more" bounds={{ min: 10, max: most }} />
        </div>
      )}
      {failure && (
        <p role="alert" className="mt-4 text-base text-danger">
          {failure}
        </p>
      )}
    </Sheet>
  );
}
