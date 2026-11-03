// Nothing to show yet: an icon, one line, and at most one action
// (docs/design/components.md). One line, because an empty screen during
// service is read in a glance; one action, because two is a decision.

import type { ReactNode } from "react";
import { Button, buttonClass } from "./Button";
import { cx } from "./cx";

export interface EmptyStateProps {
  icon: ReactNode;
  line: string;
  /** What to do about it: a button, or a link to another page (the back office, another bundle). */
  action?: { label: string; onClick: () => void } | { label: string; href: string };
  className?: string;
}

export function EmptyState({ icon, line, action, className }: EmptyStateProps) {
  return (
    <div className={cx("flex flex-col items-center gap-4 px-6 py-12 text-center", className)}>
      {/* The icon bare, in the quiet ink: no circle behind it (tokens.md, Decoration). */}
      <div aria-hidden="true" className="text-fg-muted">
        {icon}
      </div>
      <p className="max-w-md text-lg font-semibold">{line}</p>
      {action &&
        ("href" in action ? (
          // A plain link, drawn as the button: the page it leads to is another bundle.
          <a href={action.href} className={buttonClass("secondary")}>
            {action.label}
          </a>
        ) : (
          <Button onClick={action.onClick}>{action.label}</Button>
        ))}
    </div>
  );
}
