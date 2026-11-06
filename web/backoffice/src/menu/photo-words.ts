// Where an item's photo shows, said under the photo field (Phase 19 Task
// 18a1): the till draws photos only while the venue's "Show photos on the
// till" is on (ADR-430), and a guest's phone always does, so "shown on the
// order screen" was untrue on most venues, where the setting is off.

/** The line under the photo field, and whether to offer the way to Settings beside it. */
export interface PhotoWhere {
  line: string;
  /** Offer the way to the till's settings: the setting is off and this person may change it. */
  settings: boolean;
}

/**
 * Where a photo shows, by the venue's till setting and whether this person
 * may change it (`settings.edit`).
 */
export function photoWhere(tillPhotos: boolean, canChange: boolean): PhotoWhere {
  if (tillPhotos) {
    return { line: "The till shows it across the top of the item's tile, and guests see it on their phones.", settings: false };
  }
  const off = "Guests see it on their phones. The till shows no photos: Show photos on the till is off";
  return canChange ? { line: `${off}.`, settings: true } : { line: `${off}, and whoever keeps the venue's settings can turn it on.`, settings: false };
}
