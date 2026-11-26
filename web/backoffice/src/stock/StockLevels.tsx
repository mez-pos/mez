// The stock levels table of the Inventory screen (D19): each ingredient with
// what is on hand, the level it is low at, its cost, a bar for how full it
// is and a chip for where it stands. What can be done to one (receive, log
// wastage, count, correct, its history, edit) is under the row's "...". The
// back office's table (44px rows, 13px cells), with no box icon on each row
// and the bar in its state's colour (Phase 19 Task 18a2). The list to
// reorder is this table of fewer rows (EB-17, Phase 20 Task 49a).
//
// Under an ingredient below zero, that more was sold than was received;
// under one with none left, what it is holding up on the menu and whether
// each still sells (ADR-620); under one with some left that the owner has
// set to sell out, that it will.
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
import { belowZeroText, levelOf, levelPercent, lowAtText } from "./levels-logic";
import { costMeasures, type HandKind } from "./stock-logic";

export type RowAction = { kind: "move"; move: HandKind } | { kind: "history" } | { kind: "edit" };

interface StockLevelsProps {
  /** The table's name to a screen reader: the view it is, "Stock levels" or "To reorder". */
  label?: string;
  rows: readonly StockItem[];
  /** Ingredients exist but none is shown: they are all retired and hidden. */
  allRetired: boolean;
  /** The card's line when a view of some of them has none, "Nothing is low or out.", in place of the screen's own. */
  emptyLine?: string;
  /** Adds an ingredient: the empty card's next step (BO-15). Left out on a mirror. */
  onAdd?: (() => void) | undefined;
  onAction: (item: StockItem, action: RowAction) => void;
  /** What an ingredient with none left holds up, as lines ("Sold out: Brownie"); empty while the menu is read. */
  heldUp?: (item: StockItem) => readonly string[];
  /** Stock is read and not moved: a row's menu is its history alone. */
  readOnly?: boolean;
}

// The table runs to the card's edge, so its first and last columns keep 16px in, as DataTable's do.
const edge = "first:pl-4 last:pr-4";
// The bar repeats the chip beside it, so it takes the chip's state: ink is no state (tokens.md).
const fills = { ok: "bg-rule-success", low: "bg-rule-warning", out: "bg-rule-danger", below: "bg-rule-danger" } as const;
// Narrower than 40rem, the table's floor, the card holds the phone's table
// (ADR-485): the name, the state and the "..." as columns, the rest in lines
// under the name; nothing scrolls, and a row's menu hangs out of the card.
// From the floor up the columns are back. Either way the box clips only a
// table still wider than the card (a long name, say), and then keeps the
// height a row's menu opens in.
const wide = "hidden @min-[40rem]:table-cell";
const narrow = "@min-[40rem]:hidden";
// On a narrow card a chip's column and the "..." take what they need and the name the rest.
const snug = "@max-[40rem]:w-px";

const noLines = (): readonly string[] => [];

export function StockLevels({ label = "Stock levels", rows, allRetired, emptyLine, onAction, onAdd, heldUp = noLines, readOnly = false }: StockLevelsProps) {
  if (rows.length === 0) {
    if (emptyLine) {
      return (
        <Card>
          <EmptyState icon={<InboxIcon />} line={emptyLine} />
        </Card>
      );
    }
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
      <ScrollBox label={label} clip="when-wider" className="@container" boxClassName="data-clips:min-h-96">
        <table aria-label={label} className={tableClass}>
          <thead>
            <tr className="border-b border-line">
              <th scope="col" className={cx(headCellClass(), edge)}>
                Ingredient
              </th>
              <th scope="col" className={cx(headCellClass("right"), edge, wide)}>
                In stock
              </th>
              <th scope="col" className={cx(headCellClass("right"), edge, wide)}>
                Low at
              </th>
              <th scope="col" className={cx(headCellClass("right"), edge, wide)}>
                Unit cost
              </th>
              <th scope="col" className={cx(headCellClass(), edge, wide)}>
                Stock level
              </th>
              <th scope="col" className={cx(headCellClass(), edge, snug)}>
                Status
              </th>
              <th scope="col" className={cx(headCellClass(), edge, snug)}>
                <span className="sr-only">Actions</span>
              </th>
            </tr>
          </thead>
          <tbody>
            {rows.map((it, row) => {
              const level = levelOf(it);
              const percent = levelPercent(it);
              const held = it.active ? heldUp(it) : [];
              return (
                <tr key={it.id} className={rowClass}>
                  {/* A floor on a wide card, so what an ingredient holds up (ADR-620) wraps in a few lines, not seven, beside the wastage card at 1366. */}
                  <td className={cx(cellClass, edge, "leading-tight @min-[40rem]:min-w-40 @max-[40rem]:wrap-anywhere")}>
                    <span className={cx("block font-semibold", !it.active && "text-fg-muted")}>{it.name}</span>
                    {/* The three figures a wide card gives columns; the bar waits for one, since the chip says what it does. */}
                    <span className={cx("block tabular-nums text-fg-2", narrow)}>
                      <span className={cx("font-semibold", it.on_hand < 0 && "text-danger")}>{formatQty(it.on_hand, it.unit)}</span> in stock · {lowAtText(it)}{" "}
                      ·{" "}
                      {it.cost.minor === 0 ? (
                        "No cost set"
                      ) : (
                        <>
                          <Money amount={it.cost} /> / {costMeasures[it.unit].short}
                        </>
                      )}
                    </span>
                    {/* Below zero first: the chip says where it stands, this what it means and what to do (EB-17). */}
                    {it.active && level === "below" && <span className="block text-fg-2">{belowZeroText}</span>}
                    {/* What it holds up next, the switch's work; with some left, the switch alone, quiet as the close's count. */}
                    {held.map((line) => (
                      <span key={line} className="block text-fg-2">
                        {line}
                      </span>
                    ))}
                    {it.active && it.count_at_close && <span className="block text-fg-muted">Counted at the close</span>}
                    {it.active && it.sold_out_at_zero && held.length === 0 && <span className="block text-fg-muted">Sold out when none is left</span>}
                  </td>
                  {/* An amount and its unit never part: beside a long line of what an ingredient holds up, "2,000 ml" broke at 1024. */}
                  <td className={cx(cellClass, edge, wide, numericClass, "whitespace-nowrap font-semibold", it.on_hand < 0 && "text-danger")}>
                    {formatQty(it.on_hand, it.unit)}
                  </td>
                  <td className={cx(cellClass, edge, wide, numericClass, "whitespace-nowrap text-fg-2")}>
                    {it.low_level === 0 ? <span className="text-fg-muted">Not set</span> : formatQty(it.low_level, it.unit)}
                  </td>
                  <td className={cx(cellClass, edge, wide, numericClass, "whitespace-nowrap text-fg-2")}>
                    {it.cost.minor === 0 ? (
                      <span className="text-fg-muted">Not set</span>
                    ) : (
                      <>
                        <Money amount={it.cost} /> <span className="text-fg-muted">/ {costMeasures[it.unit].short}</span>
                      </>
                    )}
                  </td>
                  <td className={cx(cellClass, edge, wide, "w-32 2xl:w-40")}>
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
                                // Its own action, beside the count it is the other way to set right: it was inside Edit (EB-19).
                                { label: "Correct on hand", run: () => onAction(it, { kind: "move", move: "adjusted" }) },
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
