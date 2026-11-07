// The top navigation, as data (T04, Phase 19 Task 3): Till, Tables and Bills
// for everyone who works the floor, and Menu and Reports for those who may
// open them. Menu and Reports are the back office's screens: they are links out to
// it, shown only to a person whose role can do something there, so a pill never
// leads to a screen that would refuse them (ADR-148).

import type { Permission } from "../../../shared/api-types";
import { route } from "./routes";

export type NavId = "orders" | "tables" | "bills" | "menu" | "reports";

export interface NavItem {
  id: NavId;
  label: string;
  href: string;
  /** A page of the back office, which is another app: a link, not a route. */
  external: boolean;
}

/** The back office's own pages that the pills open, and its home, where a screen too narrow for the till sends you. */
export const backOffice = { home: "/backoffice/", menu: "/backoffice/menu", reports: "/backoffice/sales", floor: "/backoffice/floor" } as const;

export function navItems(permissions: readonly Permission[]): NavItem[] {
  const items: NavItem[] = [
    // The order screen is the Till: "Orders" also named the open orders and today's list (TILL-9).
    { id: "orders", label: "Till", href: route.order, external: false },
    { id: "tables", label: "Tables", href: route.tables, external: false },
    // The day's bills and orders, paid and open: what Tables' "Today's orders" opened.
    { id: "bills", label: "Bills", href: route.orders, external: false },
  ];
  if (permissions.includes("menu.edit")) items.push({ id: "menu", label: "Menu", href: backOffice.menu, external: true });
  if (permissions.includes("reports.view")) items.push({ id: "reports", label: "Reports", href: backOffice.reports, external: true });
  return items;
}

/** The segment to show pressed for a path: Till covers the order screen and paying, Bills the day's orders. */
export function activeNav(path: string): NavId | null {
  if (path === route.order || path.startsWith("/pay/")) return "orders";
  if (path === route.orders || path.startsWith(`${route.orders}/`)) return "bills";
  if (path === route.tables) return "tables";
  return null;
}

/**
 * The waiter's navigation (T01): Home, Orders, Menu, and More. More is a menu,
 * not a place: it holds what the app has and T01 does not draw (rebuild.md,
 * rule 4), which today is the floor plan and the print queue.
 */
export type WaiterNavId = "home" | "orders" | "menu" | "more";

export interface WaiterNavItem {
  id: Exclude<WaiterNavId, "more">;
  label: string;
  href: string;
}

export const waiterNav: readonly WaiterNavItem[] = [
  { id: "home", label: "Home", href: route.waiter },
  { id: "orders", label: "Orders", href: route.orders },
  { id: "menu", label: "Menu", href: route.order },
];

/** The waiter's tile to show pressed: Menu covers taking an order and paying it, More the floor plan and the shift summary. */
export function activeWaiterNav(path: string): WaiterNavId | null {
  if (path === route.waiter) return "home";
  if (path === route.orders || path.startsWith(`${route.orders}/`)) return "orders";
  if (path === route.order || path.startsWith("/pay/")) return "menu";
  if (path === route.tables || path === route.waiterShift) return "more";
  return null;
}
