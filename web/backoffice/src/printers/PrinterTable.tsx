// The printers as a table: each with how it is reached, its paper, what it
// prints and how its last job went. What can be done to one (a test page,
// edit, retire or bring back) is under the row's "...".

import { useState } from "react";
import type { PrinterResponse, StationPrinterResponse } from "../../../shared/api-types";
import { Card, StatusChip, useToast } from "../../../shared/ui";
import { useClock } from "../../../shared/use-clock";
import { useAway } from "../../../shared/use-realtime";
import { useVenueClock } from "../../../shared/use-venue";
import { cx } from "../../../shared/ui/cx";
import { cellClass, headCellClass, rowClass, tableClass } from "../../../shared/ui/table";
import { ScrollBox } from "../../../shared/ui/ScrollBox";
import { paperText } from "../paper-logic";
import { RowMenu } from "../RowMenu";
import { agoText, connectionText, printsText, problemOf } from "./printers-logic";
import type { PrinterSettingsApi } from "./use-printers";

interface PrinterTableProps {
  printers: readonly PrinterResponse[];
  stations: readonly StationPrinterResponse[];
  api: PrinterSettingsApi;
  onEdit: (printer: PrinterResponse) => void;
  /** Told what an action was refused for, or null as one starts. */
  onProblem: (message: string | null) => void;
}

// The table runs to the card's edge, its first and last columns 16px in, as DataTable's do.
const edge = "first:pl-4 last:pr-4";

export function PrinterTable({ printers, stations, api, onEdit, onProblem }: PrinterTableProps) {
  const toast = useToast();
  // Nothing in a row's menu can be done from away (ADR-308), so there is none.
  const away = useAway();
  // "12 min ago" moves on each half minute.
  const now = new Date(useClock(30_000));
  const { timezone } = useVenueClock();
  // The printer an action is running on: its menu waits for the answer.
  const [busy, setBusy] = useState<number | null>(null);
  const run = (p: PrinterResponse, what: () => Promise<void>, done: string) => {
    setBusy(p.id);
    onProblem(null);
    what()
      .then(() => toast(done, { tone: "success" }))
      .catch((err: unknown) => onProblem(`${p.name}: ${problemOf(err).message}`))
      .finally(() => setBusy(null));
  };

  return (
    <Card padding="none" className="min-w-0">
      {/* Under 1280px it scrolls sideways; kept tall enough there for a row's menu to open inside. */}
      <ScrollBox label="Printers" boxClassName="min-h-80 xl:min-h-0 xl:overflow-visible">
        <table aria-label="Printers" className={cx(tableClass, "min-w-168")}>
          <thead>
            <tr className="border-b border-line">
              <th scope="col" className={cx(headCellClass(), edge)}>
                Printer
              </th>
              <th scope="col" className={cx(headCellClass(), edge)}>
                Paper
              </th>
              <th scope="col" className={cx(headCellClass(), edge)}>
                Prints
              </th>
              <th scope="col" className={cx(headCellClass(), edge)}>
                Last print
              </th>
              <th scope="col" className={cx(headCellClass(), edge)}>
                <span className="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {printers.map((p, row) => (
              <tr key={p.id} className={rowClass}>
                <td className={cx(cellClass, edge, "leading-tight")}>
                  <span className={cx("block whitespace-nowrap font-semibold", !p.active && "text-fg-muted")}>{p.name}</span>
                  <span className="block tabular-nums text-fg-muted">{connectionText(p)}</span>
                </td>
                <td className={cx(cellClass, edge, "tabular-nums text-fg-2")}>{paperText(p.paper_mm, p.columns)}</td>
                <td className={cx(cellClass, edge, "whitespace-nowrap text-fg-2")}>
                  {p.active ? printsText(p, stations) : <span className="text-fg-muted">Retired</span>}
                </td>
                <td className={cx(cellClass, edge)}>
                  {p.last_job ? (
                    <span className="flex flex-col items-start gap-1">
                      <StatusChip status={{ kind: "print", status: p.last_job.state }} />
                      <span className="text-fg-muted">
                        {p.last_job.label} · {agoText(p.last_job.at, now, timezone)}
                      </span>
                      {p.last_job.error && <span className="max-w-md text-danger">{p.last_job.error}</span>}
                    </span>
                  ) : (
                    <span className="text-fg-muted">Nothing printed yet</span>
                  )}
                </td>
                <td className={cx(cellClass, edge)}>
                  <span hidden={away} className="flex justify-end">
                    <RowMenu
                      name={p.name}
                      disabled={busy === p.id}
                      up={row >= 3 && row >= printers.length - 2}
                      actions={[
                        ...(p.active ? [{ label: "Test page", run: () => run(p, () => api.testPage(p.id), "Test page queued. Check the printer.") }] : []),
                        { label: "Edit", run: () => onEdit(p) },
                        p.active
                          ? { label: "Retire", run: () => run(p, () => api.retire(p.id), `${p.name} retired.`) }
                          : { label: "Bring back", run: () => run(p, () => api.restore(p.id), `${p.name} is back in service.`) },
                      ]}
                    />
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </ScrollBox>
    </Card>
  );
}
