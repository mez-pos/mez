// The stock levels table of the Inventory screen (D19): each ingredient with
// what is on hand, the level it is low at, its cost, a bar for how full it
// is and a chip for where it stands. What can be done to one (receive, log
// wastage, count, its history, edit) is under the row's "...". The back
// office's table (44px rows, 13px cells), with no box icon on each row and
// the bar in its state's colour (Phase 19 Task 18a2).
//
// The design's Supplier column is not drawn: suppliers and purchase orders
// are out of v1.

import type { StockItem } from "../../../shared/api-types";
import { formatQty } from "../../../shared/stock-qty";
import { Card, EmptyState, InboxIcon, Money, StatusChip } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { cellClass, headCellClass, numericClass, rowClass, tableClass } from "../../../shared/ui/table";
import { ScrollBox } from "../../../shared/ui/ScrollBox";
import { RowMenu } from "../RowMenu";
import { levelOf, levelPercent } from "./levels-logic";
import { costMeasures, type HandKind } from "./stock-logic";

export type RowAction = { kind: "move"; move: HandKind } | { kind: "history" } | { kind: "edit" };

interface StockLevelsProps {
  rows: readonly StockItem[];
  /** Ingredients exist but none is shown: they are all retired and hidden. */
  allRetired: boolean;
  /** Adds an ingredient: the empty card's next step (BO-15). Left out on a mirror. */
  onAdd?: (() => void) | undefined;
  onAction: (item: StockItem, action: RowAction) => void;
  /** Stock is read and not moved: a row's menu is its history alone. */
  readOnly?: boolean;
}

// The table runs to the card's edge, so its first and last columns keep 16px in, as DataTable's do.
const edge = "first:pl-4 last:pr-4";
// The bar repeats the chip beside it, so it takes the chip's state: ink is no state (tokens.md).
const fills = { ok: "bg-rule-success", low: "bg-rule-warning", out: "bg-rule-danger" } as const;

export function StockLevels({ rows, allRetired, onAction, onAdd, readOnly = false }: StockLevelsProps) {
  if (rows.length === 0) {
    return (
      <Card>
        <EmptyState
          icon={<InboxIcon />}
          line={
            allRetired
              ? "Every ingredient is retired. Tick the box below to show them."
              : readOnly
                ? "No ingredients yet."
                : // Why Stock count and Log wastage are off, and the way on (BO-9, BO-15).
                  "No ingredients yet. Stock count and Log wastage open once there is one."
          }
          {...(onAdd && !allRetired && !readOnly ? { action: { label: "Add ingredient", onClick: onAdd } } : {})}
        />
      </Card>
    );
  }
  return (
    <Card padding="none" className="min-w-0">
      {/* Under 1280px it scrolls sideways, and a scroll box clips what hangs out of it: it is kept tall enough for a row's menu to open inside. */}
      <ScrollBox label="Stock levels" boxClassName="min-h-96 xl:min-h-0 xl:overflow-visible">
        <table aria-label="Stock levels" className={cx(tableClass, "min-w-160")}>
          <thead>
            <tr className="border-b border-line">
              <th scope="col" className={cx(headCellClass(), edge)}>
                Ingredient
              </th>
              <th scope="col" className={cx(headCellClass("right"), edge)}>
                In stock
              </th>
              <th scope="col" className={cx(headCellClass("right"), edge)}>
                Low at
              </th>
              <th scope="col" className={cx(headCellClass("right"), edge)}>
                Unit cost
              </th>
              <th scope="col" className={cx(headCellClass(), edge)}>
                Stock level
              </th>
              <th scope="col" className={cx(headCellClass(), edge)}>
                Status
              </th>
              <th scope="col" className={cx(headCellClass(), edge)}>
                <span className="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {rows.map((it, row) => {
              const level = levelOf(it);
              const percent = levelPercent(it);
              return (
                <tr key={it.id} className={rowClass}>
                  <td className={cx(cellClass, edge, "leading-tight")}>
                    <span className={cx("block font-semibold", !it.active && "text-fg-muted")}>{it.name}</span>
                    {it.active && it.count_at_close && <span className="block text-fg-muted">Counted at the close</span>}
                  </td>
                  <td className={cx(cellClass, edge, numericClass, "font-semibold", it.on_hand < 0 && "text-danger")}>{formatQty(it.on_hand, it.unit)}</td>
                  <td className={cx(cellClass, edge, numericClass, "text-fg-2")}>
                    {it.low_level === 0 ? <span className="text-fg-muted">Not set</span> : formatQty(it.low_level, it.unit)}
                  </td>
                  <td className={cx(cellClass, edge, numericClass, "whitespace-nowrap text-fg-2")}>
                    {it.cost.minor === 0 ? (
                      <span className="text-fg-muted">Not set</span>
                    ) : (
                      <>
                        <Money amount={it.cost} /> <span className="text-fg-muted">/ {costMeasures[it.unit].short}</span>
                      </>
                    )}
                  </td>
                  <td className={cx(cellClass, edge, "w-40")}>
                    {it.active && percent !== null && (
                      <span aria-hidden="true" className="block h-2 overflow-hidden rounded-tight bg-sunken">
                        <span className={cx("block h-full", fills[level])} style={{ width: `${percent}%` }} />
                      </span>
                    )}
                  </td>
                  <td className={cx(cellClass, edge)}>
                    {it.active ? <StatusChip status={{ kind: "stock", status: level }} /> : <span className="text-fg-muted">Retired</span>}
                  </td>
                  <td className={cx(cellClass, edge)}>
                    <span className="flex justify-end">
                      <RowMenu
                        name={it.name}
                        disabled={false}
                        up={row >= 3 && row >= rows.length - 3}
                        actions={[
                          ...(it.active && !readOnly
                            ? [
                                { label: "Receive", run: () => onAction(it, { kind: "move", move: "received" }) },
                                { label: "Log wastage", run: () => onAction(it, { kind: "move", move: "wasted" }) },
                                { label: "Count", run: () => onAction(it, { kind: "move", move: "counted" }) },
                              ]
                            : []),
                          { label: "History", run: () => onAction(it, { kind: "history" }) },
                          ...(readOnly ? [] : [{ label: "Edit", run: () => onAction(it, { kind: "edit" }) }]),
                        ]}
                      />
                    </span>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </ScrollBox>
    </Card>
  );
}
