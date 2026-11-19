import { describe, expect, it } from "vitest";
import type { ShiftResponse } from "../../../shared/api-types";
import { shiftGate } from "./shift-gate";

const shift = (extra: Partial<ShiftResponse> = {}): ShiftResponse => ({
  id: 4,
  public_id: "shf_ABCD1234",
  status: "open",
  trading_day: "2026-10-04",
  opened_by: 1,
  opened_at: "2026-10-04T04:00:00Z",
  float: { minor: 200000, currency: "INR" },
  events: [],
  counted: false,
  ...extra,
});

describe("shiftGate", () => {
  it("waits until the server has said whether a shift is open", () => {
    expect(shiftGate(undefined, "/pos", "/pos")).toEqual({ kind: "wait" });
  });

  describe("with the till closed", () => {
    it("sends what would ring up or pay to /shift, where the float is counted in", () => {
      for (const path of ["/pos", "/pay/ord_ABC", "/shift/close", "/waiter", "/waiter/table/4", "/waiter/shift"]) {
        expect(shiftGate(null, path, "/pos")).toEqual({ kind: "go", to: "/shift" });
      }
    });
    it("lets /shift stand, and the Z-report the close just issued", () => {
      expect(shiftGate(null, "/shift", "/pos")).toEqual({ kind: "stay" });
      expect(shiftGate(null, "/shift/z/12", "/pos")).toEqual({ kind: "stay" });
    });
    it("lets Bills and Tables be read: yesterday's invoice, the table left open overnight (ET-4)", () => {
      for (const path of ["/orders", "/orders/ord_ABC", "/tables"]) {
        expect(shiftGate(null, path, "/pos")).toEqual({ kind: "stay" });
      }
    });
    it("does not take a path that only begins like one", () => {
      expect(shiftGate(null, "/ordersx", "/pos")).toEqual({ kind: "go", to: "/shift" });
      expect(shiftGate(null, "/tables/4", "/pos")).toEqual({ kind: "go", to: "/shift" });
    });
  });

  describe("with the drawer counted", () => {
    it("holds every screen at the close, the only way on", () => {
      for (const path of ["/pos", "/tables", "/shift", "/orders"]) {
        expect(shiftGate(shift({ counted: true }), path, "/pos")).toEqual({ kind: "go", to: "/shift/close" });
      }
      expect(shiftGate(shift({ counted: true }), "/shift/close", "/pos")).toEqual({ kind: "stay" });
    });
  });

  describe("with a shift open", () => {
    it("lets the screen asked for stand, the close included", () => {
      for (const path of ["/pos", "/tables", "/pay/ord_ABC", "/shift/close", "/shift/z/3", "/waiter"]) {
        expect(shiftGate(shift(), path, "/pos")).toEqual({ kind: "stay" });
      }
    });
    it("sends /shift on to the person's own first screen: there is nothing to open (ET-3)", () => {
      expect(shiftGate(shift(), "/shift", "/pos")).toEqual({ kind: "go", to: "/pos" });
      expect(shiftGate(shift(), "/shift", "/waiter")).toEqual({ kind: "go", to: "/waiter" });
    });
  });
});
