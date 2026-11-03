// A split in use (T09, Phase 19 Task 10, ADR-439): the same guests' columns,
// now saying whose share is paid (and how), whose is next and whose waits,
// with Collect on each not paid. The next one's Collect is the one in ink.
// Collect goes to the payment tab for that share alone; a share is paid
// whole, in one payment. The foot has one bar and one sentence for how much
// of the bill is in, and Change the split. And the strip the payment tab
// carries while a share is being paid.

import { CheckIcon, UsersIcon } from "lucide-react";
import type { Money as Amount, OrderResponse, SplitKind, SplitResponse } from "../../../shared/api-types";
import { Button, Money } from "../../../shared/ui";
import { methodNames } from "./tender-logic";
import { payerLabel, shareLines, shareState, splitNames, splitProgress, type Paid, type PaidShares } from "./split-logic";
import { GuestColumn, GuestGrid, SplitFrame } from "./SplitParts";

const staleText = "The bill changed after it was split. Change the split and make it again.";

interface SplitSharesProps {
  order: OrderResponse;
  title: string;
  split: SplitResponse;
  amountsKeyed: number;
  /** The shares paid here, and how each was. */
  paid: PaidShares;
  /** The share the next payment is for. */
  current: number | null;
  /** The bill moved since the split: it must be made again. */
  stale: boolean;
  disabled: boolean;
  /** Held while a payment's answer is out. */
  backDisabled: boolean;
  onCollect: (payer: number) => void;
  onClear: () => void;
  onBack: () => void;
}

export function SplitShares({ order, title, split, amountsKeyed, paid, current, stale, disabled, backDisabled, onCollect, onClear, onBack }: SplitSharesProps) {
  const money = (minor: number): Amount => ({ minor, currency: split.total.currency });
  const { taken, percent } = splitProgress(split, paid);

  const summary = (
    <>
      <Money amount={split.total} /> · {paid.size} of {split.shares.length} paid
      {paid.size > 0 && (
        <>
          {" · "}
          <Money amount={order.totals.balance_due} /> still owed
        </>
      )}
    </>
  );

  // The mode is fixed once the split is in use: named, not chosen.
  const mode = (
    <p className="inline-flex min-h-8 shrink-0 items-center rounded-tight bg-sunken px-3 text-sm font-semibold text-fg-2">{splitNames[split.kind]}</p>
  );

  const alert = stale ? (
    <p role="alert" className="rounded-card bg-danger-tint px-4 py-3 text-base text-danger">
      {staleText}
    </p>
  ) : null;

  const footer = (
    <>
      <div className="flex min-w-0 flex-1 flex-wrap items-center gap-x-4 gap-y-1">
        <div
          role="progressbar"
          aria-label="Paid so far"
          aria-valuemin={0}
          aria-valuemax={100}
          aria-valuenow={percent}
          className="h-2.5 min-w-24 max-w-sm flex-1 overflow-hidden rounded-pill bg-sunken"
        >
          <div className="h-full bg-rule-success" style={{ width: `${percent}%` }} />
        </div>
        <p aria-live="polite" className="shrink-0 text-base font-semibold">
          <Money amount={money(taken)} /> of <Money amount={split.total} /> paid
        </p>
      </div>
      <Button size="charge" disabled={disabled} onClick={onClear}>
        Change the split
      </Button>
    </>
  );

  return (
    <SplitFrame title={title} summary={summary} backDisabled={backDisabled} onBack={onBack} mode={mode} alert={alert} footer={footer}>
      <GuestGrid>
        {split.shares.map((s) => {
          const state = shareState(s.payer, paid, current);
          const name = payerLabel(split.kind, s.payer, amountsKeyed);
          const by = paid.get(s.payer);
          return (
            <GuestColumn
              key={s.payer}
              seat={s.payer + 1}
              name={name}
              state={state}
              lines={shareLines(split, s.payer, order.lines)}
              note={shareNote(split.kind, s.payer, amountsKeyed)}
              dueLabel={by ? `Paid · ${methodNames[by]}` : "Due"}
              due={s.amount}
            >
              {state === "paid" ? (
                // Where Collect was, so every column's figure sits on one line.
                <p className="flex min-h-charge items-center justify-center gap-2 rounded-button bg-chip-success-bg text-base font-semibold text-chip-success-fg">
                  <CheckIcon aria-hidden="true" size={18} />
                  Collected
                </p>
              ) : (
                // One button in ink: the share that is next. The others can still be taken first.
                <Button variant={state === "next" ? "primary" : "secondary"} size="charge" disabled={disabled || stale} onClick={() => onCollect(s.payer)}>
                  {/* No arrow: the label and the figure are what fits a column at 1024. */}
                  {/* Equal shares read the same: whose it is is said aloud, after what is seen. */}
                  Collect <Money amount={s.amount} />
                  <span className="sr-only"> from {name}</span>
                </Button>
              )}
            </GuestColumn>
          );
        })}
      </GuestGrid>
    </SplitFrame>
  );
}

/** What a share with no lines says about itself. */
function shareNote(kind: SplitKind, payer: number, amountsKeyed: number): string | undefined {
  if (kind === "evenly") return "An equal share of what was owed.";
  if (kind === "amount") return payer === amountsKeyed ? "What the others left." : "The amount keyed for them.";
  return undefined;
}

interface ShareStripProps {
  split: SplitResponse;
  amountsKeyed: number;
  paid: Paid;
  current: number | null;
  stale: boolean;
  disabled: boolean;
  /** Back to the guests' columns. */
  onShares: () => void;
}

/** On the payment tab: whose share this payment is. */
export function ShareStrip({ split, amountsKeyed, paid, current, stale, disabled, onShares }: ShareStripProps) {
  return (
    <section aria-label="Split" className="flex flex-wrap items-center gap-3 rounded-card border border-line bg-raised px-4 py-2">
      <UsersIcon aria-hidden="true" size={19} className="shrink-0 text-fg-3" />
      {stale ? (
        <p role="alert" className="min-w-0 flex-1 text-base text-danger">
          {staleText}
        </p>
      ) : (
        <p className="min-w-0 flex-1 text-base text-fg-2">
          {current !== null && <strong className="text-fg">{payerLabel(split.kind, current, amountsKeyed)}</strong>}
          {current !== null && " · "}
          {paid.size} of {split.shares.length} shares paid
        </p>
      )}
      <Button variant="ghost" disabled={disabled} onClick={onShares}>
        All shares
      </Button>
    </section>
  );
}
