// The form that names a category of the menu, new or renamed. The list of
// categories is CategoryRail.tsx.

import { useState } from "react";
import { ApiError } from "../../../shared/api";
import { SAME_NAME_HINT, SAME_NAME_LABEL } from "../../../shared/same-name";
import { CheckField, Field, inputClass } from "../FormFields";
import { FormModal } from "../FormModal";
import { problemOf } from "./menu-logic";

interface CategoryFormModalProps {
  title: string;
  initial: string;
  /** The words for a name another category in use has, or null when it is free (EB-4). */
  inUse: (name: string) => string | null;
  /** Saves the name; sameName is the owner's word to keep it beside another's. */
  onSave: (name: string, sameName: boolean) => Promise<void>;
  onClose: () => void;
}

export function CategoryFormModal({ title, initial, inUse, onSave, onClose }: CategoryFormModalProps) {
  const [name, setName] = useState(initial);
  const [problem, setProblem] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  // A name in use is asked about as it is typed, or when the server says so,
  // this screen's menu being behind (ADR-606). Any edit of the name asks again.
  const [keepName, setKeepName] = useState(false);
  const [serverInUse, setServerInUse] = useState<string | null>(null);
  const clash = inUse(name) ?? serverInUse;
  const save = async () => {
    if (clash !== null && !keepName) {
      setProblem(clash);
      return;
    }
    setBusy(true);
    try {
      await onSave(name, keepName && clash !== null);
      onClose();
    } catch (err) {
      if (err instanceof ApiError && err.code === "name_in_use") setServerInUse(err.message);
      setProblem(problemOf(err).message);
      setBusy(false);
    }
  };
  return (
    <FormModal title={title} busy={busy} onSave={() => void save()} onClose={onClose}>
      <div className="flex flex-col gap-2">
        {/* Why the box is there, as the name is typed; once refused, the refusal says it. */}
        <Field label="Name" hint={clash !== null && problem === null ? clash : undefined} error={problem}>
          {(id, aria) => (
            <input
              id={id}
              {...aria}
              className={inputClass}
              value={name}
              maxLength={60}
              data-autofocus
              onChange={(e) => {
                setName(e.target.value);
                setProblem(null);
                setKeepName(false);
                setServerInUse(null);
              }}
            />
          )}
        </Field>
        {clash !== null && (
          <CheckField
            label={SAME_NAME_LABEL}
            hint={SAME_NAME_HINT}
            checked={keepName}
            disabled={busy}
            onChange={(keep) => {
              setKeepName(keep);
              // Answered: the refusal that asked it has had its answer.
              setProblem(null);
            }}
          />
        )}
      </div>
    </FormModal>
  );
}
