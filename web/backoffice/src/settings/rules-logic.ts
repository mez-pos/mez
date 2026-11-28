// The shift and tip rules as a form (docs/design/screens/backoffice-settings.md,
// "Shifts, tips and receipt"): when the trading day starts, how far a drawer may
// be out before closing needs a reason, how tips are shared, how large a tip
// may be before a manager lets it through, and what a ticket's clock means. The server checks everything again, and a weight must name a
// role it knows; what is checked here costs nothing. No React in this file.

import type { RulesRequest, RulesResponse, TipRule } from "../../../shared/api-types";
import { hoursFormFrom, hoursProblem, toHoursInput, type HoursForm } from "./hours-logic";
import { majorText, parseMajor } from "./money-text";
import { problemWith, type Problem } from "./problem";

export type { TipRule };

// A Record over the server's rules, so a rule added in Go fails the build until it has words here.
const tipRuleLabels: Readonly<Record<TipRule, string>> = {
  even: "Shared evenly",
  hours: "By hours worked",
  role_weight: "By role weight",
  kept: "Kept by whoever took them",
};

export const TIP_RULES: readonly { value: TipRule; label: string }[] = (Object.keys(tipRuleLabels) as TipRule[]).map((value) => ({
  value,
  label: tipRuleLabels[value],
}));

// The server's limits (internal/service/settings/keys.go).
export const MAX_VARIANCE_MINOR = 100_000_000;
export const MIN_LATE_MINUTES = 1;
export const MAX_LATE_MINUTES = 600;
// A role at 0 takes no share (Phase 20 Task 52): one left empty weighs 1.
export const MIN_WEIGHT = 0;
export const MAX_WEIGHT = 100;
// The tip ceiling (ADR-261): a tip over this percent of its payment needs a
// manager. The server's default is the one a response without it means.
export const DEFAULT_TIP_MAX_PERCENT = 50;
export const MAX_TIP_MAX_PERCENT = 1000;

export interface RulesForm {
  /** "04:00", as a time input holds it. */
  dayStart: string;
  /** In major units, as typed: "50.00". */
  variance: string;
  tipRule: TipRule;
  /** By role name, as typed: empty counts as 1, and 0 takes no share. Only roles the venue has. */
  weights: Record<string, string>;
  /** A whole percent, as typed: "50". "0" asks for a manager on every tip. */
  tipMax: string;
  lateMinutes: string;
  /** When the venue is open, a row per weekday (ADR-360). */
  hours: HoursForm;
}

const tipRuleIds: readonly string[] = TIP_RULES.map((r) => r.value);

export function rulesFormFrom(r: RulesResponse): RulesForm {
  const weights: Record<string, string> = {};
  // A weight for a role that no longer exists is left behind: the server
  // refuses one, and a rename or a removal is how one comes to be stored.
  for (const role of r.roles) {
    const w = r.tip_role_weights[role];
    weights[role] = w === undefined ? "" : String(w);
  }
  return {
    dayStart: r.day_start,
    variance: majorText(r.variance_threshold, r.minor_per_major),
    tipRule: tipRuleIds.includes(r.tip_rule) ? (r.tip_rule as TipRule) : "even",
    weights,
    tipMax: String(r.tips_max_percent ?? DEFAULT_TIP_MAX_PERCENT),
    lateMinutes: String(r.ticket_late_minutes),
    hours: hoursFormFrom(r.opening_hours),
  };
}

/** The weights that were given: a role left empty is not listed, and weighs 1. */
function givenWeights(f: RulesForm): Record<string, number> {
  const out: Record<string, number> = {};
  for (const [role, text] of Object.entries(f.weights)) {
    const t = text.trim();
    if (t !== "") out[role] = /^\d{1,3}$/.test(t) ? Number(t) : NaN;
  }
  return out;
}

export function toRulesInput(f: RulesForm, perMajor: number): RulesRequest {
  return {
    day_start: f.dayStart.trim(),
    variance_threshold: parseMajor(f.variance, perMajor) ?? 0,
    tip_rule: f.tipRule,
    tip_role_weights: givenWeights(f),
    tips_max_percent: Number(f.tipMax.trim()),
    ticket_late_minutes: Number(f.lateMinutes.trim()),
    opening_hours: toHoursInput(f.hours),
  };
}

/** Whether the draft differs from what the server has, ignoring stray spaces. */
export function rulesChanged(draft: RulesForm, saved: RulesForm, perMajor: number): boolean {
  const norm = (f: RulesForm) =>
    JSON.stringify([
      f.dayStart.trim(),
      parseMajor(f.variance, perMajor) ?? f.variance.trim(),
      f.tipRule,
      givenWeights(f),
      f.tipMax.trim(),
      f.lateMinutes.trim(),
      toHoursInput(f.hours),
    ]);
  return norm(draft) !== norm(saved);
}

export type RulesField = "day_start" | "opening_hours" | "variance_threshold" | "tip_rule" | "tip_role_weights" | "tips_max_percent" | "ticket_late_minutes";
const rulesFields: readonly RulesField[] = [
  "day_start",
  "opening_hours",
  "variance_threshold",
  "tip_rule",
  "tip_role_weights",
  "tips_max_percent",
  "ticket_late_minutes",
];

export const rulesProblemOf = (err: unknown): Problem<RulesField> => problemWith(err, rulesFields);

/** What can be refused without asking the server, in the order the form reads. */
export function rulesProblem(f: RulesForm, perMajor: number): Problem<RulesField> | null {
  if (!/^([01]\d|2[0-3]):[0-5]\d$/.test(f.dayStart.trim())) {
    return { field: "day_start", message: "Choose when the trading day starts, like 4:00 AM." };
  }
  const hours = hoursProblem(f.hours);
  if (hours) return { field: "opening_hours", message: hours };
  const variance = parseMajor(f.variance, perMajor);
  if (variance === null || variance > MAX_VARIANCE_MINOR) {
    return { field: "variance_threshold", message: `Enter an amount from 0 to ${majorText(MAX_VARIANCE_MINOR, perMajor)}.` };
  }
  const weights = Object.entries(givenWeights(f));
  const bad = weights.find(([, w]) => !(w >= MIN_WEIGHT && w <= MAX_WEIGHT));
  if (bad) return { field: "tip_role_weights", message: `Give ${bad[0]} a weight from ${MIN_WEIGHT} to ${MAX_WEIGHT}.` };
  if (f.tipRule === "role_weight" && weights.length === 0) {
    return { field: "tip_role_weights", message: "Give at least one role a weight, or choose another way to share tips." };
  }
  // Every role the venue has at 0, none left empty: nobody would take a share.
  if (f.tipRule === "role_weight" && weights.length === Object.keys(f.weights).length && weights.every(([, w]) => w === 0)) {
    return {
      field: "tip_role_weights",
      message: "Every role is at 0, so nobody would take a share. Give at least one role a weight above 0, or choose another way to share tips.",
    };
  }
  const tipMax = f.tipMax.trim();
  if (!/^\d{1,4}$/.test(tipMax) || Number(tipMax) > MAX_TIP_MAX_PERCENT) {
    return { field: "tips_max_percent", message: `Enter a whole percent from 0 to ${MAX_TIP_MAX_PERCENT}. 0 asks for a manager on every tip.` };
  }
  const late = f.lateMinutes.trim();
  if (!/^\d{1,3}$/.test(late) || Number(late) < MIN_LATE_MINUTES || Number(late) > MAX_LATE_MINUTES) {
    return { field: "ticket_late_minutes", message: `Enter a whole number of minutes from ${MIN_LATE_MINUTES} to ${MAX_LATE_MINUTES}.` };
  }
  return null;
}
