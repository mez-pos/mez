// What the pair screen says about where a code comes from (T01). Most of the
// time it is the back office's Devices. A venue made that no device has
// paired with yet has no back office anyone can open, and is reached only at
// its computer (SET-41, ADR-729, 3): there the way is the desktop shortcut,
// which pairs this computer with an administrator's leave, or `mez pair`.

export interface PairWords {
  readonly lead: string;
  readonly steps: readonly string[];
}

/** Where a code comes from, in the back office's own words (DevicesScreen, DeviceModals). */
const fromBackOffice: PairWords = {
  lead: "It needs a code from the back office, once.",
  steps: [
    "In the back office, open Devices.",
    "Choose Pair a device, pick what this device is, and Make a code.",
    "Type its eight characters here. A code works once, for 10 minutes.",
  ],
};

/** At the venue's computer, made and nothing paired with it: the shortcut, or mez pair. */
const firstHere: PairWords = {
  lead: "The venue is made, and nothing is paired with it yet, so there is no back office to make a code in. This computer pairs itself.",
  steps: [
    "Open mez from its shortcut on this computer's desktop.",
    "Windows asks whether mez may make changes: choose Yes. mez pairs this computer and opens the till.",
    "Sign in as the venue's owner, with the PIN chosen in setting up. Or run mez pair on this computer and type its code here.",
  ],
};

/**
 * The words for this screen: the shortcut's where the venue is made, nothing
 * has paired with it, and this is its computer, which the server alone says
 * (`unpaired`, told to this computer only); the back office's otherwise.
 */
export function pairWords(here: boolean, unpaired: boolean): PairWords {
  return here && unpaired ? firstHere : fromBackOffice;
}
