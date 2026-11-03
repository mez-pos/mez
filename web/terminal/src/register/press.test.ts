import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { HOLD_MS, Press, SLOP_PX } from "./press";

describe("Press", () => {
  let held: number;
  let press: Press;
  const hold = () => {
    held += 1;
  };
  beforeEach(() => {
    vi.useFakeTimers();
    held = 0;
    press = new Press();
  });
  afterEach(() => {
    vi.useRealTimers();
  });

  it("is a tap when let go before the hold", () => {
    press.down(0, 0, hold);
    vi.advanceTimersByTime(HOLD_MS - 1);
    press.up();
    expect(press.click()).toBe(true);
    vi.advanceTimersByTime(HOLD_MS);
    expect(held).toBe(0);
  });

  it("is a hold at 400 ms, and the click that ends it is not a tap", () => {
    press.down(0, 0, hold);
    vi.advanceTimersByTime(HOLD_MS);
    expect(held).toBe(1);
    press.up();
    expect(press.click()).toBe(false);
  });

  it("starts afresh on the next press after a hold", () => {
    press.down(0, 0, hold);
    vi.advanceTimersByTime(HOLD_MS);
    press.up();
    // The dialog covered the tile, so no click reached it: the next press is still a tap.
    press.down(0, 0, hold);
    press.up();
    expect(press.click()).toBe(true);
    expect(held).toBe(1);
  });

  it("is a scroll, not a hold, once the finger drifts past the slop", () => {
    press.down(0, 0, hold);
    press.move(SLOP_PX, 0);
    vi.advanceTimersByTime(HOLD_MS / 2);
    press.move(SLOP_PX + 1, 0);
    vi.advanceTimersByTime(HOLD_MS);
    expect(held).toBe(0);
  });

  it("holds when the finger only wobbles", () => {
    press.down(10, 10, hold);
    press.move(14, 13);
    vi.advanceTimersByTime(HOLD_MS);
    expect(held).toBe(1);
  });

  it("forgets a press the browser took over", () => {
    press.down(0, 0, hold);
    press.cancel();
    vi.advanceTimersByTime(HOLD_MS);
    expect(held).toBe(0);
  });

  it("holds from a right-click or the menu key, but not twice from one long press", () => {
    press.contextMenu(hold);
    expect(held).toBe(1);
    // A long press on a touch screen fires the hold, then the browser's own context menu.
    press.down(0, 0, hold);
    vi.advanceTimersByTime(HOLD_MS);
    press.contextMenu(hold);
    expect(held).toBe(2);
  });

  it("forgets a hold once its press is over, so a later right-click still holds", () => {
    // A mouse hold opens the dialog under the pointer: the tile sees the pointer leave, and never the click.
    press.down(0, 0, hold);
    vi.advanceTimersByTime(HOLD_MS);
    press.cancel();
    vi.advanceTimersByTime(1);
    press.contextMenu(hold);
    expect(held).toBe(2);
  });

  it("keeps the hold through the click that ends its own press", () => {
    press.down(0, 0, hold);
    vi.advanceTimersByTime(HOLD_MS);
    press.up();
    // The click follows the release in the same task, before any timer.
    expect(press.click()).toBe(false);
  });

  it("ignores a move with no press", () => {
    press.move(100, 100);
    vi.advanceTimersByTime(HOLD_MS);
    expect(held).toBe(0);
  });
});
