import { describe, expect, it } from "vitest";
import type { LineResponse, SplitResponse } from "../../../shared/api-types";
import {
  assign,
  billed,
  draftLines,
  draftFor,
  looseShare,
  nextShare,
  payerLabel,
  requestFor,
  shareLines,
  shareState,
  splitBlock,
  splitNames,
  splitProgress,
  splitStale,
  unassign,
  unassigned,
  type SplitDraft,
} from "./split-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });

const line = (id: number, due: number): LineResponse => ({ id, name: `l${id}`, due: inr(due) }) as LineResponse;
const lines = [line(2, 12600), line(3, 0), line(4, 4200)];

const draft = (extra: Partial<SplitDraft>): SplitDraft => ({ kind: "evenly", ways: 3, amounts: [], payers: {}, ...extra });

describe("billed", () => {
  it("keeps only lines that cost something", () => {
    expect(billed(lines).map((l) => l.id)).toEqual([2, 4]);
  });
});

describe("requestFor", () => {
  it("evenly sends the ways", () => {
    expect(requestFor(draft({}), lines, "INR")).toEqual({ kind: "evenly", ways: 3 });
  });
  it("by amount sends each amount, and nothing until there is one", () => {
    expect(requestFor(draft({ kind: "amount", amounts: [] }), lines, "INR")).toBeNull();
    expect(requestFor(draft({ kind: "amount", amounts: [50000, 1000] }), lines, "INR")).toEqual({
      kind: "amount",
      amounts: [inr(50000), inr(1000)],
    });
  });
  it("by item sends each billed line's guests, dropping guests past the count", () => {
    const d = draft({ kind: "item", ways: 2, payers: { 2: [0, 1], 4: [1, 2] } });
    expect(requestFor(d, lines, "INR")).toEqual({
      kind: "item",
      ways: 2,
      items: [
        { line_id: 2, payers: [0, 1] },
        { line_id: 4, payers: [1] },
      ],
    });
  });
  it("by item holds the lines nobody has yet on one more payer, so the server still answers", () => {
    const d = draft({ kind: "item", ways: 2, payers: { 2: [0], 4: [2] } });
    expect(requestFor(d, lines, "INR")).toEqual({
      kind: "item",
      ways: 3,
      items: [
        { line_id: 2, payers: [0] },
        { line_id: 4, payers: [2] },
      ],
    });
  });
});

describe("unassigned", () => {
  it("is the billed lines with no guest left on them", () => {
    const d = draft({ kind: "item", ways: 2, payers: { 2: [1], 4: [5] } });
    expect(unassigned(d, lines).map((l) => l.id)).toEqual([4]);
  });
});

describe("assign and unassign", () => {
  const d = draft({ kind: "item", ways: 3, payers: { 2: [2] } });
  it("adds guests to a line, in order and once each", () => {
    expect(assign(d, 2, [0, 2]).payers[2]).toEqual([0, 2]);
    expect(assign(d, 4, [1]).payers[4]).toEqual([1]);
  });
  it("takes a guest off a line, which may leave it with nobody", () => {
    expect(unassign(assign(d, 2, [0]), 2, 2).payers[2]).toEqual([0]);
    expect(unassign(d, 2, 2).payers[2]).toEqual([]);
  });
  it("leaves the draft it was given alone", () => {
    assign(d, 2, [0]);
    expect(d.payers[2]).toEqual([2]);
  });
});

const shares = (kind: SplitResponse["kind"], amounts: number[]): SplitResponse => ({
  kind,
  total: inr(amounts.reduce((a, b) => a + b, 0)),
  shares: amounts.map((a, payer) => ({ payer, amount: inr(a), lines: [] })),
});

describe("looseShare", () => {
  it("is the holding payer's share while lines are unassigned", () => {
    const d = draft({ kind: "item", ways: 2, payers: { 2: [0] } });
    expect(looseShare(d, lines, shares("item", [12600, 0, 4200]))?.amount.minor).toBe(4200);
  });
  it("is nothing once every line has a guest, or for another kind", () => {
    const d = draft({ kind: "item", ways: 2, payers: { 2: [0], 4: [1] } });
    expect(looseShare(d, lines, shares("item", [12600, 4200]))).toBeUndefined();
    expect(looseShare(draft({}), lines, shares("evenly", [5600, 5600, 5600]))).toBeUndefined();
  });
});

describe("splitBlock", () => {
  const all = draft({ kind: "item", ways: 2, payers: { 2: [0], 4: [1] } });
  const cases: [string, SplitDraft, SplitResponse | undefined, string | null][] = [
    [
      "a line nobody has",
      draft({ kind: "item", ways: 2, payers: { 2: [0] } }),
      shares("item", [12600, 0, 4200]),
      "Assign every item before completing the split.",
    ],
    [
      "a guest with nothing",
      draft({ kind: "item", ways: 2, payers: { 2: [0], 4: [0] } }),
      shares("item", [16800, 0]),
      "Guest 2 has nothing to pay. Give them an item or take a guest off.",
    ],
    ["no amount keyed yet", draft({ kind: "amount" }), undefined, "Key what a guest pays, then add them."],
    ["no answer yet", all, undefined, "Working it out."],
    ["ready", all, shares("item", [12600, 4200]), null],
    ["evenly, ready", draft({}), shares("evenly", [5600, 5600, 5600]), null],
  ];
  it.each(cases)("%s", (_n, d, split, want) => {
    expect(splitBlock(d, lines, split)).toBe(want);
  });
});

describe("payerLabel", () => {
  const cases: [string, Parameters<typeof payerLabel>, string][] = [
    ["a guest is counted from one", ["evenly", 0, 0], "Guest 1"],
    ["by item too", ["item", 1, 0], "Guest 2"],
    ["by amount, the payer the server added", ["amount", 2, 2], "The rest"],
    ["by amount, an amount keyed", ["amount", 1, 2], "Guest 2"],
  ];
  it.each(cases)("%s", (_n, args, want) => {
    expect(payerLabel(...args)).toBe(want);
  });
});

const split = shares("evenly", [351, 350, 350]);

describe("nextShare", () => {
  it("is the first share not paid", () => {
    expect(nextShare(split, new Set())).toBe(0);
    expect(nextShare(split, new Set([0, 2]))).toBe(1);
    expect(nextShare(split, new Set([0, 1, 2]))).toBeNull();
  });
});

describe("splitStale", () => {
  const cases: [string, number[], number, boolean][] = [
    ["fresh", [], 1051, false],
    ["after paying a share here", [0], 700, false],
    ["the bill grew on another till", [], 1200, true],
    ["a payment on another till", [0], 500, true],
  ];
  it.each(cases)("%s", (_n, paid, balance, want) => {
    expect(splitStale(split, new Set(paid), balance)).toBe(want);
  });
});

describe("splitNames", () => {
  it("names the three ways as the till offers them", () => {
    expect([splitNames.item, splitNames.evenly, splitNames.amount]).toEqual(["By item", "Equally", "By amount"]);
  });
});

describe("paid shares kept with how each was paid", () => {
  const byMethod = new Map([[0, "upi" as const]]);
  it("nextShare and splitStale read a map as well as a set", () => {
    expect(nextShare(split, byMethod)).toBe(1);
    expect(splitStale(split, byMethod, 700)).toBe(false);
  });
});

// The table of three from the design (T09): a cappuccino each for guests 1
// and 2, chai and toast for guest 3, and an idli vada of 110.00 shared by all.
const table = [line(1, 19000), line(2, 19000), line(3, 7000), line(4, 32000), line(5, 11000), line(6, 0)];
const answer: SplitResponse = {
  kind: "item",
  total: inr(88000),
  shares: [
    {
      payer: 0,
      amount: inr(22667),
      lines: [
        { line_id: 1, amount: inr(19000) },
        { line_id: 5, amount: inr(3667) },
      ],
    },
    {
      payer: 1,
      amount: inr(22667),
      lines: [
        { line_id: 2, amount: inr(19000) },
        { line_id: 5, amount: inr(3667) },
      ],
    },
    {
      payer: 2,
      amount: inr(42666),
      lines: [
        { line_id: 3, amount: inr(7000) },
        { line_id: 4, amount: inr(32000) },
        { line_id: 5, amount: inr(3666) },
      ],
    },
  ],
};

describe("shareLines", () => {
  it("is each line a share covers, with the server's part of it and how many share it", () => {
    expect(shareLines(answer, 2, table).map((g) => [g.line.id, g.amount?.minor, g.sharedBy])).toEqual([
      [3, 7000, 1],
      [4, 32000, 1],
      [5, 3666, 3],
    ]);
  });
  it("leaves out a line the order no longer has, and is empty for a payer with none", () => {
    expect(shareLines(answer, 0, table.slice(1)).map((g) => g.line.id)).toEqual([5]);
    expect(shareLines(shares("evenly", [100, 100]), 0, table)).toEqual([]);
  });
});

describe("draftLines", () => {
  const d = draft({ kind: "item", ways: 3, payers: { 1: [0], 2: [1], 3: [2], 4: [2], 5: [0, 1, 2] } });
  it("is the guest's lines from the draft, a shared one with the server's part", () => {
    expect(draftLines(d, table, 0, answer).map((g) => [g.line.id, g.amount?.minor, g.sharedBy])).toEqual([
      [1, 19000, 1],
      [5, 3667, 3],
    ]);
  });
  it("gives a line one guest has its whole figure before the server answers", () => {
    expect(draftLines(d, table, 2, undefined).map((g) => [g.line.id, g.amount?.minor])).toEqual([
      [3, 7000],
      [4, 32000],
      [5, undefined],
    ]);
  });
  it("shows no part when the last answer shares the line between other guests, as many of them", () => {
    const swapped = draft({ ...d, payers: { ...d.payers, 1: [0, 2], 3: [1], 5: [0, 1] } });
    // The last answer had line 1 on guests 0 and 1, and line 5 on guests 0 and 1 as the draft does.
    const asked: SplitResponse = {
      ...answer,
      shares: [
        {
          payer: 0,
          amount: inr(13167),
          lines: [
            { line_id: 1, amount: inr(9500) },
            { line_id: 5, amount: inr(5500) },
          ],
        },
        {
          payer: 1,
          amount: inr(14500),
          lines: [
            { line_id: 1, amount: inr(9500) },
            { line_id: 5, amount: inr(5500) },
          ],
        },
        { payer: 2, amount: inr(0), lines: [] },
      ],
    };
    // Line 1 is on guests 0 and 2 in the draft, on 0 and 1 in the answer: two either way, not the same two.
    expect(draftLines(swapped, table, 0, asked).find((g) => g.line.id === 1)?.amount).toBeUndefined();
    expect(draftLines(swapped, table, 0, asked).find((g) => g.line.id === 5)?.amount?.minor).toBe(5500);
  });
  it("shows no part for a shared line the last answer split another way", () => {
    const twoWays = draft({ ...d, payers: { ...d.payers, 5: [0, 1] } });
    expect(draftLines(twoWays, table, 0, answer).find((g) => g.line.id === 5)?.amount).toBeUndefined();
  });
  it("is nothing for another mode", () => {
    expect(draftLines(draft({}), table, 0, answer)).toEqual([]);
  });
});

describe("splitProgress", () => {
  const cases: [string, number[], number, number][] = [
    ["nothing paid", [], 0, 0],
    ["the first guest", [0], 22667, 25],
    ["two of three", [0, 2], 65333, 74],
    ["every share", [0, 1, 2], 88000, 100],
  ];
  it.each(cases)("%s", (_n, paid, taken, percent) => {
    expect(splitProgress(answer, new Set(paid))).toEqual({ taken, percent });
  });
  it("is nothing of a split of nothing", () => {
    expect(splitProgress(shares("evenly", [0]), new Set())).toEqual({ taken: 0, percent: 0 });
  });
});

describe("shareState", () => {
  const paid = new Set([0]);
  const cases: [string, number, number | null, string][] = [
    ["a share paid", 0, 1, "paid"],
    ["the share collected next", 1, 1, "next"],
    ["a share after it", 2, 1, "waiting"],
  ];
  it.each(cases)("%s", (_n, payer, current, want) => {
    expect(shareState(payer, paid, current)).toBe(want);
  });
});

describe("draftFor", () => {
  const byItem = draft({ kind: "item", ways: 3, payers: { 2: [0] } });
  it("keeps by item on a bill with nothing paid", () => {
    expect(draftFor(byItem, false)).toBe(byItem);
  });
  it("turns by item to equally once anything is paid, which the server would refuse, keeping the guests", () => {
    expect(draftFor(byItem, true)).toEqual({ ...byItem, kind: "evenly" });
  });
  it("leaves the other ways alone", () => {
    const evenly = draft({});
    expect(draftFor(evenly, true)).toBe(evenly);
  });
});
