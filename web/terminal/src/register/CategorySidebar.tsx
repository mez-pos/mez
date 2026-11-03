// The categories (T04, ADR-430): All items, Popular when the menu marks
// anything popular, then each category, its name and how many dishes it
// holds, the chosen one in ink as the navigation's is. No icon: one guessed
// from the name told nobody anything.
//
// From `xl` (1280) they are a list down the left, `w-side` wide, with the
// shift's start, the venue and the version at its foot (ADR-429). They stack
// there and never scroll sideways. Below `xl` the list folds into one row of
// buttons above the tiles (CategoryStrip), which scrolls sideways when it
// overflows: beside a 184px list, a 1024 screen has room for two columns of
// tiles, and above them, three (tokens.md, "Layout", ADR-426).

import { useEffect, useRef, type ReactNode } from "react";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { pillClass } from "../../../shared/ui/pill";
import type { MenuView, SidebarEntry } from "./register-logic";

interface CategoriesProps {
  entries: readonly SidebarEntry[];
  /** Null while a search shows results from every category. */
  chosen: MenuView | null;
  onChoose: (view: MenuView) => void;
}

interface CategorySidebarProps extends CategoriesProps {
  /** The waiter's list (T02): a little narrower at the sides. */
  waiter?: boolean;
  /** Under the list: the shift, the venue and the version, on the counter's till. */
  foot?: ReactNode;
}

const pressed = "bg-accent font-semibold text-accent-fg";

/** From `xl`: the list down the left. */
export function CategorySidebar({ entries, chosen, onChoose, waiter = false, foot }: CategorySidebarProps) {
  return (
    // The list scrolls; the foot stands under it, outside the Categories landmark, never scrolled away.
    <div className="hidden w-side shrink-0 flex-col border-r border-line bg-chrome xl:flex">
      <nav aria-label="Categories" className={cx("flex min-h-0 flex-1 flex-col gap-1 overflow-y-auto py-3", waiter ? "px-2" : "px-2 2xl:px-3")}>
        {entries.map((entry) => {
          const active = entry.view === chosen;
          return (
            <button
              key={String(entry.view)}
              type="button"
              aria-pressed={active}
              onClick={() => onChoose(entry.view)}
              className={cx(
                "flex min-h-tap w-full items-center justify-between gap-3 rounded-button px-3 text-left text-base",
                focusButton,
                active ? pressed : "text-fg hover:bg-raised-high",
              )}
            >
              <span className="min-w-0 truncate">{entry.label}</span>
              <span className={cx("text-sm tabular-nums", active ? "text-current" : "text-fg-3")}>{entry.count}</span>
            </button>
          );
        })}
      </nav>
      {foot && <div className="mx-3 shrink-0 border-t border-line px-2 py-3 text-sm leading-normal text-fg-3 short:py-2">{foot}</div>}
    </div>
  );
}

/** Below `xl`: one row of buttons above the tiles, scrolling sideways when it overflows. */
export function CategoryStrip({ entries, chosen, onChoose }: CategoriesProps) {
  const current = useRef<HTMLButtonElement>(null);
  // A category chosen past the edge comes into view, so the ink one is always seen.
  useEffect(() => {
    current.current?.scrollIntoView?.({ block: "nearest", inline: "nearest" });
  }, [chosen]);
  return (
    // Its padding is inside its own scroll, so a focus ring (2px, 2px off the edge) is never clipped.
    <nav aria-label="Categories" className="flex shrink-0 gap-2 overflow-x-auto px-4 py-1 scrollbar-thin xl:hidden">
      {entries.map((entry) => {
        const active = entry.view === chosen;
        return (
          <button
            key={String(entry.view)}
            ref={active ? current : undefined}
            type="button"
            aria-pressed={active}
            onClick={() => onChoose(entry.view)}
            className={cx(pillClass(active, { size: "tap" }), "shrink-0 whitespace-nowrap px-4")}
          >
            {entry.label}
            <span className={cx("text-sm tabular-nums", active ? "text-current" : "text-fg-3")}>{entry.count}</span>
          </button>
        );
      })}
    </nav>
  );
}
