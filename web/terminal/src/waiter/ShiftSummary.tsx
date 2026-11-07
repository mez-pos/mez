// "/waiter/shift": the shift as one card (W6, Phase 19 Task 19d, ADR-490).
// Whose shift and since when, with how long they have been at it; the four
// figures in a row; their tips by table as mustard bars against the largest;
// and End shift with the one sentence on what it does. Every figure is the
// server's for the person asking (ADR-173).
//
// Left out: guest ratings (nothing collects them before phase 11), the role
// and the area beside it (the person knows their role, and no one is assigned
// an area), and Print summary (nothing prints one). End shift signs the person out: closing the day is a
// manager's, with the drawer count, and is not a waiter's to do.

import { useQuery } from "@tanstack/react-query";
import { LogOutIcon } from "lucide-react";
import { useId, type ReactNode } from "react";
import type { MyShiftResponse } from "../../../shared/api-types";
import { initials } from "../../../shared/auth/format";
import { useAuth, useAuthStore } from "../../../shared/auth/use-auth";
import { Button, Money } from "../../../shared/ui";
import { chipClass } from "../../../shared/ui/StatusChip";
import { useClock } from "../../../shared/use-clock";
import { useVenue } from "../../../shared/use-venue";
import { failureOf } from "../register/order-messages";
import { useTerminal } from "../shell/terminal-context";
import { onShiftText, shiftSpan, tipBars } from "./shift-summary-logic";

export function ShiftSummary() {
  const auth = useAuth();
  const store = useAuthStore();
  const venue = useVenue();
  const { names } = useTerminal();
  const now = useClock(30_000);
  const tipsId = useId();
  // Asked afresh each time the screen is opened: it is read at the end of a shift, not watched.
  const mine = useQuery({
    queryKey: ["shift", "mine"],
    queryFn: ({ signal }) => store.api.get<MyShiftResponse>("/api/v1/shift/mine", { signal }),
    staleTime: 0,
    gcTime: 0,
  });
  if (auth.kind !== "signed_in") return null; // the Gate never lets this happen

  const data = mine.data;
  const bars = data ? tipBars(data.tips_by_table, names) : [];

  return (
    <div className="flex min-w-0 flex-1 justify-center overflow-hidden px-5 py-5 short:py-4">
      <section aria-label="Your shift" className="flex w-170 max-w-full flex-col overflow-hidden rounded-card border border-line bg-raised shadow-card">
        <header className="flex shrink-0 items-center gap-3.5 border-b border-line-soft px-6 py-4">
          {/* The profile's own mark, larger: ink, as the header's is. */}
          <span aria-hidden="true" className="flex size-13 shrink-0 items-center justify-center rounded-round bg-accent font-title text-xl text-accent-fg">
            {initials(auth.staff.name) || "?"}
          </span>
          <div className="min-w-0 flex-1">
            <h1 className="truncate font-title text-title leading-tight">{auth.staff.name}’s shift</h1>
            {data && <p className="mt-1 text-sm text-fg-3">{shiftSpan(data.opened_at, venue?.timezone ?? null)}</p>}
          </div>
          {data && (
            <span className={chipClass("success")}>
              <span aria-hidden="true" className="size-1.5 shrink-0 rounded-round bg-current" />
              {onShiftText(data, now)}
            </span>
          )}
        </header>

        {data ? (
          <>
            {/* The counts are short and the sums long: "₹1,24,800.00" wants the wider columns. */}
            <dl className="grid shrink-0 grid-cols-[minmax(0,0.8fr)_minmax(0,0.8fr)_minmax(0,1.2fr)_minmax(0,1.2fr)] border-b border-line-soft">
              <Figure label="Tables served">{data.tables}</Figure>
              <Figure label="Orders taken">{data.orders}</Figure>
              <Figure label="Sales handled">
                <Money amount={data.sales} />
              </Figure>
              <Figure label="Tips collected">
                <Money amount={data.tips} />
              </Figure>
            </dl>

            <section aria-labelledby={tipsId} className="min-h-0 flex-1 overflow-y-auto px-6 pb-2 pt-3.5">
              <h2 id={tipsId} className="text-meta font-semibold uppercase text-fg-3">
                Tips by table
              </h2>
              {bars.length === 0 ? (
                <p className="mt-2 text-base text-fg-3">No tips yet this shift.</p>
              ) : (
                <ul className="mt-1.5 text-base">
                  {bars.map((bar) => (
                    <li key={bar.tableId} className="grid min-h-9.5 grid-cols-[5rem_minmax(0,1fr)_6rem] items-center gap-3">
                      <span className="truncate font-semibold">{bar.label}</span>
                      <span aria-hidden="true" className="h-2.5 overflow-hidden rounded-pill bg-sunken">
                        <span className="block h-full rounded-pill bg-highlight" style={{ width: `${bar.percent}%` }} />
                      </span>
                      <Money amount={bar.tips} className="justify-self-end" />
                    </li>
                  ))}
                </ul>
              )}
              <p className="mt-2 text-sm text-fg-3">
                Tables and orders are the ones you opened; sales and tips are on the payments you took. Tips are shared out after the day closes.
              </p>
            </section>
          </>
        ) : (
          <div className="flex min-h-0 flex-1 flex-col items-center gap-4 px-6 py-8 text-center">
            <p role={mine.isError ? "alert" : undefined} className={mine.isError ? "text-base text-danger" : "text-base text-fg-3"}>
              {mine.isError ? failureOf(mine.error) : "Adding up your shift"}
            </p>
            {mine.isError && <Button onClick={() => void mine.refetch()}>Try again</Button>}
          </div>
        )}

        <footer className="flex shrink-0 items-center gap-3.5 border-t border-line px-6 py-4">
          <p className="min-w-0 flex-1 text-sm text-fg-2">End shift signs you out. A manager counts the drawer and closes the day.</p>
          <Button variant="primary" size="charge" onClick={() => void store.signOut()}>
            <LogOutIcon aria-hidden="true" size={18} />
            End shift
          </Button>
        </footer>
      </section>
    </div>
  );
}

function Figure({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="border-r border-line-soft px-5 py-4 last:border-r-0">
      <dt className="text-sm text-fg-2">{label}</dt>
      <dd className="mt-2 font-title text-title leading-tight tabular-nums">{children}</dd>
    </div>
  );
}
