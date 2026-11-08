// Back, at the left of a guest screen's bar: the cart's, the bill's and the
// receipt's. An arrow on its own, so its name says where it goes.

import { cx } from "../../shared/ui/cx";
import { focusButton } from "../../shared/ui/focus";

interface BackButtonProps {
  /** Where it goes, for a screen reader: "Back to the menu". */
  label: string;
  onBack: () => void;
  /** Shut while what the screen holds is being sent: the cart's, while its order is placed (GST-26). */
  disabled?: boolean;
}

export function BackButton({ label, onBack, disabled = false }: BackButtonProps) {
  return (
    <button
      type="button"
      aria-label={label}
      onClick={onBack}
      disabled={disabled}
      className={cx("flex size-tap shrink-0 items-center justify-center rounded-button enabled:hover:bg-sunken disabled:opacity-40", focusButton)}
    >
      <svg
        aria-hidden="true"
        viewBox="0 0 24 24"
        className="size-5"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
      >
        <path d="M19 12H5M11 6l-6 6 6 6" />
      </svg>
    </button>
  );
}
