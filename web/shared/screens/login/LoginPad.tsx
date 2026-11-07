// The PIN and the keypad of the sign-in screen (T02): whose PIN it is, their
// initials over their name, the dots, the kit's keypad at its sign-in size,
// and Login in ink as the twelfth key where a Clear would be (TECH-23,
// ADR-406: one keypad). Not T02's sign-in on the fourth digit: a PIN is 4 to
// 8 digits (ADR-056), so Login is pressed. Keys report
// themselves; the screen owns what is typed and what Login does. Keys are
// 76px on a tall screen and shrink with its height, never below the 48px a
// thumb needs (ADR-014).
//
// The 900px trims stop at 821px: an arbitrary media variant is emitted after
// `short:`, and would otherwise win over it on a 768 screen.

import { ArrowRightIcon } from "lucide-react";
import { initials } from "../../auth/format";
import { cx } from "../../ui/cx";
import { focusButton } from "../../ui/focus";
import { NumPad } from "../../ui/NumPad";
import type { NumKey } from "../../ui/numpad-keys";
import { stroke } from "../../ui/stroke";
import { minPin } from "../PinDots";

interface LoginPadProps {
  /** Whose PIN this is, shown beside the dots: paging away from their tile must not lose it. */
  name: string | null;
  /** How many digits are typed. */
  length: number;
  disabled: boolean;
  /** Login is on offer: someone is chosen and a PIN long enough is typed. */
  canSubmit: boolean;
  busy: boolean;
  onKey: (key: NumKey) => void;
  onSubmit: () => void;
}

export function LoginPad({ name, length, disabled, canSubmit, busy, onKey, onSubmit }: LoginPadProps) {
  const slots = Math.max(minPin, length);
  return (
    <div className="w-full">
      <div className="flex flex-col items-center text-center">
        {/* The same mark as the chosen card's; a sunken round before anyone is chosen, so nothing moves. */}
        <span
          aria-hidden="true"
          className={cx(
            "flex size-14 items-center justify-center rounded-round text-xl font-semibold short:size-11",
            name ? "bg-accent text-accent-fg" : "bg-sunken text-fg-3",
          )}
        >
          {name ? initials(name) : ""}
        </span>
        <p className="mt-3 max-w-full truncate text-xl font-title short:mt-2">{name ?? "Choose your profile"}</p>
        <p className="text-sm text-fg-3">{name ? "Enter your PIN" : "Then enter your PIN here"}</p>
        <span role="img" aria-label={`${length} of ${slots} digits entered`} className="mt-4 flex h-4 items-center gap-4 short:mt-3">
          {Array.from({ length: slots }, (_, i) => (
            <span key={i} className={cx("size-3.5 rounded-round", i < length ? "bg-accent" : "border-2 border-fg-3")} />
          ))}
        </span>
      </div>
      <NumPad
        layout="pin"
        size="signin"
        label="PIN"
        disabled={disabled}
        onKey={onKey}
        className="mt-5 [@media(max-height:900px)]:mt-3"
        action={
          <button
            type="button"
            disabled={!canSubmit}
            onClick={onSubmit}
            className={cx(
              "flex h-[clamp(3rem,7vh,4.75rem)] items-center justify-center gap-2.5 rounded-button bg-accent text-lg font-semibold text-accent-fg",
              focusButton,
              "transition-colors hover:bg-accent-hover disabled:opacity-40 disabled:hover:bg-accent",
            )}
          >
            {busy ? "Signing in" : "Login"}
            {!busy && <ArrowRightIcon aria-hidden="true" size={20} strokeWidth={stroke.bold} />}
          </button>
        }
      />
    </div>
  );
}
