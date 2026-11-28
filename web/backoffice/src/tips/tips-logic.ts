// The words and the one conversion behind the tips screen
// (docs/design/screens/tips.md). Shares are the server's; the only sum
// here is hours and minutes into minutes.

import type { Money, PoolMember, StaffResponse, TipPoolResponse, TipRule } from "../../../shared/api-types";
import { ApiError, isUnreachable } from "../../../shared/api";
import { formatMoney } from "../../../shared/money";
import { dayText } from "../../../shared/venue-clock";

const rules: Readonly<Record<TipRule, string>> = {
  even: "Split evenly",
  hours: "Split by hours worked",
  role_weight: "Split by role weight",
  kept: "Kept by whoever took them",
};

/**
 * The line under the title: which trading day the tips are for, then the
 * rule (EB-19, Phase 20 Task 49e2, ADR-679). The page said the rule alone,
 * and nothing of which shift's tips these were.
 */
export function headWords(pool: Pick<TipPoolResponse, "trading_day" | "rule">): string[] {
  return pool.trading_day ? [`Shift of ${dayText(pool.trading_day)}`, ruleWords(pool.rule)] : [ruleWords(pool.rule)];
}

export function ruleWords(r: TipRule): string {
  return rules[r];
}

/** Longest shift the server accepts, in minutes. */
export const maxMinutes = 36 * 60;

/** Hours and minutes typed in, as minutes, or null when either is not a whole number in range. */
export function toMinutes(hours: string, minutes: string): number | null {
  const h = hours.trim() === "" ? 0 : Number(hours);
  const m = minutes.trim() === "" ? 0 : Number(minutes);
  if (!Number.isInteger(h) || !Number.isInteger(m) || h < 0 || m < 0 || m > 59) return null;
  const total = h * 60 + m;
  return total > maxMinutes ? null : total;
}

/** A person on the screen: in the pool or not, and their time as typed. */
export interface Row {
  staffId: string;
  name: string;
  inPool: boolean;
  hours: string;
  minutes: string;
}

/**
 * The rows to start from: the server's suggested members, in, then the
 * rest of the staff, out. A suggestion's time, if it has one, is kept.
 * Kept by whoever took them has no one to add: its members are the takers,
 * each in, and the rest of the staff are not offered (Phase 19 Task 18c2).
 */
export function startingRows(pool: TipPoolResponse, staff: readonly StaffResponse[]): Row[] {
  const rows: Row[] = pool.members.map((m) => ({
    staffId: m.staff_id,
    name: m.name,
    inPool: m.in_pool,
    hours: m.minutes > 0 ? String(Math.trunc(m.minutes / 60)) : "",
    minutes: m.minutes > 0 ? String(m.minutes % 60) : "",
  }));
  if (pool.rule === "kept") return rows;
  for (const s of staff) {
    if (!rows.some((r) => r.staffId === s.id)) rows.push({ staffId: s.id, name: s.name, inPool: false, hours: "", minutes: "" });
  }
  return rows;
}

/** What pooling is called under a rule: kept by whoever took them is recorded, not pooled, since nothing is shared. */
export interface PoolWords {
  button: string;
  confirm: string;
  done: string;
  /** Before "at 1:52 AM" on a pool already made. */
  when: string;
}

export function poolWords(rule: TipRule, total: Money, count: number): PoolWords {
  const people = `${count} ${count === 1 ? "person" : "people"}`;
  if (rule === "kept") {
    return {
      button: "Record the tips",
      confirm: `Each keeps the tips on their own payments: ${formatMoney(total)} among ${people}. Once recorded it can't be changed.`,
      done: "The tips are recorded.",
      when: "Recorded",
    };
  }
  return {
    button: "Pool the tips",
    confirm: `Pool ${formatMoney(total)} among ${people}? A pool can't be changed once it's made.`,
    done: "The tips are pooled.",
    when: "Pooled",
  };
}

/** The members to send, or null when someone in has hours that are not a time. */
export function membersOf(rows: readonly Row[]): PoolMember[] | null {
  const out: PoolMember[] = [];
  for (const r of rows) {
    if (!r.inPool) continue;
    const minutes = toMinutes(r.hours, r.minutes);
    if (minutes === null) return null;
    out.push({ staff_id: r.staffId, minutes });
  }
  return out;
}

/** Why the server would not split or pool, in words. */
export function tipProblem(err: unknown, rule: TipRule): string {
  if (err instanceof ApiError) {
    if (isUnreachable(err)) return "Can't reach the mez server to load the tips.";
    switch (err.code) {
      case "forbidden":
        return "You don't have permission to do that. Ask a manager.";
      case "already_pooled":
        return "This shift's tips are already pooled.";
      case "shift_still_open":
        return "The shift is still open. Tips are pooled after it closes.";
      // An empty pool never reaches the server: the screen says so first.
      case "invalid_tip_pool":
        if (rule === "hours") return "Enter hours for everyone in the pool.";
        // The screen sends each person once and someone always: by role weight
        // what is left is a pool of roles at 0 (Phase 20 Task 52).
        if (rule === "role_weight") return "Everyone in the pool has a role at 0, which takes no share. Put in someone whose role weighs more.";
        return "These people can't be pooled. Check who is in.";
    }
  }
  return "The server refused this. Try again.";
}
