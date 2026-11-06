// The terminal is fetched in parts (TECH-25, ADR-408), and the parts hold
// only while no file imports, by a plain import, what is meant to be fetched
// apart. Nothing in the build says so when one does: the bundler quietly puts
// the screen back into the file every device parses. So this reads the
// imports themselves (shared/import-walk.ts).

import { describe, expect, it } from "vitest";
import { importWalk } from "../../shared/import-walk";

// Every source file of the terminal and the shared kit, as text, by its path from terminal/src.
const walk = importWalk(
  import.meta.glob(["./**/*.{ts,tsx}", "../../shared/**/*.{ts,tsx}", "!**/*.test.*"], { query: "?raw", import: "default", eager: true }) as Record<
    string,
    string
  >,
);
const { graph, fetchedApart, staticImports } = walk;

describe("the terminal in parts (TECH-25, ADR-408)", () => {
  it("boots without the till or the kitchen display: each device fetches its own", () => {
    const apart = fetchedApart("main.tsx");
    expect(apart).toEqual(expect.arrayContaining(["App.tsx", "kitchen/KitchenApp.tsx"]));
    const boot = graph("main.tsx");
    expect(apart.filter((file) => boot.has(file))).toEqual([]);
  });

  it("boots the till without the screens it fetches while idle", () => {
    const apart = fetchedApart("App.tsx");
    const routes = [
      "shell/PayPage.tsx",
      "shell/ShiftPages.tsx",
      "waiter/WaiterHome.tsx",
      "waiter/ShiftSummary.tsx",
      "waiter/TableDetail.tsx",
      "kitchen/CookBoard.tsx",
    ];
    expect(apart).toEqual(expect.arrayContaining(routes));
    const till = graph("App.tsx");
    expect(apart.filter((file) => till.has(file))).toEqual([]);
  });

  it("draws the kitchen display without any of the till's screens", () => {
    // The kitchen shares the till's rules (a ticket's title, a line's key,
    // a tender's failure), which are .ts; a component of the till's is not.
    const tillScreens = [...graph("kitchen/KitchenApp.tsx")].filter(
      (file) => file.endsWith(".tsx") && !file.startsWith("kitchen/") && !file.startsWith("../../shared/"),
    );
    expect(tillScreens).toEqual([]);
    expect(graph("kitchen/KitchenApp.tsx").has("App.tsx")).toBe(false);
  });

  it("misses no import: each is read, and each names a file", () => {
    // A statement the walk cannot read (a comment inside its braces, single
    // quotes) would be skipped, and the checks above would pass without it.
    expect(walk.unread()).toEqual([]);
    expect(walk.unnamed()).toEqual([]);
  });

  it("reads imports as the bundler does", () => {
    // The walk itself: a type import is not followed, a plain one is.
    expect(staticImports("kitchen/KitchenApp.tsx")).not.toContain("kitchen/BoardFoot.tsx");
    expect(staticImports("kitchen/KitchenApp.tsx")).toContain("kitchen/KitchenBoard.tsx");
    expect(graph("App.tsx").has("register/OrderScreen.tsx")).toBe(true);
  });
});
