// How this display draws its board (ADR-743): the tickets' layout, and the size
// of the dishes' names. Set once for the wall it hangs on and seldom after, so
// both are a tap away in the foot, with what else the display is set to, and
// not in the head, where at 1024 the two took All day's dishes off the row
// (ADR-443). The board behind changes as each is tapped, to be judged by eye.

import { CheckIcon } from "lucide-react";
import { useState, type CSSProperties } from "react";
import { browserStorage } from "../../../shared/auth/storage";
import { Sheet } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";
import { radioGroup } from "../../../shared/ui/radio-group";
import { stroke } from "../../../shared/ui/stroke";
import { boardLayouts, dishSizes, dishText, readDishSize, writeDishSize, type BoardLayout } from "./board-prefs";

const layoutSaid: Record<BoardLayout, string> = {
  Paged: "A page at a time, the pass beside it",
  Lanes: "New, Preparing and Ready side by side",
  Cards: "Every ticket on one page that scrolls",
};

interface DisplaySheetProps {
  open: boolean;
  onClose: () => void;
  /** The station board's layout; the expo's has one, and does not ask. */
  layout?: { chosen: BoardLayout; onChoose: (layout: BoardLayout) => void };
  size: number;
  onSize: (size: number) => void;
}

export function DisplaySheet({ open, onClose, layout, size, onSize }: DisplaySheetProps) {
  return (
    <Sheet open={open} onClose={onClose} title="Display">
      <div className="grid gap-6">
        {layout && (
          <div role="radiogroup" {...radioGroup} aria-label="Ticket layout" className="grid gap-2">
            <p className="text-lg font-semibold">Ticket layout</p>
            {boardLayouts.map((l) => (
              <button
                key={l}
                type="button"
                role="radio"
                aria-checked={layout.chosen === l}
                onClick={() => layout.onChoose(l)}
                className={cx(choice(layout.chosen === l), "flex items-center gap-3 px-4 py-2 text-left")}
              >
                <span className="min-w-0 flex-1">
                  <span className="block text-lg font-semibold">{l}</span>
                  <span className="block text-base text-fg-2">{layoutSaid[l]}</span>
                </span>
                <Chosen on={layout.chosen === l} />
              </button>
            ))}
          </div>
        )}
        <div role="radiogroup" {...radioGroup} aria-label="Dish text size" className="grid grid-cols-3 gap-2">
          <p className="col-span-full text-lg font-semibold">Dish text size</p>
          {dishSizes.map((n) => (
            <button
              key={n}
              type="button"
              role="radio"
              aria-checked={size === n}
              onClick={() => onSize(n)}
              className={cx(choice(size === n), "flex items-center justify-between gap-1 px-3 text-lg font-semibold tabular-nums")}
            >
              {n}%
              <Chosen on={size === n} />
            </button>
          ))}
        </div>
      </div>
    </Sheet>
  );
}

const choice = (on: boolean) =>
  cx("min-h-tap rounded border", focusButton, on ? "border-accent bg-selected" : "border-line-strong bg-raised hover:bg-raised-high");

/** A tick on the chosen one, its room kept on the rest: a border's colour alone is lost across a dim kitchen. */
function Chosen({ on }: { on: boolean }) {
  return <CheckIcon aria-hidden="true" size={22} strokeWidth={stroke.bold} className={cx("shrink-0", !on && "invisible")} />;
}

interface DishSize {
  size: number;
  /** Keeps it on this device. */
  setSize: (size: number) => void;
  /** For the board's `main`: every dish's name in it takes the size. */
  style: CSSProperties | undefined;
}

/** This display's dish size. */
export function useDishSize(): DishSize {
  const [size, setSize] = useState(() => readDishSize(browserStorage("local")));
  const text = dishText(size);
  return {
    size,
    setSize: (next) => {
      setSize(next);
      writeDishSize(browserStorage("local"), next);
    },
    style: text === null ? undefined : ({ "--text-kitchen": text } as CSSProperties),
  };
}
