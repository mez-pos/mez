// Receive, waste, count or correct one stock item (backoffice-stock.md).
// A count says what it will record before it is saved; the server works
// out the delta from the ledger as it stands then (ADR-111). Receive takes
// what the delivery cost, opening on the ingredient's cost, and who it came
// from in its note (EB-17, Phase 20 Task 49b, ADR-675).

import { useState } from "react";
import type { StockItem, StockMovementInput, StockRecorded } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { Field, inputClass } from "../FormFields";
import { FormModal } from "../FormModal";
import { formatDelta, formatQty } from "../../../shared/stock-qty";
import { costMeasures, countDelta, movementFormFor, problemOf, reasons, toMovementInput, type HandKind, type MovementForm, type Problem } from "./stock-logic";

const copy: Readonly<Record<HandKind, { title: string; qty: string; save: string }>> = {
  received: { title: "Receive", qty: "How much came in", save: "Receive" },
  wasted: { title: "Waste", qty: "How much was thrown away", save: "Record waste" },
  counted: { title: "Count", qty: "How much is there now", save: "Record count" },
  adjusted: { title: "Correct", qty: "The change, like 500 or -500", save: "Correct" },
};

interface MovementModalProps {
  item: StockItem;
  kind: HandKind;
  onSave: (input: StockMovementInput) => Promise<StockRecorded>;
  /** What was written, and what was sent for it: the toast claims a cost only when one was sent. */
  onDone: (recorded: StockRecorded, sent: StockMovementInput) => void;
  onClose: () => void;
}

export function MovementModal({ item, kind, onSave, onDone, onClose }: MovementModalProps) {
  const [form, setForm] = useState<MovementForm>(() => movementFormFor(kind, item));
  const [problem, setProblem] = useState<Problem | null>(null);
  const [busy, setBusy] = useState(false);
  const set = (patch: Partial<MovementForm>) => {
    setForm((f) => ({ ...f, ...patch }));
    setProblem(null);
  };
  const save = async () => {
    if (busy) return;
    const built = toMovementInput(kind, form, item.cost);
    if ("problem" in built) {
      setProblem(built.problem);
      return;
    }
    setBusy(true);
    try {
      onDone(await onSave(built.input), built.input);
      onClose();
    } catch (err) {
      setProblem(problemOf(err));
      setBusy(false);
    }
  };
  const on = (field: string) => (problem?.field === field ? problem.message : null);
  const delta = kind === "counted" ? countDelta(form.qty, item.on_hand) : null;
  const c = copy[kind];

  return (
    <FormModal
      title={`${c.title}: ${item.name}`}
      busy={busy}
      saveLabel={c.save}
      onSave={() => void save()}
      onClose={onClose}
      refusal={problem && problem.field === null ? problem.message : null}
    >
      <Field label={`${c.qty}, in ${item.unit}`} error={on("qty")}>
        {(id, aria) => (
          <input
            id={id}
            {...aria}
            className={cx(inputClass, "text-right tabular-nums")}
            value={form.qty}
            inputMode="decimal"
            autoComplete="off"
            data-autofocus
            onChange={(e) => set({ qty: e.target.value })}
          />
        )}
      </Field>
      {kind === "counted" && (
        <p role="status" className="rounded border border-line bg-sunken px-3 py-2.5 text-sm text-fg-2">
          The ledger says <span className="font-semibold tabular-nums">{formatQty(item.on_hand, item.unit)}</span>.
          {delta !== null && (
            <>
              {" "}
              This records <span className="font-semibold tabular-nums">{formatDelta(delta, item.unit)}</span>.
            </>
          )}
        </p>
      )}
      {kind === "wasted" && (
        <Field label="Why" error={on("reason")}>
          {(id, aria) => (
            <select id={id} {...aria} className={inputClass} value={form.reason} onChange={(e) => set({ reason: e.target.value as MovementForm["reason"] })}>
              <option value="">Choose a reason</option>
              {reasons.map((r) => (
                <option key={r.value} value={r.value}>
                  {r.label}
                </option>
              ))}
            </select>
          )}
        </Field>
      )}
      {kind === "received" && (
        <Field
          label={`Cost of ${costMeasures[item.unit].full}, in ${item.cost.currency}`}
          hint={
            item.cost.minor > 0
              ? "What this delivery cost. A new figure is its cost from now on."
              : "What this delivery cost: its cost from now on. Empty for not known."
          }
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
      )}
      <Field
        label={kind === "received" ? "From whom, or a note" : kind === "adjusted" || form.reason === "other" ? "Note" : "Note, if any"}
        {...(kind === "adjusted"
          ? { hint: "Say why it is being corrected." }
          : kind === "received"
            ? { hint: "The supplier, or their bill's number. If any." }
            : {})}
        error={on("note")}
      >
        {(id, aria) => <input id={id} {...aria} className={inputClass} value={form.note} maxLength={200} onChange={(e) => set({ note: e.target.value })} />}
      </Field>
    </FormModal>
  );
}
