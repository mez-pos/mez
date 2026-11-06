// The back office is fetched in parts (Phase 19 Task 18c4c, ADR-486;
// TECH-29), as the till is (ADR-408), and the parts hold only while no file
// imports, by a plain import, a screen that is meant to be fetched apart.
// The bundler would quietly put it back into the file every visit parses,
// so this reads the imports themselves (shared/import-walk.ts).

import { describe, expect, it } from "vitest";
import { importWalk } from "../../shared/import-walk";

// Every source file of the back office and the shared kit, as text, by its path from backoffice/src.
const walk = importWalk(
  import.meta.glob(["./**/*.{ts,tsx}", "../../shared/**/*.{ts,tsx}", "!**/*.test.*"], { query: "?raw", import: "default", eager: true }) as Record<
    string,
    string
  >,
);
const { graph, fetchedApart } = walk;

// Every screen but the dashboard: fetched when first opened, and once the first screen is up.
const apart = [
  "menu/MenuScreen.tsx",
  "audit/AuditScreen.tsx",
  "sales/SalesScreen.tsx",
  "sales/ItemsScreen.tsx",
  "sales/StaffScreen.tsx",
  "people/PeopleScreen.tsx",
  "stock/StockScreen.tsx",
  "settings/SettingsScreen.tsx",
  "devices/DevicesScreen.tsx",
  "printers/PrintersScreen.tsx",
  "reports/ZReportsScreen.tsx",
  "reports/ReportRoute.tsx",
  "tips/TipsScreen.tsx",
  "floor/FloorScreen.tsx",
];
// And what they bring with them, which the boot must not reach by another way.
const screens = [...apart, "reports/ExportsPanel.tsx", "../../shared/zreport/ZReportScreen.tsx"];

describe("the back office in parts (TECH-29, ADR-486)", () => {
  it("fetches every screen but the dashboard apart", () => {
    expect(fetchedApart("App.tsx")).toEqual(expect.arrayContaining(apart));
  });

  it("boots without them: no plain import brings one back", () => {
    const boot = graph("main.tsx");
    expect(screens.filter((file) => boot.has(file))).toEqual([]);
  });

  it("boots with the dashboard, the screen most visits open on, and the way in", () => {
    const boot = graph("main.tsx");
    expect(
      ["dashboard/Dashboard.tsx", "shell/BackOfficeShell.tsx", "../../shared/screens/PairScreen.tsx", "../../shared/screens/LockScreen.tsx"].filter(
        (f) => !boot.has(f),
      ),
    ).toEqual([]);
  });

  it("misses no import: each is read, and each names a file", () => {
    expect(walk.unread()).toEqual([]);
    expect(walk.unnamed()).toEqual([]);
  });
});
