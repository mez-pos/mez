import { describe, expect, it } from "vitest";
import { containerLinkCommand, containerPairCommand, macLinkCommand, macPairCommand, placeOf, type Place } from "./system";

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
