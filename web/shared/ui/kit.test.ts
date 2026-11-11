import { describe, expect, it } from "vitest";
import { buttonClass } from "./Button";
import { fieldClass, inputClass } from "./field";
import { focusField } from "./focus";
import { pillClass } from "./pill";

// Every source file of the three apps and the shared kit, as text.
const sources = import.meta.glob(
  ["../../terminal/src/**/*.{ts,tsx}", "../../backoffice/src/**/*.{ts,tsx}", "../../shared/**/*.{ts,tsx}", "../../guest/src/**/*.{ts,tsx}", "!**/*.test.*"],
  { query: "?raw", import: "default", eager: true },
) as Record<string, string>;

/**
 * A source's path from web/. The glob names files from this folder: its own
 * "./x", the rest of shared "../screens/x", and the apps "../../guest/src/x".
 */
const named = (file: string): string => {
  if (file.startsWith("./")) return `shared/ui/${file.slice(2)}`;
  if (file.startsWith("../../")) return file.slice(6);
  if (file.startsWith("../")) return `shared/${file.slice(3)}`;
  // A key of another shape would match no folder, and every check would pass on nothing.
  throw new Error(`kit.test: a source named ${file}`);
};

/** Where a pattern is, outside the kit's own file for it. */
const outside = (pattern: RegExp, kitFile: string): string[] =>
  Object.entries(sources).flatMap(([file, text]) =>
    named(file) === kitFile ? [] : text.split("\n").flatMap((line, i) => (pattern.test(line) ? [`${named(file)}:${i + 1}`] : [])),
  );

describe("one of each in the kit (TECH-23, ADR-406)", () => {
  it("one input: the field's look is written once", () => {
    expect(fieldClass).toContain(focusField);
    expect(inputClass).toContain(fieldClass);
    expect(outside(/border-line-strong bg-raised text-fg placeholder:text-fg-muted/, "shared/ui/field.ts")).toEqual([]);
  });

  it("one switch", () => {
    expect(outside(/role="switch"/, "shared/ui/Switch.tsx")).toEqual([]);
  });

  it("one keypad", () => {
    expect(outside(/\["7", "8", "9"\]/, "shared/ui/NumPad.tsx")).toEqual([]);
  });

  it("one toggle, at the back office's size or the till's, ink when chosen, a button's corners", () => {
    expect(pillClass(false)).toContain("min-h-10");
    expect(pillClass(true, { size: "tap" })).toMatch(/min-h-tap.*bg-accent/);
    expect(pillClass(false)).toContain("rounded-button");
  });

  it("one button: a link that must look like a Button wears its classes", () => {
    expect(buttonClass()).toContain("border-line-strong");
    expect(buttonClass("secondary", null)).not.toContain("min-h-tap");
  });

  it("draws every button at 10px corners and no glow (tokens.md, Buttons)", () => {
    for (const variant of ["primary", "secondary", "ghost", "danger", "tint"] as const) {
      expect(buttonClass(variant)).toContain("rounded-button");
      expect(buttonClass(variant)).not.toMatch(/rounded-pill|shadow-action/);
    }
  });

  // Every folder since Task 23b8b took the last of them out and their aliases with them (TECH-36, ADR-528);
  // `accent-tint`, `text-hero` and the accent chip since Task 23c (ADR-530).
  it.each(["shared/", "terminal/src/", "backoffice/src/", "guest/src/"])("asks for no retired role in %s (tokens.md, From the old roles)", (folder) => {
    const files = Object.entries(sources).filter(([file]) => named(file).startsWith(folder));
    const retired =
      /\b(font-serif|font-mono|font-script|(bg|text|border|outline|ring)-attention[\w-]*|shadow-action|accent-tint|text-hero|chip-accent[\w-]*)\b/;
    expect(files.length).toBeGreaterThan(0);
    expect(files.flatMap(([file, text]) => (retired.test(text) ? [named(file)] : []))).toEqual([]);
  });
});
