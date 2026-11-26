// Items and inventory (D16): how each item sold beside the days before, what
// was written off, and how the stock stands. Under "In detail" are the full
// tables the design does not draw (rebuild.md, rule 4): what sold by item and
// by category, and the closing stock counts.
//
// Cost and Margin are the server's (ADR-189): what the stock ledger moved for
// each dish, at the cost it had then. "Raise purchase order" is not drawn:
// purchasing is out of v1.

import { useQuery } from "@tanstack/react-query";
import { CheckIcon, CircleXIcon, MinusIcon, PackageIcon, TrendingDownIcon, TrendingUpIcon, TriangleAlertIcon, type LucideIcon } from "lucide-react";
import { Link } from "wouter";
import type { ItemMargin, ItemsReport, ReportSheet, SalesReport, WasteReport } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { formatQty } from "../../../shared/stock-qty";
import { Money } from "../../../shared/ui";
import { buttonClass } from "../../../shared/ui/Button";
import { cx } from "../../../shared/ui/cx";
import { DietMark } from "../../../shared/ui/DietMark";
import { cellClass, headCellClass, numericClass, rowClass, tableClass } from "../../../shared/ui/table";
import { ScrollBox } from "../../../shared/ui/ScrollBox";
import { useMenu } from "../../../shared/use-menu";
import { changeText, type Change } from "../dashboard/dashboard-logic";
import { Nothing, Panel, ReadState } from "../dashboard/Panel";
import { usePermissions } from "../shell/BackOfficeShell";
import { useStockItems, wastageKey } from "../stock/use-stock";
import {
  entriesText,
  itemRows,
  itemsText,
  namesText,
  reasonName,
  stockHealth,
  wasteBars,
  wasteLeftOut,
  wastePath,
  worstReason,
  costingNote,
  itemsPath,
  marginText,
  netNote,
} from "./items-logic";
import { beforeText } from "./overview-logic";
import { useReportRange } from "./report-range";
import { ReportState } from "./ReportState";
import { ClosingStock } from "./SalesClosingStock";
import { ExportMenu, ReportHead } from "./SalesHead";
import { SoldItems } from "./SalesTables";
import { closingCsvPath } from "./closing-logic";
import { csvPath } from "./sales-logic";
import { useCsvDownload, useCsvFile } from "./use-csv-download";
import { useRangeSales } from "./use-range-sales";
import { stroke } from "../../../shared/ui/stroke";

/** How many items the performance card lists; "What sold" under it has them all. */
const performanceRows = 8;
/** How many write-offs have a bar. */
const wasteRows = 5;

export function ItemsScreen() {
  const store = useAuthStore();
  const held = usePermissions();
  const { range, every, picked, problem } = useReportRange();
  const { report, shown, prior, priorFailed, stale } = useRangeSales();
  const file = useCsvFile();
  const button = useCsvDownload(file);
  const csv = (sheet: ReportSheet) => button(csvPath(range, every, sheet), stale);

  const waste = useQuery({
    queryKey: [...wastageKey, range],
    queryFn: ({ signal }) => store.api.get<WasteReport>(wastePath(range), { signal }),
    enabled: picked,
  });
  // The stock list is the stock keeper's: without stock.manage the card is not drawn.
  const canStock = held.includes("stock.manage");
  const stock = useStockItems(canStock);

  return (
    <div className="flex flex-col gap-4">
      <ReportHead tab="items" title="Item and inventory reports">
        <ExportMenu
          file={file}
          files={[
            { label: "Items", path: csvPath(range, every, "items") },
            { label: "Categories", path: csvPath(range, every, "categories") },
            { label: "Closing stock", path: closingCsvPath(range) },
          ]}
          disabled={!shown || stale}
        />
      </ReportHead>

      <ReportState picked={picked} problem={problem} pending={report.isPending} error={report.error} onRetry={() => void report.refetch()} />
      {shown && (
        <div aria-busy={stale} className={cx(stale && "opacity-40")}>
          <Panel
            title="Item performance"
            more={{ label: "View all", onClick: () => document.getElementById("what-sold")?.scrollIntoView({ behavior: "smooth" }) }}
          >
            <ItemPerformance report={shown} prior={prior} against={beforeText(range)} failed={priorFailed} />
          </Panel>
        </div>
      )}

      {picked && (
        <div className={cx("grid grid-cols-1 gap-4", canStock && "lg:grid-cols-[minmax(0,1fr)_var(--aside)]")}>
          <Panel title="Wastage">
            {waste.data ? (
              <Wastage report={waste.data} />
            ) : (
              <ReadState what="what was written off" failed={waste.isError} onRetry={() => void waste.refetch()} />
            )}
          </Panel>
          {canStock && (
            <Panel title="Stock health">
              {stock.data ? (
                <StockHealthCard health={stockHealth(stock.data.items)} />
              ) : (
                <ReadState what="the stock" failed={stock.isError} onRetry={() => void stock.refetch()} />
              )}
            </Panel>
          )}
        </div>
      )}

      {picked && (
        <>
          <h2 className="mt-4 text-meta font-semibold uppercase text-fg-muted">In detail</h2>
          <div className="flex max-w-6xl flex-col gap-6">
            {shown && (
              <div aria-busy={stale} className={cx("flex flex-col gap-6", stale && "opacity-40")}>
                <SoldItems report={shown} itemsCsv={csv("items")} categoriesCsv={csv("categories")} />
              </div>
            )}
            {/* Its own read, so the sales above show while it adds up. */}
            <ClosingStock range={range} />
          </div>
        </>
      )}
    </div>
  );
}

// Inside the card's padding: the table's first and last cells meet it, not the card's edge.
const edge = "first:pl-0 last:pr-0";

interface ItemPerformanceProps {
  report: SalesReport;
  prior: SalesReport | null;
  /** What `prior` is, in words: "the 7 days before". */
  against: string;
  /** The days before could not be read. */
  failed: boolean;
}

function ItemPerformance({ report, prior, against, failed }: ItemPerformanceProps) {
  const store = useAuthStore();
  const menu = useMenu();
  const range = { from: report.from, to: report.to };
  // What each item cost to make and what was left, worked out by the server (ADR-189).
  const costs = useQuery({
    queryKey: ["items-report", range],
    queryFn: ({ signal }) => store.api.get<ItemsReport>(itemsPath(range), { signal }),
  });
  const rows = itemRows(report.totals.by_item, prior?.totals.by_item ?? null, menu.data?.items ?? [], costs.data?.items ?? null, performanceRows);
  if (rows.length === 0) return <Nothing>Nothing sold in these days.</Nothing>;
  const note = costs.data ? costingNote(costs.data) : "";
  return (
    <div>
      <ScrollBox label="Item performance">
        <table aria-label="Item performance" className={cx(tableClass, "min-w-184")}>
          <thead>
            <tr className="border-b border-line">
              <th scope="col" className={cx(headCellClass(), edge)}>
                Item
              </th>
              <th scope="col" className={cx(headCellClass("right"), edge)}>
                Qty
              </th>
              <th scope="col" className={cx(headCellClass("right"), edge)}>
                Net sales
              </th>
              <th scope="col" className={cx(headCellClass("right"), edge)}>
                Cost
              </th>
              <th scope="col" className={cx(headCellClass("right"), edge)}>
                Margin
              </th>
              <th scope="col" className={cx(headCellClass(), edge, "pl-6")}>
                Trend
              </th>
            </tr>
          </thead>
          <tbody>
            {rows.map((r) => (
              <tr key={r.key} className={rowClass}>
                <td className={cx(cellClass, edge)}>
                  <span className="flex items-center gap-2 font-semibold">
                    <DietMark diet={r.diet} className="" />
                    {r.name}
                  </span>
                </td>
                <td className={cx(cellClass, edge, numericClass)}>{r.qty}</td>
                <td className={cx(cellClass, edge, numericClass)}>
                  <Money amount={r.net} className="font-semibold" />
                </td>
                <td className={cx(cellClass, edge, numericClass)}>
                  <Cost margin={r.margin} failed={costs.isError} />
                </td>
                <td className={cx(cellClass, edge, numericClass)}>
                  <Margin margin={r.margin} />
                </td>
                <td className={cx(cellClass, edge, "w-44 pl-6")}>
                  <Trend change={r.trend} against={against} failed={failed} />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </ScrollBox>
      <p className="pt-3 text-sm text-fg-muted">
        {netNote(report.totals.by_item)} Cost is what the stock ledger moved for the dish, at what the stock cost then.
        {note && <> {note}</>}
      </p>
    </div>
  );
}

const quiet = "text-fg-muted";

/** What a dish cost to make: the figure, the figure marked as short of the whole, or why there is none. */
function Cost({ margin, failed }: { margin: ItemMargin | undefined; failed: boolean }) {
  if (!margin) return failed ? <span className={quiet}>Not read</span> : null;
  if (margin.costing === "none" || !margin.cost) return <span className={quiet}>Not costed</span>;
  if (margin.costing === "part") {
    // The cost covers fewer units than sold when the dish also sold before it had a recipe.
    const covers = margin.costed_qty !== margin.qty ? `${margin.costed_qty} of ${margin.qty} costed` : "Part costed";
    return (
      <span className="flex flex-col items-end">
        <Money amount={margin.cost} className="text-fg-2" />
        <span className={quiet}>{covers}</span>
      </span>
    );
  }
  return <Money amount={margin.cost} className="text-fg-2" />;
}

/** What was left: the amount and its share of net sales, in green above zero and brick below, with the sign as well. */
function Margin({ margin }: { margin: ItemMargin | undefined }) {
  if (!margin?.margin) return null;
  const ink = margin.margin.minor < 0 ? "text-danger" : "text-success";
  return (
    <span className="flex flex-col items-end">
      <Money amount={margin.margin} className={cx("font-semibold", ink)} />
      {margin.margin_bp !== undefined && <span className={ink}>{marginText(margin.margin_bp)}</span>}
    </span>
  );
}

const trends: Record<Change["direction"], { icon: LucideIcon; ink: string }> = {
  up: { icon: TrendingUpIcon, ink: "text-success" },
  down: { icon: TrendingDownIcon, ink: "text-danger" },
  same: { icon: MinusIcon, ink: "text-fg-muted" },
};

/** How many sold beside the days before: an arrow and the percentage, with the words for a screen reader. */
function Trend({ change, against, failed }: { change: Change | null | undefined; against: string; failed: boolean }) {
  if (change === undefined) return failed ? <span className="text-fg-muted">Not compared</span> : null;
  if (change === null) return <span className="text-fg-muted">New in these days</span>;
  const { icon: Icon, ink } = trends[change.direction];
  return (
    <span className={cx("flex items-center gap-1 font-semibold", ink)} title={changeText(change, against)}>
      <span className="sr-only">{changeText(change, against)}</span>
      <Icon aria-hidden="true" size={15} strokeWidth={stroke.bold} />
      <span aria-hidden="true">{change.direction === "same" ? "Level" : `${change.percent}%`}</span>
    </span>
  );
}

// No track under bars that take the series in turn: the fourth, rule-strong,
// is 1.35:1 on the sunken well and 1.6:1 on the card's white, and a chart's
// colours stand 1.5:1 or more from what is beside them (tokens.md, Charts).
const wasteFills = ["bg-series-1", "bg-series-2", "bg-series-3", "bg-series-4", "bg-series-5"];

function Wastage({ report }: { report: WasteReport }) {
  const { bars, more } = wasteBars(report.items, wasteRows);
  if (report.entries === 0) return <Nothing>Nothing was written off in these days.</Nothing>;
  const worst = worstReason(report.reasons);
  const leftOut = wasteLeftOut(report);
  return (
    <div>
      <ul className="grid gap-3 text-base">
        {bars.map((b, i) => (
          <li key={b.item.stock_item_id} className="flex items-center gap-3">
            <span className="w-32 shrink-0 truncate text-fg-2">{b.item.name}</span>
            <span aria-hidden="true" className="h-2 min-w-8 flex-1">
              <span className={cx("block h-full rounded-tight", wasteFills[Math.min(i, wasteFills.length - 1)])} style={{ width: `${b.percent}%` }} />
            </span>
            <span className="w-24 shrink-0 text-right text-sm text-fg-muted">{formatQty(b.item.qty, b.item.unit)}</span>
            {b.notCosted ? (
              <span className="w-28 shrink-0 text-right text-sm text-fg-muted">Not costed</span>
            ) : (
              <Money amount={b.item.value} className="w-28 shrink-0 font-semibold" />
            )}
          </li>
        ))}
      </ul>
      {more > 0 && (
        <p className="pt-3 text-sm text-fg-muted">
          {more} more {more === 1 ? "item" : "items"} written off
        </p>
      )}
      {/* A sentence under a rule: what the bars come to is a figure, not a warning. */}
      <p className="mt-4 border-t border-line-soft pt-3 text-sm text-fg-2">
        Total wastage <Money amount={report.value} className="font-semibold text-fg" /> over {entriesText(report.entries)}.
        {worst && (
          <>
            {" "}
            {reasonName(worst.reason)} stock cost the most, <Money amount={worst.value} />.
          </>
        )}
        {leftOut && <> {leftOut}</>}
      </p>
    </div>
  );
}

// The state's icon in its ink beside the words that say it (tokens.md: a
// state's colour always beside a word), with no tinted square behind it.
const healthIcons = {
  healthy: { icon: CheckIcon, ink: "text-success" },
  low: { icon: TriangleAlertIcon, ink: "text-warning" },
  out: { icon: CircleXIcon, ink: "text-danger" },
} as const;

function HealthRow({ kind, title, note }: { kind: keyof typeof healthIcons; title: string; note: string }) {
  const { icon: Icon, ink } = healthIcons[kind];
  return (
    <li className="flex items-start gap-3 border-b border-line-soft py-2 last:border-b-0">
      <Icon aria-hidden="true" size={18} className={cx("mt-0.5 shrink-0", ink)} />
      <span className="min-w-0">
        <span className="block text-base font-semibold">{title}</span>
        <span className="block truncate text-sm text-fg-muted">{note}</span>
      </span>
    </li>
  );
}

function StockHealthCard({ health }: { health: ReturnType<typeof stockHealth> }) {
  if (health.healthy + health.low + health.out === 0) return <Nothing>No stock items yet.</Nothing>;
  return (
    <div className="flex flex-col">
      <ul>
        <HealthRow kind="healthy" title={`${itemsText(health.healthy)} healthy`} note="Above their low level" />
        <HealthRow kind="low" title={`${itemsText(health.low)} low`} note="At or under their low level" />
        <HealthRow kind="out" title={`${itemsText(health.out)} out`} note={health.out > 0 ? namesText(health.outNames) : "Nothing has run out"} />
      </ul>
      <Link href="/stock" className={cx(buttonClass("secondary", "md"), "mt-4 self-start")}>
        <PackageIcon aria-hidden="true" size={18} />
        Go to inventory
      </Link>
    </div>
  );
}
