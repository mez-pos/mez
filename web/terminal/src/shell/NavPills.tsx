// The top navigation as a segmented control (T04): Till, Tables, Bills and,
// for those who may open them, Menu and Reports. Each segment is 48px, the
// floor for anything tapped during service (ADR-014), at the button's 10px
// corners; the one you are on is filled in ink, as the screen's chosen thing
// is (tokens.md). Below xl the icons give way and the words stay; so they do
// in a bar with no room, whose segments close up too (bar-fit.ts).

import { ArmchairIcon, ChartColumnIcon, LayoutGridIcon, ReceiptTextIcon, UtensilsIcon, type LucideIcon } from "lucide-react";
import { Link } from "wouter";
import { folded } from "../../../shared/shell/bar-fit";
import { cx } from "../../../shared/ui/cx";
import type { NavId, NavItem } from "./nav-logic";
import { focusButton } from "../../../shared/ui/focus";

const icons: Record<NavId, LucideIcon> = {
  orders: LayoutGridIcon,
  tables: ArmchairIcon,
  bills: ReceiptTextIcon,
  menu: UtensilsIcon,
  reports: ChartColumnIcon,
};

interface NavPillsProps {
  items: readonly NavItem[];
  active: NavId | null;
  /**
   * Asked before an external link is followed: the back office is another
   * bundle, and a page load drops whatever the till holds in memory. False
   * keeps the person here.
   */
  mayLeave?: () => boolean;
}

export function NavPills({ items, active, mayLeave }: NavPillsProps) {
  return (
    <nav aria-label="Main" className="flex gap-1">
      {items.map((item) => {
        const Icon = icons[item.id];
        const pressed = item.id === active;
        const shape = cx(
          cx("inline-flex min-h-tap items-center gap-2 rounded-button px-4 text-base xl:px-5", focusButton),
          folded.room,
          pressed ? "bg-accent font-semibold text-accent-fg" : "font-medium text-fg-2 hover:bg-sunken hover:text-fg",
        );
        const body = (
          <>
            <Icon aria-hidden="true" size={20} className={cx("shrink-0 max-xl:hidden", folded.icons)} />
            {item.label}
          </>
        );
        return item.external ? (
          <a
            key={item.id}
            href={item.href}
            className={shape}
            onClick={(event) => {
              if (mayLeave && !mayLeave()) event.preventDefault();
            }}
          >
            {body}
          </a>
        ) : (
          <Link key={item.id} href={item.href} aria-current={pressed ? "page" : undefined} className={shape}>
            {body}
          </Link>
        );
      })}
    </nav>
  );
}
