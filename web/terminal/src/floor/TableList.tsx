// The table list (D06's table list, T12): the same tables as the floor plan,
// as rows, for a floor too big to read as a picture or a screen too small for
// it. Above them, how the floor stands: a bar for each state, drawn as its
// tiles are, Paid apart from Paying and from Free (TBS-24). A row picks its
// table for the panel, as a tile does.

import { useEffect, useRef } from "react";
import type { AreaResponse, LiveFloorResponse, LiveTableResponse } from "../../../shared/api-types";
import { Money, StatusChip } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { selectedRing } from "../../../shared/ui/focus";
import { tableChip, tablePaid } from "../../../shared/ui/status";
import { availability, lateOf, listRows, tileText } from "./floor-logic";
import { LateBadge, WantsToOrder } from "./FloorPlan";
import { tableLook } from "./tones";

interface TableListProps {
  data: LiveFloorResponse;
  areas: readonly AreaResponse[];
  now: number;
  /** Minutes after which a party is late; 0 for never. */
  lateAfter: number;
  names: ReadonlyMap<number, string>;
  picked: number | null;
  onTap: (t: LiveTableResponse) => void;
  /** The tables a guest's phone has asked to order at, unanswered. */
  wanting?: ReadonlySet<number> | undefined;
}

// Six columns need about 640px, which the floor has from 1024 with no sidebar.
// Narrower (a tablet held upright), Area goes and the time sits under the
// guests, so Balance, the column a cashier is looking for, never leaves (TBS-5).
const columns =
  "grid grid-cols-[minmax(4rem,1fr)_minmax(6rem,1.6fr)_minmax(7.5rem,1.4fr)_6rem] items-center gap-4 lg:grid-cols-[minmax(4rem,1fr)_minmax(5rem,1.2fr)_minmax(6rem,1.4fr)_minmax(8rem,1.6fr)_4rem_6rem]";

export function TableList({ data, areas, now, lateAfter, names, picked, onTap, wanting }: TableListProps) {
  // The table picked stays in view: upright its panel opens under the list and
  // takes half the height, and a waiter's link may name a table far down it.
  const list = useRef<HTMLUListElement>(null);
  useEffect(() => {
    if (picked !== null) list.current?.querySelector('[aria-pressed="true"]')?.scrollIntoView({ block: "nearest" });
  }, [picked]);
  const rows = listRows(data, areas);
  const areaNames = new Map(data.areas.map((a) => [a.id, a.name]));
  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3">
      <Availability tables={rows} />
      <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-card border border-line bg-raised shadow-card">
        <div className={cx(columns, "border-b border-line px-4 py-3 text-meta font-semibold uppercase text-fg-3 short:py-2")}>
          <span>Table</span>
          <span className="max-lg:hidden">Area</span>
          <span>
            Guests<span className="lg:hidden"> · Time</span>
          </span>
          <span>Status</span>
          <span className="max-lg:hidden">Time</span>
          <span className="text-right">Balance</span>
        </div>
        {rows.length === 0 ? (
          <p className="px-4 py-8 text-base text-fg-3">No tables in this area.</p>
        ) : (
          <ul ref={list} aria-label="Tables" className="min-h-0 flex-1 overflow-y-auto">
            {rows.map((t) => {
              const text = tileText(t, now, names);
              const late = lateOf(t, now, lateAfter);
              const on = picked === t.id;
              return (
                <li key={t.id} className="border-b border-line-soft last:border-b-0">
                  <button
                    type="button"
                    onClick={() => onTap(t)}
                    aria-pressed={on}
                    className={cx(
                      columns,
                      // The focus ring inside the row: outside it, the list's own edge would cut it.
                      "min-h-tap w-full px-4 py-1.5 text-left text-base outline-offset-[-3px] outline-focus focus-visible:outline-2",
                      on ? cx("bg-selected", selectedRing) : "hover:bg-raised-high",
                    )}
                  >
                    <span className="truncate font-title text-lg">{t.name}</span>
                    <span className="truncate text-fg-2 max-lg:hidden">{areaNames.get(t.area_id) ?? ""}</span>
                    <span className="flex min-w-0 flex-col">
                      <span className="truncate">{text.people}</span>
                      {text.time && <span className="text-sm text-fg-2 lg:hidden">{text.time}</span>}
                    </span>
                    <span className="flex flex-wrap items-center gap-1.5">
                      {wanting?.has(t.id) && <WantsToOrder brief />}
                      <StatusChip status={{ kind: "table", status: t.status, paid: tablePaid(t) }} />
                      {late && <LateBadge />}
                    </span>
                    <span className="text-fg-2 max-lg:hidden">{text.time ?? ""}</span>
                    <span className="text-right">{t.balance && t.balance.minor !== 0 && <Money amount={t.balance} className="font-semibold" />}</span>
                  </button>
                </li>
              );
            })}
          </ul>
        )}
      </div>
    </div>
  );
}

function Availability({ tables }: { tables: readonly LiveTableResponse[] }) {
  return (
    <section aria-label="Table availability" className="rounded-card border border-line bg-raised px-4 py-3 shadow-card short:py-2.5">
      <h2 className="font-title text-lg">Table availability</h2>
      <ul className="mt-2 grid grid-cols-6 gap-4">
        {availability(tables).map((a) => (
          <li key={a.paid ? "paid" : a.status} className="flex min-w-0 flex-col gap-1.5">
            <span className="flex items-baseline justify-between gap-2 text-sm text-fg-2">
              <span className="truncate">{tableChip(a.status, a.paid).word}</span>
              <strong className="text-base tabular-nums text-fg">{a.count}</strong>
            </span>
            <span aria-hidden="true" className="h-2.5 overflow-hidden rounded-pill bg-sunken">
              {/* Nothing drawn for none: an empty fill's edge would still show as a sliver. */}
              {a.share > 0 && <span className={cx("block h-full rounded-pill border", tableLook(a.status, a.paid).swatch)} style={{ width: `${a.share}%` }} />}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}
