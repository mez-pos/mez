// The category sidebar (D03, T04): the search, then All Items, Popular, then
// each category, an icon and a name each. The one chosen is ink, as the
// navigation's is. At its foot, the shift's start, the venue and the version,
// which the status bar carried until Phase 19 Task 3. They stack, never scroll sideways: a category off the edge of
// the screen is one nobody finds mid-service. Its width is the `side` token
// (tokens.md, "Layout"): the drawing's 240px on a wide screen, less on a small
// one.
//
// The search stands over the categories on the counter too, as on the waiter's
// (T02): beside the title it took a row of its own at 1024 and 1366, a row of
// cards (TILL-3).

import type { ReactNode } from "react";
import { cx } from "../../../shared/ui/cx";
import { CategoryIcon } from "./CategoryIcon";
import type { MenuView, SidebarEntry } from "./register-logic";

interface CategorySidebarProps {
  entries: readonly SidebarEntry[];
  /** Null while a search shows results from every category. */
  chosen: MenuView | null;
  onChoose: (view: MenuView) => void;
  /** The search field, over the categories. */
  search: ReactNode;
  /** The waiter's sidebar (T02): a little narrower at the sides. */
  waiter?: boolean;
  /** Under the list: the shift, the venue and the version, on the counter's till. */
  foot?: ReactNode;
}

export function CategorySidebar({ entries, chosen, onChoose, search, waiter = false, foot }: CategorySidebarProps) {
  const pressed = "bg-accent font-semibold text-accent-fg";
  return (
    // The list scrolls; the foot stands under it, outside the Categories landmark, never scrolled away.
    <div className="flex w-side shrink-0 flex-col border-r border-line bg-chrome">
      <nav aria-label="Categories" className={cx("flex min-h-0 flex-1 flex-col gap-1 overflow-y-auto py-4 short:py-3", waiter ? "px-3" : "px-3 2xl:px-3.5")}>
        <div role="search" aria-label="Search the menu" className="mb-2">
          {search}
        </div>
        {entries.map((entry) => {
          const active = entry.view === chosen;
          return (
            <button
              key={String(entry.view)}
              type="button"
              aria-pressed={active}
              onClick={() => onChoose(entry.view)}
              className={cx(
                "flex min-h-tap w-full items-center gap-3 rounded px-3 text-left text-base 2xl:px-4",
                "outline-offset-2 outline-focus focus-visible:outline-2",
                active ? pressed : "text-fg hover:bg-raised-high",
              )}
            >
              <CategoryIcon name={entry.icon} className="shrink-0" />
              <span className="min-w-0 flex-1 truncate">{entry.label}</span>
              <span className={cx("text-sm tabular-nums", active ? "text-current" : "text-fg-muted")}>{entry.count}</span>
            </button>
          );
        })}
      </nav>
      {foot && <div className="mx-3 shrink-0 border-t border-line px-2 py-3 text-sm leading-normal text-fg-3 short:py-2">{foot}</div>}
    </div>
  );
}
