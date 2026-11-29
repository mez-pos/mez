// Needs attention (Phase 19 Task 17c1, B1): problems before praise. What
// is wrong now, from reads the back office already makes, each in words
// with what it means and the screen where it is fixed; then what was
// checked and is fine. The order is what costs the venue most: a printer
// the kitchen's tickets go to, then a table waiting too long (Task 17c2),
// then a restore not yet read (ADR-690), then the backup, then the stock,
// then the menu, then a newer mez (ADR-659).

import type {
  BackupOffer,
  BackupResponse,
  DayOrderResponse,
  EditorItem,
  PrinterResponse,
  PrintersResponse,
  RestoreResponse,
  StockItem,
  VersionResponse,
  WaitingOrderResponse,
  WaitingResponse,
} from "../../../shared/api-types";
import { causeShort, invoiceCount, salesDays, type AtRisk } from "../../../shared/backup-words";
import { formatMoney } from "../../../shared/money";
import { versionText } from "../../../shared/venue-text";
import { orderNumberText } from "../../../shared/order-number";
import { formatQty } from "../../../shared/stock-qty";
import { venueDate, venueDateTime, venueTime } from "../../../shared/venue-clock";
import { destinationText } from "../settings/backup-logic";
import { restoreNeedLine, unreadRestores } from "../settings/restore-words";
import { reorderRows } from "../stock/levels-logic";

export type NeedKind = "printer" | "table" | "restored" | "backup" | "stock" | "sold_out" | "update";
export type NeedTone = "danger" | "warning" | "neutral";

/** One thing that needs someone. */
export interface Need {
  key: string;
  kind: NeedKind;
  tone: NeedTone;
  /** What is wrong: "Kitchen printer is not answering". */
  title: string;
  /** What it means, and what to do. */
  line: string;
  /** The back office path where it is fixed; null where that is not in the back office, as a table waiting is the kitchen's. */
  href: string | null;
  /** How many problems the row stands for, where it is more than one: "3 more are waiting too long". */
  count?: number;
}

/**
 * When something happened, as a problem's line says it: the time alone on
 * the venue's today, "11:40 PM", and with its date otherwise, "31 Oct 2026,
 * 11:40 PM", so a printer down since Saturday does not read as since last
 * night.
 */
export function whenText(iso: string, now: number, timezone: string | null): string {
  return venueDate(iso, timezone) === venueDate(new Date(now), timezone) ? venueTime(iso, timezone) : venueDateTime(iso, timezone);
}

/** "Oat milk", "Oat milk and Idli batter", "Oat milk, Idli batter and 3 more". */
export function namesText(names: readonly string[]): string {
  if (names.length <= 1) return names[0] ?? "";
  if (names.length === 2) return `${names[0]} and ${names[1]}`;
  return `${names[0]}, ${names[1]} and ${names.length - 2} more`;
}

/** A printer's name as the subject of a sentence: "Kitchen printer", "Bar printer", "Epson printer". */
function printerName(name: string): string {
  return /printer/i.test(name) ? name : `${name} printer`;
}

/** What a printer puts on paper: "Kitchen and Bar tickets and bills", "Bills", "Its jobs". */
function printsText(p: Pick<PrinterResponse, "stations" | "is_receipt">, stations: PrintersResponse["stations"]): string {
  const names = p.stations.map((code) => stations.find((s) => s.code === code)?.name ?? code);
  const tickets = names.length > 0 ? `${namesText(names)} tickets` : "";
  if (tickets && p.is_receipt) return `${tickets} and bills`;
  if (tickets) return tickets;
  return p.is_receipt ? "Bills" : "Its jobs";
}

/**
 * A printer in use whose last failure is after its last print, whatever is
 * queued behind: its newest job often waits its turn behind one being tried
 * again, so the newest says nothing (ADR-361's rule).
 */
export function isNotAnswering(p: Pick<PrinterResponse, "active" | "last_printed_at" | "last_failed_at">): boolean {
  if (!p.active || !p.last_failed_at) return false;
  return !p.last_printed_at || Date.parse(p.last_failed_at) > Date.parse(p.last_printed_at);
}

/**
 * Each printer not answering: what is not reaching paper and since when,
 * the last try in the queue's own words, and whether a person must retry a
 * job the queue gave up on.
 */
export function printerNeeds(data: Pick<PrintersResponse, "printers" | "stations">, time: (iso: string) => string): Need[] {
  return data.printers.filter(isNotAnswering).map((p) => {
    const what = printsText(p, data.stations);
    const since = p.last_printed_at ? `${what} have not printed since ${time(p.last_printed_at)}.` : `${what} have never printed on it.`;
    const last = `Last try at ${time(p.last_failed_at!)}${p.failure ? `: ${p.failure.replace(/\.$/, "")}` : ""}.`;
    const retry = p.given_up ? " A job was given up: retry it in Printers." : "";
    return {
      key: `printer-${p.id}`,
      kind: "printer",
      tone: "danger",
      title: `${printerName(p.name)} is not answering`,
      line: `${since} ${last}${retry}`,
      href: "/printers",
    };
  });
}

/** "Those sales and their 212 invoices", "Those sales": what the counts are, said after the days. */
function thoseSales(risk: AtRisk): string {
  return risk.invoices > 0 ? `Those sales and their ${invoiceCount(risk.invoices)}` : "Those sales";
}

/**
 * The backup when it is not well: off, or failing. Where the server could
 * count it, the title says how many days of sales no backup holds and the
 * line their invoices (ADR-557 point 3, ADR-560); where it could not, the
 * words are as they were. Its note at the sidebar's foot says it on every
 * screen; here it is a problem among the others, and as they are, it stands
 * until it is put right.
 */
export function backupNeed(
  b: { status: Pick<BackupResponse["status"], "state" | "last_synced_at" | "cause">; offer?: BackupOffer } | undefined,
  risk: AtRisk | null | undefined,
  time: (iso: string) => string,
): Need | null {
  if (!b) return null;
  const href = "/settings/backup";
  const lost = risk ?? null;
  const are = (days: number) => (days === 1 ? "is" : "are");
  if (b.status.state === "off" && b.offer) {
    // Off since a restore, which keeps where it came from to offer and does not turn it on (ADR-694, ADR-278).
    const where = destinationText(b.offer) ?? "its backup";
    const alone = lost ? `${thoseSales(lost)} are on this computer alone. ` : "";
    return {
      key: "backup",
      kind: "backup",
      tone: "warning",
      title: lost ? `Backups are off since the restore: ${salesDays(lost.days)} ${are(lost.days)} not backed up` : "Backups are off since the restore",
      line: `${alone}It was restored from ${where} at ${time(b.offer.restored_at)}: Settings backs up there again in one press, if the computer it came from is not selling on it.`,
      href,
    };
  }
  if (b.status.state === "off") {
    return {
      key: "backup",
      kind: "backup",
      tone: "warning",
      ...(lost
        ? {
            title: `${salesDays(lost.days)} ${are(lost.days)} not backed up`,
            line: `${thoseSales(lost)} are on this computer alone: if its disk fails, they go with it. Set it up in Settings.`,
          }
        : {
            title: "Nothing is being backed up",
            line: "If this computer's disk fails, the sales, menu and settings go with it. Set it up in Settings.",
          }),
      href,
    };
  }
  if (b.status.state === "failing") {
    // Where the server counted it, its time: a destination that lost what it had holds no copy, though its
    // status still says when it last reached it (ADR-557 point 5).
    const since = lost ? lost.since : (b.status.last_synced_at ?? null);
    const last = since ? `It last had everything at ${time(since)}.` : lost ? "Nothing it holds now has everything." : "It has not had everything yet.";
    // The cause where mez can name it (ADR-660), and then Settings for what to do, not for why.
    const short = causeShort(b.status.cause);
    const why = short ? `${short} Settings says what to do.` : "See why in Settings.";
    return {
      key: "backup",
      kind: "backup",
      tone: "danger",
      title: lost ? `The backup is failing: ${salesDays(lost.days)} ${are(lost.days)} not in it` : "The backup is failing",
      line: lost ? `${last} ${thoseSales(lost)} are on this computer alone. ${why}` : `${last} ${why}`,
      href,
    };
  }
  return null;
}

/**
 * Each restore nobody has read (ADR-690): the venue came back from its
 * backup, and what was sold after the backup was last written is not in
 * mez. It stands until someone who may change the settings reads it on Tax
 * and numbering, where it is said in full.
 */
export function restoreNeeds(restores: readonly RestoreResponse[], time: (iso: string) => string): Need[] {
  return unreadRestores(restores).map((r) => ({
    key: `restore-${r.id}`,
    kind: "restored",
    tone: "warning",
    title: "The venue was restored from its backup",
    line: `Restored at ${time(r.restored_at)}. ${restoreNeedLine(r)}`,
    href: "/settings/tax",
  }));
}

/** What one short ingredient has: none, more sold than received (EB-17), or how much. */
function leftText(it: StockItem): string {
  if (it.on_hand < 0) return `${it.name}: sold more than was received`;
  return it.on_hand === 0 ? `${it.name}: none left` : `${it.name}: ${formatQty(it.on_hand, it.unit)} left`;
}

/** What is low or out, as one problem: what has none left first, each with what is left; counted as the Inventory screen counts (isShort). */
export function stockNeed(items: readonly StockItem[]): Need | null {
  const low = reorderRows(items);
  if (low.length === 0) return null;
  const out = low.filter((it) => it.on_hand <= 0).length;
  const state = out === low.length ? "out" : out === 0 ? "low" : "low or out";
  const verb = low.length === 1 ? "is" : "are";
  const left = low.slice(0, 2).map(leftText);
  const more = low.length > 2 ? ` And ${low.length - 2} more in Inventory.` : "";
  return {
    key: "stock",
    kind: "stock",
    tone: out > 0 ? "danger" : "warning",
    title: `${namesText(low.map((it) => it.name))} ${verb} ${state}`,
    line: `${left.join(". ")}.${more}`,
    href: "/stock",
  };
}

/** The dishes sold out now, as one problem, with when they are back; one alone links straight to it. */
export function soldOutNeed(
  items: readonly Pick<EditorItem, "id" | "name" | "active" | "sold_out_until">[],
  now: number,
  time: (iso: string) => string,
): Need | null {
  const out = items
    .filter((it) => it.active && it.sold_out_until && Date.parse(it.sold_out_until) > now)
    .sort((a, b) => Date.parse(a.sold_out_until!) - Date.parse(b.sold_out_until!) || a.name.localeCompare(b.name));
  if (out.length === 0) return null;
  const first = out[0]!;
  const back =
    out.length === 1
      ? `Back on sale at ${time(first.sold_out_until!)}, or sooner from Menu.`
      : `The first is back on sale at ${time(first.sold_out_until!)}, or sooner from Menu.`;
  return {
    key: "sold-out",
    kind: "sold_out",
    tone: "neutral",
    title: `${namesText(out.map((it) => it.name))} ${out.length === 1 ? "is" : "are"} sold out`,
    line: back,
    href: out.length === 1 ? `/menu?item=${first.id}` : "/menu",
  };
}

/** An order as a sentence names it: "Table 3" for a table named in figures, "Patio 2", "#0142" with no table. */
export function waitName(o: Pick<WaitingOrderResponse, "table" | "number">): string {
  if (o.table) return /^\d+$/.test(o.table) ? `Table ${o.table}` : o.table;
  return orderNumberText(o.number) || "An order";
}

/** How long, in words: "1 minute", "37 minutes", "1 h 05 min". */
export function waitedText(ms: number): string {
  const minutes = Math.max(0, Math.floor(ms / 60_000));
  if (minutes < 60) return minutes === 1 ? "1 minute" : `${minutes} minutes`;
  return `${Math.floor(minutes / 60)} h ${String(minutes % 60).padStart(2, "0")} min`;
}

/** How many waiting orders have a row each; past it, the rest are one row. */
const waitRows = 3;

/**
 * Each order waiting too long (ADR-473): a ticket late in the kitchen by its
 * station's own minutes. Said by its table and how long since the late
 * ticket went in, with where the rest of the order is. The kitchen's board
 * is where it is put right, so the row opens nothing here. Past three, the
 * two waiting longest and one row for the rest.
 */
export function waitingNeeds(w: Pick<WaitingResponse, "at" | "orders" | "more">): Need[] {
  const at = Date.parse(w.at);
  const row = (o: WaitingOrderResponse): Need => {
    const inKitchen = [...o.late, ...o.cooking.filter((s) => !o.late.includes(s))];
    const parts = [
      inKitchen.length > 0 ? `still with ${namesText(inKitchen)}` : "",
      o.at_pass.length > 0 ? `on the pass from ${namesText(o.at_pass)}` : "",
      o.held > 0 ? "a later course is held" : "",
    ].filter(Boolean);
    const line = parts.join("; ");
    return {
      key: `table-${o.id}`,
      kind: "table",
      tone: "danger",
      title: `${waitName(o)} has waited ${waitedText(at - Date.parse(o.since))}`,
      line: `${line.charAt(0).toUpperCase()}${line.slice(1)}.`,
      href: null,
    };
  };
  if (w.orders.length <= waitRows && !w.more) return w.orders.map(row);
  // Past three, or where more were in the kitchen than the server read: the
  // two waiting longest, and one row for the rest that says which it is.
  const shown = w.orders.slice(0, waitRows - 1);
  const rest = w.orders.length - shown.length;
  const title = rest > 0 ? `${w.more ? "At least " : ""}${rest} more ${rest === 1 ? "is" : "are"} waiting too long` : "More may be waiting too long";
  return [
    ...shown.map(row),
    {
      key: "tables-more",
      kind: "table",
      tone: "danger",
      title,
      line: w.more ? "More orders are in the kitchen than are read here: each station's board shows its own." : "Each is late on its station's board.",
      href: null,
      count: Math.max(rest, 1),
    },
  ];
}

/** What was read for Needs attention: undefined where the role may not read it, or it has not come. */
export interface Checked {
  printers?: Pick<PrintersResponse, "printers" | "stations">;
  /** The backup, and where the venue was restored from while that is offered (ADR-694). */
  backup?: Pick<BackupResponse, "status" | "offer">;
  /** What no backup holds, where it was counted (ADR-560): null where nothing is at risk or it was not read. */
  backupRisk?: AtRisk | null;
  stock?: readonly StockItem[];
  menu?: readonly Pick<EditorItem, "id" | "name" | "active" | "sold_out_until">[];
  waiting?: Pick<WaitingResponse, "at" | "orders" | "more">;
  /** The venue's restores, read and not (ADR-690). */
  restores?: readonly RestoreResponse[];
  /** The server's version, and a newer release where the relay named one (ADR-659). */
  release?: Pick<VersionResponse, "version" | "newer">;
}

/**
 * A newer mez, where mez Cloud named one (ADR-659): not a fault, so last
 * and quiet, and it stands until this computer runs it. Settings has the
 * release's page. Nothing is said where no release was named: that is not
 * "up to date", only unknown.
 */
export function updateNeed(r: Pick<VersionResponse, "version" | "newer"> | undefined): Need | null {
  if (!r?.newer) return null;
  return {
    key: "update",
    kind: "update",
    tone: "neutral",
    title: `${versionText(r.newer.version)} is out`,
    // Settings links to the release's page only where the server gave one it may show.
    line: `This computer runs ${r.version.replace(/^v/, "")}. ${r.newer.url ? "Settings links to what changed. " : ""}Upgrade outside service hours, with the backup checked first.`,
    href: "/settings",
  };
}

/** Every problem, in the order they cost the venue. */
export function needs(c: Checked, now: number, time: (iso: string) => string): Need[] {
  return [
    ...(c.printers ? printerNeeds(c.printers, time) : []),
    ...(c.waiting ? waitingNeeds(c.waiting) : []),
    ...(c.restores ? restoreNeeds(c.restores, time) : []),
    backupNeed(c.backup, c.backupRisk, time),
    c.stock ? stockNeed(c.stock) : null,
    c.menu ? soldOutNeed(c.menu, now, time) : null,
    updateNeed(c.release),
  ].filter((n): n is Need => n !== null);
}

/**
 * What was checked and is fine, in words: "no printer is failing,
 * nothing is low or sold out, and the last backup was at 10:30 PM". Only
 * what was read and found well; null where nothing was.
 */
export function fineText(c: Checked, found: readonly Need[], time: (iso: string) => string): string | null {
  const has = (kind: NeedKind) => found.some((n) => n.kind === kind);
  const parts: string[] = [];
  // Said only of printers that have printed: one never used, or with its jobs still waiting, is not known to work.
  const inUse = c.printers?.printers.filter((p) => p.active) ?? [];
  if (inUse.length > 0 && inUse.every((p) => p.last_printed_at && !isNotAnswering(p))) parts.push("no printer is failing");
  // Not said where the server left orders in the kitchen unread.
  if (c.waiting && !c.waiting.more && !has("table")) parts.push("nothing is late in the kitchen");
  const tracked = c.stock?.some((it) => it.active) ?? false;
  const lowFine = tracked && !has("stock");
  const soldFine = c.menu !== undefined && !has("sold_out");
  if (lowFine && soldFine) parts.push("nothing is low or sold out");
  else if (lowFine) parts.push("nothing is low");
  else if (soldFine) parts.push("nothing is sold out");
  const synced = c.backup?.status.state === "ok" ? c.backup.status.last_synced_at : undefined;
  if (synced) parts.push(`the last backup was at ${time(synced)}`);
  if (parts.length === 0) return null;
  if (parts.length === 1) return parts[0]!;
  return `${parts.slice(0, -1).join(", ")} and ${parts[parts.length - 1]}`;
}

/** "Right now: 6 open orders worth ₹4,980.00 on 5 tables." from the day's orders, those still open from before it included. */
export function rightNowText(orders: readonly Pick<DayOrderResponse, "status" | "table_id" | "total">[], currency: string): string {
  const open = orders.filter((o) => o.status === "open");
  if (open.length === 0) return "Right now: no open orders.";
  const worth = formatMoney({ minor: open.reduce((s, o) => s + o.total.minor, 0), currency });
  const tables = new Set(open.filter((o) => (o.table_id ?? 0) > 0).map((o) => o.table_id)).size;
  const atTables = open.filter((o) => (o.table_id ?? 0) > 0).length;
  const count = `${open.length} open ${open.length === 1 ? "order" : "orders"} worth ${worth}`;
  const tablesText = `${tables} ${tables === 1 ? "table" : "tables"}`;
  if (tables === 0) return `Right now: ${count}, none at a table.`;
  if (atTables === open.length) return `Right now: ${count} on ${tablesText}.`;
  return `Right now: ${count}, ${atTables} of them on ${tablesText}.`;
}
