// The Audit screen (docs/design/screens/backoffice-audit.md): every
// correction to a bill, from the record, with who did it, who let it
// through, why and what it was worth (ADR-117).

import { orderNumberText } from "../../../shared/order-number";
import { useInfiniteQuery } from "@tanstack/react-query";
import { useState } from "react";
import type { AuditEntry, AuditPage } from "../../../shared/api-types";
import { wordsOf } from "../../../shared/api";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { useStaffList } from "../../../shared/use-staff-list";
import { useVenueClock } from "../../../shared/use-venue";
import { dayRunsText, venueDateTime } from "../../../shared/venue-clock";
import { Button, EmptyState, InboxIcon, Money } from "../../../shared/ui";
import { DataTable, type Column } from "../../../shared/ui/DataTable";
import { cx } from "../../../shared/ui/cx";
import { pillClass } from "../../../shared/ui/pill";
import { inputClass } from "../FormFields";
import { RangeButton } from "../sales/RangeButton";
import { useCsvDownload } from "../sales/use-csv-download";
import {
  auditCsvPath,
  auditQuery,
  authorisedText,
  emptyText,
  kindOne,
  filterFromSearch,
  itemText,
  kinds,
  kindWords,
  reasonWords,
  type AuditFilter,
} from "./audit-logic";

export function AuditScreen() {
  const store = useAuthStore();
  // The filter in the address, when the screen was opened on one (a link from the Sales reports).
  const clock = useVenueClock();
  const [filter, setFilter] = useState<AuditFilter>(() => filterFromSearch(window.location.search, new Date(), clock));
  const staff = useStaffList();
  const trail = useInfiniteQuery({
    queryKey: ["audit", filter],
    initialPageParam: 0,
    queryFn: ({ pageParam, signal }) => store.api.get<AuditPage>(auditQuery(filter, pageParam), { signal }),
    getNextPageParam: (last) => last.next_before,
    enabled: filter.from !== "" && filter.to !== "",
  });
  const entries = trail.data?.pages.flatMap((p) => p.entries) ?? [];
  const counts = trail.data?.pages[0]?.counts;
  const set = (patch: Partial<AuditFilter>) => setFilter((f) => ({ ...f, ...patch }));
  const csvButton = useCsvDownload();

  return (
    <div className="flex max-w-6xl flex-col gap-4">
      <div className="flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="font-title text-title leading-tight">Audit</h1>
          <p className="mt-1 text-base text-fg-muted">Every correction to a bill, from the record. Amounts are what the bill itself used.</p>
        </div>
        <div className="flex flex-wrap items-center gap-2.5">
          {/* The rows on the filter as a file, every page of them, here where they are read (EB-19, ADR-679). */}
          {csvButton(auditCsvPath(filter), !trail.data)}
          <RangeButton range={{ from: filter.from, to: filter.to }} onChange={(range) => set(range)} note={`Both are trading days. ${dayRunsText(clock)}`} />
        </div>
      </div>

      <div role="group" aria-label="Filter" className="flex flex-wrap items-end gap-4">
        <label className="flex min-w-56 flex-col gap-1.5 text-sm font-semibold">
          Person
          <select className={inputClass} value={filter.staff} onChange={(e) => set({ staff: e.target.value })}>
            <option value="">Anyone</option>
            {/* Opened on someone not on the list (deactivated since): say the trail is filtered. */}
            {filter.staff !== "" && staff.data && !staff.data.some((s) => s.id === filter.staff) && (
              <option value={filter.staff}>Someone no longer active</option>
            )}
            {staff.data?.map((s) => (
              <option key={s.id} value={s.id}>
                {s.name}
              </option>
            ))}
          </select>
        </label>
      </div>

      <div role="group" aria-label="Kinds" className="flex flex-wrap gap-tap-gap">
        {kinds.map((k) => {
          const on = filter.kind === k;
          return (
            <button key={k} type="button" aria-pressed={on} onClick={() => set({ kind: on ? null : k })} className={pillClass(on)}>
              {kindWords[k].many}
              <span className="text-sm">{counts ? counts[k] : "·"}</span>
            </button>
          );
        })}
      </div>

      {trail.isPending && <p className="text-base text-fg-muted">Reading the record</p>}
      {trail.error && (
        <EmptyState
          icon={<InboxIcon />}
          line={wordsOf(trail.error, "Can't reach the mez server. Check this computer's connection.")}
          action={{ label: "Try again", onClick: () => void trail.refetch() }}
        />
      )}
      {trail.data && <Trail entries={entries} empty={emptyText(filter.kind, filter.from, filter.to)} />}
      {trail.hasNextPage && (
        <Button className="self-start" disabled={trail.isFetchingNextPage} onClick={() => void trail.fetchNextPage()}>
          {trail.isFetchingNextPage ? "Loading" : "Show older"}
        </Button>
      )}
    </div>
  );
}

function Trail({ entries, empty }: { entries: readonly AuditEntry[]; empty: string }) {
  const { timezone } = useVenueClock();
  const columns: Column<AuditEntry>[] = [
    {
      id: "when",
      header: "When",
      cell: (e) => <span className="whitespace-nowrap">{venueDateTime(e.at, timezone)}</span>,
    },
    {
      id: "what",
      header: "What",
      cell: (e) => (
        // Two lines at a label's height, so the row is 44px (Phase 19 Task 18b3).
        <span className="flex flex-col leading-tight">
          <span className="font-semibold">{kindOne(e.kind)}</span>
          {itemText(e) && <span className="text-fg-3">{itemText(e)}</span>}
        </span>
      ),
    },
    { id: "amount", header: "Amount", align: "right", cell: (e) => (e.amount ? <Money amount={e.amount} /> : null) },
    { id: "by", header: "By", cell: (e) => e.by?.name ?? <span className="text-fg-muted">A guest</span> },
    {
      id: "authorised",
      header: "Authorised by",
      cell: (e) => {
        const a = authorisedText(e);
        return <span className={cx(a.muted && "text-fg-muted")}>{a.text}</span>;
      },
    },
    { id: "why", header: "Why", cell: (e) => reasonWords(e.reason) },
    // The bill's daily number beside the entry's date, never its ord_ id (ADR-431).
    { id: "bill", header: "Bill", cell: (e) => <span className="font-semibold">{orderNumberText(e.number) || "–"}</span> },
  ];
  return (
    <DataTable label="Corrections" columns={columns} rows={entries} rowKey={(e) => String(e.id)} empty={<EmptyState icon={<InboxIcon />} line={empty} />} />
  );
}
