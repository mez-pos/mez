// The venue's Z-reports (docs/design/screens/zreport.md), as R2 draws them
// (Phase 19 Task 18c1): the list, newest first and fifty a page, and beside
// it the day chosen, with the way to its report, its tips and its exports.
// From 1024px the two sit side by side; on a narrower screen the day chosen
// is above the list, and choosing another brings it back into view.

import { ChevronRightIcon } from "lucide-react";
import { useId, useRef, useState } from "react";
import { Link } from "wouter";
import type { ZSummary } from "../../../shared/api-types";
import { useAuth } from "../../../shared/auth/use-auth";
import { Card, EmptyState, InboxIcon, Money } from "../../../shared/ui";
import { Button, buttonClass } from "../../../shared/ui/Button";
import { cx } from "../../../shared/ui/cx";
import { chipClass } from "../../../shared/ui/StatusChip";
import { cellClass, headCellClass, numericClass, rowClass, tableClass } from "../../../shared/ui/table";
import { ScrollBox } from "../../../shared/ui/ScrollBox";
import { useAway } from "../../../shared/use-realtime";
import { useVenueClock } from "../../../shared/use-venue";
import { dayText, venueDateTime } from "../../../shared/venue-clock";
import { reportProblem } from "../../../shared/zreport/zreport-logic";
import { statusOf, useZReports } from "../../../shared/zreport/use-zreport";
import { tillPath } from "../shell/nav-logic";
import { useTipPool } from "../tips/use-tips";
import { ExportsPanel } from "./ExportsPanel";
import { correctionNote, tipsAction, tipsLine } from "./zlist-logic";
import { MonthRegisterCard } from "./MonthRegisterCard";
import { focusButton } from "../../../shared/ui/focus";

const COLUMNS = 3;

export function ZReportsScreen() {
  // Each page's cursor; the first page is 0.
  const [pages, setPages] = useState<number[]>([0]);
  const [chosen, setChosen] = useState<ZSummary | null>(null);
  const first = useZReports(0);
  const auth = useAuth();
  // A device that is a till can be sent to it to close the day.
  const till = auth.kind === "signed_in" ? tillPath(auth.device) : null;
  const panel = useRef<HTMLDivElement>(null);
  // The newest until another is chosen.
  const shown = chosen ?? first.data?.reports[0] ?? null;
  const choose = (z: ZSummary) => {
    setChosen(z);
    // Above the list, on a narrower screen, the day is brought back into view; beside it nothing moves.
    if (!window.matchMedia("(min-width: 1024px)").matches) panel.current?.scrollIntoView({ block: "nearest" });
  };

  return (
    <div className="flex flex-col gap-4">
      <div>
        <h1 className="font-title text-title leading-tight">Z-reports</h1>
        <p className="mt-1 text-base text-fg-muted">One is issued each time a shift closes. Newest first.</p>
      </div>
      {first.isPending && <p className="text-base text-fg-muted">Loading the reports</p>}
      {first.isError && !first.data && <Problem error={first.error} onRetry={() => void first.refetch()} />}
      {first.data && first.data.reports.length === 0 && (
        // The next step, and the way to it where this device is a till (BO-15).
        <EmptyState
          icon={<InboxIcon />}
          line="No Z-reports yet. Close the day on the till, from its profile menu, to issue the first."
          {...(till ? { action: { label: "Open the till", href: till } } : {})}
        />
      )}
      {first.data && shown && (
        <div className="grid grid-cols-1 items-start gap-4 lg:grid-cols-[minmax(0,1fr)_var(--aside)]">
          <Card padding="none" className="min-w-0">
            <ScrollBox label="Z-reports" boxClassName="pb-1">
              <table aria-label="Z-reports" className={tableClass}>
                <thead>
                  <tr className="border-b border-line">
                    <th scope="col" className={cx(headCellClass(), "first:pl-4")}>
                      Report
                    </th>
                    <th scope="col" className={headCellClass("right")}>
                      Total
                    </th>
                    <th scope="col" className={cx(headCellClass(), "last:pr-4")}>
                      <span className="sr-only">Correction</span>
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {pages.map((before, i) => (
                    <Page
                      key={before}
                      before={before}
                      last={i === pages.length - 1}
                      chosen={shown.number}
                      onChoose={choose}
                      onMore={(next) => setPages((p) => [...p, next])}
                    />
                  ))}
                </tbody>
              </table>
            </ScrollBox>
          </Card>
          <div ref={panel} className="order-first flex scroll-mt-4 flex-col gap-4 lg:sticky lg:top-4 lg:order-none">
            <DayPanel z={shown} />
            {/* A month's register, beside the shift's files (EB-16, ADR-672). */}
            <MonthRegisterCard />
          </div>
        </div>
      )}
    </div>
  );
}

function Problem({ error, onRetry }: { error: unknown; onRetry: () => void }) {
  const status = statusOf(error);
  return (
    <EmptyState icon={<InboxIcon />} line={reportProblem(status)} {...(status === undefined ? { action: { label: "Try again", onClick: onRetry } } : {})} />
  );
}

interface PageProps {
  before: number;
  last: boolean;
  chosen: number;
  onChoose: (z: ZSummary) => void;
  onMore: (next: number) => void;
}

/** A page of the list, as rows of the one table. */
function Page({ before, last, chosen, onChoose, onMore }: PageProps) {
  const page = useZReports(before);
  if (page.isPending) return <Note>Loading the reports</Note>;
  // A read again that fails over a page already read keeps its rows.
  if (!page.data) {
    return (
      <tr>
        <td colSpan={COLUMNS} className="px-4 py-2">
          <Problem error={page.error} onRetry={() => void page.refetch()} />
        </td>
      </tr>
    );
  }
  const { reports, next_before: next } = page.data;
  return (
    <>
      {reports.map((z) => (
        <ReportRow key={z.number} z={z} on={z.number === chosen} onChoose={onChoose} />
      ))}
      {last && next !== undefined && (
        <tr>
          <td colSpan={COLUMNS} className="px-4 py-3">
            <Button size="md" onClick={() => onMore(next)}>
              Older reports
            </Button>
          </td>
        </tr>
      )}
    </>
  );
}

function Note({ children }: { children: string }) {
  return (
    <tr>
      <td colSpan={COLUMNS} className="px-4 py-3 text-fg-muted">
        {children}
      </td>
    </tr>
  );
}

/** A report: the row's button chooses it, and the day chosen is on the selected ground. */
function ReportRow({ z, on, onChoose }: { z: ZSummary; on: boolean; onChoose: (z: ZSummary) => void }) {
  return (
    <tr className={cx(rowClass, on && "bg-selected")}>
      {/* Its own padding: the button is the row's 44px, and the cell's would add 12 to it. */}
      <td className="py-0 pl-2 pr-3">
        <button
          type="button"
          aria-current={on ? "true" : undefined}
          onClick={() => onChoose(z)}
          className={cx("flex min-h-11 w-full items-center gap-3 rounded px-2 text-left leading-tight", focusButton)}
        >
          <span className="min-w-0">
            <span className="block text-base font-semibold">Z-report {z.number}</span>
            <span className="block text-sm text-fg-muted">{dayText(z.trading_day)}</span>
          </span>
          <ChevronRightIcon aria-hidden="true" size={18} className={cx("ml-auto shrink-0", on ? "text-fg" : "text-fg-muted")} />
        </button>
      </td>
      <td className={cx(cellClass, numericClass)}>
        <Money amount={z.sales_total} />
      </td>
      <td className={cx(cellClass, "last:pr-4")}>
        {/* A correction says which it corrects; a report corrected since, what replaced it (EB-12, ADR-670). */}
        <span className="flex flex-wrap items-center gap-2">
          {z.correction && <Correction />}
          {correctionNote(z) && <span className="text-sm text-fg-muted">{correctionNote(z)}</span>}
        </span>
      </td>
    </tr>
  );
}

function Correction() {
  return (
    <span className={chipClass("warning", "row")}>
      <span aria-hidden="true" className="size-1.5 shrink-0 rounded-round bg-current" />
      Correction
    </span>
  );
}

/** The day chosen: the way to its report, its tips and its exports (R2). */
function DayPanel({ z }: { z: ZSummary }) {
  const titleId = useId();
  return (
    <Card padding="lg" role="region" aria-labelledby={titleId} className="flex min-w-0 flex-col gap-4">
      <div>
        <h2 id={titleId} className="font-title text-xl">
          Z-report {z.number}
        </h2>
        {/* The day the heading's report is of; the shift's shf_ id is no name an owner knows (BO-22). */}
        <p className="mt-1 text-sm text-fg-muted">{dayText(z.trading_day)}</p>
        {z.correction && (
          <p className="mt-2 flex flex-wrap items-center gap-2 text-sm text-fg-2">
            <Correction />
            {z.corrects !== undefined && z.corrects > 0 && `Corrects Z-report ${z.corrects}: `}
            {z.reason}
          </p>
        )}
        {z.replaced_by !== undefined && z.replaced_by > 0 && (
          <p className="mt-2 text-sm text-fg-2">Replaced by Z-report {z.replaced_by}, a correction: the shift&apos;s figures stand there now.</p>
        )}
      </div>
      <p className="flex items-baseline justify-between gap-3">
        <span className="text-sm text-fg-2">Total</span>
        <Money amount={z.sales_total} className="text-lg font-semibold" />
      </p>
      <Link href={`/reports/${z.number}`} className={buttonClass("secondary", "md")}>
        Open the report
      </Link>
      <TipsPart shiftId={z.shift_id} />
      <ExportsPanel shiftId={z.shift_id} level={3} />
    </Card>
  );
}

/** The shift's tips in a line, and the way to them. */
function TipsPart({ shiftId }: { shiftId: number }) {
  const pool = useTipPool(shiftId);
  const { timezone } = useVenueClock();
  // From away the tips are read and not pooled (ADR-308).
  const away = useAway();
  return (
    <section aria-label="Tips" className="flex flex-col gap-2 border-t border-line pt-4">
      <h3 className="text-base font-semibold">Tips</h3>
      <p className="text-sm text-fg-2">
        {pool.data
          ? tipsLine(pool.data, (at) => `on ${venueDateTime(at, timezone)}`)
          : pool.isError
            ? "Can't reach the mez server to read the tips."
            : "Reading the tips"}
      </p>
      {pool.data && pool.data.total.minor > 0 && (
        <Link href={`/shifts/${shiftId}/tips`} className={cx(buttonClass("secondary", "md"), "self-start")}>
          {tipsAction(pool.data, away)}
        </Link>
      )}
    </section>
  );
}
