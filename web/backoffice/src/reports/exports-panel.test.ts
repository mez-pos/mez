import { describe, expect, it } from "vitest";
import { taxRow } from "../../../shared/zreport/layout";
import { fileRow, sizeText } from "./ExportsPanel";

// The panel as text, to hold which layout it takes where.
const panel = Object.values(import.meta.glob("./ExportsPanel.tsx", { query: "?raw", import: "default", eager: true }))[0] as string;

describe("sizeText", () => {
  it("says bytes, then kilobytes to one place", () => {
    expect(sizeText(512)).toBe("512 bytes");
    expect(sizeText(1024)).toBe("1 KB");
    expect(sizeText(12_700)).toBe("12.4 KB");
  });
});

const classes = (s: string) => s.split(/\s+/).filter(Boolean);
const floorOf = (s: string) =>
  new Set(
    classes(s)
      .filter((c) => c.startsWith("@max-"))
      .map((c) => c.slice(0, c.indexOf(":"))),
  );

describe("a file's row (RB-11, ADR-728)", () => {
  it("under a report, gives way at the Tax card's floor, measured on its own list: Download under the words", () => {
    expect(classes(fileRow.report.list)).toContain("@container");
    expect(classes(fileRow.report.words)).toContain("@max-[24rem]:basis-full");
    expect(floorOf(fileRow.report.words)).toEqual(floorOf(taxRow));
  });

  it("under a report, wraps the file's name where it must and keeps its size whole", () => {
    expect(classes(fileRow.report.file)).toContain("wrap-anywhere");
    expect(classes(fileRow.report.file)).not.toContain("truncate");
    expect(classes(fileRow.report.size)).toContain("whitespace-nowrap");
  });

  it("beside the day chosen, shortens the name and never the size, Download beside them at every width", () => {
    expect(classes(fileRow.panel.list)).not.toContain("@container");
    expect(classes(fileRow.panel.name)).toContain("truncate");
    expect(classes(fileRow.panel.size)).toEqual(expect.arrayContaining(["shrink-0", "whitespace-pre"]));
    expect(classes(fileRow.panel.file)).not.toContain("truncate");
  });

  it("is taken by where the panel is: a report's under a report (level 2), the panel's beside the day chosen", () => {
    const rows = panel.slice(panel.indexOf("<ul "), panel.indexOf("</ul>"));
    expect(rows).toContain("level === 2 ? fileRow.report.list : fileRow.panel.list");
    expect(rows).toContain("level === 2 ? fileRow.report.words : fileRow.panel.words");
    // The file line: the report's wraps its name, the panel's shortens it; each keeps the size apart.
    const report = rows.slice(rows.indexOf("{level === 2 ? ("), rows.indexOf(") : ("));
    expect(report).toContain("className={fileRow.report.file}");
    expect(report).toContain("className={fileRow.report.size}");
    const beside = rows.slice(rows.indexOf(") : ("));
    expect(beside).toContain("className={fileRow.panel.name}");
    expect(beside).toContain("className={fileRow.panel.size}");
    // Nothing in the rows shortens a name but the panel's own class.
    expect(rows).not.toContain("truncate");
  });
});
