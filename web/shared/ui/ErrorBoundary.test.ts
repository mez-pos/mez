import { describe, expect, it } from "vitest";
import { ErrorBoundary } from "./ErrorBoundary";

// What the boundary keeps from what it caught (ADR-402, ADR-486): a screen
// whose code never arrived is told apart from one that failed as it drew.
describe("ErrorBoundary", () => {
  it("knows a screen whose code could not be fetched", () => {
    const error = new TypeError("Failed to fetch dynamically imported module: http://venue.local:7777/backoffice/assets/StockScreen-B1x.js");
    expect(ErrorBoundary.getDerivedStateFromError(error)).toEqual({ failed: true, unfetched: true });
  });

  it("knows a screen that failed as it drew", () => {
    expect(ErrorBoundary.getDerivedStateFromError(new TypeError("Cannot read properties of undefined (reading 'qty')"))).toEqual({
      failed: true,
      unfetched: false,
    });
  });
});
