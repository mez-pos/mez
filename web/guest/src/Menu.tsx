// M02, the menu (docs/design/screens/guest-menu.md): every dish, narrowed by
// a category, a search and the diets the menu has. A dish opens in a sheet
// (ItemSheet.tsx); one with no choices to make is added straight from its
// card. The cart's bar stays at the foot while there is anything in it.

import { useState, type ReactNode } from "react";
import type { GuestItemResponse, GuestMenuResponse, GuestTableResponse } from "../../shared/api-types";
import { formatMoney } from "../../shared/money";
import { Button } from "../../shared/ui/Button";
import { cx } from "../../shared/ui/cx";
import { DietMark } from "../../shared/ui/DietMark";
import { focusButton } from "../../shared/ui/focus";
import { pillClass } from "../../shared/ui/pill";
import { SearchField } from "../../shared/ui/SearchField";
import { countsByDish, inCartText, itemsText } from "./cart-logic";
import { ItemSheet } from "./ItemSheet";
import { NotOrderingNote, OrderingBy, tableLabel } from "./Landing";
import { Notice } from "./Notice";
import type { CartApi } from "./use-cart";
import {
  categoriesWithItems,
  countText,
  dietFilterWords,
  headingFor,
  noFilter,
  offeredDietFilters,
  photoUrl,
  showsPhotoFrames,
  toggleDiet,
  visibleItems,
  withCategory,
  withSearch,
  type MenuFilter,
} from "./menu-logic";

interface MenuProps {
  table: GuestTableResponse;
  menu: GuestMenuResponse;
  cart: CartApi;
  onViewCart: () => void;
  /** The order placed, over the head, sticking with it (GST-4). */
  strip?: ReactNode;
  /** Why the table takes no orders now, or null while it does (GST-16): the menu is there to look at, with no Add. */
  notOrdering?: string | null;
  /** To the table's bill, where this phone has one to read (GST-19); none otherwise. */
  onBill?: (() => void) | undefined;
}

/** A category or a diet: the kit's toggle at the touch floor, the chosen one in ink (TECH-23). */
const chip = (on: boolean) => cx(pillClass(on, { size: "tap" }), "shrink-0");

export function Menu({ table, menu, cart, onViewCart, strip, notOrdering = null, onBill }: MenuProps) {
  // The dish that is open, by id: read from the menu each time, so a sheet
  // left open shows it sold out when it does.
  const [openId, setOpenId] = useState<number | null>(null);
  const open = openId === null ? undefined : menu.items.find((it) => it.id === openId);
  const [filter, setFilter] = useState<MenuFilter>(noFilter);
  // Clearing the search from outside the field means giving it a new one.
  const [searchKey, setSearchKey] = useState(0);
  const categories = categoriesWithItems(menu);
  const diets = offeredDietFilters(menu);
  const items = visibleItems(menu, filter);
  const framed = showsPhotoFrames(menu);
  const inCart = countsByDish(cart.lines);
  const filtered = filter.search.trim() !== "" || filter.diets.length > 0 || filter.category !== null;

  const clear = () => {
    setFilter(noFilter);
    setSearchKey((k) => k + 1);
  };
  // A category chosen is browsing again (EG-1): the search goes, and the field is given a new one, which also
  // drops a report it had not made yet, so a word typed a moment before cannot take the category back.
  const choose = (category: number | null) => {
    setFilter((f) => withCategory(f, category));
    setSearchKey((k) => k + 1);
  };

  return (
    <div className={cx("mx-auto min-h-dvh w-full max-w-md bg-canvas text-fg", cart.count > 0 ? "pb-28" : "pb-10")}>
      {/* The order's strip and the head stick together: a decline is never scrolled out of sight (GST-4). */}
      <div className="sticky top-0 z-10">
        {strip}
        {/* The venue's name in the bar, where mez's logo was (GST-10). */}
        <header className="flex h-14 items-center justify-between gap-3 border-b border-line bg-chrome px-4">
          <p className="min-w-0 truncate text-xl font-title">{table.venue.name}</p>
          <div className="flex shrink-0 items-center gap-2">
            {/* The bill from the menu, once this phone has one (GST-19): a word in the bar, as Back is. */}
            {onBill && (
              <button type="button" onClick={onBill} className={cx("min-h-tap min-w-tap rounded-button px-3 text-base font-semibold underline", focusButton)}>
                Bill
              </button>
            )}
            <p className="rounded-tight bg-sunken px-2.5 py-1 text-sm font-semibold text-fg">{tableLabel(table.table.name)}</p>
          </div>
        </header>
      </div>

      <main className="px-4">
        {notOrdering !== null && <NotOrderingNote text={notOrdering} className="mt-3" />}
        <Notice text={cart.notice} onDismiss={cart.dismissNotice} />

        {/* A search looks at the whole menu, and the chips say All while it does (EG-1). */}
        <SearchField key={searchKey} className="mt-3" label="Search for dishes" onSearch={(search) => setFilter((f) => withSearch(f, search))} />

        {categories.length > 1 && (
          // The rows scroll sideways, which clips up and down too: room for the focus ring, given back below.
          <nav aria-label="Categories" className="-mx-4 mt-1.5 -mb-1.5 flex gap-2 overflow-x-auto px-4 py-1.5 scrollbar-none">
            <button type="button" aria-pressed={filter.category === null} className={chip(filter.category === null)} onClick={() => choose(null)}>
              All
            </button>
            {categories.map((c) => (
              <button key={c.id} type="button" aria-pressed={filter.category === c.id} className={chip(filter.category === c.id)} onClick={() => choose(c.id)}>
                {c.name}
              </button>
            ))}
          </nav>
        )}

        {diets.length > 0 && (
          <div role="group" aria-label="Diet" className="-mx-4 mt-0.5 -mb-1.5 flex gap-2 overflow-x-auto px-4 py-1.5 scrollbar-none">
            {diets.map((diet) => {
              const on = filter.diets.includes(diet);
              return (
                <button key={diet} type="button" aria-pressed={on} className={chip(on)} onClick={() => setFilter((f) => toggleDiet(f, diet))}>
                  {dietFilterWords[diet]}
                </button>
              );
            })}
          </div>
        )}

        <div className="mt-5 flex items-end justify-between gap-3">
          <h1 className="text-xl font-title">{headingFor(menu, filter)}</h1>
          <p aria-live="polite" className="shrink-0 text-sm text-fg-3">
            {countText(items.length)}
          </p>
        </div>

        {items.length === 0 ? (
          <div className="mt-6 rounded-card border border-line bg-raised p-6 text-center">
            <p className="text-base text-fg-2">{menu.items.length === 0 ? "The menu is empty for now." : "Nothing on the menu matches."}</p>
            {filtered && (
              <Button variant="secondary" className="mt-4" onClick={clear}>
                Show everything
              </Button>
            )}
          </div>
        ) : (
          <ul className="mt-3 grid grid-cols-2 gap-3">
            {items.map((item) => (
              <DishCard
                key={item.id}
                item={item}
                framed={framed}
                inCart={inCart.get(item.id) ?? 0}
                onOpen={() => setOpenId(item.id)}
                // Nothing to choose: one tap adds one. Anything to choose opens it. Not taking orders, no Add.
                onAdd={
                  notOrdering !== null
                    ? null
                    : () => (item.modifier_groups.length === 0 ? cart.add({ item_id: item.id, modifier_ids: [], qty: 1 }) : setOpenId(item.id))
                }
              />
            ))}
          </ul>
        )}
        <OrderingBy className="mt-10" />
      </main>

      {cart.count > 0 && (
        // Clear of the phone's home bar: the page is drawn to the edges (GST-6).
        <div className="fixed inset-x-0 bottom-0 z-10 mx-auto w-full max-w-md px-3 pb-[max(--spacing(3),env(safe-area-inset-bottom))]">
          <button
            type="button"
            onClick={onViewCart}
            className={cx("flex min-h-charge w-full items-center gap-3 rounded-button bg-accent px-4 text-accent-fg shadow-modal", focusButton)}
          >
            {/* A count on a button is mustard with ink on it (tokens.md, Buttons). */}
            <span
              aria-hidden="true"
              className="flex h-7 min-w-7 items-center justify-center rounded-pill bg-highlight px-1.5 text-sm font-semibold text-highlight-fg"
            >
              {cart.count}
            </span>
            <span className="text-lg font-semibold">View cart</span>
            <span aria-live="polite" className="ml-auto text-lg font-semibold">
              <span className="sr-only">{itemsText(cart.count)}, </span>
              {formatMoney(cart.total)}
            </span>
          </button>
        </div>
      )}

      {open && <ItemSheet key={open.id} menu={menu} item={open} onAdd={cart.add} onClose={() => setOpenId(null)} notOrdering={notOrdering} />}
    </div>
  );
}

interface DishCardProps {
  item: GuestItemResponse;
  /** Whether cards have a frame for a photo: once any dish on the menu has one. */
  framed: boolean;
  /** How many of it the cart holds already, whatever was chosen (GST-8). */
  inCart: number;
  onOpen: () => void;
  /** Adds it, or opens it to choose; null where the table takes no orders now (GST-16). */
  onAdd: (() => void) | null;
}

function DishCard({ item, framed, inCart, onOpen, onAdd }: DishCardProps) {
  return (
    // Sold out is a sunken card with its photo in grey and every word at full
    // contrast, never a fade (TECH-13, ADR-390).
    <li className={cx("flex flex-col overflow-hidden rounded-card border border-line", item.sold_out ? "bg-sunken" : "bg-raised")}>
      {/* The whole of the card above the button opens the dish. The card clips, so the focus ring is
          the kit's drawn inside the edge (as TableList's rows), not focusButton, whose offset is outside. */}
      <button type="button" onClick={onOpen} className="flex flex-1 flex-col text-left outline-offset-[-3px] outline-focus focus-visible:outline-2">
        {framed &&
          (item.photo ? (
            // Below the fold on a slow link a photo is fetched when it is
            // scrolled to, and decoded off the main thread.
            <img
              src={photoUrl(item.photo)}
              alt=""
              loading="lazy"
              decoding="async"
              className={cx("aspect-4/3 w-full bg-sunken object-cover", item.sold_out && "grayscale")}
            />
          ) : (
            // The menu has photos and this dish has none yet: the frame is
            // kept, empty, so the cards line up.
            <span aria-hidden="true" className="block aspect-4/3 w-full bg-sunken" />
          ))}
        <span className="flex flex-1 flex-col p-3 pb-2">
          {/* A word, not mustard: mustard asks for attention, and a popular dish asks nothing (tokens.md). */}
          {item.popular && !item.sold_out && (
            <span className="mb-1.5 self-start rounded-tight bg-sunken px-2 py-0.5 text-sm font-semibold text-fg-2">Popular</span>
          )}
          <span className="flex items-start gap-1.5">
            <DietMark diet={item.diet} className="mt-0.5" />
            <span className="text-base leading-snug font-semibold">{item.name}</span>
          </span>
          {item.description && <span className="mt-1 line-clamp-2 text-sm text-fg-3">{item.description}</span>}
          {/* Said quietly: on a menu of coffees it is on nearly every card (GST-9). */}
          {item.gluten_free && <span className="mt-1 text-sm text-fg-3">Gluten free</span>}
          {/* What is in the cart already, beside the price; under it on a narrow card (GST-8). */}
          <span className="mt-auto flex flex-wrap items-baseline justify-between gap-x-2 pt-2">
            <span className={cx("text-lg font-semibold", item.sold_out && "text-fg-3")}>{formatMoney(item.price)}</span>
            {inCart > 0 && <span className="text-sm font-semibold text-fg">{inCartText(inCart)}</span>}
          </span>
        </span>
      </button>
      {item.sold_out ? (
        <div className="px-3 pb-3">
          <p className="flex min-h-tap items-center justify-center rounded-tight border border-chip-warning-border bg-chip-warning-bg text-base font-semibold text-chip-warning-fg">
            Sold out
          </p>
        </div>
      ) : (
        // The tint, not the fill: one on every dish, and View cart is the primary (GST-9). None while the
        // table takes no orders: the card still opens the dish, to read (GST-16).
        onAdd !== null && (
          <div className="px-3 pb-3">
            <Button variant="tint" className="w-full" aria-label={`Add ${item.name}`} onClick={onAdd}>
              + Add
            </Button>
          </div>
        )
      )}
    </li>
  );
}
