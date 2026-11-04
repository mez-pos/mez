import { describe, expect, it } from "vitest";
import { DEFAULT_PAPER, PAPERS, paperByKey, paperOf, paperText } from "./paper-logic";

describe("a printer's line", () => {
  it("is one of three, each a pairing the server takes", () => {
    expect(PAPERS.map((p) => [p.mm, p.columns])).toEqual([
      [80, 48],
      [80, 42],
      [58, 32],
    ]);
    expect(new Set(PAPERS.map((p) => p.key)).size).toBe(3);
    expect(DEFAULT_PAPER).toEqual({ key: "80-48", mm: 80, columns: 48, label: "80mm, 48 characters" });
  });
  it("is read from what the server holds", () => {
    expect(paperOf(80, 48).key).toBe("80-48");
    expect(paperOf(80, 42).key).toBe("80-42");
    expect(paperOf(58, 32).key).toBe("58-32");
  });
  it("reads anything else as its paper's usual", () => {
    expect(paperOf(80, undefined).key).toBe("80-48");
    expect(paperOf(58, 48).key).toBe("58-32");
    expect(paperOf(80, 32).key).toBe("80-48");
  });
  it("is found by its key, an unknown one being the usual", () => {
    expect(paperByKey("80-42")).toEqual(PAPERS[1]);
    expect(paperByKey("76")).toEqual(DEFAULT_PAPER);
  });
  it("says itself in a table", () => {
    expect(paperText(80, 42)).toBe("80mm, 42 characters");
    expect(paperText(58, 32)).toBe("58mm, 32 characters");
  });
});
