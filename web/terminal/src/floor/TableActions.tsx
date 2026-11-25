// The order's More actions on the table's panel (T12, Phase 19 Task 11b): what
// the foot's buttons leave out. The order's history, its guests counted again
// (ADR-644), parting joined tables (ADR-088), and letting go guests who
// ordered nothing. Move, Join and Fire are
// buttons of their own in the foot. It sits beside the table's name and opens
// downward.

import { ClockIcon, EllipsisIcon, LogOutIcon, UnlinkIcon, UsersIcon } from "lucide-react";
import { cx } from "../../../shared/ui/cx";
import { ActionItem } from "../register/MoreActions";
import { useDisclosure } from "../../../shared/shell/use-disclosure";
import { focusButton } from "../../../shared/ui/focus";

interface TableActionsProps {
  /** The party is over more than one table. */
  joined: boolean;
  /** Seated and nothing ordered: the guests can simply leave. */
  canRelease: boolean;
  /** The order still takes a count of its guests: not saved, invoiced or closed. */
  canCount: boolean;
  disabled: boolean;
  onPart: () => void;
  onHistory: () => void;
  onGuests: () => void;
  onRelease: () => void;
}

export function TableActions({ joined, canRelease, canCount, disabled, onPart, onHistory, onGuests, onRelease }: TableActionsProps) {
  const { open, toggle, box, trigger, panel, panelId, pick, leaves } = useDisclosure();
  return (
    <div ref={box} onBlur={leaves} className="relative shrink-0">
      <button
        ref={trigger}
        type="button"
        disabled={disabled}
        aria-expanded={open}
        aria-controls={panelId}
        aria-label="More actions"
        onClick={toggle}
        className={cx(
          "flex size-tap items-center justify-center rounded-button border border-line bg-raised hover:bg-raised-high disabled:opacity-40",
          focusButton,
          open && "bg-raised-high",
        )}
      >
        <EllipsisIcon aria-hidden="true" size={20} />
      </button>
      {open && (
        <div
          ref={panel}
          id={panelId}
          role="group"
          aria-label="More actions"
          className="absolute right-0 top-full z-20 mt-2 w-64 rounded-card border border-line bg-raised p-2 shadow-modal"
        >
          <ActionItem icon={ClockIcon} label="Order history" onClick={pick(onHistory)} />
          {/* Not "Guests" alone: "Guests left", two rows down, lets the party go. */}
          {canCount && <ActionItem icon={UsersIcon} label="Change guests" onClick={pick(onGuests)} />}
          {joined && <ActionItem icon={UnlinkIcon} label="Part tables" onClick={pick(onPart)} />}
          {canRelease && <ActionItem icon={LogOutIcon} label="Guests left" onClick={pick(onRelease)} />}
        </div>
      )}
    </div>
  );
}
