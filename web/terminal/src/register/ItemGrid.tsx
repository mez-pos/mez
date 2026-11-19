// The dish tiles (T04, Phase 19 Task 4, ADR-430): what a cashier needs and
// nothing else. The diet mark and the name, two lines at most; the price;
// "Pick bread" beside it when a tap cannot ring the dish up as it is, or a
// quiet choices mark by the name when a tap rings it up with its defaults
// and a hold opens the rest (ET-10, ADR-575); and,
// once the dish is on the order, how many in an ink badge on its corner.
// One target per tile: a tap adds it with its defaults (or opens the dialog
// when a choice is open), and a hold of 400 ms opens the dialog, where
// ADR-154 drew a second target, the round "+". A sold-out dish keeps its
// place, hatched, its name struck and the word beside its price, and cannot
// be rung up (ADR-109): staff can tell a guest it is gone.
//
// Photos are the venue's choice ("Show photos on the till", off): when on,
// a dish that has one wears it as a 64px band, and a dish that has none is
// a plain tile, never an empty icon.

import type { MenuItemResponse, ModifierGroupResponse } from "../../../shared/api-types";
import { photoUrl } from "../../../shared/menu";
import { formatMoney } from "../../../shared/money";
import { Money, StatusChip } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { DietMark } from "../../../shared/ui/DietMark";
import { focusButton } from "../../../shared/ui/focus";
import { SlidersHorizontalIcon } from "lucide-react";
import { cardLabel, holdsChoices, pickText, type TileTap } from "./register-logic";
import { usePress } from "./use-press";

interface ItemGridProps {
  items: readonly MenuItemResponse[];
  groupsFor: (item: MenuItemResponse) => readonly ModifierGroupResponse[];
  onTap: (item: MenuItemResponse, tap: TileTap) => void;
  soldOut: (item: MenuItemResponse) => boolean;
  /** How many of each dish the order in front holds, by item id. */
  inOrder: ReadonlyMap<number, number>;
  /** The venue's "Show photos on the till". */
  photos: boolean;
}

// The grid is auto-fill on the tile's floor (`--tile`, 184px; tokens.md,
// "Layout"): three across at 1024 with the categories folded above it, four
// at 1366, six at 1920. Never a fixed count of columns.

export function ItemGrid({ items, groupsFor, onTap, soldOut, inOrder, photos }: ItemGridProps) {
  return (
    <ul className="grid grid-cols-[repeat(auto-fill,minmax(var(--tile),1fr))] gap-2 2xl:gap-3">
      {items.map((item) => (
        <Tile
          key={item.id}
          item={item}
          pick={pickText(groupsFor(item))}
          holds={holdsChoices(groupsFor(item))}
          count={inOrder.get(item.id) ?? 0}
          gone={soldOut(item)}
          photo={photos ? item.photo : undefined}
          onTap={onTap}
        />
      ))}
    </ul>
  );
}

interface TileProps {
  item: MenuItemResponse;
  pick: string | null;
  /** Choices a tap does not ask for, opened by a hold. */
  holds: boolean;
  count: number;
  gone: boolean;
  /** The photo to draw, when the venue shows them and the dish has one. */
  photo: string | undefined;
  onTap: (item: MenuItemResponse, tap: TileTap) => void;
}

// Sold out is stripes of the tile's two grounds, every word on it at full
// contrast (TECH-13, ADR-390): the quiet ink holds 4.5:1 on both.
const hatched = "bg-[repeating-linear-gradient(135deg,var(--raised)_0_8px,var(--sunken)_8px_16px)]";

function Tile({ item, pick, holds, count, gone, photo, onTap }: TileProps) {
  const press = usePress(
    () => onTap(item, "tap"),
    () => onTap(item, "hold"),
  );
  return (
    // A long press on a sold-out tile, which has no hold, still gets no browser menu.
    <li className="relative" onContextMenu={(e) => e.preventDefault()}>
      <button
        type="button"
        disabled={gone}
        aria-label={cardLabel(item, formatMoney(item.price), { pick, holds, inOrder: count, soldOut: gone })}
        // Shift+Enter opens the dialog, as a hold does (use-press.ts).
        aria-keyshortcuts={gone ? undefined : "Shift+Enter"}
        {...(gone ? {} : press)}
        className={cx(
          // A long press is the hold: no text selection, no callout, no double-tap zoom.
          "flex h-full w-full touch-manipulation select-none flex-col overflow-hidden rounded border border-line text-left [-webkit-touch-callout:none]",
          focusButton,
          gone ? cx("cursor-not-allowed", hatched) : "bg-raised shadow-card hover:bg-raised-high active:bg-sunken",
        )}
      >
        {photo && (
          // The name is under it, so the photo says nothing a reader needs.
          <img
            src={photoUrl(photo)}
            alt=""
            loading="lazy"
            decoding="async"
            draggable={false}
            className={cx("h-16 w-full shrink-0 object-cover", gone && "grayscale")}
          />
        )}
        {/* At the tile's foot: in a row where a neighbour has a photo, names and prices still line up. */}
        <span className="mt-auto flex min-h-24 flex-col justify-between gap-2 p-3">
          <span className="flex items-start gap-2">
            <DietMark diet={item.diet} className="mt-0.5" />
            <span className={cx("line-clamp-2 text-base font-semibold leading-tight", gone ? "text-fg-3 line-through" : "text-fg")}>{item.name}</span>
            {holds && !pick && !gone && (
              // Choices behind a hold (a right click, Shift+Enter): a mark, quiet, so the name still leads; the label says it.
              <SlidersHorizontalIcon aria-hidden="true" size={15} className="ml-auto mt-0.5 shrink-0 text-fg-3">
                <title>Hold for choices</title>
              </SlidersHorizontalIcon>
            )}
          </span>
          <span className="flex min-w-0 items-center gap-2">
            <Money amount={item.price} className={cx("shrink-0 text-base font-semibold", gone ? "text-fg-3" : "text-fg")} />
            {item.shortcode !== "" && !gone && !pick && (
              // Typed in the search to ring it up ("2 fc", ADR-436); quiet, so the price still leads. Not beside
              // "Pick bread": at 1366 the tag cut it to "Pick bre...", and that is the word a tap needs.
              <span aria-hidden="true" title="Shortcode" className="shrink-0 rounded-tight bg-sunken px-1.5 text-meta font-semibold uppercase text-fg-2">
                {item.shortcode}
              </span>
            )}
            {item.gluten_free && !gone && (
              // The word, which says it at a glance (TILL-15, ADR-389); its icon down every coffee was noise.
              <span aria-hidden="true" title="Gluten free" className="shrink-0 text-sm font-semibold text-fg-3">
                GF
              </span>
            )}
            {gone ? (
              // The word is the one thing a sold-out tile must say: it never shrinks or clips.
              <StatusChip status={{ kind: "menu", status: "sold_out" }} className="ml-auto shrink-0 px-1.5 py-0.5" />
            ) : (
              pick && <span className="ml-auto min-w-0 truncate text-sm text-fg-3">{pick}</span>
            )}
          </span>
        </span>
      </button>
      {count > 0 && !gone && (
        // On the tile's corner, outside its clip; the count is in the tile's label.
        <span
          aria-hidden="true"
          className="pointer-events-none absolute -right-1.5 -top-1.5 grid h-6 min-w-6 place-items-center rounded-pill bg-accent px-1.5 text-sm font-bold tabular-nums text-accent-fg"
        >
          {count}
        </span>
      )}
    </li>
  );
}
