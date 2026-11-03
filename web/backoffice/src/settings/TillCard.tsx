// How the till draws the menu (backoffice-settings.md, "On the till";
// ADR-430): whether a dish's photo is a band on its tile, the quick notes
// the item dialog offers above the kitchen note (Phase 19 Task 7), and after
// a payment Fast Cash, the receipt and Next order (Task 9b, ADR-438). Photos
// are off by default, so a tile is the dish's name and price and the whole
// menu fits the screen.

import { useId } from "react";
import type { TillSettingsRequest, TillSettingsResponse } from "../../../shared/api-types";
import { Switch } from "../../../shared/ui";
import { fieldAria, inputClass } from "../FormFields";
import { problemWith } from "./problem";
import { SectionCard } from "./SectionCard";
import {
  fastCashWords,
  MAX_QUICK_NOTE_CHARS,
  nextOrderChoices,
  nextOrderLabel,
  nextOrderWords,
  photosWords,
  quickNoteProblem,
  receiptWords,
  tillChanged,
  tillFields,
  tillFormFrom,
  tillProblem,
  toTillInput,
} from "./till-logic";
import { useSectionDraft } from "./use-section-draft";

export interface TillCardProps {
  till: TillSettingsResponse;
  /** Saves, and resolves with the settings as the server now holds them. */
  onSave: (input: TillSettingsRequest) => Promise<TillSettingsResponse>;
  onDirty: (dirty: boolean) => void;
}

// Saved from away too: it changes how the tiles and the item dialog look and nothing else, as the receipt's words do.
export function TillCard({ till, onSave, onDirty }: TillCardProps) {
  const d = useSectionDraft({
    saved: tillFormFrom(till),
    changed: tillChanged,
    check: tillProblem,
    send: (f) => onSave(toTillInput(f)).then(tillFormFrom),
    problemOf: (err) => problemWith(err, tillFields),
    onDirty,
  });
  const { form, busy } = d;
  const notesId = useId();
  const notesError = d.on("quick_notes");
  // The box to mark, when the words under the notes are about one of them.
  const badBox = notesError ? quickNoteProblem(form.notes)?.box : undefined;
  const notesAria = fieldAria(notesId, true, notesError !== null);
  const setNote = (box: number, text: string) => d.update((f) => ({ ...f, notes: f.notes.map((n, i) => (i === box ? text : n)) }));
  const receiptId = useId();
  const nextId = useId();

  return (
    <SectionCard
      title="On the till"
      saves="the till's settings"
      description="How the till shows the menu to whoever is taking the order. Every till shows a change as soon as it is saved."
      dirty={d.dirty}
      busy={busy}
      saved={d.done}
      error={d.footerError}
      onSave={d.save}
      onDiscard={d.discard}
    >
      <div className="flex flex-col gap-2">
        <Switch label="Show photos on the till" layout="row" on={form.photos} disabled={busy} onChange={(on) => d.update((f) => ({ ...f, photos: on }))} />
        <p className="text-base text-fg-2">{photosWords(form.photos)}</p>
      </div>

      <fieldset className="flex min-w-0 flex-col gap-1.5">
        <legend className="mb-1.5 text-base font-semibold">Quick notes</legend>
        <div className="grid gap-2 sm:grid-cols-2">
          {form.notes.map((note, i) => (
            <input
              key={i}
              aria-label={`Quick note ${i + 1}`}
              {...notesAria}
              aria-invalid={notesError !== null && (badBox === undefined || badBox === i) ? true : undefined}
              className={inputClass}
              value={note}
              disabled={busy}
              placeholder="Not used"
              onChange={(e) => setNote(i, e.target.value)}
            />
          ))}
        </div>
        <p id={`${notesId}-hint`} className="text-sm text-fg-muted">
          Tapped in the item dialog to add a note for the kitchen. Up to {MAX_QUICK_NOTE_CHARS} characters each; leave a box empty to show fewer.
        </p>
        {notesError && (
          <p id={`${notesId}-error`} role="alert" className="text-sm text-danger">
            {notesError}
          </p>
        )}
      </fieldset>

      <div className="flex flex-col gap-2">
        <Switch label="Fast Cash" layout="row" on={form.fastCash} disabled={busy} onChange={(on) => d.update((f) => ({ ...f, fastCash: on }))} />
        <p className="text-base text-fg-2">{fastCashWords(form.fastCash)}</p>
        {d.on("fast_cash") && (
          <p role="alert" className="text-sm text-danger">
            {d.on("fast_cash")}
          </p>
        )}
      </div>

      <div className="flex flex-col gap-1.5">
        <label htmlFor={receiptId} className="text-base font-semibold">
          Receipt
        </label>
        <select
          id={receiptId}
          className={inputClass}
          value={form.receipt}
          disabled={busy}
          onChange={(e) => d.update((f) => ({ ...f, receipt: e.target.value === "none" ? "none" : "print" }))}
        >
          <option value="print">Print with the payment</option>
          <option value="none">Only when asked</option>
        </select>
        <p className="text-sm text-fg-muted">{receiptWords(form.receipt)}</p>
        {d.on("receipt") && (
          <p role="alert" className="text-sm text-danger">
            {d.on("receipt")}
          </p>
        )}
      </div>

      <div className="flex flex-col gap-1.5">
        <label htmlFor={nextId} className="text-base font-semibold">
          Next order
        </label>
        <select
          id={nextId}
          className={inputClass}
          value={form.nextOrder}
          disabled={busy}
          onChange={(e) => d.update((f) => ({ ...f, nextOrder: Number(e.target.value) }))}
        >
          {nextOrderChoices(till.next_order_seconds).map((s) => (
            <option key={s} value={s}>
              {nextOrderLabel(s)}
            </option>
          ))}
        </select>
        <p className="text-sm text-fg-muted">{nextOrderWords(form.nextOrder)}</p>
        {d.on("next_order_seconds") && (
          <p role="alert" className="text-sm text-danger">
            {d.on("next_order_seconds")}
          </p>
        )}
      </div>
    </SectionCard>
  );
}
