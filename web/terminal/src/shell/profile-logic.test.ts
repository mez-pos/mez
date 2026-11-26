import { describe, expect, it } from "vitest";
import { closeNote, shiftMenu } from "./profile-logic";

const open = { counted: false };
const counted = { counted: true };

describe("shiftMenu", () => {
  it("offers Close the day to shift.manage with a shift open, and says nothing more", () => {
    expect(shiftMenu(["shift.manage", "payment.take"], open)).toEqual({ close: true, moveCash: true, note: null });
  });

  it("tells a cashier who closes the day, where the menu has no Close the day for them (ET-22)", () => {
    expect(shiftMenu(["payment.take"], open)).toEqual({ close: false, moveCash: true, note: closeNote });
    expect(closeNote).toMatch(/manager/);
  });

  it("offers nothing and says nothing about the shift with none open", () => {
    expect(shiftMenu(["shift.manage", "payment.take"], null)).toEqual({ close: false, moveCash: false, note: null });
    expect(shiftMenu(["payment.take"], undefined)).toEqual({ close: false, moveCash: false, note: null });
  });

  it("moves no cash once the drawer is counted, which the server refuses too (ADR-663)", () => {
    expect(shiftMenu(["shift.manage", "payment.take"], counted)).toEqual({ close: true, moveCash: false, note: null });
    expect(shiftMenu(["payment.take"], counted).moveCash).toBe(false);
  });

  it("moves no cash for someone who takes no payments", () => {
    expect(shiftMenu(["orders.take"], open)).toEqual({ close: false, moveCash: false, note: closeNote });
  });
});
