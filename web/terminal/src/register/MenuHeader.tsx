// The head of the menu (T04, ADR-430): what is showing and how many, the
// search, and the dietary filters, on one row so the tiles keep the height
// (TILL-3). Veg or not is the filter an Indian cafe uses, so it is one toggle,
// Veg only; the five (Veg, Non-veg, Egg, Vegan, Gluten free) wait behind the
// Diet button beside it, which says what is on and opens them under it. The
// search stands here at every width: the category list folds above the tiles
// below `xl`, and the search went with it from over the categories.

import { ChevronDownIcon, ListFilterIcon } from "lucide-react";
import type { ReactNode } from "react";
import { useDisclosure } from "../../../shared/shell/use-disclosure";
import { cx } from "../../../shared/ui/cx";
import { pillClass } from "../../../shared/ui/pill";
import { dietBeyondVeg, dietLabels, dietSummary, type DietFilter } from "./register-logic";

interface MenuHeaderProps {
  title: string;
  /** How many dishes the view, the search and the filters leave. */
  shown: number;
  /** The search field. */
  search: ReactNode;
  filter: DietFilter;
  onFilter: (next: DietFilter) => void;
}

export function MenuHeader({ title, shown, search, filter, onFilter }: MenuHeaderProps) {
  return (
    // One row from 1024 up; on a narrower menu (a tablet held upright) the controls wrap under the title, never off the edge.
    <div className="flex flex-wrap items-center gap-2">
      <h1 className="min-w-0 truncate font-title text-title">{title}</h1>
      <span className="mr-auto shrink-0 text-sm tabular-nums text-fg-3">{shown === 1 ? "1 item" : `${shown} items`}</span>
      {/* The row's spare room, up to a width in em: at Large it grows with its placeholder, which
          a 224px box cut, and it never pushes Diet to a second row; it gives way first (Task 22a). */}
      <div role="search" aria-label="Search the menu" className="min-w-36 max-w-[15em] flex-1 2xl:max-w-[17em]">
        {search}
      </div>
      <button
        type="button"
        aria-pressed={filter.veg}
        onClick={() => onFilter({ ...filter, veg: !filter.veg })}
        className={cx(pillClass(filter.veg, { size: "tap" }), "shrink-0 whitespace-nowrap px-4")}
      >
        Veg only
      </button>
      <DietMenu filter={filter} onFilter={onFilter} />
    </div>
  );
}

/** One button saying what is on, and the four filters under it. A tap elsewhere closes it. */
function DietMenu({ filter, onFilter }: { filter: DietFilter; onFilter: (next: DietFilter) => void }) {
  const { open, toggle, box, trigger, panel, panelId, leaves } = useDisclosure();
  return (
    <div ref={box} onBlur={leaves} className="relative shrink-0">
      <button
        ref={trigger}
        type="button"
        aria-expanded={open}
        aria-controls={panelId}
        onClick={toggle}
        // Another filter on, the button says so in ink, so a short menu never looks broken.
        className={cx(pillClass(dietBeyondVeg(filter), { size: "tap" }), "whitespace-nowrap px-4")}
      >
        <ListFilterIcon aria-hidden="true" size={18} />
        {dietSummary(filter)}
        <ChevronDownIcon aria-hidden="true" size={16} className={cx("shrink-0", open && "rotate-180")} />
      </button>
      {open && (
        <div ref={panel} id={panelId} className="absolute right-0 top-full z-20 mt-2 rounded border border-line bg-raised p-2 shadow-modal">
          <div role="group" aria-label="Dietary filters" className="flex w-52 flex-col gap-2">
            {(Object.keys(dietLabels) as (keyof DietFilter)[]).map((key) => (
              <button
                key={key}
                type="button"
                aria-pressed={filter[key]}
                onClick={() => onFilter({ ...filter, [key]: !filter[key] })}
                className={pillClass(filter[key], { size: "tap" })}
              >
                {dietLabels[key]}
              </button>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
