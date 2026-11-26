// The People screen's forms (backoffice-people.md): a person, a new PIN,
// and a role with its permissions in words. Each shows the server's
// refusal under its field, or over the form.

import { roleText } from "../../../shared/auth/format";
import { useState, type ReactNode } from "react";
import { ApiError } from "../../../shared/api";
import type { Permission, Person, PersonInput, Role, RoleInput } from "../../../shared/api-types";
import { weakPinAsTyped } from "../../../shared/pin-rule";
import { SAME_NAME_HINT, SAME_NAME_LABEL } from "../../../shared/same-name";
import { CheckField, Field, inputClass } from "../FormFields";
import { FormModal } from "../FormModal";
import {
  mayGive,
  minPinLengthOf,
  newStaffForm,
  permissionGroups,
  permissionWords,
  pinFieldHint,
  cloudEditNote,
  pinProblem,
  problemOf,
  roleChangePinHint,
  roleFormFrom,
  staffFormFrom,
  staffNameInUse,
  toggled,
  toPersonInput,
  toRoleInput,
  type Problem,
  type RoleForm,
  type StaffForm,
} from "./people-logic";
import { Checkbox } from "../../../shared/ui/Checkbox";

/**
 * A modal form that saves, shows what it refused and closes on success. A
 * refusal may name several fields at once (BO-25); each is counted, so the
 * modal takes the focus to the first.
 */
function useSave(onClose: () => void) {
  const [problems, setProblems] = useState<readonly Problem[]>([]);
  const [refusals, setRefusals] = useState(0);
  const [busy, setBusy] = useState(false);
  const refuse = (...found: Problem[]) => {
    setProblems(found);
    setRefusals((n) => n + 1);
  };
  const clear = () => setProblems([]);
  const save = async (fn: () => Promise<void>) => {
    setBusy(true);
    try {
      await fn();
      onClose();
    } catch (err) {
      refuse(problemOf(err));
      setBusy(false);
    }
  };
  const on = (field: string) => problems.find((p) => p.field === field)?.message ?? null;
  return { problems, refusals, refuse, clear, busy, save, on };
}

/** The fields these forms show a refusal under; any other is said over them. */
const ownFields: readonly string[] = ["name", "pin", "again", "role_id"];

function Frame({
  title,
  busy,
  onSave,
  onClose,
  saving,
  size = "sm",
  children,
}: {
  title: string;
  busy: boolean;
  onSave: () => void;
  onClose: () => void;
  saving: Pick<ReturnType<typeof useSave>, "problems" | "refusals">;
  size?: "sm" | "md";
  children: ReactNode;
}) {
  const over = saving.problems.find((p) => p.field === null || !ownFields.includes(p.field));
  return (
    <FormModal title={title} size={size} busy={busy} onSave={onSave} onClose={onClose} refusal={over?.message ?? null} refusals={saving.refusals}>
      {children}
    </FormModal>
  );
}

function PinFields({
  pin,
  again,
  min,
  onChange,
  on,
}: {
  pin: string;
  again: string;
  /** The shortest PIN the role allows. */
  min: number;
  onChange: (p: { pin?: string; again?: string }) => void;
  on: (f: string) => string | null;
}) {
  const props = { type: "password", inputMode: "numeric" as const, autoComplete: "new-password", maxLength: 8, className: `${inputClass} tabular-nums` };
  // A PIN anyone would try is said as it is typed (EB-10): no Save can take it.
  const error = on("pin") ?? weakPinAsTyped(pin, min);
  return (
    <>
      {/* The rule until there is an error, which says it after what was typed (EB-18). */}
      <Field label="PIN" hint={pinFieldHint(min, error)} error={error}>
        {(id, aria) => <input id={id} {...aria} {...props} value={pin} onChange={(e) => onChange({ pin: e.target.value })} />}
      </Field>
      <Field label="The PIN again" error={on("again")}>
        {(id, aria) => <input id={id} {...aria} {...props} value={again} onChange={(e) => onChange({ again: e.target.value })} />}
      </Field>
    </>
  );
}

interface StaffModalProps {
  person: Person | null;
  /** Everyone, so a name another active person has is asked about as it is typed (ADR-607). */
  staff: readonly Person[];
  roles: readonly Role[];
  held: readonly Permission[];
  onSave: (input: PersonInput) => Promise<void>;
  onClose: () => void;
}

export function StaffModal({ person, staff, roles, held, onSave, onClose }: StaffModalProps) {
  const [form, setForm] = useState<StaffForm>(person ? staffFormFrom(person) : newStaffForm());
  const s = useSave(onClose);
  const cloudNote = cloudEditNote(person);
  // A name in use is asked about as it is typed, or when the server says so,
  // this screen's list being behind (ADR-607). Any edit of the name asks again.
  const [keepName, setKeepName] = useState(false);
  const [serverInUse, setServerInUse] = useState<string | null>(null);
  const inUse = staffNameInUse(staff, person?.id ?? null, form.name) ?? serverInUse;
  const set = (patch: Partial<StaffForm>) => {
    setForm((f) => ({ ...f, ...patch }));
    if (patch.name !== undefined) {
      setKeepName(false);
      setServerInUse(null);
    }
    s.clear();
  };
  const submit = () => {
    const built = toPersonInput(form, person === null, roles, { inUse, kept: keepName });
    if ("problems" in built) {
      s.refuse(...built.problems);
      return;
    }
    void s.save(async () => {
      try {
        await onSave(built.input);
      } catch (err) {
        if (err instanceof ApiError && err.code === "name_in_use") setServerInUse(err.message);
        throw err;
      }
    });
  };

  return (
    <Frame title={person ? `Edit ${person.name}` : "Add a person"} busy={s.busy} onSave={submit} onClose={onClose} saving={s}>
      {cloudNote && <p className="text-base text-fg-2">{cloudNote}</p>}
      <div className="flex flex-col gap-2">
        {/* Why the box is there, as the name is typed; once refused, the refusal says it. */}
        <Field label="Name" hint={inUse !== null && s.on("name") === null ? inUse : undefined} error={s.on("name")}>
          {(id, aria) => (
            <input id={id} {...aria} className={inputClass} value={form.name} maxLength={40} data-autofocus onChange={(e) => set({ name: e.target.value })} />
          )}
        </Field>
        {inUse !== null && (
          <CheckField
            label={SAME_NAME_LABEL}
            hint={SAME_NAME_HINT}
            checked={keepName}
            disabled={s.busy}
            onChange={(keep) => {
              setKeepName(keep);
              // Answered: the refusal that asked it has had its answer.
              s.clear();
            }}
          />
        )}
      </div>
      <Field label="Role" error={s.on("role_id")}>
        {(id, aria) => (
          <select id={id} {...aria} className={inputClass} value={form.roleId} onChange={(e) => set({ roleId: Number(e.target.value) })}>
            {form.roleId === 0 && <option value={0}>Choose a role</option>}
            {roles.map((r) => {
              const mine = mayGive(held, r.permissions);
              return (
                <option key={r.id} value={r.id} disabled={!mine && r.id !== form.roleId}>
                  {mine ? roleText(r.name) : `${roleText(r.name)} (not yours to give)`}
                </option>
              );
            })}
          </select>
        )}
      </Field>
      {person && !person.cloud && <RoleChangeHint hint={roleChangePinHint(roles, person.role_id, form.roleId)} />}
      {!person && <PinFields pin={form.pin} again={form.again} min={minPinLengthOf(roles, form.roleId)} onChange={set} on={s.on} />}
    </Frame>
  );
}

/** Under the role, when the move needs a longer PIN than the person may have (ADR-260). */
function RoleChangeHint({ hint }: { hint: string | null }) {
  if (!hint) return null;
  return (
    <p role="status" className="text-base text-fg-2">
      {hint}
    </p>
  );
}

interface PinModalProps {
  person: Person;
  roles: readonly Role[];
  onSave: (pin: string) => Promise<void>;
  onClose: () => void;
}

export function PinModal({ person, roles, onSave, onClose }: PinModalProps) {
  const [pins, setPins] = useState({ pin: "", again: "" });
  const s = useSave(onClose);
  const min = minPinLengthOf(roles, person.role_id);
  const submit = () => {
    const problem = pinProblem(pins.pin, pins.again, min);
    if (problem) {
      s.refuse(problem);
      return;
    }
    void s.save(() => onSave(pins.pin));
  };
  return (
    <Frame title={`New PIN for ${person.name}`} busy={s.busy} onSave={submit} onClose={onClose} saving={s}>
      <p className="text-base text-fg-2">They will be signed out of every terminal and back office now.</p>
      <PinFields
        pin={pins.pin}
        again={pins.again}
        min={min}
        onChange={(p) => {
          setPins((x) => ({ ...x, ...p }));
          s.clear();
        }}
        on={s.on}
      />
    </Frame>
  );
}

interface RoleModalProps {
  role: Role | null;
  held: readonly Permission[];
  onSave: (input: RoleInput) => Promise<void>;
  onClose: () => void;
}

export function RoleModal({ role, held, onSave, onClose }: RoleModalProps) {
  const [form, setForm] = useState<RoleForm>(roleFormFrom(role));
  const s = useSave(onClose);

  return (
    <Frame
      title={role ? `Edit ${roleText(role.name)}` : "Add a role"}
      busy={s.busy}
      onSave={() => void s.save(() => onSave(toRoleInput(form, role)))}
      onClose={onClose}
      saving={s}
      size="md"
    >
      <Field label="Name" error={s.on("name")}>
        {(id, aria) => (
          <input
            id={id}
            {...aria}
            className={inputClass}
            value={form.name}
            maxLength={40}
            data-autofocus
            onChange={(e) => {
              setForm((f) => ({ ...f, name: e.target.value }));
              s.clear();
            }}
          />
        )}
      </Field>
      {permissionGroups.map((g) => {
        const someNotMine = g.permissions.some((p) => !held.includes(p));
        return (
          <fieldset key={g.title} className="flex flex-col gap-0.5">
            <legend className="mb-1 text-base font-semibold">{g.title}</legend>
            {g.note && <p className="mb-1 text-sm text-fg-muted">{g.note}</p>}
            {g.permissions.map((p) => {
              const mine = held.includes(p);
              return (
                <label key={p} className={`flex min-h-tap items-center gap-2.5 text-base ${mine ? "" : "text-fg-muted"}`}>
                  <Checkbox
                    checked={form.permissions.includes(p)}
                    disabled={!mine}
                    onChange={(e) => {
                      setForm((f) => toggled(f, p, e.target.checked));
                      s.clear();
                    }}
                  />
                  {permissionWords[p]}
                </label>
              );
            })}
            {someNotMine && <p className="text-sm text-fg-muted">You don't have the greyed ones, so you can't give them.</p>}
          </fieldset>
        );
      })}
    </Frame>
  );
}
