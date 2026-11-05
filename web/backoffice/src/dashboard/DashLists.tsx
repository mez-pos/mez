// What is running low (D12), beside the day's figures: a handful of rows,
// and Inventory has the rest. Task 17c folds it into Needs attention.

import { PackageIcon } from "lucide-react";
import { Link } from "wouter";
import type { StockItem } from "../../../shared/api-types";
import { formatQty } from "../../../shared/stock-qty";
import { StatusChip } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { lowRows, lowStockEmpty } from "./dashboard-logic";
import { Nothing } from "./Panel";

/** How many rows the list has room for. */
const listRows = 5;

const row = "flex items-center gap-3 border-b border-line-soft py-2.5 last:border-b-0";

const inks = { ok: "text-fg-2", low: "text-warning", out: "text-danger" } as const;

export function LowStock({ items }: { items: readonly StockItem[] }) {
  const { rows, more } = lowRows(items, listRows);
  if (rows.length === 0) {
    // Nothing tracked is not "nothing is low" (BO-10): it says so, and where to start.
    const tracked = items.some((it) => it.active);
    return (
      <Nothing>
        {lowStockEmpty(items)}
        {!tracked && (
          <>
            {" "}
            <Link href="/stock" className="font-semibold text-accent-text underline underline-offset-2">
              Add what you keep, in Inventory.
            </Link>
          </>
        )}
      </Nothing>
    );
  }
  return (
    <>
      <ul>
        {rows.map(({ item, level }) => (
          <li key={item.id} className={row}>
            <span aria-hidden="true" className="flex size-9 shrink-0 items-center justify-center rounded-tight bg-raised-high text-fg-muted">
              <PackageIcon size={18} />
            </span>
            <span className="min-w-0 flex-1 truncate text-base font-semibold">{item.name}</span>
            <span className={cx("shrink-0 text-sm font-semibold", inks[level])}>{formatQty(item.on_hand, item.unit)} left</span>
            <StatusChip status={{ kind: "stock", status: level }} />
          </li>
        ))}
      </ul>
      {more > 0 && (
        <p className="pt-2.5 text-sm text-fg-muted">
          {more} {more === 1 ? "more item is low" : "more items are low"}
        </p>
      )}
    </>
  );
}
