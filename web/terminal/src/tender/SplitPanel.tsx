// Making a split (T09, Phase 19 Task 10, ADR-439): by item, equally, or by
// amount. The head says what is split and holds how many guests and the
// mode; the guests are columns across the width; Complete split is in the
// foot. Every figure on a column comes from POST /orders/{id}/split, which
// runs the domain's split package; the panel only says what was chosen.
// "Complete split" fixes the shares, and each is then collected as one
// payment (SplitShares.tsx).
//
// By item, the items nobody has yet are a column of their own before the
// guests: a guest's column is tapped to pick them, and an item tapped goes to
// whoever is picked, or is shared between every guest. A shared line says
// "Shared by 3" on each column it is on, with that guest's part of it, the
// server's: the parts add up to the line, the odd paisa on the earlier guests.
// By amount, the last column is the keypad for the next guest's amount.

import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { CoinsIcon, DivideIcon, UsersIcon, type LucideIcon } from "lucide-react";
import { useState } from "react";
import type { Money as Amount, OrderResponse, SplitResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { Button, Money, NumPad, Qty, keyAmount, moneyPad, unkeyed, type Keyed } from "../../../shared/ui";
import { exponentOf } from "../../../shared/money";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { radioGroup } from "../../../shared/ui/radio-group";
import { failureOf } from "../register/order-messages";
import { orderQueryKey } from "../register/use-ticket";
import {
  assign,
  draftLines,
  looseShare,
  maxWays,
  payerLabel,
  requestFor,
  splitBlock,
  splitNames,
  unassign,
  unassigned,
  type SplitDraft,
  type TillSplit,
} from "./split-logic";
import { ColumnHeading, GuestColumn, GuestGrid, SplitFrame } from "./SplitParts";

interface SplitPanelProps {
  order: OrderResponse;
  /** "Table T4", or how the order is served. */
  title: string;
  draft: SplitDraft;
  onDraft: (draft: SplitDraft) => void;
  onUse: (split: SplitResponse, amountsKeyed: number) => void;
  /** Held while a payment's answer is out. */
  backDisabled: boolean;
  /** "Back to order" unless said otherwise: the waiter's goes back to the bill. */
  backLabel?: string;
  onBack: () => void;
}

const modes: readonly { kind: TillSplit; icon: LucideIcon }[] = [
  { kind: "item", icon: UsersIcon },
  { kind: "evenly", icon: DivideIcon },
  { kind: "amount", icon: CoinsIcon },
];

export function SplitPanel({ order, title, draft, onDraft, onUse, backDisabled, backLabel, onBack }: SplitPanelProps) {
  const store = useAuthStore();
  // Keyed as it is said (ADR-568): whole rupees, the point for paise.
  const [keyed, setKeyed] = useState<Keyed>(unkeyed);
  const [picked, setPicked] = useState(0);
  const currency = order.currency;
  const money = (minor: number): Amount => ({ minor, currency });
  const request = requestFor(draft, order.lines, currency);
  // The server divides the lines only on a bill with nothing paid yet.
  const partPaid = order.totals.net_paid.minor !== 0;

  // Asked again whenever the choices or the order move, so the shares shown
  // are always the server's for the bill as it is now. The last answer stays
  // up, dimmed, while the next is on its way.
  const split = useQuery({
    queryKey: [...orderQueryKey(order.id), "split", order.last_seq, request],
    queryFn: ({ signal }) => store.api.post<SplitResponse>(`/api/v1/orders/${encodeURIComponent(order.id)}/split`, request, { signal }),
    enabled: request !== null,
    staleTime: Infinity,
    retry: false,
    placeholderData: keepPreviousData,
  });
  const answer = request && split.data?.kind === draft.kind ? split.data : undefined;
  const settling = split.isPlaceholderData || split.isFetching;
  const fresh = answer && !settling ? answer : undefined;
  const block = splitBlock(draft, order.lines, fresh);

  const set = (patch: Partial<SplitDraft>) => onDraft({ ...draft, ...patch });
  const guest = Math.min(picked, draft.ways - 1);
  const loose = unassigned(draft, order.lines);
  const held = answer ? looseShare(draft, order.lines, answer) : undefined;
  const guests = draft.kind === "amount" ? (answer ? answer.shares.length : draft.amounts.length) : draft.ways;
  // By item, one payer is kept free to hold the items nobody has yet.
  const most = draft.kind === "item" ? maxWays - 1 : maxWays;
  const everyone = Array.from({ length: draft.ways }, (_, i) => i);

  const summary = (
    <>
      <Money amount={order.totals.balance_due} />
      {partPaid && " still owed"}
      {guests > 0 ? ` · ${guests} ${guests === 1 ? "guest" : "guests"}` : " · key what each guest pays"}
    </>
  );

  const stepper = draft.kind !== "amount" && (
    <div className="flex shrink-0 items-center gap-2">
      <span className="text-base font-semibold text-fg-2">Guests</span>
      <Qty value={draft.ways} onChange={(ways) => set({ ways })} bounds={{ min: 2, max: most }} label="Guests" />
    </div>
  );

  const modeSwitch = (
    <div role="radiogroup" {...radioGroup} aria-label="Split mode" className="flex shrink-0 gap-1 rounded-pill bg-sunken p-1">
      {modes.map(({ kind, icon: Icon }) => {
        const on = draft.kind === kind;
        return (
          <button
            key={kind}
            type="button"
            role="radio"
            aria-checked={on}
            disabled={kind === "item" && partPaid}
            onClick={() => set({ kind, ways: Math.min(draft.ways, kind === "item" ? maxWays - 1 : maxWays) })}
            className={cx(
              "flex min-h-tap items-center justify-center gap-2 whitespace-nowrap rounded-pill px-3.5 text-base disabled:opacity-40",
              focusButton,
              on ? "bg-accent font-semibold text-accent-fg" : "text-fg-2 hover:bg-raised-high",
            )}
          >
            {/* Below 1280 the icons give way, so the head stays one row at 1024. */}
            <Icon aria-hidden="true" size={18} className="hidden xl:block" />
            {splitNames[kind]}
          </button>
        );
      })}
    </div>
  );

  const alert =
    split.isError && request ? (
      <p role="alert" className="text-base text-danger">
        {failureOf(split.error)}
      </p>
    ) : null;

  const footer = (
    <>
      <p className="min-w-0 flex-1 text-base text-fg-2" aria-live="polite">
        {draft.kind === "item" && answer && (
          <>
            Assigned <Money amount={money(answer.total.minor - (held?.amount.minor ?? 0))} className="font-semibold text-fg" /> of{" "}
            <Money amount={answer.total} />
          </>
        )}
        {draft.kind !== "item" && fresh && `${fresh.shares.length} shares`}
        {block && !split.isError && <span className="block text-sm text-fg-3">{block}</span>}
        {/* Said in the foot, not over the guests: the columns keep the height. */}
        {partPaid && <span className="block text-sm text-fg-3">By item is for a bill with nothing paid yet.</span>}
      </p>
      <Button
        variant="primary"
        size="charge"
        disabled={!fresh || block !== null}
        onClick={() => fresh && onUse(fresh, draft.amounts.length)}
        className="xl:w-64"
      >
        Complete split
      </Button>
    </>
  );

  const column = (payer: number) => {
    const share = answer?.shares.find((s) => s.payer === payer);
    const keyedHere = draft.kind === "amount" && payer < draft.amounts.length;
    const name = payerLabel(draft.kind, payer, draft.amounts.length);
    const lines = draftLines(draft, order.lines, payer, answer).map((l) => ({ ...l, onRemove: () => onDraft(unassign(draft, l.line.id, payer)) }));
    return (
      <GuestColumn
        key={payer}
        seat={payer + 1}
        name={name}
        lines={lines}
        note={columnNote(draft.kind, keyedHere)}
        dueLabel="Due"
        due={share?.amount ?? (keyedHere ? money(draft.amounts[payer] ?? 0) : undefined)}
        settling={settling}
        picked={draft.kind === "item" && payer === guest}
        onPick={draft.kind === "item" ? () => setPicked(payer) : undefined}
      >
        {keyedHere && (
          <Button variant="ghost" onClick={() => set({ amounts: draft.amounts.filter((_, j) => j !== payer) })}>
            Remove<span className="sr-only"> {name}</span>
          </Button>
        )}
      </GuestColumn>
    );
  };

  return (
    <SplitFrame
      title={title}
      summary={summary}
      backDisabled={backDisabled}
      {...(backLabel ? { backLabel } : {})}
      onBack={onBack}
      guests={stepper}
      mode={modeSwitch}
      alert={alert}
      footer={footer}
    >
      <GuestGrid>
        {draft.kind === "item" && loose.length > 0 && (
          <section aria-label="Unassigned items" className="flex min-w-0 flex-col rounded-card border border-dashed border-line-strong">
            <div className="flex min-h-tap flex-col justify-center border-b border-line-soft px-4 py-3 short:py-2">
              <ColumnHeading>Unassigned · {loose.length}</ColumnHeading>
              <p className="mt-0.5 text-sm text-fg-2">Tap one to give it to Guest {guest + 1}.</p>
            </div>
            <ul className="grid content-start gap-2 p-2">
              {loose.map((l) => (
                <li key={l.id} className="flex items-stretch overflow-hidden rounded-button border border-line bg-raised">
                  <button
                    type="button"
                    aria-label={`Give ${l.name} to Guest ${guest + 1}`}
                    onClick={() => onDraft(assign(draft, l.id, [guest]))}
                    className={cx("flex min-h-tap min-w-0 flex-1 flex-col justify-center px-3 py-1 text-left hover:bg-raised-high", focusButton)}
                  >
                    {/* The name over its price, so Share keeps its room beside them in a narrow column. */}
                    <span className="text-base">{l.qty > 1 ? `${l.qty} × ${l.name}` : l.name}</span>
                    <Money amount={l.due} className="text-sm text-fg-2" />
                  </button>
                  <button
                    type="button"
                    aria-label={`Share ${l.name} between every guest`}
                    onClick={() => onDraft(assign(draft, l.id, everyone))}
                    className={cx(
                      "min-h-tap shrink-0 border-l border-line-soft px-3 text-base font-semibold text-accent-text hover:bg-raised-high",
                      focusButton,
                    )}
                  >
                    Share
                  </button>
                </li>
              ))}
            </ul>
          </section>
        )}

        {Array.from({ length: guests }, (_, payer) => column(payer))}

        {draft.kind === "amount" && (
          <AmountChooser
            guest={draft.amounts.length + 1}
            keyed={money(keyed.minor)}
            typed={keyed.decimals}
            full={draft.amounts.length >= maxWays - 1}
            onKey={(k) => setKeyed((m) => keyAmount(m, k, order.totals.balance_due.minor, exponentOf(currency)))}
            onAdd={() => {
              set({ amounts: [...draft.amounts, keyed.minor] });
              setKeyed(unkeyed);
            }}
          />
        )}
      </GuestGrid>
    </SplitFrame>
  );
}

/** What a column with no lines says about its share. */
function columnNote(kind: TillSplit, keyed: boolean): string | undefined {
  if (kind === "evenly") return "An equal share of what is owed.";
  if (kind === "amount") return keyed ? "The amount keyed for them." : "What the others leave.";
  return "Nothing yet. Pick them, then tap an item.";
}

interface AmountChooserProps {
  /** Which guest the amount being keyed is for, counted from one. */
  guest: number;
  keyed: Amount;
  /** How many minor digits were keyed after the point. */
  typed: number | null;
  /** No more guests can be added. */
  full: boolean;
  onKey: Parameters<typeof NumPad>[0]["onKey"];
  onAdd: () => void;
}

/** By amount, the last column: the next guest's amount on the keypad, then Add guest. */
function AmountChooser({ guest, keyed, typed, full, onKey, onAdd }: AmountChooserProps) {
  return (
    <section
      aria-label={`Guest ${guest} pays`}
      className="flex min-w-0 flex-col gap-3 rounded-card border border-dashed border-line-strong p-4 short:gap-2 short:p-3"
    >
      <ColumnHeading>Guest {guest} pays</ColumnHeading>
      <div className="flex min-h-charge items-center justify-end rounded border border-line-field bg-raised px-4 outline-2 outline-offset-2 outline-focus">
        <Money amount={keyed} typed={typed} className="text-xl font-bold" />
      </div>
      <NumPad layout={moneyPad(exponentOf(keyed.currency))} label={`What guest ${guest} pays`} onKey={onKey} />
      <Button disabled={keyed.minor <= 0 || full} onClick={onAdd}>
        Add guest
      </Button>
      <p className="text-sm text-fg-3">Whatever is left is one more guest&apos;s.</p>
    </section>
  );
}
