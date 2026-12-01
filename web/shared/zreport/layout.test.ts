import { describe, expect, it } from "vitest";
import { figureAmount, figureRow, reportCard, reportPage, taxAmount, taxOn, taxRow, taxRows } from "./layout";

// The report's sources as text, to hold that they are laid out by these.
const sources = import.meta.glob(
  ["./ZReportView.tsx", "./ZReportScreen.tsx", "./ZTables.tsx", "./ZPaper.tsx", "../../backoffice/src/reports/ReportRoute.tsx"],
  {
    query: "?raw",
    import: "default",
    eager: true,
  },
) as Record<string, string>;
const source = (name: string): string => {
  const hit = Object.entries(sources).find(([file]) => file.endsWith(`/${name}`));
  if (!hit) throw new Error(`layout.test: no source ${name}`);
  return hit[1];
};
const view = source("ZReportView.tsx");

const classes = (s: string) => s.split(/\s+/).filter(Boolean);
const narrow = (s: string) => classes(s).filter((c) => c.startsWith("@max-"));
const wide = (s: string) => classes(s).filter((c) => !c.startsWith("@"));
/** A narrow class with its floor taken off: "@max-[24rem]:block" is "block". */
const under = (s: string) => narrow(s).map((c) => c.slice(c.indexOf(":") + 1));

describe("the Tax card's rows (RB-11, ADR-728)", () => {
  it("are measured on the card: the rows' box is the container, and every narrow class asks the one floor of it", () => {
    expect(classes(taxRows)).toContain("@container");
    const floors = new Set([taxRow, taxOn, taxAmount].flatMap(narrow).map((c) => c.slice(0, c.indexOf(":"))));
    // A container query, not a viewport breakpoint (`max-md:`): the side nav takes width the viewport does not show.
    expect([...floors]).toEqual(["@max-[24rem]"]);
  });

  it("wide, are one line of four as before: the name and rate, on, the taxable value, the amount lined up at the right", () => {
    expect(wide(taxRow)).toEqual(expect.arrayContaining(["grid", "grid-cols-[1fr_auto_auto_auto]", "items-baseline", "gap-3"]));
    // No box round "on" and the taxable value: its two parts are the row's second and third cells.
    expect(wide(taxOn)).toEqual(["contents"]);
    expect(wide(taxAmount)).toEqual(["min-w-28", "text-right"]);
  });

  it("narrow, are two lines: the amount beside the name and rate, then on and the taxable value under them", () => {
    expect(under(taxRow)).toEqual(expect.arrayContaining(["grid-cols-[1fr_auto]"]));
    // The tax on the first line, at the right, with no width kept for the column it no longer lines up in.
    expect(under(taxAmount)).toEqual(expect.arrayContaining(["col-start-2", "row-start-1", "min-w-0"]));
    // On and the taxable value a box of their own across the second line, as words.
    expect(under(taxOn)).toEqual(expect.arrayContaining(["block", "row-start-2", "col-span-full"]));
  });

  it("lay out the view's Tax card, each figure drawn once", () => {
    const card = view.slice(view.indexOf('<Section title="Tax">'), view.indexOf("</Section>", view.indexOf('<Section title="Tax">')));
    expect(card).toContain("className={taxRows}");
    expect(card).toContain("className={taxRow}");
    expect(card).toContain("className={taxOn}");
    expect(card).toContain("className={taxAmount}");
    // The taxable value and the tax once each per row: no second copy for the other width.
    expect(card.match(/<Money /g)).toHaveLength(2);
    expect(card).not.toContain("grid-cols-");
  });
});

describe("the report on a phone: the chrome gives way first (ADR-728)", () => {
  it("below 640 the report's page keeps no side padding of its own, and is as before from 640", () => {
    expect(classes(reportPage)).toEqual(["px-6", "py-6", "max-sm:px-0"]);
    expect(source("ZReportScreen.tsx")).toMatch(/\$\{reportPage\}/);
  });

  it("below 640 every card of the report is 16px inside its edge, not 24: the report's, the slip and the exports under it", () => {
    expect(classes(reportCard)).toEqual(["max-sm:p-4"]);
    expect(source("ZTables.tsx")).toMatch(/<Card padding="lg" className=\{cx\("flex flex-col gap-2", reportCard\)\}>/);
    expect(source("ZPaper.tsx")).toContain('cx("text-sm", reportCard, className)');
    expect(source("ReportRoute.tsx")).toMatch(/\$\{reportCard\}/);
    // Every card of the view is a Section or the slip: none with a padding of its own.
    expect(view).not.toMatch(/<Card /);
  });
});

describe("a row of label and figure (ADR-728)", () => {
  it("a total's: where its large figure and its label do not fit on one line, the figure goes under, at the right", () => {
    const row = classes(figureRow(true));
    expect(row).toEqual(expect.arrayContaining(["flex", "flex-wrap", "justify-between", "gap-x-3", "font-semibold"]));
    // No gap between the label's line and the figure's under it.
    expect(row).not.toContain("gap-3");
    expect(classes(figureAmount(true))).toEqual(["ml-auto"]);
  });

  it("a plain one's as before: its label wraps and its figure stays beside it", () => {
    const row = classes(figureRow(false));
    expect(row).toEqual(expect.arrayContaining(["flex", "justify-between", "gap-3", "text-fg-2"]));
    expect(row).not.toContain("flex-wrap");
    expect(figureAmount(false)).toBe("");
  });

  it("is how the report's Row lays itself out, a total's or a plain one's by its own strong", () => {
    const tables = source("ZTables.tsx");
    const row = tables.slice(tables.indexOf("export function Row("), tables.indexOf("export function Pair("));
    expect(row).toContain("className={figureRow(strong)}");
    expect(row).toContain("className={figureAmount(strong)}");
    // Its own classes are the layout's: no flex row written beside them.
    expect(row).not.toMatch(/className="flex /);
  });
});
