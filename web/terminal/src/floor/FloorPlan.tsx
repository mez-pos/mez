// The floor plan (T12, Phase 19 Task 11a, ADR-440): the tables of an area where
// the back office drew them, each a tile in its state's look with its name,
// its state as an icon and a word, who is at it and for how long, and what it
// owes. A tile takes the room its seats ask for, so the plan reads like the
// room. Late and a guest's phone asking to order are badges on the tile. A tap
// picks the table for the panel; while moving or joining a party, a tap is a
// step of that instead (ADR-088).

import { BellRingIcon, CircleCheckIcon, CircleIcon, ReceiptIcon, SparklesIcon, UsersIcon, UtensilsIcon, type LucideIcon } from "lucide-react";
import type { AreaResponse, LiveFloorResponse, LiveTableResponse, TableStatus } from "../../../shared/api-types";
import { Money } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { stroke } from "../../../shared/ui/stroke";
import { tableChip, tablePaid } from "../../../shared/ui/status";
import { availability, columnWeights, lateOf, packed, tileCeiling, tileText, tileWidth, tilesOf } from "./floor-logic";
import { tableLook } from "./tones";

interface FloorPlanProps {
  data: LiveFloorResponse;
  areas: readonly AreaResponse[];
  now: number;
  /** Minutes after which a party is late; 0 for never. */
  lateAfter: number;
  names: ReadonlyMap<number, string>;
  /** The table in the panel, or the party's table while moving or joining. */
  picked: number | null;
  onTap: (t: LiveTableResponse) => void;
  /** The tables a guest's phone has asked to order at, unanswered. */
  wanting?: ReadonlySet<number> | undefined;
}

export function FloorPlan({ data, areas, ...rest }: FloorPlanProps) {
  return (
    <div className="min-h-0 flex-1 overflow-auto rounded-card border border-line bg-sunken p-4 short:p-3 2xl:p-6">
      <div className="flex min-h-full flex-col gap-6">
        {areas.map((area) => (
          <section key={area.id} aria-label={area.name} className="flex flex-1 flex-col gap-3">
            {areas.length > 1 && <h2 className="text-meta font-semibold uppercase text-fg-3">{area.name}</h2>}
            <AreaGrid data={data} areaId={area.id} {...rest} />
          </section>
        ))}
      </div>
    </div>
  );
}

interface AreaGridProps extends Omit<FloorPlanProps, "areas"> {
  areaId: number;
}

function AreaGrid({ data, areaId, now, lateAfter, names, picked, onTap, wanting }: AreaGridProps) {
  const rows = packed(tilesOf(data, areaId));
  if (rows.length === 0) return <p className="text-base text-fg-3">No tables in this area.</p>;
  const weights = columnWeights(rows);
  return (
    <ul
      aria-label="Tables"
      className="grid flex-1 gap-3 2xl:gap-5"
      // Each column takes the share its largest table asks for, no narrower
      // than a tile's words; the rows share the height, no shorter than a
      // tile's lines (a floor too big for that scrolls) and no taller than a
      // tile should be when the area has only a row or two.
      style={{
        gridTemplateColumns: weights.map((w) => `minmax(5.75rem, ${w}fr)`).join(" "),
        gridTemplateRows: `repeat(${rows.length}, minmax(min-content, 1fr))`,
        maxHeight: `${rows.length * 15}rem`,
      }}
    >
      {rows.flatMap((row, y) =>
        row.map((t, x) =>
          t === null ? (
            <li key={`${x},${y}`} aria-hidden="true" />
          ) : (
            <li key={t.id} className="flex justify-center">
              <TableTile
                table={t}
                width={tileWidth(t, weights[x] ?? 1)}
                now={now}
                lateAfter={lateAfter}
                names={names}
                picked={picked === t.id}
                wants={wanting?.has(t.id) ?? false}
                onTap={() => onTap(t)}
              />
            </li>
          ),
        ),
      )}
    </ul>
  );
}

/** Each state's icon, beside its word (T12). */
const stateIcons: Readonly<Record<TableStatus, LucideIcon>> = {
  free: CircleIcon,
  seated: UsersIcon,
  ordered: UtensilsIcon,
  settling: ReceiptIcon,
  dirty: SparklesIcon,
};

interface TableTileProps {
  table: LiveTableResponse;
  /** How much of its column the tile spans on the plan, in percent: its share by seats. Left out, it fills its cell (the waiter's grid, W1). */
  width?: number;
  now: number;
  lateAfter: number;
  names: ReadonlyMap<number, string>;
  /** Picked on the plan, its panel open; left out where nothing is picked. */
  picked?: boolean;
  wants: boolean;
  onTap: () => void;
}

/** A table in its state's look, its badges on its head: on the till's plan, and the waiter's home (ADR-487). */
export function TableTile({ table: t, width, now, lateAfter, names, picked, wants, onTap }: TableTileProps) {
  const text = tileText(t, now, names);
  const paid = tablePaid(t);
  const look = tableLook(t.status, paid);
  const chip = tableChip(t.status, paid);
  const late = lateOf(t, now, lateAfter);
  const owes = t.balance !== undefined && t.balance.minor !== 0;
  const Icon = paid ? CircleCheckIcon : stateIcons[t.status];
  const small = [text.people, text.time].filter(Boolean).join(" · ");
  const said = [`Table ${t.name}`, chip.word, text.people, text.time, late ? "late" : null, wants ? "wants to order" : null];
  return (
    <button
      type="button"
      onClick={onTap}
      aria-pressed={picked}
      aria-label={said.filter(Boolean).join(", ")}
      style={width === undefined ? undefined : { width: `${width}%`, maxWidth: `${tileCeiling(t.seats)}rem` }}
      className={cx(
        // A tile is never narrower than its words, whatever its seats.
        "flex h-full min-w-[min(100%,5.75rem)] flex-col overflow-hidden rounded-card border-2 text-left hover:shadow-card",
        focusButton,
        look.tile,
        // With no share of a column, the whole of its cell (the waiter's grid).
        width === undefined && "w-full",
        // Picked is an ink ring outside the edge, apart from focus: an Ordered tile's edge is ink already.
        picked && "ring-2 ring-fg ring-offset-2 ring-offset-sunken",
      )}
    >
      <span className={cx("flex flex-wrap items-center gap-x-2 gap-y-1 px-3 pt-2.5 short:px-2.5 short:pt-2", look.head && cx(look.head, "pb-2"))}>
        <span className="min-w-0 truncate font-title text-xl leading-tight">{t.name}</span>
        {(wants || late) && (
          <span className="ml-auto flex flex-wrap gap-1">
            {/* A phone asking to order here is what staff need to know of this table, before how late it is. */}
            {wants && <WantsToOrder brief />}
            {late && <LateBadge />}
          </span>
        )}
      </span>
      <span className="mt-auto flex flex-col gap-1 px-3 pb-2.5 pt-2 short:px-2.5 short:pb-2">
        <span className={cx("inline-flex items-center gap-1.5 text-sm font-semibold", look.word)}>
          <Icon aria-hidden="true" size={14} strokeWidth={stroke.bold} className="shrink-0" />
          {chip.word}
        </span>
        {(small || owes) && (
          <span className={cx("flex flex-wrap items-baseline justify-between gap-x-2 text-sm", look.meta)}>
            {small && <span className="truncate">{small}</span>}
            {owes && t.balance && <Money amount={t.balance} className="font-semibold" />}
          </span>
        )}
      </span>
    </button>
  );
}

/**
 * A party past the venue's limit: red and a word (tokens.md: red is Late).
 * How long is in the tile's small print already, so the badge fits a two-top.
 */
export function LateBadge() {
  return (
    <span className="inline-flex items-center whitespace-nowrap rounded-tight bg-chip-danger-bg px-2 py-0.5 text-sm font-semibold text-chip-danger-fg">
      Late
    </span>
  );
}

/**
 * The tables shown, by state (T12): a swatch drawn as the tile is and a count
 * with its word, "3 free · 1 seated · 2 ordered". It is the legend too: every
 * state on the floor is named here, Paid apart from Paying and from Free.
 */
export function FloorCounts({ tables }: { tables: readonly LiveTableResponse[] }) {
  return (
    <ul aria-label="Tables by state" className="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-fg-2">
      <li className="font-semibold text-fg">
        {tables.length} {tables.length === 1 ? "table" : "tables"}
      </li>
      {availability(tables)
        .filter((a) => a.count > 0)
        .map((a) => (
          <li key={a.paid ? "paid" : a.status} className="flex items-center gap-2">
            <span aria-hidden="true" className={cx("size-3.5 shrink-0 rounded-[4px] border-2", tableLook(a.status, a.paid).swatch)} />
            {a.count} {tableChip(a.status, a.paid).word.toLowerCase()}
          </li>
        ))}
    </ul>
  );
}

/**
 * The mark on a table a guest's phone has asked to order at: a bell and a
 * word, in mustard (tokens.md: mustard asks). A tile on a small screen has
 * room for one word, so `brief` says "Request" there and the whole of it
 * from 1536px.
 */
export function WantsToOrder({ className, brief = false }: { className?: string; brief?: boolean }) {
  return (
    <span
      className={cx(
        "inline-flex max-w-full items-center gap-1 whitespace-nowrap rounded-tight bg-highlight px-2 py-0.5 text-sm font-semibold text-highlight-fg",
        className,
      )}
    >
      <BellRingIcon aria-hidden="true" size={13} className="shrink-0" />
      {brief ? (
        <>
          <span className="2xl:hidden">Request</span>
          <span className="max-2xl:hidden">Wants to order</span>
        </>
      ) : (
        "Wants to order"
      )}
    </span>
  );
}
