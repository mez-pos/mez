// What the pair screen says about where a code comes from (T01). Most of the
// time it is the back office's Devices. A venue made that no device has
// paired with yet has no back office anyone can open, and is reached only at
// its computer (SET-41, ADR-729, 3): there the way is the desktop shortcut,
// which pairs this computer with an administrator's leave, or `mez pair`. On
// a Mac mez.app pairs nothing (ADR-735, 6): the way is `mez pair` in
// Terminal, as the daemon's account (ADR-738). In a container, which is here
// only where it shares its computer's network, the way is `mez pair` run in
// the container (ADR-739).

import { containerPairCommand, macPairCommand, type Place } from "./setup/system";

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

/** The same, on a Mac: Terminal, since mez.app does not pair the Mac. */
const firstHereOnAMac: PairWords = {
  lead: "The venue is made, and nothing is paired with it yet, so there is no back office to make a code in. This Mac makes its own code.",
  steps: [
    "Open Terminal on this Mac: it is in Applications, in Utilities.",
    `Run ${macPairCommand} and give your password when it asks. It prints a code.`,
    "Type the code here, then sign in as the venue's owner, with the PIN chosen in setting up.",
  ],
};

/** The same, in a container: no shortcut, and the code made in the container. */
const firstHereInAContainer: PairWords = {
  lead: "The venue is made, and nothing is paired with it yet, so there is no back office to make a code in. mez makes one in its container.",
  steps: [
    "Open a terminal on this computer, in the folder with mez's compose file.",
    `Run ${containerPairCommand}. It prints a code.`,
    "Type the code here, then sign in as the venue's owner, with the PIN chosen in setting up.",
  ],
};

/**
 * Getting the mez app on an Android tablet whose browser opened a pairing
 * code (ADR-748). The code is not used by offering this: the app scans it.
 */
export const tabletAppWords = {
  scanned: "You scanned a pairing code. On an Android tablet there are two ways to use it: the mez app, or this browser.",
  title: "Get the mez app for this tablet",
  lead: "The app keeps mez full screen and awake, and finds the PC again if its address changes. The code you scanned is not used up: the app pairs with it.",
  steps: [
    "Download the app. The browser may warn that the file might be harmful: it comes from your own PC, so download it anyway.",
    "Open it from the notification or Downloads. Android asks to allow installs from this browser: allow it, then Install.",
    "Open mez, tap Scan the code, and scan the same code on the PC again.",
  ],
} as const;

const firstHereAt: Record<Place, PairWords> = { pc: firstHere, mac: firstHereOnAMac, container: firstHereInAContainer };

/**
 * The words for this screen: the shortcut's (Terminal's on a Mac, the
 * container's command in one) where the venue is made, nothing has paired
 * with it, and this is its computer, which the server alone says (`unpaired`
 * and `system`, told to this computer only); the back office's otherwise.
 */
export function pairWords(here: boolean, unpaired: boolean, place: Place = "pc"): PairWords {
  if (!here || !unpaired) return fromBackOffice;
  return firstHereAt[place];
}
