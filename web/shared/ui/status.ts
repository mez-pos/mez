// Every status a StatusChip can show, as data: the tone it takes and the word
// it says. A chip takes one of these keys, never free text, so a screen cannot
// invent "Almost ready" in a colour nobody agreed on.
//
// The server's vocabularies are Records over the generated unions, so a status
// added in Go fails the TypeScript build here until it has a tone and a word.
// Tones follow docs/design/tokens.md: green, red and blue describe a state,
// mustard (warning) asks; Late is red (ADR-425).

import type { DayStatus, LineStatus, OrderStatus, PaymentStatus, PrintJobState, TableStatus, TunnelState } from "../api-types";

export type ChipTone = "neutral" | "success" | "warning" | "danger" | "info" | "ink";

export interface ChipSpec {
  readonly tone: ChipTone;
  readonly word: string;
  /** Voided things stay visible forever, struck through (docs/02-domain.md). */
  readonly struck?: true;
  /** Drawn as a solid fill, not a tint: a table paid in full, which must never read as Free (TBS-24). */
  readonly solid?: true;
}

/** A kitchen ticket's stages in the board's words (tokens.md, "A kitchen card"). Not a server enum. */
export type KitchenStatus = "new" | "preparing" | "ready" | "late" | "void";

export const kitchenStatuses: Readonly<Record<KitchenStatus, ChipSpec>> = {
  new: { tone: "warning", word: "New" },
  preparing: { tone: "info", word: "Preparing" },
  ready: { tone: "success", word: "Ready" },
  late: { tone: "danger", word: "Late" },
  // Red, as the board's VOID chip, and not struck: the word is read across the pass (KDS-13).
  void: { tone: "danger", word: "Void" },
};

export const orderStatuses: Readonly<Record<OrderStatus, ChipSpec>> = {
  open: { tone: "neutral", word: "Open" },
  held: { tone: "info", word: "Held" },
  settling: { tone: "warning", word: "Settling" },
  closed: { tone: "success", word: "Closed" },
  reopened: { tone: "warning", word: "Reopened" },
};

export const paymentStatuses: Readonly<Record<PaymentStatus, ChipSpec>> = {
  pending: { tone: "warning", word: "Pending" },
  captured: { tone: "success", word: "Paid" },
  voided: { tone: "neutral", word: "Voided", struck: true },
  refunded: { tone: "danger", word: "Refunded" },
};

export const lineStatuses: Readonly<Record<LineStatus, ChipSpec>> = {
  active: { tone: "neutral", word: "Active" },
  voided: { tone: "neutral", word: "Void", struck: true },
  comped: { tone: "info", word: "Comped" },
};

// A print job's words are about the paper, not the queue: staff need to
// know whether the guest has their receipt (ADR-081).
export const printStatuses: Readonly<Record<PrintJobState, ChipSpec>> = {
  queued: { tone: "neutral", word: "Waiting" },
  printing: { tone: "info", word: "Printing" },
  done: { tone: "success", word: "Printed" },
  failed: { tone: "warning", word: "Retrying" },
  dead: { tone: "danger", word: "Not printed" },
  // Let go by a person, or with a test page's printer (ADR-508): nothing to see to.
  cancelled: { tone: "neutral", word: "Cancelled" },
};

// A job held by a restore (EO-16, ADR-692): not "Not printed", for it may
// have printed before the failure; a decision waiting, not a fault.
const heldByRestore: ChipSpec = { tone: "warning", word: "Held" };

// A table's turn (terminal-floor.md, ADR-086). The words are the floor's:
// staff say a table is paying or needs clearing, not that it is settling
// or dirty. The tones are tokens.md's "Tables' six states", one per state:
// free is green, seated is blue, a table with an order on it is ink (an
// outline: red is Late, ADR-425, ADR-440), paying is mustard and one to
// clear is the cleaning grey.
export const tableStatuses: Readonly<Record<TableStatus, ChipSpec>> = {
  free: { tone: "success", word: "Free" },
  seated: { tone: "info", word: "Seated" },
  ordered: { tone: "ink", word: "Ordered" },
  settling: { tone: "warning", word: "Paying" },
  dirty: { tone: "neutral", word: "To clear" },
};

/**
 * A table whose bill is paid in full while the party may still sit at it
 * (ADR-372): settling in its turn, with nothing owed. "Paying" there told the
 * floor money was still to come (ADR-383).
 */
export const paidTable: ChipSpec = { tone: "success", word: "Paid", solid: true };

/** Whether a table in its turn is paid in full: settling, and nothing owed. */
export function tablePaid(t: { readonly status: TableStatus; readonly balance?: { readonly minor: number } }): boolean {
  return t.status === "settling" && t.balance !== undefined && t.balance.minor === 0;
}

/** A table's chip: Paid for one settling with nothing owed, its turn's word otherwise. */
export function tableChip(status: TableStatus, paid = false): ChipSpec {
  return paid && status === "settling" ? paidTable : tableStatuses[status];
}

// An order on the day's list (D09), in the list's words. Open is the
// pending mustard: it still wants its bill. Joined is an order that ended
// by going onto another table's bill (ADR-644): nothing was voided, so it
// is not struck, and nothing is owed on it, so it is calm.
export const dayStatuses: Readonly<Record<DayStatus, ChipSpec>> = {
  open: { tone: "warning", word: "Open" },
  paid: { tone: "success", word: "Paid" },
  refunded: { tone: "danger", word: "Refunded" },
  voided: { tone: "neutral", word: "Voided", struck: true },
  joined: { tone: "neutral", word: "Joined" },
};

// Where a stock item stands (D12, D19). Low, at or under its level, is the
// pending mustard; none left is the alarm. Below zero is none left too, as
// the ledger has it, and says so rather than Out: more was sold than was
// received, and a count is what it wants (EB-17, Phase 20 Task 49a).
export type StockLevel = "ok" | "low" | "out" | "below";

export const stockLevels: Readonly<Record<StockLevel, ChipSpec>> = {
  ok: { tone: "success", word: "Healthy" },
  low: { tone: "warning", word: "Low" },
  out: { tone: "danger", word: "Out" },
  below: { tone: "danger", word: "Below zero" },
};

// A menu item in the back office's list (D18). Sold out is for the rest of
// the trading day (ADR-109); retired is off every till until brought back.
export type MenuItemState = "active" | "sold_out" | "retired";

export const menuItemStates: Readonly<Record<MenuItemState, ChipSpec>> = {
  active: { tone: "success", word: "Active" },
  sold_out: { tone: "warning", word: "Sold out" },
  retired: { tone: "neutral", word: "Retired" },
};

// A staff member on the back office's list (D20). Deactivated is off the
// sign-in screen until brought back; their name stays on what they did.
// Locked is too many wrong PINs (ADR-260): off the sign-in screen too, until
// someone who can manage staff unlocks them.
export type StaffState = "active" | "off" | "locked";

export const staffStates: Readonly<Record<StaffState, ChipSpec>> = {
  active: { tone: "success", word: "Active" },
  off: { tone: "neutral", word: "Deactivated" },
  locked: { tone: "danger", word: "Locked" },
};

// A paired device on the back office's list. Quiet is one not heard from
// for a day: a till in a drawer, or one that is off. Locked is one too many
// wrong PINs were typed on, for a while (ADR-610). Revoked is for good.
export type DeviceState = "in_service" | "quiet" | "locked" | "revoked";

export const deviceStates: Readonly<Record<DeviceState, ChipSpec>> = {
  in_service: { tone: "success", word: "In service" },
  quiet: { tone: "warning", word: "Quiet" },
  locked: { tone: "danger", word: "Locked" },
  revoked: { tone: "neutral", word: "Revoked" },
};

// The venue's link to the relay, which is how a guest's phone reaches it.
// Off is a venue that has not set one up, which is most of them and no
// fault. Refused and replaced are the two that will not mend by waiting.
// Not carried is the relay turning the venue away with its key in order: a
// date that has passed, or a relay that was never told to carry it.
export const tunnelStates: Readonly<Record<TunnelState, ChipSpec>> = {
  off: { tone: "neutral", word: "Not set up" },
  connecting: { tone: "info", word: "Connecting" },
  connected: { tone: "success", word: "Connected" },
  waiting: { tone: "warning", word: "Reconnecting" },
  refused: { tone: "danger", word: "Key refused" },
  not_entitled: { tone: "danger", word: "Not carried" },
  replaced: { tone: "danger", word: "In use elsewhere" },
  stopped: { tone: "neutral", word: "Stopped" },
};

/**
 * Whether the back office can be opened away from the venue (ADR-306). Off
 * is how nearly every venue is, and no fault. Unreachable is on, with the
 * relay it goes through not reached.
 */
export type RemoteState = "off" | "on" | "unreachable";

export const remoteStates: Readonly<Record<RemoteState, ChipSpec>> = {
  off: { tone: "neutral", word: "Only at the venue" },
  on: { tone: "success", word: "Open" },
  unreachable: { tone: "warning", word: "Not reachable" },
};

/**
 * Where a venue stands with mez Cloud (ADR-313, ADR-351), as its owner's
 * account area shows it: the same words as the Devices card's cloud line.
 * New is a venue added and never paired. Cancelled is still carried to the
 * day paid to, and no alarm; stopped is the relay turning it away.
 */
export type CloudState = "new" | "trial" | "active" | "grace" | "suspended" | "cancelled" | "closed";

export const cloudStates: Readonly<Record<CloudState, ChipSpec>> = {
  new: { tone: "neutral", word: "Not paired yet" },
  trial: { tone: "info", word: "Free trial" },
  active: { tone: "success", word: "Paid" },
  grace: { tone: "warning", word: "Payment due" },
  suspended: { tone: "danger", word: "Stopped" },
  cancelled: { tone: "neutral", word: "Cancelled" },
  closed: { tone: "neutral", word: "Closed" },
};

/** What a StatusChip is given: which vocabulary, and a value from it. */
export type ChipStatus =
  | { readonly kind: "kitchen"; readonly status: KitchenStatus }
  | { readonly kind: "order"; readonly status: OrderStatus }
  | { readonly kind: "payment"; readonly status: PaymentStatus }
  | { readonly kind: "line"; readonly status: LineStatus }
  // held: a job held when the venue was restored, which may have printed before the failure (ADR-692).
  | { readonly kind: "print"; readonly status: PrintJobState; readonly held?: boolean }
  | { readonly kind: "table"; readonly status: TableStatus; readonly paid?: boolean }
  | { readonly kind: "day"; readonly status: DayStatus }
  | { readonly kind: "stock"; readonly status: StockLevel }
  | { readonly kind: "menu"; readonly status: MenuItemState }
  | { readonly kind: "staff"; readonly status: StaffState }
  | { readonly kind: "device"; readonly status: DeviceState }
  | { readonly kind: "tunnel"; readonly status: TunnelState }
  | { readonly kind: "remote"; readonly status: RemoteState }
  | { readonly kind: "cloud"; readonly status: CloudState };

export function chipSpec(chip: ChipStatus): ChipSpec {
  switch (chip.kind) {
    case "kitchen":
      return kitchenStatuses[chip.status];
    case "order":
      return orderStatuses[chip.status];
    case "payment":
      return paymentStatuses[chip.status];
    case "line":
      return lineStatuses[chip.status];
    case "print":
      return chip.held && chip.status === "dead" ? heldByRestore : printStatuses[chip.status];
    case "table":
      return tableChip(chip.status, chip.paid);
    case "day":
      return dayStatuses[chip.status];
    case "stock":
      return stockLevels[chip.status];
    case "menu":
      return menuItemStates[chip.status];
    case "staff":
      return staffStates[chip.status];
    case "device":
      return deviceStates[chip.status];
    case "tunnel":
      return tunnelStates[chip.status];
    case "remote":
      return remoteStates[chip.status];
    case "cloud":
      return cloudStates[chip.status];
  }
}
