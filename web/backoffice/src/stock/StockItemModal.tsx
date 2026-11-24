// Add or edit a stock item (backoffice-stock.md). On an existing item the
// form also offers Correct and Retire / Bring back. "Sold out when none is
// left" (ADR-618) says what it does, what the ingredient is used in, and
// what saving it changes at once when none is left (ADR-620).

import { useState } from "react";
import type { StockItem, StockItemInput } from "../../../shared/api-types";
import { Button } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { Choice, Field, inputClass } from "../FormFields";
import { FormModal } from "../FormModal";
import { costMeasures, emptyItemForm, itemFormFrom, problemOf, toItemInput, units, type ItemForm, type Problem } from "./stock-logic";
import { Checkbox } from "../../../shared/ui/Checkbox";
import { switchLines, type MadeWith } from "./held-up-logic";

interface StockItemModalProps {
  /** Null to add one. */
  item: StockItem | null;
  /** The venue currency, which stock is costed in. */
  currency: string;
  /** What the menu makes with it, and whether each sells; empty for one being added, null while the menu or the recipes are read. */
  made: readonly MadeWith[] | null;
  onSave: (input: StockItemInput) => Promise<void>;
  onCorrect: () => void;
  onSetActive: (active: boolean) => Promise<void>;
  onClose: () => void;
}

export function StockItemModal({ item, currency, made, onSave, onCorrect, onSetActive, onClose }: StockItemModalProps) {
  const [form, setForm] = useState<ItemForm>(item ? itemFormFrom(item) : emptyItemForm());
  const [problem, setProblem] = useState<Problem | null>(null);
  const [busy, setBusy] = useState(false);
  const set = (patch: Partial<ItemForm>) => {
    setForm((f) => ({ ...f, ...patch }));
    setProblem(null);
  };
  const run = async (fn: () => Promise<void>) => {
    setBusy(true);
    try {
      await fn();
      onClose();
    } catch (err) {
      setProblem(problemOf(err));
      setBusy(false);
    }
  };
  const save = () => {
    const built = toItemInput(form, currency);
    if ("problem" in built) {
      setProblem(built.problem);
      return;
    }
    void run(() => onSave(built.input));
  };
  const on = (field: string) => (problem?.field === field ? problem.message : null);
  const uses = switchLines(item, made, form.soldOutAtZero);

  return (
    <FormModal
      title={item ? `Edit ${item.name}` : "Add a stock item"}
      busy={busy}
      onSave={save}
      onClose={onClose}
      refusal={problem && problem.field === null ? problem.message : null}
    >
      <Field label="Name" error={on("name")}>
        {(id, aria) => (
          <input id={id} {...aria} className={inputClass} value={form.name} maxLength={60} data-autofocus onChange={(e) => set({ name: e.target.value })} />
        )}
      </Field>
      <Choice label="Counted in" value={form.unit} options={units} onChange={(unit) => set({ unit })} error={on("unit")} />
      <Field label={`Low at, in ${form.unit}`} hint="Shown as low at or under this. Empty for never." error={on("low_level")}>
        {(id, aria) => (
          <input
            id={id}
            {...aria}
            className={cx(inputClass, "text-right tabular-nums")}
            value={form.low}
            inputMode="decimal"
            autoComplete="off"
            onChange={(e) => set({ low: e.target.value })}
          />
        )}
      </Field>
      <Field
        label={`Cost of ${costMeasures[form.unit].full}, in ${currency}`}
        hint="What you pay for it. It values a count that comes up short or over. Empty for not known."
        error={on("cost")}
      >
        {(id, aria) => (
          <input
            id={id}
            {...aria}
            className={cx(inputClass, "text-right tabular-nums")}
            value={form.cost}
            inputMode="decimal"
            autoComplete="off"
            onChange={(e) => set({ cost: e.target.value })}
          />
        )}
      </Field>
      <label className="flex min-h-tap items-center gap-2.5 text-base">
        <Checkbox checked={form.countAtClose} onChange={(e) => set({ countAtClose: e.target.checked })} />
        <span>
          Count at close
          <span className="block text-sm text-fg-muted">Counted, blind, on the terminal as each shift closes.</span>
        </span>
      </label>
      <label className="flex min-h-tap items-start gap-2.5 py-1 text-base">
        <Checkbox className="mt-0.5" checked={form.soldOutAtZero} onChange={(e) => set({ soldOutAtZero: e.target.checked })} />
        <span>
          Sold out when none is left
          <span className="block text-sm text-fg-muted">
            While the ledger has none, what is made with it is sold out on the tills and the guest's phone, until stock is received or counted. Off, it still
            sells, and the till says none is left.
          </span>
          {uses.map((line) => (
            <span key={line} className="mt-1 block text-sm text-fg-2">
              {line}
            </span>
          ))}
        </span>
      </label>
      {item && (
        <div className="flex flex-wrap gap-tap-gap border-t border-line-soft pt-4">
          {item.active && (
            <Button
              disabled={busy}
              onClick={() => {
                onClose();
                onCorrect();
              }}
            >
              Correct on hand
            </Button>
          )}
          <Button disabled={busy} onClick={() => void run(() => onSetActive(!item.active))}>
            {item.active ? "Retire" : "Bring back"}
          </Button>
        </div>
      )}
      <button type="submit" hidden />
    </FormModal>
  );
}
