// The printers as a table: each with how it is reached, its paper, what it
// prints and how its last job went. What can be done to one (a test page,
// edit, retire or bring back) is under the row's "...".

import { useState } from "react";
import { RetireConfirm } from "../RetireConfirm";
import { retirePrinterWords, type RetireWords } from "../retire-logic";
import type { LastJobResponse, PrinterResponse, StationPrinterResponse } from "../../../shared/api-types";
import { Card, StatusChip, useToast } from "../../../shared/ui";
import { useClock } from "../../../shared/use-clock";
import { useAway } from "../../../shared/use-realtime";
import { useVenueClock } from "../../../shared/use-venue";
import { cx } from "../../../shared/ui/cx";
import { cellClass, headCellClass, rowClass, tableClass } from "../../../shared/ui/table";
import { ScrollBox } from "../../../shared/ui/ScrollBox";
import { paperText } from "../paper-logic";
import { RowMenu } from "../RowMenu";
import { agoText, connectionText, paperPrintsText, printsText, problemOf } from "./printers-logic";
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
// Narrower than 42rem, the table's floor, the card holds the phone's table
// (ADR-485): the name, the state and the "..." as columns, the rest in lines
// under the name; nothing scrolls, and a row's menu hangs out of the card.
// From the floor up the columns are back. Either way the box clips only a
// table still wider than the card (a long name, say), and then keeps the
// height a row's menu opens in.
const wide = "hidden @min-[42rem]:table-cell";
const narrow = "@min-[42rem]:hidden";
// On a narrow card a chip's column and the "..." take what they need and the name the rest.
const snug = "@max-[42rem]:w-px";

export function PrinterTable({ printers, stations, api, onEdit, onProblem }: PrinterTableProps) {
  const toast = useToast();
  // Nothing in a row's menu can be done from away (ADR-308), so there is none.
  const away = useAway();
  // "12 min ago" moves on each half minute.
  const now = new Date(useClock(30_000));
  const { timezone } = useVenueClock();
  // The printer an action is running on: its menu waits for the answer.
  const [busy, setBusy] = useState<number | null>(null);
  // What a Retire is asking about, and what it does once agreed (BO-31).
  const [retiring, setRetiring] = useState<{ words: RetireWords; retire: () => void } | null>(null);
  const stationNames = new Map(stations.map((s) => [s.code, s.name]));
  const askRetire = (p: PrinterResponse) =>
    setRetiring({
      words: retirePrinterWords(p.name, { receipts: p.is_receipt, stations: p.stations.map((code) => stationNames.get(code) ?? code) }),
      retire: () => run(p, () => api.retire(p.id), `${p.name} retired.`),
    });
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
      <ScrollBox label="Printers" clip="when-wider" className="@container" boxClassName="data-clips:min-h-80">
        <table aria-label="Printers" className={tableClass}>
          <thead>
            <tr className="border-b border-line">
              <th scope="col" className={cx(headCellClass(), edge)}>
                Printer
              </th>
              <th scope="col" className={cx(headCellClass(), edge, wide)}>
                Paper
              </th>
              <th scope="col" className={cx(headCellClass(), edge, wide)}>
                Prints
              </th>
              <th scope="col" className={cx(headCellClass(), edge, snug)}>
                Last print
              </th>
              <th scope="col" className={cx(headCellClass(), edge, snug)}>
                <span className="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {printers.map((p, row) => (
              <tr key={p.id} className={rowClass}>
                <td className={cx(cellClass, edge, "leading-tight @max-[42rem]:wrap-anywhere")}>
                  <span className={cx("block font-semibold @min-[42rem]:whitespace-nowrap", !p.active && "text-fg-muted")}>{p.name}</span>
                  <span className="block tabular-nums text-fg-muted">{connectionText(p)}</span>
                  <span className={cx("block", p.active ? "text-fg-2" : "text-fg-muted", narrow)}>{paperPrintsText(p, stations)}</span>
                  <span className={cx("flex flex-col gap-0.5", narrow)}>
                    {p.last_job ? <JobWords job={p.last_job} now={now} timezone={timezone} /> : <span className="text-fg-muted">Nothing printed yet</span>}
                  </span>
                </td>
                <td className={cx(cellClass, edge, wide, "tabular-nums text-fg-2")}>{paperText(p.paper_mm, p.columns)}</td>
                <td className={cx(cellClass, edge, wide, "whitespace-nowrap text-fg-2")}>
                  {p.active ? printsText(p, stations) : <span className="text-fg-muted">Retired</span>}
                </td>
                <td className={cx(cellClass, edge)}>
                  {/* On a narrow card the chip alone: its words are under the name. */}
                  {p.last_job ? (
                    <span className="flex flex-col items-start gap-1">
                      <StatusChip status={{ kind: "print", status: p.last_job.state, held: p.last_job.held_by_restore ?? false }} />
                      <span className="hidden flex-col gap-1 @min-[42rem]:flex">
                        <JobWords job={p.last_job} now={now} timezone={timezone} />
                      </span>
                    </span>
                  ) : (
                    <span className="hidden text-fg-muted @min-[42rem]:inline">Nothing printed yet</span>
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
                          ? { label: "Retire", run: () => askRetire(p) }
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
      <RetireConfirm words={retiring?.words ?? null} onClose={() => setRetiring(null)} onRetire={() => retiring?.retire()} />
    </Card>
  );
}

/** What the last job was and when, and why it failed if it did. */
/** A job held by a restore, as the back office says it: Retry and Cancel are the till's (ADR-692). */
const heldWords = "Held after the venue was restored: it may already have printed. The till's print queue prints it again or lets it go.";

function JobWords({ job, now, timezone }: { job: LastJobResponse; now: Date; timezone: string | null }) {
  return (
    <>
      <span className="text-fg-muted">
        {job.label} · {agoText(job.at, now, timezone)}
      </span>
      {/* A job let go (a test page with its printer retired, ADR-508) says why, as no fault (BO-42); one held by a restore, what to do (ADR-692). */}
      {job.held_by_restore ? (
        <span className="max-w-md text-fg-2">{heldWords}</span>
      ) : (
        job.error && <span className={cx("max-w-md", job.state === "cancelled" ? "text-fg-muted" : "text-danger")}>{job.error}</span>
      )}
    </>
  );
}
