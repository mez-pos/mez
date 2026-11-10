// A quantity typed on a keyboard, waiting for its dish (Phase 19 Task 8,
// ADR-436): "3 ×  Tap a dish", in ink at the foot of the menu, over the
// tiles, so the grid never moves. Escape or its × drops it.
import { CloseIcon } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";

interface TypedQtyProps {
  qty: number | null;
  onClear: () => void;
}

export function TypedQty({ qty, onClear }: TypedQtyProps) {
  return (
    // Always in the page, so a screen reader hears the quantity as it is typed.
    <div role="status" className="pointer-events-none absolute inset-x-0 bottom-4 flex justify-center">
      {qty !== null && (
        <span className="pointer-events-auto flex items-center gap-3 rounded-pill bg-accent py-1 pl-5 pr-1 text-accent-fg shadow-modal">
          <span className="text-xl font-semibold tabular-nums">{qty} ×</span>
          <span className="text-base">Tap a dish</span>
          <button
            type="button"
            aria-label="Drop the quantity"
            onClick={onClear}
            className={cx("flex size-tap items-center justify-center rounded-round hover:bg-accent-hover", focusButton)}
          >
            <CloseIcon />
          </button>
        </span>
      )}
    </div>
  );
}
