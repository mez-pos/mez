// Staff and roles (D20): the staff in a table, and beside it the role of
// whoever is picked, with what it may do as switches. What you may give is
// what you hold (ADR-115): the server decides, the screen shows it.
//
// Left out of the design: the roster and the Shift column (there are no
// timesheets), "on shift now", a phone number, and the PIN column: a PIN is
// kept as a hash and none of it can be shown. A new PIN is set from a row's
// menu, and so is Unlock for someone too many wrong PINs locked (ADR-260).

import { ChevronRightIcon, UserPlusIcon } from "lucide-react";
import { useState } from "react";
import type { Permission, Person, Role } from "../../../shared/api-types";
import { useVenueClock } from "../../../shared/use-venue";
import { initials, roleText } from "../../../shared/auth/format";
import { useAuth } from "../../../shared/auth/use-auth";
import { OnAMirror } from "../../../shared/shell/OnAMirror";
import { Button, Card, Confirm, EmptyState, InboxIcon, StatusChip, useToast } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { cellClass, headCellClass, rowClass, tableClass } from "../../../shared/ui/table";
import { ScrollBox } from "../../../shared/ui/ScrollBox";
import { useClock } from "../../../shared/use-clock";
import { useOnMirror } from "../../../shared/use-mirror";
import { CheckField } from "../FormFields";
import { RowMenu } from "../RowMenu";
import { usePermissions } from "../shell/BackOfficeShell";
import { useLeave } from "../shell/leave-guard";
import { PinModal, RoleModal, StaffModal } from "./PeopleForms";
import {
  chosenRole,
  deactivateWords,
  lockedNote,
  peopleSummary,
  problemOf,
  sinceText,
  reachOf,
  staffActions,
  staffRows,
  staffStateOf,
  unlockWords,
  type StaffAction,
} from "./people-logic";
import { RolePanel } from "./RolePanel";
import { usePeople, type PeopleApi } from "./use-people";
import { focusButton } from "../../../shared/ui/focus";

type Open =
  | { kind: "add-staff" }
  | { kind: "edit-staff"; person: Person }
  | { kind: "pin"; person: Person }
  | { kind: "deactivate"; person: Person }
  | { kind: "unlock"; person: Person }
  | { kind: "add-role" };

/** What picking a person does, said once above the table and read with each person (BO-12). */
const pickHint = "staff-pick-hint";
export function PeopleScreen() {
  const api = usePeople();
  const toast = useToast();
  const held = usePermissions();
  // A mirror shows who is on the staff and what each role may do, and changes neither (ADR-330).
  const mirror = useOnMirror();
  const [open, setOpen] = useState<Open | null>(null);
  const [problem, setProblem] = useState<string | null>(null);
  const [wanted, setWanted] = useState<number | null>(null);
  const [showOff, setShowOff] = useState(false);
  const data = api.list.data;
  const role = data ? chosenRole(data.roles, wanted) : null;
  // Another role, by its pill, a person's row or a role just added, asks first
  // while the one shown holds switches not saved (BO-20).
  const leave = useLeave();
  const chooseRole = (id: number) => {
    if (id !== role?.id) leave(() => setWanted(id));
  };
  const off = data ? data.staff.filter((p) => !p.active).length : 0;
  const now = new Date(useClock(30_000));

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="font-title text-title leading-tight">Staff</h1>
          <p className="mt-1 text-base text-fg-muted">{data ? peopleSummary(data.staff) : "Reading the staff"}</p>
        </div>
        {mirror ? (
          <OnAMirror />
        ) : (
          <div className="flex flex-wrap gap-2.5">
            <Button disabled={!data} onClick={() => setOpen({ kind: "add-role" })}>
              Add a role
            </Button>
            {/* A secondary: the role panel's Save role is the screen's one primary (tokens.md). */}
            <Button disabled={!data} onClick={() => setOpen({ kind: "add-staff" })}>
              <UserPlusIcon aria-hidden="true" size={18} />
              Add a person
            </Button>
          </div>
        )}
      </div>

      {problem && (
        <p role="alert" className="text-base text-danger">
          {problem}
        </p>
      )}
      {api.list.isPending && <p className="text-base text-fg-muted">Loading the people</p>}
      {api.list.error && (
        <EmptyState icon={<InboxIcon />} line={problemOf(api.list.error).message} action={{ label: "Try again", onClick: () => void api.list.refetch() }} />
      )}
      {data && (
        <div className="grid grid-cols-1 items-start gap-4 xl:grid-cols-[minmax(0,1fr)_var(--aside)]">
          <div className="flex min-w-0 flex-col gap-3">
            <StaffTable
              staff={staffRows(data.staff, showOff)}
              roles={data.roles}
              held={held}
              roleId={role?.id ?? null}
              now={now}
              api={api}
              readOnly={mirror}
              onRole={chooseRole}
              onOpen={setOpen}
              onProblem={setProblem}
            />
            {off > 0 && (
              <div className="max-w-md">
                <CheckField label={`Show the ${off} deactivated`} checked={showOff} onChange={setShowOff} />
              </div>
            )}
          </div>
          {role && (
            <RolePanel
              roles={data.roles}
              role={role}
              staff={data.staff}
              held={held}
              readOnly={mirror}
              onRole={chooseRole}
              onSave={async (id, input) => {
                await api.updateRole(id, input);
                toast("Saved. It applies to everyone with this role from their next step.", { tone: "success" });
              }}
              onDelete={async (r) => {
                await api.deleteRole(r.id);
                setWanted(null);
                toast(`Deleted the ${roleText(r.name)} role.`, { tone: "success" });
              }}
            />
          )}
        </div>
      )}
      {data && open && <Opened open={open} staff={data.staff} roles={data.roles} api={api} onRole={chooseRole} onClose={() => setOpen(null)} />}
    </div>
  );
}

interface StaffTableProps {
  staff: readonly Person[];
  /** Every role, for what each person's grants: a row offers only what the server lets the viewer do (EB-19). */
  roles: readonly Role[];
  /** The signed-in person's own permissions. */
  held: readonly Permission[];
  /** The role shown beside the table: its people are marked. */
  roleId: number | null;
  /** For how long ago a lock fell. */
  now: Date;
  api: PeopleApi;
  /** Nobody is changed: a row has no menu. */
  readOnly: boolean;
  onRole: (id: number) => void;
  onOpen: (o: Open) => void;
  onProblem: (message: string | null) => void;
}

// The table runs to the card's edge, its first and last columns 16px in, as DataTable's do.
const edge = "first:pl-4 last:pr-4";
// Narrower than 34rem, the table's floor, the card holds the phone's table
// (ADR-485): the name, the state and the "..." as columns, the rest in lines
// under the name; nothing scrolls, and a row's menu hangs out of the card.
// From the floor up the columns are back. Either way the box clips only a
// table still wider than the card (a long name, say), and then keeps the
// height a row's menu opens in.
const wide = "hidden @min-[34rem]:table-cell";
const narrow = "@min-[34rem]:hidden";
// On a narrow card a chip's column and the "..." take what they need and the name the rest.
const snug = "@max-[34rem]:w-px";
// A Record over the actions, so one added in the logic fails the build until it has a label.
const actionLabels: Record<StaffAction, string> = { unlock: "Unlock", edit: "Edit", pin: "New PIN", deactivate: "Deactivate", "bring-back": "Bring back" };

function StaffTable({ staff, roles, held, roleId, now, api, readOnly, onRole, onOpen, onProblem }: StaffTableProps) {
  const { timezone } = useVenueClock();
  const status = useAuth();
  const me = status.kind === "signed_in" ? status.staff.id : "";
  const bringBack = (p: Person) => {
    onProblem(null);
    api.setActive(p.id, true).catch((err: unknown) => onProblem(problemOf(err).message));
  };
  const run = (action: StaffAction, p: Person) => {
    switch (action) {
      case "unlock":
        return onOpen({ kind: "unlock", person: p });
      case "edit":
        return onOpen({ kind: "edit-staff", person: p });
      case "pin":
        return onOpen({ kind: "pin", person: p });
      case "deactivate":
        return onOpen({ kind: "deactivate", person: p });
      case "bring-back":
        return bringBack(p);
    }
  };
  if (staff.length === 0) {
    return (
      <Card>
        <EmptyState icon={<InboxIcon />} line="Nobody is on the staff list." />
      </Card>
    );
  }
  return (
    <Card padding="none" className="min-w-0">
      <p id={pickHint} className="px-4 pt-3 text-sm text-fg-muted">
        Pick a person to show their role&apos;s permissions.
      </p>
      {/* While it clips, 4px at its foot, so the last person's focus ring is not cut. */}
      <ScrollBox label="Staff" clip="when-wider" className="@container" boxClassName="data-clips:min-h-80 data-clips:pb-1">
        <table aria-label="Staff" className={tableClass}>
          <thead>
            <tr className="border-b border-line">
              <th scope="col" className={cx(headCellClass(), edge)}>
                Person
              </th>
              <th scope="col" className={cx(headCellClass(), edge, wide)}>
                Role
              </th>
              <th scope="col" className={cx(headCellClass(), edge, snug)}>
                State
              </th>
              <th scope="col" className={cx(headCellClass(), edge, snug)}>
                <span className="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {staff.map((p, row) => {
              const shown = p.role_id === roleId;
              const lock = lockedNote(p, now, timezone);
              const theirs = roles.find((r) => r.id === p.role_id)?.permissions;
              const actions = staffActions(p, me, now, readOnly, reachOf(held, theirs, p.id === me));
              return (
                // The person whose role is shown on the selected ground: the role's pill is the panel's choice in ink.
                <tr key={p.id} className={cx(rowClass, shown && "bg-selected")}>
                  {/* Its own padding: the button is the row's 44px, and the cell's would add 12 to it. */}
                  <td className="py-0 pl-2 pr-3 @max-[34rem]:wrap-anywhere">
                    {/* The person is the button: picking them shows their role's permissions (BO-12). On a narrow card the name wraps: cut short, it would hold the table to its whole width. */}
                    <button
                      type="button"
                      onClick={() => onRole(p.role_id)}
                      aria-current={shown ? "true" : undefined}
                      aria-describedby={pickHint}
                      className={cx("flex min-h-11 w-full items-center gap-2.5 rounded px-2 text-left leading-tight", focusButton)}
                    >
                      {/* Initials in a round mark, 32px: an avatar is the one thing round besides a dot (tokens.md). It repeats the name, so a narrow card leaves it out for the words. */}
                      <span
                        aria-hidden="true"
                        className="hidden size-8 shrink-0 items-center justify-center rounded-round bg-sunken text-sm font-semibold text-fg-2 @min-[34rem]:flex"
                      >
                        {initials(p.name) || "?"}
                      </span>
                      <span className="min-w-0">
                        <span className={cx("block truncate text-base font-semibold @max-[34rem]:whitespace-normal", !p.active && "text-fg-muted")}>
                          {p.name}
                          {p.id === me && <span className="font-normal text-fg-muted"> (you)</span>}
                        </span>
                        <span className="block text-sm tabular-nums text-fg-muted">
                          <span className={narrow}>{roleText(p.role_name)} · </span>
                          {sinceText(p, timezone)}
                        </span>
                      </span>
                      <ChevronRightIcon aria-hidden="true" size={18} className={cx("ml-auto shrink-0", shown ? "text-fg" : "text-fg-muted")} />
                    </button>
                    {/* On a narrow card why they are locked goes under them, in line with their name: the button's 8 in. */}
                    {lock && <span className={cx("block pb-1.5 pl-2 leading-tight text-fg-muted", narrow)}>{lock}</span>}
                  </td>
                  <td className={cx(cellClass, edge, wide, "text-fg-2")}>{roleText(p.role_name)}</td>
                  <td className={cx(cellClass, edge)}>
                    <StatusChip status={{ kind: "staff", status: staffStateOf(p, now) }} />
                    {lock && <span className="mt-1 hidden text-fg-muted @min-[34rem]:block">{lock}</span>}
                  </td>
                  <td className={cx(cellClass, edge)}>
                    {actions.length > 0 && (
                      <span className="flex justify-end">
                        <RowMenu
                          name={p.name}
                          disabled={false}
                          up={row >= 3 && row >= staff.length - 2}
                          actions={actions.map((action) => ({ label: actionLabels[action], run: () => run(action, p) }))}
                        />
                      </span>
                    )}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </ScrollBox>
    </Card>
  );
}

interface OpenedProps {
  open: Open;
  staff: readonly Person[];
  roles: readonly Role[];
  api: PeopleApi;
  /** Shows a role just made. */
  onRole: (id: number) => void;
  onClose: () => void;
}

function Opened({ open, staff, roles, api, onRole, onClose }: OpenedProps) {
  const held = usePermissions();
  const toast = useToast();
  switch (open.kind) {
    case "add-staff":
      return (
        <StaffModal
          person={null}
          staff={staff}
          roles={roles}
          held={held}
          onSave={async (input) => {
            await api.addStaff(input);
            toast(`Added ${input.name}.`, { tone: "success" });
          }}
          onClose={onClose}
        />
      );
    case "edit-staff":
      return (
        <StaffModal
          person={open.person}
          staff={staff}
          roles={roles}
          held={held}
          onSave={async (input) => {
            await api.updateStaff(open.person.id, input);
            toast("Saved.", { tone: "success" });
          }}
          onClose={onClose}
        />
      );
    case "pin":
      return (
        <PinModal
          person={open.person}
          roles={roles}
          onSave={async (pin) => {
            await api.resetPIN(open.person.id, pin);
            toast(`${open.person.name} has a new PIN and is signed out.`, { tone: "success" });
          }}
          onClose={onClose}
        />
      );
    case "deactivate":
      return <DeactivateConfirm person={open.person} api={api} onClose={onClose} />;
    case "unlock":
      return <UnlockConfirm person={open.person} api={api} onClose={onClose} />;
    case "add-role":
      return (
        <RoleModal
          role={null}
          held={held}
          onSave={async (input) => {
            onRole(await api.addRole(input));
            toast(`Added the ${input.name} role.`, { tone: "success" });
          }}
          onClose={onClose}
        />
      );
  }
}

function DeactivateConfirm({ person, api, onClose }: { person: Person; api: PeopleApi; onClose: () => void }) {
  const toast = useToast();
  const [problem, setProblem] = useState<string | null>(null);
  return (
    <Confirm
      open
      title={`Deactivate ${person.name}?`}
      confirmLabel="Deactivate"
      onClose={onClose}
      onConfirm={() => {
        api
          .setActive(person.id, false)
          .then(() => {
            toast(`${person.name} is deactivated.`, { tone: "success" });
            onClose();
          })
          .catch((err: unknown) => setProblem(problemOf(err).message));
      }}
    >
      <p className="text-base">{deactivateWords(person)}</p>
      {problem && (
        <p role="alert" className="mt-3 text-base text-danger">
          {problem}
        </p>
      )}
    </Confirm>
  );
}

function UnlockConfirm({ person, api, onClose }: { person: Person; api: PeopleApi; onClose: () => void }) {
  const toast = useToast();
  const [problem, setProblem] = useState<string | null>(null);
  // The minutes left of a timed lock count down while the confirm is open (EB-15).
  const now = new Date(useClock(30_000));
  return (
    <Confirm
      open
      title={`Unlock ${person.name}?`}
      confirmLabel="Unlock"
      onClose={onClose}
      onConfirm={() => {
        api
          .unlock(person.id)
          .then(() => {
            toast(`${person.name} is unlocked.`, { tone: "success" });
            onClose();
          })
          .catch((err: unknown) => setProblem(problemOf(err).message));
      }}
    >
      <p className="text-base">{unlockWords(person, now)}</p>
      {problem && (
        <p role="alert" className="mt-3 text-base text-danger">
          {problem}
        </p>
      )}
    </Confirm>
  );
}
