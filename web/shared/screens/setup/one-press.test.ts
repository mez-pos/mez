import { describe, expect, it } from "vitest";
import { onePress } from "./one-press";

describe("onePress", () => {
  it.each([
    ["a key, which counts no clicks", 0, 1],
    ["a single click", 1, 1],
    ["a double click's second click", 2, 0],
    ["a triple click's third", 3, 0],
  ])("acts on %s as %d presses", (_, detail, presses) => {
    let pressed = 0;
    onePress(() => (pressed += 1))({ detail: detail as number });
    expect(pressed).toBe(presses);
  });
});
