// What the split needs besides the server (T09, Phase 19 Task 10). The shares
// themselves always come from POST /orders/{id}/split, which runs the
// domain's split package: nothing here divides money. This turns the panel's
// choices into that request, names the guests, lists each guest's lines with
// the server's part of each, says why a split cannot be completed yet, how
// much of it is paid, and when a split made earlier no longer matches the bill.

import type { Money, LineResponse, PaymentMethod, ShareResponse, SplitKind, SplitRequest, SplitResponse } from "../../../shared/api-types";

/** The most payers the server accepts in one split. */
export const maxWays = 20;

/**
 * The ways the till splits (D08a): by item, equally, custom amounts. The
 * server's by guest is not offered: a line here can have several guests,
 * which is what a seat's shared plate was.
 */
export type TillSplit = Exclude<SplitKind, "guest">;

/** A split's mode, as the till names it. By guest is named for a split made elsewhere. */
export const splitNames: Readonly<Record<SplitKind, string>> = {
  item: "By item",
  evenly: "Equally",
  amount: "By amount",
  guest: "By guest",
};

/** The shares paid on this device, and how each was. */
export type PaidShares = ReadonlyMap<number, PaymentMethod>;

/** Which shares are paid: a set, or the map of how each was. */
export type Paid = Pick<ReadonlySet<number>, "has" | "size">;

/** What the panel has chosen so far. Guests are 0-based. */
export interface SplitDraft {
  kind: TillSplit;
  ways: number;
  /** Custom amounts: each guest's amount in minor units, in order. */
  amounts: readonly number[];
  /** By item: line id to the guests sharing it. A line not here is nobody's yet. */
  payers: Readonly<Record<number, readonly number[]>>;
}

/**
 * The draft the split opens on: by item is for a bill with nothing paid (the
 * server refuses it after), so once anything is paid it becomes equally,
 * keeping the guests.
 */
export function draftFor(d: SplitDraft, partPaid: boolean): SplitDraft {
  return partPaid && d.kind === "item" ? { ...d, kind: "evenly" } : d;
}

/** The lines that cost something: a voided or comped line needs no payer. */
export function billed(lines: readonly LineResponse[]): LineResponse[] {
  return lines.filter((l) => l.due.minor > 0);
}

/** A line's guests. Guests past the count went when the count came down. */
export function payersOf(d: SplitDraft, lineId: number): number[] {
  return (d.payers[lineId] ?? []).filter((p) => p < d.ways);
}

/** The billed lines no guest has yet. */
export function unassigned(d: SplitDraft, lines: readonly LineResponse[]): LineResponse[] {
  return billed(lines).filter((l) => payersOf(d, l.id).length === 0);
}

/** Adds guests to a line. */
export function assign(d: SplitDraft, lineId: number, guests: readonly number[]): SplitDraft {
  const next = [...new Set([...payersOf(d, lineId), ...guests])].sort((a, b) => a - b);
  return { ...d, payers: { ...d.payers, [lineId]: next } };
}

/** Takes a guest off a line. With nobody left, the line is unassigned again. */
export function unassign(d: SplitDraft, lineId: number, guest: number): SplitDraft {
  return { ...d, payers: { ...d.payers, [lineId]: payersOf(d, lineId).filter((p) => p !== guest) } };
}

/**
 * The request for a draft, or null while there is nothing to ask. By item,
 * the server refuses a line with no payer, so the lines nobody has yet are
 * held on one payer past the guests: each guest's share is then the server's
 * figure while the split is still being made, and so is what is left over.
 */
export function requestFor(d: SplitDraft, lines: readonly LineResponse[], currency: string): SplitRequest | null {
  switch (d.kind) {
    case "evenly":
      return { kind: "evenly", ways: d.ways };
    case "amount":
      if (d.amounts.length === 0) return null;
      return { kind: "amount", amounts: d.amounts.map((minor) => ({ minor, currency })) };
    case "item": {
      const loose = unassigned(d, lines).length > 0;
      return {
        kind: "item",
        ways: loose ? d.ways + 1 : d.ways,
        items: billed(lines).map((l) => {
          const kept = payersOf(d, l.id);
          return { line_id: l.id, payers: kept.length > 0 ? kept : [d.ways] };
        }),
      };
    }
  }
}

/** The share holding the lines nobody has yet, when there are any. */
export function looseShare(d: SplitDraft, lines: readonly LineResponse[], split: SplitResponse): ShareResponse | undefined {
  if (d.kind !== "item" || unassigned(d, lines).length === 0) return undefined;
  return split.shares.find((s) => s.payer === d.ways);
}

/**
 * What the till calls a share. By amount, the server adds one payer after
 * those keyed for whatever they leave.
 */
export function payerLabel(kind: SplitKind, payer: number, amountsKeyed: number): string {
  if (kind === "amount" && payer === amountsKeyed) return "The rest";
  return `Guest ${payer + 1}`;
}

/** Why a draft cannot be completed yet, in the till's words; null when it can. */
export function splitBlock(d: SplitDraft, lines: readonly LineResponse[], split: SplitResponse | undefined): string | null {
  if (d.kind === "amount" && d.amounts.length === 0) return "Key what a guest pays, then add them.";
  if (d.kind === "item" && unassigned(d, lines).length > 0) return "Assign every item before completing the split.";
  if (!split) return "Working it out.";
  // A share of nothing cannot be paid, and would never read as paid.
  const empty = split.shares.find((s) => s.amount.minor <= 0);
  if (empty) return `${payerLabel(d.kind, empty.payer, d.amounts.length)} has nothing to pay. Give them an item or take a guest off.`;
  return null;
}

/** The first share not yet paid, or null when every one is. */
export function nextShare(split: SplitResponse, paid: Paid): number | null {
  return split.shares.find((s) => !paid.has(s.payer))?.payer ?? null;
}

/**
 * True when the shares left to pay no longer add up to what is owed: the
 * bill changed, or money was taken, somewhere other than this split. The
 * split is then wrong and must be made again.
 */
export function splitStale(split: SplitResponse, paid: Paid, balance: number): boolean {
  const left = split.shares.filter((s) => !paid.has(s.payer)).reduce((sum, s) => sum + s.amount.minor, 0);
  return left !== balance;
}

/** A line on a guest's card: what this guest pays of it, and between how many it is shared. */
export interface GuestLine {
  line: LineResponse;
  /** The server's figure for this guest's part; undefined until it has answered for the split as it is. */
  amount: Money | undefined;
  sharedBy: number;
}

/** The payers an answer has on a line, in order. */
function payersIn(split: SplitResponse, lineId: number): number[] {
  return split.shares.filter((s) => s.lines.some((l) => l.line_id === lineId)).map((s) => s.payer);
}

/** How many shares of an answer cover a line. */
function coveredBy(split: SplitResponse, lineId: number): number {
  return payersIn(split, lineId).length;
}

/** A share's part of a line, as the server answered. */
function partOf(split: SplitResponse | undefined, payer: number, lineId: number): Money | undefined {
  return split?.shares.find((s) => s.payer === payer)?.lines.find((l) => l.line_id === lineId)?.amount;
}

/** A split in use: the lines a share covers, each with the server's part of it. A line the order no longer has is left out. */
export function shareLines(split: SplitResponse, payer: number, lines: readonly LineResponse[]): GuestLine[] {
  const share = split.shares.find((s) => s.payer === payer);
  if (!share) return [];
  return share.lines.flatMap((part) => {
    const line = lines.find((l) => l.id === part.line_id);
    return line ? [{ line, amount: part.amount, sharedBy: coveredBy(split, part.line_id) }] : [];
  });
}

/**
 * A split by item being made: a guest's lines from the draft. A line the
 * guest has alone is its whole figure; a shared line's part is the server's,
 * once its last answer shares the line between the same guests (the paise land
 * where the domain puts them: the earlier guests carry the odd paisa).
 */
export function draftLines(d: SplitDraft, lines: readonly LineResponse[], payer: number, answer: SplitResponse | undefined): GuestLine[] {
  if (d.kind !== "item") return [];
  return billed(lines).flatMap((line) => {
    const payers = payersOf(d, line.id);
    if (!payers.includes(payer)) return [];
    const sharedBy = payers.length;
    // The answer's part is this guest's only while it shares the line between the same guests.
    const answered = answer !== undefined && payersIn(answer, line.id).join() === payers.join();
    const amount = sharedBy === 1 ? line.due : answered ? partOf(answer, payer, line.id) : undefined;
    return [{ line, amount, sharedBy }];
  });
}

/**
 * How much of a split is paid: the sum of the shares paid, and how far along
 * the bar is, in whole percent, rounded down so it is full only when every
 * share is paid.
 */
export function splitProgress(split: SplitResponse, paid: Paid): { taken: number; percent: number } {
  const taken = split.shares.filter((s) => paid.has(s.payer)).reduce((sum, s) => sum + s.amount.minor, 0);
  const total = split.total.minor;
  return { taken, percent: total > 0 ? Math.floor((taken * 100) / total) : 0 };
}

/** Where a share stands: paid, the one collected next, or waiting its turn. */
export type ShareState = "paid" | "next" | "waiting";

export function shareState(payer: number, paid: Paid, current: number | null): ShareState {
  if (paid.has(payer)) return "paid";
  return payer === current ? "next" : "waiting";
}
