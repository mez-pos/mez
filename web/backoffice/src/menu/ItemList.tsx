// The menu items card of the menu editor (D18): each item with its photo or a
// plain tile, its name and price, where it stands, where it is made and how
// it is taxed (EB-9), and "..." for what can be
// done to it without opening it. The row itself opens it in the editor. A row
// is 44px: the name at 15px, the price and a state under it at 13px (Phase 19
// Task 18a1). The open one is on the selected ground: the category beside it
// is the list's choice in ink.

import { useState } from "react";
import type { EditorItem, MenuEditor } from "../../../shared/api-types";
import { photoUrl } from "../../../shared/menu";
import { Card, Money, StatusChip } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { useClock } from "../../../shared/use-clock";
import { useOnMirror } from "../../../shared/use-mirror";
import { inputClass } from "../FormFields";
import { RowMenu } from "../RowMenu";
import { canReorder, emptyLine, itemState, listItems, listTitle, orderOptions, type ListFilter, type Order } from "./browse-logic";
import { itemPlaceText, itemsOf, moved, problemOf } from "./menu-logic";
import type { MenuEditorApi } from "./use-menu-editor";
import { useRetireItem } from "./use-retire-item";
import { focusButton } from "../../../shared/ui/focus";

interface ItemListProps {
  menu: MenuEditor;
  filter: ListFilter;
  onOrder: (order: Order) => void;
  /** The item open in the editor, if any. */
  openId: number | null;
  onOpen: (item: EditorItem) => void;
  api: MenuEditorApi;
  onProblem: (message: string) => void;
}

export function ItemList({ menu, filter, onOrder, openId, onOpen, api, onProblem }: ItemListProps) {
  const [busy, setBusy] = useState(false);
  // On a mirror a row opens its item to read, and has no menu (ADR-330).
  const mirror = useOnMirror();
  const now = new Date(useClock(60_000));
  const items = listItems(menu, filter, now);
  const retire = useRetireItem(api, onProblem);
  const run = (fn: () => Promise<void>) => {
    setBusy(true);
    fn()
      .catch((err: unknown) => onProblem(problemOf(err).message))
      .finally(() => setBusy(false));
  };
  // Moving an item saves its category's whole order, so it is offered only when the list is that order.
  const order = canReorder(filter) ? itemsOf(menu, filter.scope).map((i) => i.id) : null;
  const move = (item: EditorItem, delta: -1 | 1) => {
    const next = order && moved(order, order.indexOf(item.id), delta);
    if (next) run(() => api.orderItems(item.category_id, next));
  };

  const anyPhoto = items.some((i) => Boolean(i.photo));
  return (
    <Card padding="none" className="flex min-w-0 flex-col overflow-hidden">
      <div className="flex flex-wrap items-center gap-3 border-b border-line p-4">
        <h2 className="min-w-40 flex-1 font-title text-xl">{listTitle(items.length)}</h2>
        <div className="w-36 shrink-0">
          <select
            aria-label="Order"
            value={filter.order}
            onChange={(e) => onOrder(e.target.value as Order)}
            className={cx(inputClass, "text-base font-semibold")}
          >
            {orderOptions.map((o) => (
              <option key={o.value} value={o.value}>
                {o.label}
              </option>
            ))}
          </select>
        </div>
      </div>
      {typeof filter.scope === "number" && menu.categories.some((c) => c.id === filter.scope && !c.active) && (
        <p className="border-b border-line-soft p-4 text-sm text-fg-2">This category is retired: none of its items are on the order screen.</p>
      )}
      {items.length === 0 ? (
        <p className="p-4 text-sm text-fg-2">{emptyLine(menu, filter)}</p>
      ) : (
        <ul aria-label="Menu items" className="flex max-h-[70vh] min-h-64 flex-col gap-0.5 overflow-y-auto p-2 scrollbar-thin">
          {items.map((item, row) => {
            const state = itemState(item, now);
            const at = order ? order.indexOf(item.id) : -1;
            return (
              <li key={item.id} className={cx("flex min-w-0 shrink-0 items-center gap-1 rounded", item.id === openId ? "bg-selected" : "hover:bg-raised-high")}>
                <button
                  type="button"
                  aria-current={item.id === openId ? "true" : undefined}
                  onClick={() => onOpen(item)}
                  className={cx("flex min-h-11 min-w-0 flex-1 items-center gap-2.5 rounded px-2 py-1 text-left", focusButton)}
                >
                  {/* A photo where there is one; where others have one, its room, so the names line up;
                      never a placeholder on every row (BO-16). */}
                  {item.photo ? (
                    <img src={photoUrl(item.photo)} alt="" loading="lazy" className="size-9 shrink-0 rounded-tight object-cover" />
                  ) : (
                    anyPhoto && <span aria-hidden="true" className="size-9 shrink-0" />
                  )}
                  <span className="min-w-0 flex-1">
                    <span className={cx("block truncate text-base font-semibold leading-tight", state === "retired" && "text-fg-muted")}>{item.name}</span>
                    {/* The price and where it stands share the second line, so the name has the whole of the first. */}
                    {/* One line, never wrapped, so the row stays 44px: the price and any state whole, then
                        its station and tax class, cut to what is left (EB-9). */}
                    <span className="flex min-w-0 items-center gap-x-2.5 leading-tight">
                      <Money amount={item.price} tone={state === "retired" ? "muted" : "default"} className="shrink-0 text-sm" />
                      {/* On sale is every item's state: only what differs is said (BO-16). */}
                      {state !== "active" && (
                        <span className="shrink-0">
                          <StatusChip status={{ kind: "menu", status: state }} size="row" />
                        </span>
                      )}
                      <span className="min-w-0 truncate text-sm text-fg-muted">{itemPlaceText(menu, item)}</span>
                    </span>
                  </span>
                </button>
                <RowMenu
                  hidden={mirror}
                  name={item.name}
                  disabled={busy}
                  // The list scrolls inside itself, so near its foot the menu opens upward to stay in sight.
                  up={row >= 3 && row >= items.length - 3}
                  actions={[
                    ...(state !== "retired"
                      ? [
                          {
                            label: state === "sold_out" ? "Back on sale" : "Sold out today",
                            run: () => run(() => api.setItemSoldOut(item.id, state !== "sold_out")),
                          },
                        ]
                      : []),
                    {
                      label: state === "retired" ? "Bring back" : "Retire",
                      run: () => run(() => (state === "retired" ? api.setItemActive(item.id, true) : retire(item))),
                    },
                    ...(order && at > 0 ? [{ label: "Move up", run: () => move(item, -1) }] : []),
                    ...(order && at >= 0 && at < order.length - 1 ? [{ label: "Move down", run: () => move(item, 1) }] : []),
                  ]}
                />
              </li>
            );
          })}
        </ul>
      )}
      {!mirror && typeof filter.scope === "number" && !order && filter.search.trim() === "" && (
        <p className="border-t border-line-soft p-4 text-sm text-fg-muted">To move an item up or down, show every item in menu order.</p>
      )}
    </Card>
  );
}
