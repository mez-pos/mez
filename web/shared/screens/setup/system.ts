// Which system the server runs on, as it tells its own computer alone
// (GET /api/v1/setup's `system`, Go's runtime.GOOS; ADR-738). There the
// wizard and the pair screen say where setting up starts again, and how the
// computer pairs itself, in a Mac's own words: the package, where Windows
// has its installer's Open mez now; Terminal, where Windows has the shortcut
// that pairs it (ADR-735, 6). Anywhere else, and where nothing is said, the
// words are as they were.

/** The server's binary inside mez.app, where the Mac's package puts it (ADR-732, 3). */
export const macAppBinary = "/Applications/mez.app/Contents/MacOS/mez";

/** Prints the setup link again on a Mac: as root, since the token is in a folder of the daemon's account (ADR-736, 8). */
export const macLinkCommand = `sudo ${macAppBinary} setup-link`;

/** Pairs this Mac: `mez pair`, as the account the daemon runs as, so that what it writes stays the venue's (ADR-734). */
export const macPairCommand = `sudo -u _mez ${macAppBinary} pair`;

/** Whether the server says it is on a Mac. */
export function onAMac(system: string | undefined): boolean {
  return system === "darwin";
}
