// The permissions card of the Staff and roles screen (D20): the roles as
// pills, and the chosen one's permissions as switches, grouped, with Reset and
// Save role. What you may give is what you hold (ADR-115): a switch for a
// permission you lack cannot be moved, and the server decides in any case.
// Once a switch is moved, Reset and Save role stick to the foot of the
// screen, as the item editor's do, so Save is never scrolled to past the
// switches; Delete this role asks first (EB-19, Phase 20 Task 49c).
//
// The design lists eight switches; a role here grants any of the server's
// permissions, so they are listed in their groups. Its note says anything
// switched off asks for a manager's PIN: that is so for the corrections, and
// the note sits with that group.

import { useEffect, useRef, useState } from "react";
import type { Permission, Person, Role, RoleInput } from "../../../shared/api-types";
import { roleText } from "../../../shared/auth/format";
import { OnAMirror } from "../../../shared/shell/OnAMirror";
import { Button, Card, Confirm } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { pillClass } from "../../../shared/ui/pill";
import { Field, inputClass } from "../FormFields";
import {
  appliesText,
  mayGive,
  permissionGroups,
  permissionWords,
  problemOf,
  roleChanged,
  roleFormFrom,
  toRoleInput,
  toggled,
  type Problem,
  type RoleForm,
} from "./people-logic";
import { Switch } from "../../../shared/ui/Switch";
import { useDraftHeld } from "../shell/leave-guard";

interface RolePanelProps {
  roles: readonly Role[];
  role: Role;
  staff: readonly Person[];
  /** The signed-in person's own permissions: what they may give. */
  held: readonly Permission[];
  /** The role is shown and not changed, whoever is looking: a mirror (ADR-330). */
  readOnly?: boolean;
  onRole: (id: number) => void;
  onSave: (id: number, input: RoleInput) => Promise<void>;
  onDelete: (role: Role) => Promise<void>;
}

export function RolePanel({ roles, role, staff, held, readOnly = false, onRole, onSave, onDelete }: RolePanelProps) {
  const [form, setForm] = useState<RoleForm>(() => roleFormFrom(role));
  const [problem, setProblem] = useState<Problem | null>(null);
  const [busy, setBusy] = useState(false);
  const [deleting, setDeleting] = useState(false);
  // After a delete the confirm's opener is gone or disabled, so the focus is put somewhere that says what happened.
  const heading = useRef<HTMLHeadingElement>(null);
  const alert = useRef<HTMLParagraphElement>(null);
  const [focusAlert, setFocusAlert] = useState(false);
  useEffect(() => {
    if (focusAlert && problem) {
      alert.current?.focus();
      setFocusAlert(false);
    }
  }, [focusAlert, problem]);
  // Another role, or this one's name or grants changed (saved here or on
  // another screen), is the form's new start. Not its people count: someone
  // joining the role must not wipe what is being typed.
  const saved = `${role.id}|${role.name}|${role.permissions.join(",")}`;
  useEffect(() => {
    setForm(roleFormFrom(role));
    setProblem(null);
    // eslint-disable-next-line react-hooks/exhaustive-deps -- `saved` is the role's content
  }, [saved]);

  // A role that grants what you do not hold is not yours to change (ADR-115): the server would refuse.
  const mine = mayGive(held, role.permissions) && !readOnly;

  const changed = roleChanged(role, form);
  // Another role, a person's row, another screen or Sign out asks before the switches are lost (BO-20, ADR-387).
  useDraftHeld(changed && mine, roleText(role.name));
  const run = (fn: () => Promise<void>) => {
    setBusy(true);
    setProblem(null);
    fn()
      .catch((err: unknown) => setProblem(problemOf(err)))
      .finally(() => setBusy(false));
  };

  return (
    <Card padding="lg" className="flex min-w-0 flex-col">
      <div role="group" aria-label="Roles" className="flex flex-wrap gap-2">
        {roles.map((r) => (
          <button key={r.id} type="button" aria-pressed={r.id === role.id} className={pillClass(r.id === role.id)} onClick={() => onRole(r.id)}>
            {roleText(r.name)}
            <span className="text-sm tabular-nums" aria-label={r.people === 1 ? "1 person" : `${r.people} people`}>
              {r.people}
            </span>
          </button>
        ))}
      </div>

      <form
        aria-label={`Permissions of ${roleText(role.name)}`}
        className="mt-5 flex flex-1 flex-col"
        onSubmit={(e) => {
          e.preventDefault();
          if (mine) run(() => onSave(role.id, toRoleInput(form, role)));
        }}
      >
        <h2 ref={heading} tabIndex={-1} className="font-title text-xl focus:outline-none">
          Permissions · {roleText(role.name)}
        </h2>
        <p className="mt-1 text-sm text-fg-muted">{appliesText(staff, role)}</p>
        {!mine && !readOnly && (
          <p className="mt-3 rounded bg-chip-warning-bg px-3 py-2.5 text-sm leading-relaxed text-chip-warning-fg">
            This role can do things you cannot, so it is not yours to change.
          </p>
        )}

        {problem && problem.field !== "name" && (
          <p ref={alert} tabIndex={-1} role="alert" className="mt-3 text-base text-danger focus:outline-none">
            {problem.message}
          </p>
        )}

        <div className="mt-4">
          <Field label="Role name" error={problem?.field === "name" ? problem.message : null}>
            {(id, aria) => (
              <input
                id={id}
                {...aria}
                className={inputClass}
                value={form.name}
                maxLength={40}
                disabled={!mine}
                onChange={(e) => {
                  setForm((f) => ({ ...f, name: e.target.value }));
                  setProblem(null);
                }}
              />
            )}
          </Field>
        </div>

        {permissionGroups.map((g) => (
          <fieldset key={g.title} className="mt-5">
            <legend className="text-meta font-semibold uppercase text-fg-muted">{g.title}</legend>
            {g.permissions.map((p) => (
              <Switch
                key={p}
                layout="row"
                label={permissionWords[p]}
                on={form.permissions.includes(p)}
                disabled={!mine || !held.includes(p)}
                onChange={(on) => {
                  setForm((f) => toggled(f, p, on));
                  setProblem(null);
                }}
              />
            ))}
            {g.note && <p className="mt-1 rounded bg-chip-warning-bg px-3 py-2.5 text-sm leading-relaxed text-chip-warning-fg">{g.note}</p>}
            {!readOnly && g.permissions.some((p) => !held.includes(p)) && (
              <p className="mt-1 text-sm text-fg-muted">You don't have the greyed ones, so you can't give them.</p>
            )}
          </fieldset>
        ))}

        {readOnly && <OnAMirror className="mt-6" />}
        <div
          hidden={readOnly}
          className={cx(
            "mt-6 flex flex-wrap items-center gap-2.5",
            changed && "sticky bottom-0 z-10 rounded-card border border-line bg-raised px-4 py-3 shadow-card short:py-2",
          )}
        >
          {/* Always there, so a screen reader hears its words change; out of sight, and taking no line, while there are none. */}
          <p role="status" className={changed ? "w-full text-base text-fg-2" : "sr-only"}>
            {changed ? `Changes to ${roleText(role.name)} not saved yet.` : ""}
          </p>
          <Button
            className="flex-1"
            disabled={busy || !changed}
            onClick={() => {
              setForm(roleFormFrom(role));
              setProblem(null);
            }}
          >
            Reset
          </Button>
          <Button type="submit" variant="primary" className="flex-1" disabled={busy || !changed || !mine}>
            {busy ? "Saving" : "Save role"}
          </Button>
        </div>
        {role.people === 0 && mine && (
          <Button variant="danger" className="mt-2.5" disabled={busy} onClick={() => setDeleting(true)}>
            Delete this role
          </Button>
        )}
      </form>
      <Confirm
        open={deleting}
        title={`Delete the ${roleText(role.name)} role?`}
        confirmLabel="Delete role"
        tone="danger"
        onClose={() => setDeleting(false)}
        onConfirm={() => {
          setDeleting(false);
          setBusy(true);
          setProblem(null);
          onDelete(role)
            .then(() => heading.current?.focus())
            .catch((err: unknown) => {
              setProblem(problemOf(err));
              setFocusAlert(true);
            })
            .finally(() => setBusy(false));
        }}
      >
        <p className="text-base">Nobody holds it, so nobody's permissions change. Its name and switches go: to have it again, add it again.</p>
      </Confirm>
    </Card>
  );
}
