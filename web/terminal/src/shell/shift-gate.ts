// Where the terminal must be, given the shift (ADR-094, ADR-148). With no shift
// open nothing can be rung up, so a screen that would ring up or take money
// waits at /shift, where the float is counted in; Bills and Tables are read
// (ET-4, ADR-572), what they would change refused by the server in the till's
// words. A shift whose drawer has been counted is being closed, and the close
// is the only way on. Otherwise the screen asked for stands, and /shift, with
// nothing to open, goes on to the person's own first screen (ET-3).

import type { ShiftResponse } from "../../../shared/api-types";
import { route } from "./routes";

export type ShiftGate = { kind: "wait" } | { kind: "go"; to: string } | { kind: "stay" };

/**
 * What can be read with the till closed: yesterday's invoice looked up in
 * Bills, the table left open overnight on the floor. Paths, as wouter gives
 * them, without the query.
 */
function readsClosed(path: string): boolean {
  return path === route.orders || path.startsWith(`${route.orders}/`) || path === route.tables;
}

/**
 * shift is the open shift, null when the till is closed, undefined until the
 * server has said. home is the person's own first screen (landingFor).
 */
export function shiftGate(shift: ShiftResponse | null | undefined, path: string, home: string): ShiftGate {
  if (shift === undefined) return { kind: "wait" };
  if (shift === null) {
    // A Z-report just issued is read at /shift/z/:n, with the till closed.
    if (path === route.shift || path.startsWith("/shift/z/") || readsClosed(path)) return { kind: "stay" };
    return { kind: "go", to: route.shift };
  }
  if (shift.counted) return path === route.shiftClose ? { kind: "stay" } : { kind: "go", to: route.shiftClose };
  if (path === route.shift) return { kind: "go", to: home };
  return { kind: "stay" };
}
