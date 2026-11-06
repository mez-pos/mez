// One list of the Stations and courses view (backoffice-menu.md): each row with
// what names it, how many items it carries, and what can be done to it. A
// station and a course are drawn the same way, so one card does both. A row
// is 44px at least, its buttons the back office's 32px (Phase 19 Task 18a1).

import type { ReactNode } from "react";
import { Button, Card, EmptyState, InboxIcon } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { flowText, itemsText, timingText, type SetupRow } from "./setup-logic";

export interface SetupCardProps {
  title: string;
  description: ReactNode;
  addLabel: string;
  empty: string;
  rows: readonly SetupRow[];
  /** An edit is out: nothing else is started meanwhile. */
  busy: boolean;
  /** The rows are read and none is changed: a mirror (ADR-330). */
  readOnly?: boolean;
  onAdd: () => void;
  /** What its edit button says: a course is renamed; a station's times are edited with its name. */
  editLabel?: string;
  onRename: (row: SetupRow) => void;
  onMove: (row: SetupRow, delta: -1 | 1) => void;
  onRetire: (row: SetupRow) => void;
  onRestore: (row: SetupRow) => void;
}

export function SetupCard({
  title,
  description,
  addLabel,
  empty,
  rows,
  busy,
  readOnly = false,
  onAdd,
  editLabel = "Rename",
  onRename,
  onMove,
  onRetire,
  onRestore,
}: SetupCardProps) {
  return (
    <Card padding="lg" className="min-w-0">
      <div className="flex flex-wrap items-start justify-between gap-4">
        <div className="min-w-0 flex-1">
          <h2 className="font-title text-xl">{title}</h2>
          <p className="mt-1 text-base text-fg-2">{description}</p>
        </div>
        {!readOnly && (
          <Button disabled={busy} onClick={onAdd}>
            {addLabel}
          </Button>
        )}
      </div>

      {rows.length === 0 ? (
        <div className="mt-4">
          <EmptyState icon={<InboxIcon />} line={empty} />
        </div>
      ) : (
        <ul className="mt-4 flex flex-col divide-y divide-line-soft border-y border-line-soft">
          {rows.map((r, i) => (
            <li key={r.id} className="flex min-h-11 flex-wrap items-center gap-x-4 gap-y-2 py-1.5">
              {/* The name and what is known of it on one line where they fit, so a row is 44px. */}
              <div className="flex min-w-0 flex-1 flex-wrap items-baseline gap-x-3 gap-y-1">
                <p className={cx("text-base font-semibold leading-tight", !r.active && "text-fg-muted line-through")}>{r.name}</p>
                <p className="flex flex-wrap gap-x-3 text-sm leading-tight text-fg-muted">
                  <span>{r.tag}</span>
                  {r.kind === "expo" ? <span>Expo: every station&apos;s tickets</span> : <span>{itemsText(r.items)}</span>}
                  {r.timing && <span>{timingText(r.timing)}</span>}
                  {r.kind !== "expo" && r.flow && flowText(r.flow) !== "" && <span>{flowText(r.flow)}</span>}
                  {!r.active && <span>Retired</span>}
                </p>
              </div>
              <div hidden={readOnly} className="flex flex-wrap gap-2">
                <Button size="sm" aria-label={`${editLabel} ${r.name}`} disabled={busy} onClick={() => onRename(r)}>
                  {editLabel}
                </Button>
                <Button size="sm" aria-label={`Move ${r.name} up`} disabled={busy || i === 0} onClick={() => onMove(r, -1)}>
                  ↑
                </Button>
                <Button size="sm" aria-label={`Move ${r.name} down`} disabled={busy || i === rows.length - 1} onClick={() => onMove(r, 1)}>
                  ↓
                </Button>
                {r.active ? (
                  <Button size="sm" variant="danger" disabled={busy} onClick={() => onRetire(r)}>
                    Retire
                  </Button>
                ) : (
                  <Button size="sm" disabled={busy} onClick={() => onRestore(r)}>
                    Bring back
                  </Button>
                )}
              </div>
            </li>
          ))}
        </ul>
      )}
    </Card>
  );
}
