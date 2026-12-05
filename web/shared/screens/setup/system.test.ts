import { describe, expect, it } from "vitest";
import { macLinkCommand, macPairCommand, onAMac } from "./system";

describe("the server's system, as it tells this computer (ADR-738)", () => {
  it.each<[string, string | undefined, boolean]>([
    ["a Mac", "darwin", true],
    ["Windows", "windows", false],
    ["Linux", "linux", false],
    ["not said: a device on the network", undefined, false],
    ["not said, as an empty string", "", false],
  ])("%s", (_name, system, mac) => {
    expect(onAMac(system)).toBe(mac);
  });

  it("names the binary inside mez.app, the link as root and pairing as the daemon's account", () => {
    expect(macLinkCommand).toBe("sudo /Applications/mez.app/Contents/MacOS/mez setup-link");
    expect(macPairCommand).toBe("sudo -u _mez /Applications/mez.app/Contents/MacOS/mez pair");
  });
});
