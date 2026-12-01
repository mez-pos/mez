// Words for a Z-report on screen (docs/design/screens/zreport.md). Nothing
// here adds money up: every figure is the stored report's.

import type { Balance, Money, PaymentMethod, Tally, ZChange, ZLost, ZMove, ZNameResponse, ZRestored } from "../api-types";
import { formatMoney } from "../money";
import { dayShort, dayStartText, dayText, tradingDay, venueDay, venueTime, type VenueClock } from "../venue-clock";

/**
 * The tips a manager let through over the venue's ceiling (ADR-261), or null
 * when there were none. A report issued before they were counted has no
 * such field, whatever the type says.
 */
export function approvedTips(r: { tips_approved?: Tally }): Tally | null {
  const t = r.tips_approved;
  return t && t.count > 0 ? t : null;
}

/**
 * How much of the gross was packing, and on how many bills (ADR-632), or
 * null when no bill had any. It is inside the gross already. A report
 * issued before it was counted has no such field, whatever the type says.
 */
export function packingSold(r: { packing?: Tally }): Tally | null {
  const t = r.packing;
  return t && t.count > 0 ? t : null;
}

/** A tax rate, thousandths of a percent, as "2.5%": by string, never a float. */
export function rateText(rate: number): string {
  const whole = Math.trunc(rate / 1000);
  const frac = String(Math.abs(rate % 1000))
    .padStart(3, "0")
    .replace(/0+$/, "");
  return frac === "" ? `${whole}%` : `${whole}.${frac}%`;
}

const channels: Readonly<Record<string, string>> = {
  counter: "Counter",
  qr_table: "QR at the table",
  web: "Web",
  kiosk: "Kiosk",
  aggregator: "Delivery apps",
};

/** A channel's name for a person. */
/** A channel in words; one this build does not list said as its words, "new_thing" as "New thing", as the paper and the files say it (ADR-678). */
export function channelName(key: string): string {
  const listed = channels[key];
  if (listed) return listed;
  const words = key.replace(/_/g, " ").trim();
  return words ? words[0]!.toUpperCase() + words.slice(1) : key;
}

const methods: Readonly<Record<PaymentMethod, string>> = { cash: "Cash", card: "Card", upi: "UPI", other: "Other" };

export function methodName(m: PaymentMethod): string {
  return methods[m];
}

/** One cash in or out as the report lists it (RT-19, Phase 20 Task 66). */
export interface MoveLines {
  /** Which way and when: "Out at 10:12 AM". */
  readonly head: string;
  /** As moved, out below zero, as the Cash out line says it. */
  readonly amount: Money;
  /** What it was for, as typed at the till. */
  readonly reason: string;
  /** "By Meera Iyer, allowed by Arjun Mehta". */
  readonly who: string;
}

/**
 * A cash movement in the paper's words (escpos `moveHead` and `moveWho`),
 * the time on the venue's clock as the screen writes it: who moved it and
 * who allowed it, "By and allowed by Arjun Mehta" where a manager did both
 * on their own PIN (by who they are, not by name: two staff may share one),
 * "By Meera Iyer" where no one is recorded. Where the time cannot be read
 * it says which way alone, not "In at".
 */
export function moveLines(m: ZMove, names: readonly ZNameResponse[], timezone: string | null): MoveLines {
  const out = m.kind === "cash_out";
  const way = out ? "Out" : "In";
  const time = venueTime(m.at, timezone);
  const by = staffName(names, m.by);
  const who = !m.authorised_by
    ? `By ${by}`
    : m.authorised_by === m.by
      ? `By and allowed by ${by}`
      : `By ${by}, allowed by ${staffName(names, m.authorised_by)}`;
  return {
    head: time ? `${way} at ${time}` : way,
    amount: out ? { ...m.amount, minor: -m.amount.minor } : m.amount,
    reason: m.reason,
    who,
  };
}

/** Who an ID is, from the names the report was issued with. */
export function staffName(names: readonly ZNameResponse[], id: number): string {
  return names.find((n) => n.id === id)?.name ?? `Staff ${id}`;
}

/** One line of where payments and sales differ. */
export interface BalanceRow {
  readonly label: string;
  readonly amount: Money;
}

/**
 * Where a report's payments and sales differ, a row for each part not zero
 * (EC-6, ADR-549): cash rounding, money taken on bills still open, money
 * taken earlier on bills invoiced now (taken off), and what is left. A report
 * issued before the parts were counted says its one figure, as payments less
 * sales. A day that balances to the paisa has no row.
 */
export function balanceRows(b: Balance): BalanceRow[] {
  if (!b.parts) return b.difference.minor === 0 ? [] : [{ label: "Payments less sales", amount: b.difference }];
  const p = b.parts;
  const rows: BalanceRow[] = [
    { label: "Cash rounding", amount: p.rounding },
    { label: "Taken on bills still open", amount: p.taken_on_open },
    { label: "Taken earlier, on bills invoiced now", amount: { ...p.taken_earlier, minor: -p.taken_earlier.minor } },
    { label: "Other difference", amount: p.other },
  ];
  return rows.filter((r) => r.amount.minor !== 0);
}

/** How the drawer came out: a word and a tone, never colour alone. */
export function differenceWords(variance: Money): { text: string; tone: "success" | "danger" | "warning" } {
  const by = formatMoney({ ...variance, minor: Math.abs(variance.minor) });
  if (variance.minor < 0) return { text: `Short ${by}`, tone: "danger" };
  if (variance.minor > 0) return { text: `Over ${by}`, tone: "warning" };
  return { text: "Balanced", tone: "success" };
}

/**
 * The same as a slip's line, as the printed report sets it (ET-22): "Short"
 * or "Over" with the amount beside it, or "Balanced" with none.
 */
export function differenceLine(variance: Money): { label: string; amount: string | null } {
  if (variance.minor === 0) return { label: "Balanced", amount: null };
  return { label: variance.minor < 0 ? "Short" : "Over", amount: formatMoney({ ...variance, minor: Math.abs(variance.minor) }) };
}

/** The venue's tax number as the report was issued, "GSTIN 29ABCDE1234F1ZW", or null with none. */
export function registrationText(z: { registration?: string; registration_label?: string }): string | null {
  if (!z.registration) return null;
  return z.registration_label ? `${z.registration_label} ${z.registration}` : z.registration;
}

/** "bills from SLC/26-27/000061", "bills after SLC/26-27/000060 or from SLC/27-28/000001" where a year began since; null where the server could not say. */
function lostText(many: string, lost: ZLost): string | null {
  if (!lost.from) return null;
  return lost.earlier ? `${many} after ${lost.earlier} or from ${lost.from}` : `${many} from ${lost.from}`;
}

/**
 * A restore during the shift, as the printed report says it (ADR-691):
 * when, that sales after the backup was last written are not in the report
 * nor their cash in Expected, and which numbers may be on paper only. `when`
 * writes an instant on the venue's clock with its date, "27 Nov 2026,
 * 5:30 PM", as the slip does: a shift may run for days, and a backup may
 * have stopped days before.
 */
export function restoredText(r: ZRestored, when: (iso: string) => string): string {
  const written = r.backup_written_at
    ? `Sales after the backup was last written, at ${when(r.backup_written_at)}, are not in this report, nor their cash in Expected.`
    : "Sales after the backup was last written are not in this report, nor their cash in Expected.";
  const parts = [lostText("bills", r.invoices), lostText("credit notes", r.credits)].filter((p): p is string => p !== null);
  const lost = parts.length > 0 ? parts.join(" and ") : "bills and credit notes printed before the restore";
  return `At ${when(r.at)}. ${written} ${lost.charAt(0).toUpperCase()}${lost.slice(1)} may be on paper only: give them to the accountant.`;
}

/** "6:02 PM" on the venue's clock, whatever zone the device showing it is in (ADR-385). */
export function clockText(iso: string, timezone: string | null): string {
  return venueTime(iso, timezone);
}

/**
 * A slip's date line: the trading day, and when the shift closed on the
 * venue's clock, said as the close, "5 Oct 2026 · closed 11:38 PM". A close
 * after midnight is on a later date than its trading day, and says it, so
 * 12:15 AM does not read as the trading day's own (BO-38): "7 Nov 2026 ·
 * closed 8 Nov, 12:15 AM", with the year where it is another.
 */
export function stampText(tradingDay: string, closedAt: string, timezone: string | null): string {
  const at = clockText(closedAt, timezone);
  if (!at) return dayText(tradingDay);
  const on = venueDay(closedAt, timezone);
  if (on === tradingDay || on === "") return `${dayText(tradingDay)} · closed ${at}`;
  const date = on.slice(0, 4) === tradingDay.slice(0, 4) ? dayShort(on) : dayText(on);
  return `${dayText(tradingDay)} · closed ${date}, ${at}`;
}

const services: Readonly<Record<string, string>> = { dine_in: "Dine-in", takeaway: "Takeaway", delivery: "Delivery" };

/** How an order was served, for a person. */
export function serviceName(key: string): string {
  return services[key] ?? key;
}

/**
 * What the Tax card says under its rows when credit notes were issued in the
 * shift: its rows are the tax invoiced less the tax credited, so they come to
 * less than the Sales card's Tax, which is the tax invoiced. Null with none.
 */
export function taxNote(creditNotes: number): string | null {
  if (creditNotes <= 0) return null;
  return `After ${creditNotes} ${creditNotes === 1 ? "credit note" : "credit notes"}: the tax invoiced, less the tax credited.`;
}

/**
 * The slip's two lines under its Total when credit notes were issued in the
 * shift: what they take off it, and the net sales left. The slip's Total is
 * before credit notes and its tax rows are after them, and with nothing
 * between the two the slip did not add up to the eye (ADR-342). The printout
 * has the same two lines. Null with none.
 */
export function creditLines(r: { sales: { net_of_credits: Money }; credit_notes: { count: number; amount: Money } }): {
  label: string;
  less: Money;
  net: Money;
} | null {
  if (r.credit_notes.count <= 0) return null;
  return {
    label: `Less credit notes (${r.credit_notes.count})`,
    less: { ...r.credit_notes.amount, minor: -Math.abs(r.credit_notes.amount.minor) },
    net: r.sales.net_of_credits,
  };
}

/** The error a report screen shows, in words. */
export function reportProblem(status: number | undefined, number?: number): string {
  if (status === 403) return "You don't have permission to see reports. Ask a manager.";
  if (status === 404 && number !== undefined) return `There is no Z-report ${number}.`;
  return "Can't reach the mez server to load the report.";
}

/**
 * The orders still open when the shift closed, which went on into the next
 * one, and what was still to pay on them (ADR-384): "3 · ₹650.00 to pay",
 * "None", or null on a report issued before they were counted.
 */
export function carriedText(carried: Tally | undefined): string | null {
  if (!carried) return null;
  if (carried.count === 0) return "None";
  const due = carried.amount.minor > 0 ? `${formatMoney(carried.amount)} to pay` : "nothing to pay";
  return `${carried.count} · ${due}`;
}

const salesNames: Readonly<Record<string, string>> = {
  gross: "Gross",
  discounts: "Discounts",
  net: "Net",
  taxable: "Taxable value",
  tax: "Tax",
  total: "Total",
  net_of_credits: "Net sales",
};

/**
 * What a correction changed, in the report's words (EB-12, ADR-670):
 * "Gross", "Coffee, by category", "UPI payments", "Tips, apart from sales".
 */
export function changeLabel(c: Pick<ZChange, "kind" | "name">): string {
  switch (c.kind) {
    case "sales":
      return salesNames[c.name] ?? c.name;
    case "category":
      return `${c.name}, by category`;
    case "channel":
      return `${channelName(c.name)}, by channel`;
    case "staff":
      return `${c.name}, by staff`;
    case "service":
      return `${serviceName(c.name)}, by how it was served`;
    case "item":
      return `${c.name}, by item`;
    case "payment":
      return `${(methods as Readonly<Record<string, string>>)[c.name] ?? c.name} payments`;
    case "tips":
      return "Tips, apart from sales";
    default:
      return c.name;
  }
}

/**
 * What a Z-report says of a shift that ran past the start of the next
 * trading day (EB-13, Phase 20 Task 48b, ADR-671): the report is the
 * shift's, all of it, where the Sales report counts a bill on the trading
 * day it was invoiced, so the two read differently for those days. Null
 * for a shift that closed within its own trading day.
 */
export function crossedDayText(shift: { readonly trading_day: string; readonly closed_at: string }, clock: VenueClock): string | null {
  const closedOn = tradingDay(new Date(shift.closed_at), clock);
  if (closedOn === "" || closedOn <= shift.trading_day) return null;
  const at = dayStartText(clock);
  return (
    `This shift ran past ${at} into ${dayText(closedOn)}, when a new trading day starts. This report counts all of the shift; ` +
    `the Sales report counts a bill on the trading day it was invoiced, so bills invoiced after ${at} are on ${dayShort(closedOn)} there, not ${dayShort(shift.trading_day)}.`
  );
}
