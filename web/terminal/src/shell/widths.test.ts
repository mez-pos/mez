import { describe, expect, it } from "vitest";
import css from "../../../shared/tokens.css?raw";
import { tooNarrow, upright } from "./widths";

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
