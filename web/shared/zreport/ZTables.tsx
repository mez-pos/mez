// The pieces a Z-report is laid out from: a card, a row of figures, a
// table of groups. Every amount is given; nothing is summed here. A table
// of groups is the back office's table (44px rows, 13px cells), lined up
// with its card's title (Phase 19 Task 18c1).

import { useState, type ReactNode } from "react";
import type { Group, Money as Amount } from "../api-types";
import { Button, Card, Money } from "../ui";
import { cx } from "../ui/cx";
import { ScrollBox } from "../ui/ScrollBox";
import { cellClass, headCellClass, numericClass, rowClass, tableClass } from "../ui/table";
import { figureAmount, figureRow, reportCard } from "./layout";

// The table sits under its card's title and lines up with it: no inset at either end.
const edge = "first:pl-0 last:pr-0";

export function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <Card padding="lg" className={cx("flex flex-col gap-2", reportCard)}>
      <h2 className="font-title text-xl">{title}</h2>
      {children}
    </Card>
  );
}

interface RowProps {
  label: ReactNode;
  amount: Amount;
  count?: number;
  strong?: boolean;
  tone?: "default" | "muted" | "danger" | "success";
}

/** A label, an optional count, and an amount, right-aligned; a total's under its label where they do not fit (ADR-728). */
export function Row({ label, amount, count, strong = false, tone = "default" }: RowProps) {
  return (
    <div className={figureRow(strong)}>
      <span>
        {label}
        {count !== undefined && <span className="ml-2 text-sm text-fg-muted">×{count}</span>}
      </span>
      <Money amount={amount} tone={tone} variant={strong ? "total" : "figure"} className={figureAmount(strong)} />
    </div>
  );
}

export function Pair({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex items-baseline justify-between gap-3 py-0.5 text-base text-fg-2">
      <span>{label}</span>
      <span>{value}</span>
    </div>
  );
}

interface GroupTableProps {
  title: string;
  groups: readonly Group[];
  /** What the count counts: units of an item, bills of a channel. */
  unit: string;
  name?: (g: Group) => string;
  /** Show only this many rows until asked for all. */
  fold?: number;
}

/** A heading's groups: name, count, gross, discounts, total. */
export function GroupTable({ title, groups, unit, name = (g) => g.name, fold }: GroupTableProps) {
  const [all, setAll] = useState(false);
  if (groups.length === 0) return null;
  const shown = fold !== undefined && !all ? groups.slice(0, fold) : groups;
  return (
    <Section title={title}>
      <ScrollBox label={title}>
        <table aria-label={title} className={tableClass}>
          <thead>
            <tr className="border-b border-line">
              <th scope="col" className={cx(headCellClass(), edge)}>
                Name
              </th>
              <th scope="col" className={cx(headCellClass("right"), edge)}>
                {unit}
              </th>
              <th scope="col" className={cx(headCellClass("right"), edge)}>
                Gross
              </th>
              <th scope="col" className={cx(headCellClass("right"), edge)}>
                Discounts
              </th>
              <th scope="col" className={cx(headCellClass("right"), edge)}>
                Total
              </th>
            </tr>
          </thead>
          <tbody>
            {shown.map((g) => (
              <tr key={g.key} className={rowClass}>
                <td className={cx(cellClass, edge)}>{name(g)}</td>
                <td className={cx(cellClass, edge, numericClass)}>{g.qty}</td>
                <td className={cx(cellClass, edge, numericClass)}>
                  <Money amount={g.gross} />
                </td>
                <td className={cx(cellClass, edge, numericClass)}>
                  <Money amount={g.discounts} tone="muted" />
                </td>
                <td className={cx(cellClass, edge, numericClass)}>
                  <Money amount={g.total} />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </ScrollBox>
      {shown.length < groups.length && (
        <Button className="self-start" onClick={() => setAll(true)}>
          Show all {groups.length} items
        </Button>
      )}
    </Section>
  );
}
