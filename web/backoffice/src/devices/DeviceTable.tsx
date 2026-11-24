// The paired devices as a table: each with its kind, when it was paired and
// last heard from, and a chip for where it stands. Unlock (while wrong PINs
// hold it), rename and revoke are under the row's "...". A revoked device stays on the list, with nothing
// left to do to it. The back office's table (44px rows, 13px cells), with no
// icon beside a name: the kind is said in words under it (Phase 19 Task 18b2).

import type { DeviceRecordResponse } from "../../../shared/api-types";
import { Card, StatusChip } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { chipClass } from "../../../shared/ui/StatusChip";
import { cellClass, headCellClass, rowClass, tableClass } from "../../../shared/ui/table";
import { ScrollBox } from "../../../shared/ui/ScrollBox";
import { useOnMirror } from "../../../shared/use-mirror";
import { useAway } from "../../../shared/use-realtime";
import { useVenueClock } from "../../../shared/use-venue";
import { RowMenu } from "../RowMenu";
import { dateText, deviceActions, deviceLockNote, heardText, kindText, lastSeenText, revokedText, stateOf, type DeviceAction } from "./devices-logic";

interface DeviceTableProps {
  /** In the order shown: in service, then revoked. */
  devices: readonly DeviceRecordResponse[];
  now: Date;
  onRename: (device: DeviceRecordResponse) => void;
  onRevoke: (device: DeviceRecordResponse) => void;
  /** A device locked by wrong PINs (ADR-610). */
  onUnlock: (device: DeviceRecordResponse) => void;
}

// The table runs to the card's edge, its first and last columns 16px in, as DataTable's do.
const edge = "first:pl-4 last:pr-4";
// Narrower than 44rem, the table's floor, the card holds the phone's table
// (ADR-485): the name, the state and the "..." as columns, the rest in lines
// under the name; nothing scrolls, and a row's menu hangs out of the card.
// From the floor up the columns are back. Either way the box clips only a
// table still wider than the card (a long name, say), and then keeps the
// height a row's menu opens in.
const wide = "hidden @min-[44rem]:table-cell";
const narrow = "@min-[44rem]:hidden";
// On a narrow card a chip's column and the "..." take what they need and the name the rest.
const snug = "@max-[44rem]:w-px";
// A Record over the actions, so one added in the logic fails the build until it has a label.
const actionLabels: Record<DeviceAction, string> = { unlock: "Unlock", rename: "Rename", revoke: "Revoke" };

export function DeviceTable({ devices, now, onRename, onRevoke, onUnlock }: DeviceTableProps) {
  const { timezone } = useVenueClock();
  // From away a device can be unpaired, a lost phone say, and not renamed (ADR-308).
  const away = useAway();
  const mirror = useOnMirror();
  return (
    <Card padding="none" className="min-w-0">
      <ScrollBox label="Devices" clip="when-wider" className="@container" boxClassName="data-clips:min-h-80">
        <table aria-label="Devices" className={tableClass}>
          <thead>
            <tr className="border-b border-line">
              <th scope="col" className={cx(headCellClass(), edge)}>
                Device
              </th>
              <th scope="col" className={cx(headCellClass(), edge, wide)}>
                Paired
              </th>
              <th scope="col" className={cx(headCellClass(), edge, wide)}>
                Last heard from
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
            {devices.map((d, row) => {
              const revoked = d.revoked_at !== undefined;
              const actions = deviceActions(d, away, now, mirror);
              const lock = deviceLockNote(d, now);
              const run = { unlock: onUnlock, rename: onRename, revoke: onRevoke } satisfies Record<DeviceAction, (device: DeviceRecordResponse) => void>;
              return (
                <tr key={d.id} className={rowClass}>
                  <td className={cx(cellClass, edge, "leading-tight @max-[44rem]:wrap-anywhere")}>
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
                    <span className={cx("block text-fg-2", narrow)}>{heardText(d, now, timezone)}</span>
                  </td>
                  <td className={cx(cellClass, edge, wide, "whitespace-nowrap text-fg-2")}>{dateText(d.paired_at, timezone)}</td>
                  <td className={cx(cellClass, edge, wide, "text-fg-2")}>{lastSeenText(d, now, timezone)}</td>
                  <td className={cx(cellClass, edge)}>
                    <StatusChip status={{ kind: "device", status: stateOf(d, now) }} />
                    {/* Why it is locked and for how long, under the chip, as a person's is on Staff (ADR-610). */}
                    {lock && <span className="mt-1 block text-fg-muted">{lock}</span>}
                  </td>
                  {/* Every row is 44px at least (rowClass), with its menu or without. */}
                  <td className={cx(cellClass, edge)}>
                    {actions.length > 0 && (
                      <span className="flex justify-end">
                        <RowMenu
                          name={d.name}
                          disabled={false}
                          up={row >= 3 && row >= devices.length - 2}
                          actions={actions.map((action) => ({ label: actionLabels[action], run: () => run[action](d) }))}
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
