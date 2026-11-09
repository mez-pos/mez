import { describe, expect, it } from "vitest";
import { depthOf, edgesOf, sameView, scrollsDown, still, widerThan } from "./scroll-cue";

// A 358px box (a card at 390 wide) over a 704px table, the Devices table's width.
const box = 358;
const table = 704;
const far = table - box;

describe("edgesOf", () => {
  const tests = [
    { name: "a table that fits has nothing beyond either edge", left: 0, width: 300, want: { start: false, end: false } },
    { name: "a table exactly the box's width fits", left: 0, width: box, want: { start: false, end: false } },
    { name: "unscrolled, the rest of the table is beyond the far edge", left: 0, width: table, want: { start: false, end: true } },
    { name: "part way, there is more on both sides", left: 120, width: table, want: { start: true, end: true } },
    { name: "at the far end, only the start is hidden", left: far, width: table, want: { start: true, end: false } },
    { name: "a fraction short of the far end counts as there", left: far - 0.5, width: table, want: { start: true, end: false } },
    { name: "a fraction off the start counts as unscrolled", left: 0.6, width: table, want: { start: false, end: true } },
    { name: "a table a pixel too wide is not worth a shade", left: 0, width: box + 1, want: { start: false, end: false } },
    { name: "two pixels too wide is", left: 0, width: box + 2, want: { start: false, end: true } },
  ];
  for (const tt of tests) {
    it(tt.name, () => expect(edgesOf(tt.left, tt.width, box)).toEqual(tt.want));
  }

  it("a box not laid out (hidden, or not yet drawn) has nothing to shade", () => {
    expect(edgesOf(0, 0, 0)).toEqual({ start: false, end: false });
  });
});

describe("widerThan", () => {
  const tests = [
    { name: "a table the box's width fits", table: box, want: false },
    { name: "a table narrower fits", table: 300, want: false },
    { name: "a pixel wider is rounding", table: box + 1, want: false },
    { name: "a long name that pushes it wider does not fit", table: box + 40, want: true },
  ];
  for (const tt of tests) {
    it(tt.name, () => expect(widerThan(tt.table, box)).toBe(tt.want));
  }
});

describe("scrollsDown", () => {
  const tests = [
    { name: "a box kept taller than its table does not", scroll: 320, client: 320, want: false },
    { name: "a box with a limit over a longer table does", scroll: 900, client: 288, want: true },
    { name: "a pixel over is rounding, not more to see", scroll: 289, client: 288, want: false },
  ];
  for (const tt of tests) {
    it(tt.name, () => expect(scrollsDown(tt.scroll, tt.client)).toBe(tt.want));
  }
});

describe("depthOf", () => {
  const tests = [
    // A box kept tall for a row's menu: the shade stops at the table's foot.
    { name: "stops at the foot of a table shorter than its box", bottom: 220, top: 0, height: 320, want: 220 },
    // A box with a limit, the table scrolling under it: the shade stops at the box's foot.
    { name: "stops at the foot of a box shorter than its table", bottom: 900, top: 0, height: 288, want: 288 },
    { name: "stays at the box's foot as the tall table scrolls", bottom: 900, top: 400, height: 288, want: 288 },
    { name: "rises with the table's foot scrolled into the box", bottom: 900, top: 700, height: 288, want: 200 },
    { name: "is never negative", bottom: 100, top: 300, height: 288, want: 0 },
  ];
  for (const tt of tests) {
    it(tt.name, () => expect(depthOf(tt.bottom, tt.top, tt.height)).toBe(tt.want));
  }
});

describe("sameView", () => {
  it("is the same for the same edges and lengths", () => {
    expect(sameView(still, { ...still })).toBe(true);
  });

  it("differs on any one of them", () => {
    const changes = [{ clips: true }, { start: true }, { end: true }, { down: true }, { top: 1 }, { right: 1 }, { left: 1 }, { height: 1 }, { first: 1 }];
    for (const change of changes) {
      expect(sameView(still, { ...still, ...change })).toBe(false);
    }
  });
});
