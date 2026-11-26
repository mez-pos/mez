// Who is signed in, and what they may do about it. The avatar and name are the
// button; the choices open under it, as a disclosure (use-disclosure.ts). The
// terminal gives it Lock, Cash in or out, Close the day, Print queue (flow
// map) and the device's Text size and night (Phase 19 Task 22a), and to one
// who cannot close the day a word on who can (ET-22); the back office gives it
// Sign out (D12). In a bar that has given way (bar-fit.ts, Task 22b1) the
// button is the initials alone, and the panel names who it is.

import { ChevronDownIcon, type LucideIcon } from "lucide-react";
import { initials, roleText } from "../auth/format";
import { cx } from "../ui/cx";
import { folded } from "./bar-fit";
import { useDisclosure } from "./use-disclosure";
import { focusButton } from "../ui/focus";

export interface ProfileAction {
  icon: LucideIcon;
  label: string;
  onClick: () => void;
}

interface ProfileMenuProps {
  name: string;
  role: string;
  /** The choices, in the order they are listed. */
  actions: readonly ProfileAction[];
  /** A word at the panel's foot, under the choices: the till's on who closes the day (ET-22). */
  note?: string | null;
  /**
   * Under 640px the button is the initials alone, and the name and role
   * are in the panel it opens: for a bar that is also shown on a phone.
   */
  compact?: boolean;
}

export function ProfileMenu({ name, role, actions, note = null, compact = false }: ProfileMenuProps) {
  const { open, toggle, box, trigger, panel, panelId, pick, leaves } = useDisclosure();

  return (
    <div ref={box} onBlur={leaves} className="relative">
      <button
        ref={trigger}
        type="button"
        aria-expanded={open}
        aria-controls={panelId}
        onClick={toggle}
        aria-label={compact ? `${name}, ${roleText(role)}` : undefined}
        className={cx(
          cx("flex min-h-tap shrink-0 items-center gap-2.5 rounded-button border border-line pl-1 hover:bg-raised-high", focusButton),
          compact ? "pr-1 sm:pr-3" : "pr-3 fit-profile:pr-1",
        )}
      >
        <span aria-hidden="true" className="flex size-9 items-center justify-center rounded-round bg-accent text-sm font-bold text-accent-fg">
          {initials(name) || "?"}
        </span>
        {/* In a bar that has given way (bar-fit.ts) the name is heard, not seen: the initials are its face. */}
        <span className={cx("text-left leading-tight fit-profile:sr-only", compact && "hidden sm:block")}>
          <span className="block text-base font-bold">{name}</span>
          <span className="block text-sm text-fg-muted">{roleText(role)}</span>
        </span>
        <ChevronDownIcon
          aria-hidden="true"
          size={16}
          className={cx("text-fg-muted transition-transform", folded.profile, open && "rotate-180", compact && "hidden sm:block")}
        />
      </button>
      {open && (
        <div
          ref={panel}
          id={panelId}
          role="group"
          aria-label="Your account"
          className="absolute right-0 top-full z-20 mt-2 w-64 rounded-card border border-line bg-raised p-2 shadow-card"
        >
          {/* Who it is, where the button shows the initials alone: under 640px, or in a bar that has given way. */}
          <p className={cx("border-b border-line px-4 pb-2 pt-1 leading-tight", compact ? "sm:hidden" : "hidden fit-profile:block")}>
            <span className="block text-base font-bold">{name}</span>
            <span className="block text-sm text-fg-muted">{roleText(role)}</span>
          </p>
          {actions.map((a) => (
            <Item key={a.label} icon={a.icon} label={a.label} onClick={pick(a.onClick)} />
          ))}
          {/* The bar does not wrap its words; a sentence here does. */}
          {note && <p className="mt-1 whitespace-normal border-t border-line px-4 pb-1 pt-2 text-sm text-fg-muted">{note}</p>}
        </div>
      )}
    </div>
  );
}

function Item({ icon: Icon, label, onClick }: { icon: LucideIcon; label: string; onClick: () => void }) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={cx("flex min-h-tap w-full items-center gap-3 rounded px-4 text-left text-base hover:bg-raised-high", focusButton)}
    >
      <Icon aria-hidden="true" size={18} />
      {label}
    </button>
  );
}
