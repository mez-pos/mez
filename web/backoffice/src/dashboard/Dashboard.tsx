// The back office home (Phase 19 Tasks 17b and 17c1, B1): today so far
// against the same weekday last week at this time. Under the title the
// shift, open or not and how the last one closed (Phase 20 Task 30e). Four
// figures along the top; sales by hour, today's bars beside last week's,
// over the dishes that took the most and how guests paid, with the orders
// open right now; beside them Needs attention, problems before praise.
//
// Each card is for whoever may read what is in it: the figures and the
// charts need reports.view, "Right now" order.open too, and each problem in
// Needs attention is for whoever may fix it. A card nobody could fill is
// not drawn.

import type { UseQueryResult } from "@tanstack/react-query";
import type { Permission, TodayReport } from "../../../shared/api-types";
import { Button, Card, Money } from "../../../shared/ui";
import { useClock } from "../../../shared/use-clock";
import { useVenueClock } from "../../../shared/use-venue";
import { dayShort, dayStartHour, tradingDay, venueHour, venueTime } from "../../../shared/venue-clock";
import { usePermissions } from "../shell/BackOfficeShell";
import { visibleNav } from "../shell/nav-logic";
import { BusiestLine, ChangeLine, Figure } from "./Figure";
import { HourBars, HourKey } from "./HourBars";
import { rightNowText } from "./needs-logic";
import { NeedsAttention } from "./NeedsAttention";
import { Panel, ReadState } from "./Panel";
import { ShiftLines } from "./ShiftLines";
import { figures, lastWeekday, weekdayOf } from "./today-logic";
import { HowPaid, TopDishes } from "./TodayLists";
import { useDayOrders, useToday } from "./use-dashboard";
import { useNeeds } from "./use-needs";

export function Dashboard() {
  const held = usePermissions();
  const clock = useVenueClock();
  // The minute, so the date under the title turns over on a screen left open.
  const now = useClock(60_000);
  const canSales = held.includes("reports.view");
  const today = useToday(canSales);
  const orders = useDayOrders(canSales && held.includes("order.open"));
  const attention = useNeeds(held, now, clock.timezone);

  if (!canSales && !attention.visible) return <NothingHere held={held} />;

  const t = today.data;
  const rightNow = t && orders.data ? rightNowText(orders.data.orders, t.currency) : null;
  const startHour = dayStartHour(clock);
  const nowHour = t ? venueHour(t.at, clock.timezone) : null;
  return (
    <div className="flex flex-col gap-4">
      <header>
        <h1 className="font-title text-title leading-tight">Today</h1>
        <p className="mt-1 text-base text-fg-2">{t ? subtitle(t) : dateText(tradingDay(new Date(now), clock))}</p>
        {t && <ShiftLines shift={t.shift} at={t.at} timezone={clock.timezone} />}
        {/* A read that failed after one that worked: the figures stay, and say how old they are. */}
        {t && today.isError && (
          <div role="status" className="mt-2 flex flex-wrap items-center gap-3">
            <p className="text-sm text-fg-2">These are the figures at {venueTime(t.at, clock.timezone)}: the latest could not be read.</p>
            <Button size="tap" onClick={() => void today.refetch()}>
              Try again
            </Button>
          </div>
        )}
      </header>

      {canSales && <TodayFigures today={today} startHour={startHour} />}

      {/* The narrow column runs the height of the wide one, so what is fine sits at its foot, as B1 draws it. */}
      <div className={canSales && attention.visible ? "grid gap-4 xl:grid-cols-[minmax(0,2fr)_minmax(0,1fr)]" : "grid gap-4"}>
        {canSales && (
          <div className="flex min-w-0 flex-col gap-4">
            <Panel
              title="Sales by hour"
              aside={t && <HourKey against={lastWeekday(t)} compared={t.before.traded} running={t.hours.some((h) => h.hour === nowHour && h.bills > 0)} />}
            >
              {t ? (
                <HourBars
                  today={t.hours}
                  before={t.before.traded ? t.before.hours : null}
                  against={lastWeekday(t)}
                  currency={t.currency}
                  startHour={startHour}
                  nowHour={nowHour}
                />
              ) : (
                <ReadState what="today's sales" failed={today.isError} onRetry={() => void today.refetch()} />
              )}
            </Panel>
            <div className="grid gap-4 md:grid-cols-2">
              <Panel title="Top dishes" more={{ label: "View all", href: "/sales" }}>
                {t ? <TopDishes items={t.by_item} /> : <ReadState what="what sold" failed={today.isError} onRetry={() => void today.refetch()} />}
              </Panel>
              <Panel title="How guests paid">
                <div className="flex h-full flex-col">
                  {t ? <HowPaid payments={t.payments} /> : <ReadState what="how guests paid" failed={today.isError} onRetry={() => void today.refetch()} />}
                  {rightNow && <p className="mt-auto border-t border-line-soft pt-3 text-sm text-fg-2">{rightNow}</p>}
                </div>
              </Panel>
            </div>
          </div>
        )}
        {attention.visible && (
          // Problems before praise: under 1280px, one column, it comes straight after the figures.
          <NeedsAttention
            found={attention.found}
            fine={attention.fine}
            reading={attention.reading}
            unread={attention.unread}
            onRetry={attention.retry}
            className="order-first xl:order-none"
          />
        )}
      </div>
    </div>
  );
}

/** The four figures along the top: net sales, bills, the average bill and guests. */
function TodayFigures({ today, startHour }: { today: UseQueryResult<TodayReport>; startHour: number }) {
  const f = today.data ? figures(today.data, startHour) : null;
  const reading = <span className="text-base font-normal text-fg-muted">{today.isError ? "Not read" : "Reading"}</span>;
  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <Figure label="Net sales so far" note={f?.netNote && <ChangeLine note={f.netNote} />}>
        {f ? <Money amount={f.net} variant="total" /> : reading}
      </Figure>
      <Figure label="Bills" note={f?.billsNote && <ChangeLine note={f.billsNote} />}>
        {f ? f.bills : reading}
      </Figure>
      <Figure label="Average bill" note={f?.averageNote && <ChangeLine note={f.averageNote} />}>
        {!f ? reading : f.average ? <Money amount={f.average} variant="total" /> : <span className="text-lg font-normal text-fg-muted">No bills yet</span>}
      </Figure>
      <Figure label="Guests" note={f?.busiest && <BusiestLine span={f.busiest} />}>
        {f ? f.guests : reading}
      </Figure>
    </div>
  );
}

/** "Thu 5 Nov" for a trading day. */
function dateText(day: string): string {
  return `${weekdayOf(day).slice(0, 3)} ${dayShort(day)}`.trim();
}

/** Under the title: the day, and what it is set beside, or that there is nothing yet to set it beside. */
function subtitle(t: TodayReport): string {
  const weekday = weekdayOf(t.day);
  const against = t.before.traded ? `compared with ${lastWeekday(t)} at this time` : `nothing to compare with until next ${weekday}`;
  return `${dateText(t.day)} · ${against}`;
}

/**
 * For a role that reads neither the figures nor the stock: where its
 * sections are, or, where it opens none, who to ask.
 */
function NothingHere({ held }: { held: readonly Permission[] }) {
  const others = visibleNav(held).some((g) => g.sections.some((s) => s.id !== "dashboard" && s.built));
  return (
    <Card padding="lg" className="max-w-prose">
      <h1 className="font-title text-title leading-tight">Today</h1>
      <p className="mt-2 text-base text-fg-2">
        {others
          ? "Today's figures are for whoever may read the reports. Your sections are in the sidebar."
          : "Your role opens no back office sections. Ask the owner if you need one."}
      </p>
    </Card>
  );
}
