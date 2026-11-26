import { describe, expect, it } from "vitest";
import { ApiError } from "../../../shared/api";
import type { OrderResponse } from "../../../shared/api-types";
import { failureOf } from "../register/order-messages";
import {
  canCountGuests,
  countedElsewhere,
  guestsBounds,
  guestsChange,
  guestsFailure,
  guestsNow,
  guestsShut,
  guestsStart,
  guestsTitle,
  sheetMoved,
  sheetOpened,
  sheetRefused,
  sheetSaving,
  sheetStepped,
} from "./guests-logic";

const order = (extra: Partial<OrderResponse> = {}): OrderResponse => ({ id: "ord_1", status: "open", invoiced: false, covers: 2, ...extra }) as OrderResponse;

// What a command of the table's order rejects with: the till's words, the server's refusal its cause.
const refused = (code: string, status = 409) => {
  const cause = new ApiError(code as never, "db: in transaction: projecting order.covers_changed at seq 9", status, null);
  return new Error(failureOf(cause), { cause });
};

describe("canCountGuests: offered where the server takes it (ADR-644, 1)", () => {
  it.each([
    ["open", order(), true],
    ["part paid", order({ status: "settling" }), true],
    ["a table opened with no count", order({ covers: 0 }), true],
    ["saved for later", order({ status: "held" }), false],
    ["paid in full and still at its table", order({ status: "settling", invoiced: true }), false],
    ["closed", order({ status: "closed", invoiced: true }), false],
    ["closed with nothing on it", order({ status: "closed" }), false],
    ["reopened, its invoice standing", order({ status: "reopened", invoiced: true }), false],
    ["reopened with no invoice", order({ status: "reopened" }), true],
  ])("%s", (_name, o, want) => {
    expect(canCountGuests(o)).toBe(want);
  });
});

describe("guestsShut: why a sheet left open takes no count any more", () => {
  it("says nothing while the order takes one", () => {
    expect(guestsShut(order())).toBeNull();
    expect(guestsShut(order({ status: "settling" }))).toBeNull();
  });

  it("says an invoiced bill before anything else, as the server does", () => {
    expect(guestsShut(order({ status: "settling", invoiced: true }))).toBe("This bill is invoiced: its guests are counted.");
    expect(guestsShut(order({ status: "closed", invoiced: true }))).toBe("This bill is invoiced: its guests are counted.");
  });

  it("says an order saved for later, and one closed", () => {
    expect(guestsShut(order({ status: "held" }))).toBe("This order is saved. Resume it to count its guests.");
    expect(guestsShut(order({ status: "closed" }))).toBe("This order is closed.");
  });
});

describe("guestsStart: where the stepper opens", () => {
  it("opens on the order's own count", () => {
    expect(guestsStart(4, 2)).toBe(4);
    expect(guestsStart(1, 6)).toBe(1);
  });

  it("opens on the table's seats for an order nobody counted, as Seat does", () => {
    expect(guestsStart(0, 4)).toBe(4);
    expect(guestsStart(0, 20)).toBe(12);
    expect(guestsStart(0, 0)).toBe(1);
    expect(guestsStart(-1, 4)).toBe(4);
  });

  it("stays inside what the stepper can show", () => {
    expect(guestsStart(250, 4)).toBe(guestsBounds.max);
    expect(guestsBounds).toEqual({ min: 1, max: 99 });
  });
});

describe("guestsChange: what Save sends", () => {
  it("sends the count the sheet saw and the count chosen", () => {
    expect(guestsChange(2, 5)).toEqual({ from: 2, to: 5 });
    expect(guestsChange(0, 4)).toEqual({ from: 0, to: 4 });
  });

  it("sends one guest, and ninety-nine: the stepper's own ends", () => {
    expect(guestsChange(2, 1)).toEqual({ from: 2, to: 1 });
    expect(guestsChange(2, 99)).toEqual({ from: 2, to: 99 });
  });

  it("sends nothing for the count the order already has", () => {
    expect(guestsChange(4, 4)).toBeNull();
    expect(guestsChange(1, 1)).toBeNull();
  });

  it("sends nothing outside what the stepper shows", () => {
    expect(guestsChange(2, 0)).toBeNull();
    expect(guestsChange(2, -1)).toBeNull();
    expect(guestsChange(2, 2.5)).toBeNull();
    expect(guestsChange(2, 100)).toBeNull();
  });
});

describe("the sheet's words", () => {
  it("is titled by the table, joined ones too", () => {
    expect(guestsTitle("Table T4")).toBe("Guests at Table T4");
    expect(guestsTitle("Table T4 + T7")).toBe("Guests at Table T4 + T7");
  });

  it("says what the order has now", () => {
    expect(guestsNow(0)).toBe("No guest count yet.");
    expect(guestsNow(1)).toBe("1 guest on the order now.");
    expect(guestsNow(6)).toBe("6 guests on the order now.");
  });

  it("says a count made on another screen, with the number to look at", () => {
    expect(countedElsewhere(6)).toBe("The guests were counted on another screen: 6 now. Look at the number again.");
    expect(countedElsewhere(1)).toBe("The guests were counted on another screen: 1 now. Look at the number again.");
  });
});

describe("guestsFailure: a refusal in the sheet's own words", () => {
  it("says a stale count as the till does, and asks for the order to be read again", () => {
    expect(guestsFailure(refused("covers_mismatch"))).toEqual({
      text: "The guests were counted on another screen. Look at the number again.",
      stale: true,
      counted: true,
    });
  });

  it("does not tell someone counting guests to start a new order", () => {
    const got = guestsFailure(refused("order_invoiced"));
    expect(got).toEqual({ text: "This bill is invoiced: its guests are counted.", stale: true, counted: false });
    expect(got.text).not.toContain("new order");
  });

  it("reads the order again when it was saved or closed under the sheet", () => {
    expect(guestsFailure(refused("order_held"))).toEqual({ text: "This order is saved. Resume it to carry on.", stale: true, counted: false });
    expect(guestsFailure(refused("order_closed"))).toEqual({ text: "This order is closed.", stale: true, counted: false });
    expect(guestsFailure(refused("order_joined"))).toEqual({ text: "This order is on another table's bill now. Look there.", stale: true, counted: false });
  });

  it("keeps the till's words for the rest, never the server's", () => {
    expect(guestsFailure(refused("forbidden", 403))).toEqual({
      text: "You don't have permission to do that. Ask a manager.",
      stale: false,
      counted: false,
    });
    expect(guestsFailure(new ApiError("network", "fetch failed"))).toEqual({ text: "Not sent: the server can't be reached.", stale: false, counted: false });
    const odd = guestsFailure(refused("invalid_payload", 422));
    expect(odd.stale).toBe(false);
    expect(odd.text).not.toContain("projecting");
    expect(odd.text).not.toBe("");
  });
});

describe("the open sheet, as the order moves under it (ADR-646, 4)", () => {
  const unreachable = guestsFailure(new ApiError("network", "fetch failed"));
  const mismatch = guestsFailure(refused("covers_mismatch"));

  it("opens on the order's count with nothing to say and nothing to send", () => {
    const s = sheetOpened(2, 4);
    expect(s).toEqual({ seen: 2, value: 2, notice: null });
    expect(guestsChange(s.seen, s.value)).toBeNull();
  });

  it("opens an order nobody counted on the table's seats, ready to save", () => {
    const s = sheetOpened(0, 4);
    expect(s).toEqual({ seen: 0, value: 4, notice: null });
    expect(guestsChange(s.seen, s.value)).toEqual({ from: 0, to: 4 });
  });

  it("is left alone by an order that has not moved", () => {
    const s = sheetStepped(sheetOpened(2, 4), 3);
    expect(sheetMoved(s, 2, 4)).toBe(s);
  });

  it("takes a count made on another screen, drops the number chosen, and says so in mustard", () => {
    const s = sheetMoved(sheetStepped(sheetOpened(2, 4), 3), 6, 4);
    expect(s).toEqual({ seen: 6, value: 6, notice: { text: countedElsewhere(6), failed: false, counted: true } });
    // What was chosen over a count nobody saw is never what Save would send.
    expect(guestsChange(s.seen, s.value)).toBeNull();
  });

  it("sends the new count as from, once the number is chosen again", () => {
    const s = sheetStepped(sheetMoved(sheetOpened(2, 4), 6, 4), 7);
    expect(guestsChange(s.seen, s.value)).toEqual({ from: 6, to: 7 });
    expect(s.notice).toBeNull();
  });

  it("clears the foot for a Save, and keeps the number and the count it saw", () => {
    const moved = sheetMoved(sheetOpened(2, 4), 6, 4);
    expect(sheetSaving(sheetStepped(moved, 7))).toEqual({ seen: 6, value: 7, notice: null });
  });

  it("stays as it was on a refusal, the words in red", () => {
    const s = sheetRefused(sheetSaving(sheetStepped(sheetOpened(2, 4), 3)), unreachable);
    expect(s).toEqual({ seen: 2, value: 3, notice: { text: "Not sent: the server can't be reached.", failed: true, counted: false } });
    expect(guestsChange(s.seen, s.value)).toEqual({ from: 2, to: 3 });
  });

  it("puts the new count in place of a refusal that only said the count moved", () => {
    const s = sheetMoved(sheetRefused(sheetStepped(sheetOpened(2, 4), 3), mismatch), 6, 4);
    expect(s).toEqual({ seen: 6, value: 6, notice: { text: countedElsewhere(6), failed: false, counted: true } });
  });

  it("keeps a failure that says something else, with the count after it, and blames no other screen", () => {
    // The Save was not answered, and the order's count is no longer the one the sheet showed:
    // this sheet's own Save may have landed, so it is not said to be another screen's.
    const s = sheetMoved(sheetRefused(sheetStepped(sheetOpened(2, 4), 3), unreachable), 3, 4);
    expect(s.seen).toBe(3);
    expect(s.value).toBe(3);
    expect(s.notice).toEqual({
      text: "Not sent: the server can't be reached. 3 guests on the order now. Look at the number again.",
      failed: true,
      counted: false,
    });
    expect(s.notice?.text).not.toContain("another screen");
    expect(guestsChange(s.seen, s.value)).toBeNull();
  });

  it("says a count that moved twice once, by its last number", () => {
    const s = sheetMoved(sheetMoved(sheetOpened(2, 4), 6, 4), 5, 4);
    expect(s).toEqual({ seen: 5, value: 5, notice: { text: countedElsewhere(5), failed: false, counted: true } });
  });

  it("starts an order whose count was taken away under it from the table's seats", () => {
    // No event takes a count back to none; a sheet handed 0 still opens somewhere sensible.
    expect(sheetMoved(sheetOpened(2, 4), 0, 4).value).toBe(4);
  });

  it("changes nothing it was given", () => {
    const opened = sheetOpened(2, 4);
    const frozen = Object.freeze({ ...opened });
    sheetStepped(frozen, 5);
    sheetMoved(frozen, 6, 4);
    sheetSaving(frozen);
    sheetRefused(frozen, mismatch);
    expect(frozen).toEqual(opened);
  });
});
