// When two names read as one (Phase 20 Task 29c, ADR-606): the rule
// internal/domain/names keeps, here so a form offers its box as the name is
// typed. The server holds the same rule and is the one that refuses; this
// only asks first.

import { fields } from "./venue-contact";

/** Whether a and b read as one name: the same words, whatever their case and the spaces between them. */
export function sameName(a: string, b: string): boolean {
  return fields(a).join(" ").toLowerCase() === fields(b).join(" ").toLowerCase();
}

/** A thing with a name: a category, an item or a person (whose id is a string). A retired one's name is free. */
export interface NamedRow {
  id: number | string;
  name: string;
  active: boolean;
}

/**
 * The first row in use, other than self, whose name reads as name; null when
 * there is none. self is the row being saved, null for a new one. A row whose
 * saved name already reads as name is never asked about: the owner said yes
 * to the pair once.
 */
export function nameClash<T extends NamedRow>(rows: readonly T[], self: T["id"] | null, name: string): T | null {
  if (self !== null && rows.some((r) => r.id === self && sameName(r.name, name))) return null;
  return rows.find((r) => r.active && r.id !== self && sameName(r.name, name)) ?? null;
}

/** A name in use as a form knows it: the words when it is, and whether the owner keeps both. */
export interface NameAsked {
  inUse: string | null;
  kept: boolean;
}

/** A form that has asked nothing. */
export const nothingAsked: NameAsked = { inUse: null, kept: false };

/** The box that keeps a name another has, and what it is for. */
export const SAME_NAME_LABEL = "Keep both with this name";
export const SAME_NAME_HINT = "Only if your staff can tell the two apart another way.";
