import { describe, expect, it } from "vitest";
import {
  containerAddressSetting,
  containerLinkCommand,
  containerNoAddressWords,
  containerNoNameWords,
  containerPairCommand,
  macLinkCommand,
  schemeOf,
  macPairCommand,
  placeOf,
  type Place,
} from "./system";

describe("where the server runs, as it tells this computer its system and every device a container (ADR-738, ADR-739)", () => {
  it.each<[string, { system?: string; container?: boolean } | undefined, Place]>([
    ["a Mac", { system: "darwin" }, "mac"],
    ["Windows", { system: "windows" }, "pc"],
    ["Linux", { system: "linux" }, "pc"],
    ["not said: a device on the network", {}, "pc"],
    ["not said, as an empty string", { system: "" }, "pc"],
    ["no answer at all", undefined, "pc"],
    ["a container, to a device on the network", { container: true }, "container"],
    ["a container, to a browser at its computer, which is Linux", { system: "linux", container: true }, "container"],
    ["not a container, said plainly", { system: "darwin", container: false }, "mac"],
  ])("%s", (_name, status, place) => {
    expect(placeOf(status)).toBe(place);
  });

  it("names the binary inside mez.app, the link as root and pairing as the daemon's account", () => {
    expect(macLinkCommand).toBe("sudo /Applications/mez.app/Contents/MacOS/mez setup-link");
    expect(macPairCommand).toBe("sudo -u _mez /Applications/mez.app/Contents/MacOS/mez pair");
  });

  // build/docker-compose.yml names the service mez, and the image's binary is /mez (build/Dockerfile).
  it("names the compose file's service and the image's binary in a container", () => {
    expect(containerLinkCommand).toBe("docker compose exec mez /mez setup-link");
    expect(containerPairCommand).toBe("docker compose exec mez /mez pair");
  });
});

describe("the address devices open, where mez runs in a container (ADR-741)", () => {
  // internal/config's lan_url, as the environment names it.
  it("names the setting as compose sets it", () => {
    expect(containerAddressSetting).toBe("MEZ_LAN_URL");
  });

  it("says to open the computer Docker runs on, with the port and the app's path, and how to have it shown", () => {
    const words = containerNoAddressWords("7777", "/kitchen");
    expect(words).toContain("the computer Docker runs on");
    expect(words).toContain("with :7777/kitchen on the end");
    expect(words).toContain("set MEZ_LAN_URL to that address in mez's compose file, like http://192.168.1.20:7777");
    expect(words).toContain("docker compose up -d again");
  });

  it("gives the port it is told, not 7777, and no path for the till", () => {
    const words = containerNoAddressWords("8085");
    expect(words).toContain("with :8085 on the end.");
    expect(words).toContain("like http://192.168.1.20:8085,");
    expect(words).not.toContain("7777");
  });

  // An empty page port is the scheme's own: written as ":80" it would be wrong over https (the review's MEDIUM).
  it("leaves out a port the page does not name, and gives the page's scheme in the example", () => {
    const words = containerNoAddressWords("", "", "https");
    expect(words).toContain("open that computer's address on the network in a browser. ");
    expect(words).toContain("like https://192.168.1.20,");
    expect(words).not.toMatch(/:80\b|:443\b/);
    expect(containerNoAddressWords("", "/backoffice/")).toContain("with /backoffice/ on the end");
    expect(schemeOf("https:")).toBe("https");
    expect(schemeOf("http:")).toBe("http");
  });

  it("says there is no name beside the address", () => {
    expect(containerNoNameWords).toContain("mez.local");
    expect(containerNoNameWords).toContain("by this address");
  });
});
