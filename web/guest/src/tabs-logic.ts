// What another tab of the same phone changed (EG-6, ADR-666). A guest who
// scanned the code twice has two tabs on one cart: the cart, its note and
// the orders placed are kept in the phone's local storage, and each tab
// takes up what the other leaves there, so an order placed in one empties
// the cart in the other and is listed in both. The browser tells a tab of
// every change another tab makes; this says which of them are for a key.

import { noteOf } from "./note-logic";

/** A storage change, as much of a StorageEvent as is read here. */
export interface StorageChange {
  /** The key changed; null when the whole storage was cleared. */
  readonly key: string | null;
  readonly newValue: string | null;
  readonly storageArea: unknown;
}

/**
 * What another tab left under `key` in `local`: its new text, or null when
 * it removed it or cleared the storage; undefined for a change to another
 * key or to another storage (a session's, which is the tab's own).
 */
export function changedBy(change: StorageChange, key: string, local: unknown): string | null | undefined {
  if (change.storageArea !== local) return undefined;
  if (change.key === null) return null;
  return change.key === key ? change.newValue : undefined;
}

/**
 * The order's note after another tab left `theirs`: the text being typed
 * here, where it says the same note, else theirs as a note. The other tab
 * keeps what was typed; taken as it is kept (trimmed), it would come back
 * here without the space just typed, and a note of two words could not be
 * typed with a second tab open.
 */
export function noteFromOtherTab(typed: string, theirs: string | null): string {
  const next = noteOf(theirs);
  return noteOf(typed) === next ? typed : next;
}
