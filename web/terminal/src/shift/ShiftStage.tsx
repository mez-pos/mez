// The ground of the shift screens (D02, T03): a card for the task on the left,
// and the shift's own details on the right, at the aside's width. Below 1280px
// the right column drops under the card. No leaf behind them: no decoration on
// a working screen (tokens.md).

import { CircleAlertIcon } from "lucide-react";
import type { ReactNode } from "react";
import { buttonClass, Card } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";

export function ShiftStage({ main, aside }: { main: ReactNode; aside: ReactNode }) {
  return (
    <div className="flex min-w-0 flex-1 overflow-hidden">
      <div className="flex min-w-0 flex-1 justify-center overflow-y-auto px-6 py-6 short:py-4 xl:px-8">
        <div className="flex w-full max-w-300 flex-col gap-7 xl:flex-row xl:items-start">
          <div className="min-w-0 flex-1 rounded-card border border-line bg-raised p-6 shadow-card">{main}</div>
          <aside className="flex w-full flex-col gap-4 xl:w-aside xl:shrink-0">{aside}</aside>
        </div>
      </div>
    </div>
  );
}

export interface DetailRow {
  label: string;
  value: string;
}

/** "This shift": who and where, as label and value pairs. */
export function ShiftDetailsCard({ rows }: { rows: readonly DetailRow[] }) {
  return (
    <Card padding="lg" className="rounded-card">
      {/* "This shift": a cafe opens in the morning. */}
      <h2 className="mb-4 text-meta font-semibold uppercase text-fg-3">This shift</h2>
      <dl className="grid gap-3 text-base">
        {rows.map((row) => (
          <div key={row.label} className="flex justify-between gap-4">
            <dt className="text-fg-2">{row.label}</dt>
            <dd className="text-right font-semibold">{row.value}</dd>
          </div>
        ))}
      </dl>
    </Card>
  );
}

/** What is sold out before service, with a way to the menu for someone who may change it. */
export function SoldOutCard({ title, body, menuHref }: { title: string; body: string; menuHref: string | null }) {
  return (
    <section aria-label="Before service" className="rounded-card border border-chip-warning-border bg-chip-warning-bg p-5 text-chip-warning-fg">
      <div className="flex gap-3">
        <CircleAlertIcon aria-hidden="true" size={20} className="mt-0.5 shrink-0" />
        <div>
          <h2 className="text-base font-semibold">{title}</h2>
          <p className="mt-1 text-sm leading-normal text-fg">{body}</p>
        </div>
      </div>
      {menuHref && (
        // A link that must look like a Button wears its classes (ADR-406).
        <a href={menuHref} className={cx(buttonClass("secondary"), "mt-3.5 w-full")}>
          Review the menu
        </a>
      )}
    </section>
  );
}
