// A note for the kitchen (EG-2, ADR-600), on the dish's sheet and in the
// cart: one line, labelled, optional, and refused as it is typed where the
// kitchen could not take it, saying why. Not cut at its length: a note
// pasted whole and cut would lose its end unsaid, so it is said too long
// instead, counted once trimmed, as the venue counts it.

import { useId } from "react";
import { inputClass } from "../../shared/ui/field";
import { cx } from "../../shared/ui/cx";
import { noteProblem } from "./note-logic";

interface NoteFieldProps {
  label: string;
  /** An example, quiet in the field until something is typed. */
  placeholder: string;
  value: string;
  onChange: (value: string) => void;
  disabled?: boolean;
  className?: string;
}

export function NoteField({ label, placeholder, value, onChange, disabled = false, className }: NoteFieldProps) {
  const id = useId();
  const problem = noteProblem(value);
  return (
    <div className={className}>
      <label htmlFor={id} className="text-lg font-semibold">
        {label} <span className="text-sm font-normal text-fg-3">(optional)</span>
      </label>
      <input
        id={id}
        type="text"
        autoComplete="off"
        enterKeyHint="done"
        value={value}
        placeholder={placeholder}
        disabled={disabled}
        onChange={(e) => onChange(e.target.value)}
        aria-invalid={problem !== null}
        aria-describedby={problem === null ? undefined : `${id}-why`}
        className={cx(inputClass, "mt-2 text-base")}
      />
      {/* Kept in place, empty while the note is fine, so a screen reader is told when it is not. */}
      <p id={`${id}-why`} role="status" className={cx("text-sm text-danger", problem !== null && "mt-1")}>
        {problem}
      </p>
    </div>
  );
}
