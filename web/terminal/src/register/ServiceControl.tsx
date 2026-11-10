// How the order is served (D03): Dine-in, Takeaway, Delivery. It is chosen
// before the order opens; once it has, it is written on the opening event and
// moves only by seating (ADR-146), so the others are shown dimmed and cannot be
// tapped, and the one it is stays plain. In the rail the reason is written
// under them (TILL-10): a dimmed button with only a hover title says nothing on
// a touch screen.

import { BikeIcon, ShoppingBagIcon, UtensilsIcon, type LucideIcon } from "lucide-react";
import { useId } from "react";
import type { ServiceType } from "../../../shared/api-types";
import { cx } from "../../../shared/ui/cx";
import { serviceLabels } from "./rail-logic";
import { focusButton } from "../../../shared/ui/focus";

const options: readonly { value: ServiceType; icon: LucideIcon }[] = [
  { value: "dine_in", icon: UtensilsIcon },
  { value: "takeaway", icon: ShoppingBagIcon },
  { value: "delivery", icon: BikeIcon },
];

/** Why the other two are shut once the order is open. */
const serviceLockReason = "Set when the order started.";

interface ServiceControlProps {
  value: ServiceType;
  locked: boolean;
  onChange: (next: ServiceType) => void;
}

export function ServiceControl({ value, locked, onChange }: ServiceControlProps) {
  const reasonId = useId();
  const group = (
    <div role="group" aria-label="How it is served" className="flex rounded-pill bg-sunken p-1">
      {options.map(({ value: option, icon: Icon }) => {
        const on = option === value;
        const shut = locked && !on;
        return (
          <button
            key={option}
            type="button"
            aria-pressed={on}
            disabled={shut}
            title={shut ? serviceLockReason : undefined}
            aria-describedby={shut ? reasonId : undefined}
            onClick={() => onChange(option)}
            className={cx(
              cx("flex min-h-tap flex-1 items-center justify-center gap-1.5 whitespace-nowrap rounded-pill px-1.5 text-base 2xl:px-2", focusButton),
              on ? "bg-accent font-semibold text-accent-fg" : "text-fg-2 hover:bg-raised-high disabled:opacity-40 disabled:hover:bg-transparent",
            )}
          >
            {/* In the rail the icon gives way to the word below 1536 wide: three words fit a narrow rail, three words and icons do not. */}
            <Icon aria-hidden="true" size={16} className="hidden 2xl:block" />
            {serviceLabels[option]}
          </button>
        );
      })}
    </div>
  );
  if (!locked) return group;
  return (
    <div>
      {group}
      <p id={reasonId} className="mt-2 px-2 text-sm text-fg-muted">
        {serviceLockReason}
      </p>
    </div>
  );
}
