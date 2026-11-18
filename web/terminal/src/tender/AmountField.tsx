// A field for an amount of money (D07): drawn as the design's input, and keyed
// as it is said, whole rupees and the point for paise (numpad-keys.ts,
// ADR-568), from a keyboard while it has focus or from the keypad while it is
// the active field, so an amount is never a string to parse. On a PC it takes
// the keyboard as the screen opens, and Enter completes (ET-9).

import { useEffect, useId, useRef } from "react";
import type { Money as Amount } from "../../../shared/api-types";
import { Money } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { keyFromKeyboard, type NumKey } from "../../../shared/ui/numpad-keys";

interface AmountFieldProps {
  label: string;
  amount: Amount;
  /** How many minor digits were keyed after the point, to show "₹12." as keyed. */
  typed?: number | null;
  /** The field the keypad types into. */
  active: boolean;
  /**
   * Takes the keyboard each time this moves on from what it was, and as it
   * appears unless it is 0: a PC's pay screen, after a tab, a quick amount
   * or a tip is tapped, so a key or Enter lands here (ET-9).
   */
  keyboardTurn?: number;
  /** Enter, from a keyboard: complete what the screen completes. */
  onEnter?: (() => void) | undefined;
  /** Shown instead of a zero amount: "Enter amount". */
  placeholder?: string | undefined;
  /** A share by card is its whole amount: nothing to key. */
  disabled?: boolean;
  onActivate: () => void;
  onKey: (key: NumKey) => void;
}

export function AmountField(props: AmountFieldProps) {
  const { label, amount, typed = null, active, keyboardTurn = 0, onEnter, placeholder, disabled = false, onActivate, onKey } = props;
  const empty = amount.minor === 0 && typed === null && placeholder !== undefined;
  const labelId = useId();
  const valueId = useId();
  const field = useRef<HTMLButtonElement>(null);
  useEffect(() => {
    if (keyboardTurn > 0 && !disabled) field.current?.focus({ preventScroll: true });
    // eslint-disable-next-line react-hooks/exhaustive-deps -- as it appears, and each time it is asked again
  }, [keyboardTurn]);
  return (
    <div className="flex flex-col gap-2">
      <span id={labelId} className="text-base font-semibold text-fg">
        {label}
      </span>
      <button
        type="button"
        // Named by its label and then what is in it, so the amount is read too.
        id={valueId}
        ref={field}
        aria-labelledby={`${labelId} ${valueId}`}
        disabled={disabled}
        onClick={onActivate}
        onFocus={onActivate}
        onKeyDown={(e) => {
          // Ctrl+0 and the like are the browser's, not digits for the till.
          if (e.ctrlKey || e.metaKey || e.altKey) return;
          // Enter completes, never re-presses the field (ET-9).
          if (e.key === "Enter" && onEnter) {
            e.preventDefault();
            onEnter();
            return;
          }
          const key = keyFromKeyboard(e.key);
          if (!key) return;
          e.preventDefault();
          onKey(key);
        }}
        className={cx(
          "flex min-h-charge w-full items-center rounded border bg-raised px-4 text-left outline-offset-0 disabled:opacity-60",
          // The field the keypad types into keeps the focus's ring while it is, and a field's edge either way (TECH-33).
          active && !disabled ? "border-line-field outline-2 outline-offset-2 outline-focus" : "border-line-field",
        )}
      >
        {empty ? <span className="text-base text-fg-muted">{placeholder}</span> : <Money amount={amount} typed={typed} className="text-xl font-bold" />}
      </button>
    </div>
  );
}
