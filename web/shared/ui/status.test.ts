import { describe, expect, it } from "vitest";
import {
  chipSpec,
  cloudStates,
  dayStatuses,
  deviceStates,
  kitchenStatuses,
  lineStatuses,
  orderStatuses,
  paymentStatuses,
  printStatuses,
  menuItemStates,
  remoteStates,
  staffStates,
  stockLevels,
  tableStatuses,
  tunnelStates,
  type ChipSpec,
} from "./status";

const all: Record<string, Readonly<Record<string, ChipSpec>>> = {
  kitchen: kitchenStatuses,
  order: orderStatuses,
  payment: paymentStatuses,
  line: lineStatuses,
  print: printStatuses,
  table: tableStatuses,
  day: dayStatuses,
  stock: stockLevels,
  menu: menuItemStates,
  staff: staffStates,
  device: deviceStates,
  tunnel: tunnelStates,
  remote: remoteStates,
  cloud: cloudStates,
};

describe("status vocabularies", () => {
  for (const [kind, table] of Object.entries(all)) {
    for (const [status, spec] of Object.entries(table)) {
      it(`${kind} ${status} has a word, not colour alone`, () => {
        expect(spec.word.trim()).not.toBe("");
      });
    }
  }

  it("says Late in red (tokens.md, ADR-425)", () => {
    expect(kitchenStatuses.late.tone).toBe("danger");
  });

  it("names a kitchen ticket's stage in the board's words (tokens.md, A kitchen card; Task 23c)", () => {
    expect(kitchenStatuses.new).toEqual({ tone: "warning", word: "New" });
    expect(kitchenStatuses.preparing).toEqual({ tone: "info", word: "Preparing" });
    // The board's VOID: red, and the word itself never struck, since it is read across the pass (KDS-13).
    expect(kitchenStatuses.void).toEqual({ tone: "danger", word: "Void" });
  });

  it("strikes through every voided record, and only those", () => {
    const struck = Object.entries(all).flatMap(([kind, table]) =>
      Object.entries(table)
        .filter(([, spec]) => spec.struck)
        .map(([status]) => `${kind}.${status}`),
    );
    expect(struck).toEqual(["payment.voided", "line.voided", "day.voided"]);
  });

  it("draws an order that joined another bill calm and unstruck: nothing was voided, nothing is owed", () => {
    expect(chipSpec({ kind: "day", status: "joined" })).toEqual({ tone: "neutral", word: "Joined" });
  });

  it("gives every table state its own tone, so the floor reads at a glance", () => {
    const tones = Object.values(tableStatuses).map((s) => s.tone);
    expect(new Set(tones).size).toBe(tones.length);
    expect(chipSpec({ kind: "table", status: "dirty" })).toEqual({ tone: "neutral", word: "To clear" });
  });

  it("draws Ordered in ink, never the red of Late (ADR-425, ADR-440)", () => {
    expect(chipSpec({ kind: "table", status: "ordered" })).toEqual({ tone: "ink", word: "Ordered" });
  });

  it("draws a table paid in full solid green, so it never reads as Free (TBS-24)", () => {
    const paid = chipSpec({ kind: "table", status: "settling", paid: true });
    const free = chipSpec({ kind: "table", status: "free" });
    expect(paid).toEqual({ tone: "success", word: "Paid", solid: true });
    expect(free.solid).toBeUndefined();
  });

  it("looks up by kind", () => {
    expect(chipSpec({ kind: "payment", status: "refunded" })).toEqual({ tone: "danger", word: "Refunded" });
    expect(chipSpec({ kind: "kitchen", status: "ready" })).toEqual({ tone: "success", word: "Ready" });
    expect(chipSpec({ kind: "print", status: "dead" })).toEqual({ tone: "danger", word: "Not printed" });
    // Held by a restore: it may have printed (ADR-692); only a job given up on is.
    expect(chipSpec({ kind: "print", status: "dead", held: true })).toEqual({ tone: "warning", word: "Held" });
    expect(chipSpec({ kind: "print", status: "done", held: true })).toEqual({ tone: "success", word: "Printed" });
  });
});
