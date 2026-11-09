import { describe, expect, it } from "vitest";
import css from "../../../shared/tokens.css?raw";
import { linedAt, tooNarrow, upright } from "./widths";

describe("the widths", () => {
  it("asks what tokens.css's upright: variant asks", () => {
    expect(css).toContain(`@custom-variant upright (@media ${upright});`);
  });

  it("is 900px and 640px at the browser's own 16px", () => {
    const px = (query: string) => Number(/^\(width < ([\d.]+)rem\)$/.exec(query)?.[1]) * 16;
    expect(px(upright)).toBe(900);
    expect(px(tooNarrow)).toBe(640);
  });
});

describe("linedAt (SET-17)", () => {
  it.each([
    ["the till", "/", true],
    ["an order", "/order/ord_7K3M9QX2", true],
    ["the kitchen", "/kitchen", true],
    ["pairing", "/pair", true],
    ["a path that only begins like the wizard's", "/setups", true],
    ["the setup wizard", "/setup", false],
    ["below the wizard", "/setup/anything", false],
  ])("%s (%s): %s", (_name, path, lined) => {
    expect(linedAt(path)).toBe(lined);
  });
});
