// The paired devices as a table: each with its kind, when it was paired and
// last heard from, and a chip for where it stands. Rename and revoke are
// under the row's "...". A revoked device stays on the list, with nothing
// left to do to it. The back office's table (44px rows, 13px cells), with no
// icon beside a name: the kind is said in words under it (Phase 19 Task 18b2).

import type { DeviceRecordResponse } from "../../../shared/api-types";
import { Card, StatusChip } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { chipClass } from "../../../shared/ui/StatusChip";
import { cellClass, headCellClass, rowClass, tableClass } from "../../../shared/ui/table";
import { useOnMirror } from "../../../shared/use-mirror";
import { useAway } from "../../../shared/use-realtime";
import { useVenueClock } from "../../../shared/use-venue";
import { RowMenu } from "../RowMenu";
import { dateText, deviceActions, kindText, lastSeenText, revokedText, stateOf, type DeviceAction } from "./devices-logic";

interface DeviceTableProps {
  /** In the order shown: in service, then revoked. */
  devices: readonly DeviceRecordResponse[];
  now: Date;
  onRename: (device: DeviceRecordResponse) => void;
  onRevoke: (device: DeviceRecordResponse) => void;
}

// The table runs to the card's edge, its first and last columns 16px in, as DataTable's do.
const edge = "first:pl-4 last:pr-4";
// A Record over the actions, so one added in the logic fails the build until it has a label.
const actionLabels: Record<DeviceAction, string> = { rename: "Rename", revoke: "Revoke" };

export function DeviceTable({ devices, now, onRename, onRevoke }: DeviceTableProps) {
  const { timezone } = useVenueClock();
  // From away a device can be unpaired, a lost phone say, and not renamed (ADR-308).
  const away = useAway();
  const mirror = useOnMirror();
  return (
    <Card padding="none" className="min-w-0">
      {/* Under 1280px it scrolls sideways; kept tall enough there for a row's menu to open inside. */}
      {/* Positioned, so the labels only a screen reader hears, which are absolute, are clipped
          with the table and do not make the whole page scroll sideways on a phone. */}
      <div className="min-h-80 relative overflow-x-auto xl:min-h-0 xl:overflow-visible">
        <table aria-label="Devices" className={cx(tableClass, "min-w-176")}>
          <thead>
            <tr className="border-b border-line">
              <th scope="col" className={cx(headCellClass(), edge)}>
                Device
              </th>
              <th scope="col" className={cx(headCellClass(), edge)}>
                Paired
              </th>
              <th scope="col" className={cx(headCellClass(), edge)}>
                Last heard from
              </th>
              <th scope="col" className={cx(headCellClass(), edge)}>
                State
              </th>
              <th scope="col" className={cx(headCellClass(), edge)}>
                <span className="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {devices.map((d, row) => {
              const revoked = d.revoked_at !== undefined;
              const actions = deviceActions(d, away, mirror);
              return (
                <tr key={d.id} className={rowClass}>
                  <td className={cx(cellClass, edge, "leading-tight")}>
                    <span className="flex flex-wrap items-center gap-x-2.5 gap-y-1">
                      <span className={cx("font-semibold", revoked && "text-fg-muted")}>{d.name}</span>
                      {/* Plain information, so the info chip's blue, with its word (tokens.md). */}
                      {d.this && (
                        <span className={chipClass("info", "row")}>
                          <span aria-hidden="true" className="size-1.5 shrink-0 rounded-round bg-current" />
                          This device
                        </span>
                      )}
                    </span>
                    <span className="block text-fg-muted">
                      {kindText(d)}
                      {revoked && `. ${revokedText(d, timezone)}`}
                      {d.this && ". You are using it: revoke it from another back office."}
                    </span>
                  </td>
                  <td className={cx(cellClass, edge, "whitespace-nowrap text-fg-2")}>{dateText(d.paired_at, timezone)}</td>
                  <td className={cx(cellClass, edge, "text-fg-2")}>{lastSeenText(d, now, timezone)}</td>
                  <td className={cx(cellClass, edge)}>
                    <StatusChip status={{ kind: "device", status: stateOf(d, now) }} />
                  </td>
                  {/* Every row is 44px at least (rowClass), with its menu or without. */}
                  <td className={cx(cellClass, edge)}>
                    {actions.length > 0 && (
                      <span className="flex justify-end">
                        <RowMenu
                          name={d.name}
                          disabled={false}
                          up={row >= 3 && row >= devices.length - 2}
                          actions={actions.map((action) => ({ label: actionLabels[action], run: () => (action === "rename" ? onRename(d) : onRevoke(d)) }))}
                        />
                      </span>
                    )}
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </Card>
  );
}
