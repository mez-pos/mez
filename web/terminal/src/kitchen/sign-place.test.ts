import { describe, expect, it } from "vitest";
import { signPlace } from "./sign-place";

describe("where Not taken is drawn", () => {
  const screen = { width: 1024, height: 768 };
  it("is over the finger, clear of it", () => {
    expect(signPlace({ x: 500, y: 700 }, screen)).toEqual({ x: 500, y: 636 });
  });
  it("is whole at the screen's sides", () => {
    expect(signPlace({ x: 4, y: 700 }, screen).x).toBe(76);
    expect(signPlace({ x: 1020, y: 700 }, screen).x).toBe(948);
  });
  it("is under the finger at the top, where there is no room over it", () => {
    expect(signPlace({ x: 500, y: 40 }, screen).y).toBe(104);
  });
  it("is in the middle when there is no place to say it at", () => {
    expect(signPlace(null, screen)).toEqual({ x: 512, y: 384 });
  });
});
