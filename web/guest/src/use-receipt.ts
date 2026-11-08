// The receipt, and which bill it is the receipt of (ADR-240, ADR-241,
// ADR-511). The phone is told a bill's id while that bill is open, on the
// bill and on an order it placed, and keeps each one by table code, newest
// first. Once a bill is settled that id, with the table's code, is what its
// receipt is asked by, after the table has moved on to another bill too.

import { useQuery, type UseQueryResult } from "@tanstack/react-query";
import type { GuestReceiptResponse } from "../../shared/api-types";
import { billIdOf, billStorageKey, mergeKept, parseKeptBills, shownReceiptKey, withKept, type KeptBill } from "./receipt-logic";
import { readReceipt, readReceiptByLink } from "./use-guest";

/** The bills for the life of the page, when storage will not keep them. */
const unkept = new Map<string, readonly KeptBill[]>();

/** The bills this phone has seen at this table, newest first, while their receipts last. */
export function keptBills(code: string): readonly KeptBill[] {
  const page = unkept.get(code) ?? [];
  try {
    const stored = parseKeptBills(window.localStorage.getItem(billStorageKey(code)), Date.now());
    // With what the page kept: a write storage refused loses no bill.
    return page.length === 0 ? stored : mergeKept(stored, page);
  } catch {
    // Storage refused: what the page itself remembers is all there is.
    return page;
  }
}

/**
 * Remembers the bills the venue just named, given newest first as the
 * visit's orders are. Anything that is not a bill's id is ignored, and a
 * bill already kept is not written again.
 */
export function keepBills(code: string, ids: readonly (string | undefined)[]): void {
  const before = keptBills(code);
  const now = Date.now();
  // The oldest first, so the newest ends at the front.
  const after = [...ids].reverse().reduce<readonly KeptBill[]>((kept, id) => {
    const bill = billIdOf(id);
    return bill === null ? kept : withKept(kept, bill, now);
  }, before);
  if (after === before) return;
  unkept.set(code, after);
  try {
    window.localStorage.setItem(billStorageKey(code), JSON.stringify(after));
  } catch {
    // Kept for as long as the page, then.
  }
}

/** Remembers one bill the venue just named. */
export function keepBill(code: string, id: string | undefined): void {
  keepBills(code, [id]);
}

/** Which receipt the tab last asked for, for as long as the page: a reload stays on it. */
const shown = new Map<string, string>();

/** The receipt the bill's screen opened (GST-35): the receipt screen shows it. */
export function showReceipt(code: string, id: string): void {
  shown.set(code, id);
  try {
    window.sessionStorage.setItem(shownReceiptKey(code), id);
  } catch {
    // Kept for as long as the page, then.
  }
}

/** The receipt last asked for on this tab, or the newest bill the phone kept, or null. */
export function shownReceipt(code: string): string | null {
  try {
    const id = billIdOf(window.sessionStorage.getItem(shownReceiptKey(code)));
    if (id !== null) return id;
  } catch {
    // Storage refused: what the page itself remembers is all there is.
  }
  return shown.get(code) ?? keptBills(code)[0]?.id ?? null;
}

export function useReceipt(code: string, bill: string | null): UseQueryResult<GuestReceiptResponse> {
  return useQuery({
    queryKey: ["guest", "receipt", code, bill ?? ""],
    queryFn: ({ signal }) => readReceipt(code, bill ?? "", signal),
    enabled: bill !== null,
    // A credit note or a refund can still change it: read when it is opened
    // and when the phone comes back, never shown from an earlier look.
    refetchOnWindowFocus: true,
    staleTime: 0,
    gcTime: 0,
    retry: false,
  });
}

/** The receipt an e-bill link opens (ADR-460), read as a table's is: fresh each time it is opened. */
export function useReceiptByLink(link: string): UseQueryResult<GuestReceiptResponse> {
  return useQuery({
    queryKey: ["guest", "receipt-link", link],
    queryFn: ({ signal }) => readReceiptByLink(link, signal),
    refetchOnWindowFocus: true,
    staleTime: 0,
    gcTime: 0,
    retry: false,
  });
}
