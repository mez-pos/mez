// The codes on the tables, without React (backoffice-floor.md, ADR-243,
// ADR-244). A code is what a table's sticker says and a guest's only
// credential, so the words here are careful about what stops working.

import { ApiError } from "../../../shared/api";
import type { PickupCodeResponse, TableCodeResponse, TableCodesResponse } from "../../../shared/api-types";

/** How many tables guests cannot order from: no code on them. */
export function missingCount(list: Pick<TableCodesResponse, "tables">): number {
  return list.tables.filter((t) => t.code === "").length;
}

/** "All 12 tables have a code.", "3 of 12 tables have no code.", under the heading. */
export function codesSummary(list: Pick<TableCodesResponse, "tables">): string {
  const total = list.tables.length;
  const missing = missingCount(list);
  if (total === 0) return "No tables on the floor yet.";
  if (missing === 0) return total === 1 ? "The table has a code." : `All ${total} tables have a code.`;
  if (missing === total) return total === 1 ? "The table has no code." : `None of the ${total} tables has a code.`;
  return `${missing} of ${total} tables ${missing === 1 ? "has" : "have"} no code.`;
}

/** Whether the venue has said where guests reach it: without it nothing can be printed. */
export function canPrint(list: Pick<TableCodesResponse, "address">): boolean {
  return list.address !== "";
}

/**
 * Whether the pickup code can be shown or printed: only at a public address.
 * Ordering to collect is paid online, so a code on the venue's own Wi-Fi
 * (ADR-682) has no pickup code to put on the door.
 */
export function pickupPrints(list: Pick<TableCodesResponse, "address" | "local">): boolean {
  return canPrint(list) && !list.local;
}

/**
 * What the card says when the venue has no public address: mez Cloud gives
 * one the moment it is paired (ADR-320), so that is said first; a relay of
 * the venue's own is set up by whoever installed mez (BO-8).
 */
export const noAddressWords =
  "Guests have no address to reach this venue at yet, so there is nothing to print on a table. Connect it to mez Cloud, on the Devices screen, and the address comes with it. A venue on a relay of its own has it set up by whoever installed mez.";

/**
 * What the card says of codes that lead to this computer on the venue's own
 * network, there being no public address (Phase 20 Task 50a, ADR-682): they
 * work only on the Wi-Fi, with no internet, and stop if the computer's
 * address changes. Without the address itself there is nothing to say.
 */
export function localWords(address: string): string {
  const host = hostOf(address);
  return `These codes work on this venue's Wi-Fi only: they open this computer, at ${host}, where a guest's phone on the Wi-Fi orders with no internet needed. If this computer's address changes, print them again; a fixed address for it on the router keeps it. With mez Cloud, guests can order from anywhere.`;
}

/** The line a printed card adds under its ask when its code works only on the venue's Wi-Fi. */
export const wifiFirst = "First join our Wi-Fi.";

/**
 * A code as it is read out or checked against a sticker: in three groups of
 * four. The code itself has no spaces; this is only how it is shown.
 */
export function codeText(code: string): string {
  return code.replace(/(.{4})(?=.)/g, "$1 ");
}

/** How many cards the sheet puts on a page of A4: two across, three down. */
export const CARDS_PER_PAGE = 6;

/** How many tables have a code to print. */
export function printableCount(list: Pick<TableCodesResponse, "tables">): number {
  return list.tables.length - missingCount(list);
}

/** "12 cards on 2 pages.", for the print dialog. count is every card, the door's among them when there is one. */
export function sheetSummary(count: number, door = false): string {
  if (count === 0) return "No table has a code to print.";
  const pages = Math.ceil(count / CARDS_PER_PAGE);
  const paper = `${count} ${count === 1 ? "card" : "cards"} on ${pages} ${pages === 1 ? "page" : "pages"} of A4`;
  if (!door) return `${paper}.`;
  return count === 1 ? `${paper}: the one for the door.` : `${paper}, one of them for the door.`;
}

/**
 * Where a card says the code leads, for a guest to recognise: the venue's
 * own host and nothing after it. The whole address is in the picture; this
 * is so a guest can see whose it is before they scan. Empty for an address
 * that is not one.
 */
export function hostOf(url: string): string {
  try {
    return new URL(url).host;
  } catch {
    return "";
  }
}

/** What a row can do. A table with no code can only be given one. */
export type CodeAction = "show" | "renew" | "revoke" | "give";

/**
 * How ordering to collect stands (ADR-252): no code; a code guests can
 * order by; or a code that leads to "not taking orders", at a venue where
 * guests cannot pay online.
 */
export type PickupState = "none" | "on" | "no_orders";

export function pickupState(pickup: Pick<PickupCodeResponse, "code" | "ordering">): PickupState {
  if (pickup.code === "") return "none";
  return pickup.ordering ? "on" : "no_orders";
}

/** What the card says of a pickup code at a venue with no way to pay online. */
export const pickupOffWords =
  "Guests cannot pay online here, so this code leads to a page that says the venue is not taking orders to collect. Paying online needs the venue's own account with a payment gateway, which whoever installed mez sets up. Until then it is not on the sheet to print.";

/**
 * What renewing or turning off the pickup code asks first. It stops the code
 * on the door. A guest who has paid keeps the code they are called by: it is
 * on their phone and on the ticket. What they lose is the phone following
 * the order.
 */
export function pickupConfirmWords(action: "renew" | "revoke"): ConfirmWords {
  const paid = "Guests who have already paid keep the code they are called by, but their phones can no longer follow the order.";
  if (action === "renew") {
    return {
      title: "Renew the code for ordering to collect?",
      body: `The code on the door stops working at once, and so does any photo of it. A guest in the middle of ordering loses their place. ${paid} Print the new code and replace the one on the door.`,
      confirm: "Renew the code",
      done: "Ordering to collect has a new code. Print it and replace the one on the door.",
    };
  }
  return {
    title: "Turn off ordering to collect?",
    body: `Nobody can order to collect by phone until you make a code again. The code on the door stops working at once. ${paid}`,
    confirm: "Turn the code off",
    done: "Nobody can order to collect by phone.",
  };
}

export function actionsFor(table: Pick<TableCodeResponse, "code">, printable: boolean): CodeAction[] {
  if (table.code === "") return ["give"];
  return printable ? ["show", "renew", "revoke"] : ["renew", "revoke"];
}

export const actionLabels: Readonly<Record<CodeAction, string>> = {
  show: "Show the QR code",
  renew: "Renew the code",
  revoke: "Turn the code off",
  give: "Give it a code",
};

export interface ConfirmWords {
  readonly title: string;
  readonly body: string;
  readonly confirm: string;
  readonly done: string;
}

/**
 * What renewing or turning off asks before it is done. Both stop a sticker
 * that may be on a table now, and whatever a guest at that table has open.
 */
export function confirmWords(action: "renew" | "revoke", tableName: string): ConfirmWords {
  if (action === "renew") {
    return {
      title: `Renew the code for ${tableName}?`,
      body: "The code on the table stops working at once, and so does any photo of it. A guest ordering from that table now loses their place. Print the new code and put it on the table.",
      confirm: "Renew the code",
      done: `${tableName} has a new code. Print it and replace the one on the table.`,
    };
  }
  return {
    title: `Turn off the code for ${tableName}?`,
    body: "Nobody can order from this table by phone until you give it a code again. The code on the table stops working at once, and a guest ordering from it now loses their place.",
    confirm: "Turn the code off",
    done: `${tableName} takes no orders by phone.`,
  };
}

/** Why something to do with the codes failed, in words to act on. */
export function codesProblem(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.code === "no_public_url") return noAddressWords;
    if (error.code === "table_not_found") return "That table is no longer on the floor. The list has been read again.";
    if (error.code === "forbidden" || error.status === 403) return "Your role cannot change the tables' codes.";
    if (error.unreachable) return "Can't reach the server. Check the connection and try again.";
  }
  return "That did not work. Try again.";
}
