// The second language's inks hold WCAG AA on every ground they are written
// on, on paper and on night (docs/design/tokens.md, ADR-425, ADR-426; before
// it ADR-388). Read from tokens.css itself, so a colour changed there is
// checked here.

import { describe, expect, it } from "vitest";
import css from "./tokens.css?raw";
import fontsCss from "./fonts/fonts.css?raw";
import guestCss from "./fonts/guest.css?raw";

type Surface = "paper" | "ink";

/** The declarations of one block: the primitives in :root, or a surface's roles. */
function block(selector: string): Map<string, string> {
  const start = css.indexOf(`${selector} {`);
  if (start < 0) throw new Error(`no ${selector} block in tokens.css`);
  const body = css.slice(start, css.indexOf("\n}", start));
  return new Map([...body.matchAll(/--([a-z0-9-]+):\s*([^;]+);/g)].map((m) => [m[1]!, m[2]!.trim()]));
}

const primitives = block(":root");
const roles: Record<Surface, Map<string, string>> = {
  paper: block('[data-surface="paper"]'),
  ink: block('[data-surface="ink"]'),
};

/** A token as a hex colour on one surface, following var() through its roles and the primitives. */
function hex(name: string, surface: Surface): string {
  const look = (key: string) => roles[surface].get(key) ?? primitives.get(key);
  let value = look(name);
  for (let hops = 0; value?.startsWith("var(") && hops < 5; hops++) value = look(value.slice(6, -1));
  if (!value?.startsWith("#")) throw new Error(`--${name} on ${surface} is not a colour: ${value}`);
  return value;
}

function luminance(colour: string): number {
  const [r, g, b] = (colour.slice(1).match(/../g) ?? []).map((h) => {
    const v = parseInt(h, 16) / 255;
    return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
  }) as [number, number, number];
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function contrast(a: string, b: string): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x) as [number, number];
  return (hi + 0.05) / (lo + 0.05);
}

const tones = ["neutral", "success", "warning", "danger", "accent", "info"] as const;

// Every ground a sentence is written on: the page, cards, wells, the
// selected row, and every tint and chip fill.
const grounds = [
  "canvas",
  "chrome",
  "raised",
  "raised-high",
  "sunken",
  "selected",
  "accent-tint",
  "highlight-tint",
  "danger-tint",
  ...tones.map((tone) => `chip-${tone}-bg`),
];

// The quiet inks and every state's ink: each must read on all of them.
const inks = [
  "fg",
  "fg-2",
  "fg-3",
  "fg-muted",
  "fg-faint",
  "highlight-text",
  "status-success",
  "status-warning",
  "status-danger",
  "status-info",
  "status-neutral",
];

// Text on a solid fill: [text, fill].
const pairs: ReadonlyArray<readonly [text: string, fill: string]> = [
  ["accent-fg", "accent"],
  ["accent-fg", "accent-hover"],
  ["highlight-fg", "highlight"],
  ["danger-fg", "danger-fill"],
  ["success-fg", "status-success"],
  ["status-danger", "danger-tint-hover"],
  ...tones.map((tone) => [`chip-${tone}-fg`, `chip-${tone}-bg`] as const),
];

describe.each(["paper", "ink"] as const)("on %s", (surface) => {
  it.each(inks)("--%s holds 4.5:1 on every ground", (ink) => {
    for (const ground of grounds) {
      expect(contrast(hex(ink, surface), hex(ground, surface)), `--${ink} on --${ground}`).toBeGreaterThanOrEqual(4.5);
    }
  });

  it.each(pairs)("--%s holds 4.5:1 on --%s", (text, fill) => {
    expect(contrast(hex(text, surface), hex(fill, surface))).toBeGreaterThanOrEqual(4.5);
  });

  it("draws a field's edge at 3:1 against its own fill and every ground it stands on (TECH-33)", () => {
    for (const ground of ["raised", "canvas", "sunken", "raised-high"]) {
      expect(contrast(hex("line-field", surface), hex(ground, surface)), `a field's edge on --${ground}`).toBeGreaterThanOrEqual(3);
    }
  });

  it("draws focus at 3:1 against the page and a card", () => {
    for (const ground of ["canvas", "raised"]) {
      expect(contrast(hex("focus-ring", surface), hex(ground, surface)), `focus on --${ground}`).toBeGreaterThanOrEqual(3);
    }
  });

  it("has one ink for the quietest text", () => {
    expect(hex("fg-faint", surface)).toBe(hex("fg-3", surface));
    expect(hex("fg-muted", surface)).toBe(hex("fg-3", surface));
  });

  it("keeps the retired roles on the ink: no maroon heading (attention, the terracotta, is gone: TECH-36)", () => {
    expect(hex("fg-heading", surface)).toBe(hex("fg", surface));
    expect(hex("chip-accent-fg", surface)).toBe(hex("chip-danger-fg", surface));
  });
});

describe("a chart's series", () => {
  // The back office draws its charts on paper. A ring puts each slice beside
  // the next and the last beside the first, so neighbours must part by
  // lightness as well as hue (1.5:1), for a reader without colour vision.
  const series = [1, 2, 3, 4, 5, 6].map((n) => hex(`series-${n}`, "paper"));

  it("is six colours", () => {
    expect(new Set(series).size).toBe(6);
  });

  it.each(series.map((_, i) => [i + 1, ((i + 1) % 6) + 1] as const))("parts series %i from series %i", (a, b) => {
    expect(contrast(series[a - 1]!, series[b - 1]!)).toBeGreaterThanOrEqual(1.5);
  });
});

describe("the primary", () => {
  it("is ink on paper and light on night", () => {
    expect(hex("accent", "paper")).toBe(primitives.get("ink"));
    expect(hex("accent", "ink")).toBe(primitives.get("night-text"));
  });
});

describe("type", () => {
  it.each([
    ["text-meta", 12],
    ["text-sm", 13],
    ["text-base", 15],
    ["text-lg", 15],
    ["text-xl", 15],
    ["text-title", 15],
  ])("--%s never falls below %ipx at any text size (ADR-014)", (token, floor) => {
    expect(primitives.get(token)).toMatch(new RegExp(`^max\\(${floor}px, calc\\(\\d+px \\* var\\(--text-scale\\)\\)\\)$`));
  });

  // The rail's head sits in a rail of fixed px: it shrinks with Compact and
  // never grows past Regular, so each is the scaled size or its Regular one,
  // whichever is smaller (Task 22a).
  it("holds the rail's head at its Regular size", () => {
    const regularTotal = /^calc\((clamp\(.+\)) \* var\(--text-scale\)\)$/.exec(primitives.get("text-total") ?? "")?.[1];
    expect(regularTotal).toBeDefined();
    expect(primitives.get("text-head-number")).toBe(`min(var(--text-number), ${regularTotal})`);
    // Each size's Regular px, as its own token has it: `calc(20px * ...)`.
    const regular = (token: string) => /calc\((\d+px) \* var\(--text-scale\)\)/.exec(primitives.get(token) ?? "")?.[1];
    for (const [head, size] of [
      ["text-head-xl", "text-xl"],
      ["text-head-title", "text-title"],
    ] as const) {
      expect(regular(size), size).toBeDefined();
      expect(primitives.get(head)).toBe(`min(var(--${size}), ${regular(size)})`);
    }
  });

  it("sets tabular figures on every surface", () => {
    expect(css).toMatch(/\[data-surface\] \{[^}]*font-variant-numeric: tabular-nums/);
  });

  it("names no retired face", () => {
    for (const [file, text] of [
      ["tokens.css", css],
      ["fonts.css", fontsCss],
      ["guest.css", guestCss],
    ] as const) {
      expect(text, file).not.toMatch(/Fraunces|Archivo|Caveat|DM Sans/);
    }
  });

  it("gives the guest Geist alone", () => {
    expect([...guestCss.matchAll(/font-family: "([^"]+)"/g)].map((m) => m[1])).toEqual(["Geist"]);
  });

  it("fetches each Indic face only for its own script", () => {
    const ranges = [...fontsCss.matchAll(/font-family: "(Noto Sans [A-Za-z]+)"[^}]*unicode-range: ([^;]+);/g)];
    expect(ranges.map((m) => m[1])).toEqual(["Noto Sans Devanagari", "Noto Sans Kannada", "Noto Sans Tamil", "Noto Sans Telugu", "Noto Sans Malayalam"]);
    for (const [, , range] of ranges) expect(range).not.toMatch(/U\+00|U\+20/);
  });
});
