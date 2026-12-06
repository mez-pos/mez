// Where the server runs, as far as the words a person reads differ. The
// server tells its own computer its system (GET /api/v1/setup's `system`,
// Go's runtime.GOOS; ADR-738), and every device on the venue's network that
// it runs in a container (`container`, ADR-739). On a Mac the wizard and the
// pair screen say the package, where Windows has its installer's Open mez
// now, and Terminal, where Windows has the shortcut that pairs it (ADR-735,
// 6); in a container they say Docker's commands, since there is no installer
// and no computer of mez's own to open it on. Anywhere else, and where
// nothing is said, the words are as they were.

import type { SetupStatusResponse } from "../../api-types";

/** The server's binary inside mez.app, where the Mac's package puts it (ADR-732, 3). */
export const macAppBinary = "/Applications/mez.app/Contents/MacOS/mez";

/** Prints the setup link again on a Mac: as root, since the token is in a folder of the daemon's account (ADR-736, 8). */
export const macLinkCommand = `sudo ${macAppBinary} setup-link`;

/** Pairs this Mac: `mez pair`, as the account the daemon runs as, so that what it writes stays the venue's (ADR-734). */
export const macPairCommand = `sudo -u _mez ${macAppBinary} pair`;

/** Prints the setup link in a container from mez's compose file, whose service is mez and binary /mez (ADR-739). */
export const containerLinkCommand = "docker compose exec mez /mez setup-link";

/** Makes a pairing code in the same container. */
export const containerPairCommand = "docker compose exec mez /mez pair";

/**
 * Where mez runs, for its words: a PC (Windows, and Linux, and a server that
 * said nothing, which keep the words they had), a Mac, or a container.
 */
export type Place = "pc" | "mac" | "container";

/** Where the server says it runs. A container is one whatever system it is. */
export function placeOf(status: Pick<SetupStatusResponse, "system" | "container"> | undefined): Place {
  if (status?.container === true) return "container";
  return status?.system === "darwin" ? "mac" : "pc";
}

/**
 * The setting that tells mez in a container the address the venue's devices
 * open it at, as its compose file sets it (`lan_url`, ADR-741). Without it
 * the only addresses mez sees there are the container's own.
 */
export const containerAddressSetting = "MEZ_LAN_URL";

/**
 * What to do where mez runs in a container that was not told that address
 * (ADR-741): the device opens the address of the computer Docker runs on,
 * and the setting puts it on this screen, with a code to scan, next time.
 * `port` is the page's, the one Docker publishes, "" where it is the
 * scheme's own and goes unwritten; then `path`, the app's; `scheme` the
 * page's, for the example.
 */
export function containerNoAddressWords(port: string, path = "", scheme: "http" | "https" = "http"): string {
  const end = (port ? `:${port}` : "") + path;
  const example = `${scheme}://192.168.1.20${port ? `:${port}` : ""}`;
  return (
    "mez runs in a container here, and cannot see the address of the computer Docker runs on. " +
    `On the new device, open that computer's address on the network in a browser${end ? `, with ${end} on the end` : ""}. ` +
    `To have it shown here, with a code to scan, set ${containerAddressSetting} to that address in mez's compose file, ` +
    `like ${example}, and run docker compose up -d again in its folder.`
  );
}

/** The page's scheme, for the example in the container's words. */
export function schemeOf(protocol: string): "http" | "https" {
  return protocol === "https:" ? "https" : "http";
}

/** Said beside the address in a container, where nothing answers for mez.local (ADR-741). */
export const containerNoNameWords = "mez runs in a container here, so it has no name on the network (mez.local): devices open it by this address.";
