import { describe, expect, it } from "vitest";
import { installQuiet, Quiet, QUIET_AFTER_MS, type QuietTarget } from "./quiet";

const after = QUIET_AFTER_MS;

describe("a quiet moment", () => {
  it("comes once the screen has been left untouched long enough, from the page's load", () => {
    const quiet = new Quiet(1_000);
    expect(quiet.quiet(1_000 + after - 1)).toBe(false);
    expect(quiet.quiet(1_000 + after)).toBe(true);
  });

  it("starts again from each touch, and an older touch does not move it back", () => {
    const quiet = new Quiet(0);
    quiet.touched(50_000);
    quiet.touched(10_000);
    expect(quiet.quiet(after)).toBe(false);
    expect(quiet.quiet(50_000 + after)).toBe(true);
  });

  it("never comes while something is held, and comes once it is let go", () => {
    const quiet = new Quiet(0);
    let busy = true;
    const release = quiet.hold(() => busy);
    expect(quiet.quiet(after)).toBe(false);
    busy = false;
    expect(quiet.quiet(after)).toBe(true);
    busy = true;
    release();
    expect(quiet.quiet(after)).toBe(true);
  });

  it("keeps the same check held twice until both are let go", () => {
    const quiet = new Quiet(0);
    const busy = () => true;
    const first = quiet.hold(busy);
    const second = quiet.hold(busy);
    first();
    expect(quiet.quiet(after)).toBe(false);
    second();
    expect(quiet.quiet(after)).toBe(true);
  });

  it("takes a hold that throws as busy", () => {
    const quiet = new Quiet(0);
    quiet.hold(() => {
      throw new Error("the screen's state is gone");
    });
    expect(quiet.quiet(after)).toBe(false);
  });
});

describe("the page's answer", () => {
  function page() {
    const listeners = new Map<string, () => void>();
    const target: QuietTarget = {
      addEventListener: (type, listener, options) => {
        expect(options).toEqual({ capture: true, passive: true });
        listeners.set(type, listener);
      },
    };
    return { target, listeners };
  }

  it("answers the app as mezQuiet, and hears touches and keys", () => {
    let now = 0;
    const { target, listeners } = page();
    installQuiet(target, new Quiet(0), () => now);
    expect([...listeners.keys()].sort()).toEqual(["keydown", "pointerdown", "wheel"]);

    now = after;
    expect(target.mezQuiet?.()).toBe(true);
    listeners.get("pointerdown")?.();
    expect(target.mezQuiet?.()).toBe(false);
    now = 2 * after;
    expect(target.mezQuiet?.()).toBe(true);
    listeners.get("keydown")?.();
    expect(target.mezQuiet?.()).toBe(false);
  });
});
