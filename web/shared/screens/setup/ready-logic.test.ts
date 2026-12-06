import { describe, expect, it } from "vitest";
import { ApiError, type ApiClient } from "../../api";
import type { AddressResponse } from "../../api-types";
import {
  addressPieces,
  codeError,
  makeCode,
  namedPlaceFor,
  placesFor,
  secondDevice,
  secondDevices,
  serverAddresses,
  svgSrc,
  typed,
  untilWords,
} from "./ready-logic";

/** An address as the server answers it, with every app at it. */
function address(host: string, adapter: string, virtual = false): AddressResponse {
  const base = `http://${host}:7777`;
  return {
    adapter,
    virtual,
    apps: [
      { kind: "terminal", url: base, svg: `<svg>${host}</svg>` },
      { kind: "kitchen", url: `${base}/kitchen`, svg: `<svg>${host}/kitchen</svg>` },
      { kind: "back_office", url: `${base}/backoffice/`, svg: `<svg>${host}/backoffice/</svg>` },
    ],
  };
}

describe("secondDevices", () => {
  it("offers a till, a kitchen display and a back office, and never a guest", () => {
    expect(secondDevices.map((d) => d.kind)).toEqual(["terminal", "kitchen", "back_office"]);
  });

  it("falls back to a till for a kind it does not know", () => {
    expect(secondDevice("kitchen").label).toBe("Kitchen display");
    expect(secondDevice("guest").kind).toBe("terminal");
  });

  it("writes an address as it is typed", () => {
    expect(typed("http://192.168.1.10:7777/kitchen")).toBe("192.168.1.10:7777/kitchen");
  });
});

describe("placesFor", () => {
  const wifi = address("192.168.29.211", "Wi-Fi");
  const cable = address("192.168.1.40", "Ethernet");
  const wsl = address("172.25.224.1", "vEthernet (WSL)", true);
  const vbox = address("10.0.75.1", "VirtualBox Host-Only Network", true);

  it("shows the one real adapter's address large, and virtual ones small", () => {
    const { main, others } = placesFor([wifi, wsl, vbox], "kitchen");
    expect(main).toEqual([{ url: "http://192.168.29.211:7777/kitchen", svg: "<svg>192.168.29.211/kitchen</svg>", adapter: "Wi-Fi" }]);
    expect(others.map((p) => p.adapter)).toEqual(["vEthernet (WSL)", "VirtualBox Host-Only Network"]);
  });

  it("shows two real adapters as equals, in the server's order", () => {
    const { main, others } = placesFor([cable, wifi, wsl], "terminal");
    expect(main.map((p) => [p.adapter, p.url])).toEqual([
      ["Ethernet", "http://192.168.1.40:7777"],
      ["Wi-Fi", "http://192.168.29.211:7777"],
    ]);
    expect(others).toHaveLength(1);
  });

  it("shows the virtual adapters large when they are all there is", () => {
    const { main, others } = placesFor([wsl, vbox], "back_office");
    expect(main.map((p) => p.url)).toEqual(["http://172.25.224.1:7777/backoffice/", "http://10.0.75.1:7777/backoffice/"]);
    expect(others).toEqual([]);
  });

  it("has nothing to show with no addresses, or for a kind the server did not answer for", () => {
    expect(placesFor([], "terminal")).toEqual({ main: [], others: [] });
    expect(placesFor([wifi], "guest")).toEqual({ main: [], others: [] });
  });
});

describe("namedPlaceFor", () => {
  const named = address("mez.local", "").apps;

  it("is the kind's address by the server's name, with its code (SET-1)", () => {
    expect(namedPlaceFor(named, "kitchen")).toEqual({ url: "http://mez.local:7777/kitchen", svg: "<svg>mez.local/kitchen</svg>", adapter: "" });
  });

  it("is nothing where the server announces no name, or for a kind it did not answer for", () => {
    expect(namedPlaceFor([], "terminal")).toBeNull();
    expect(namedPlaceFor(named, "guest")).toBeNull();
  });
});

describe("svgSrc", () => {
  it("is a data address an image can show, whatever is in the SVG", () => {
    const src = svgSrc('<svg viewBox="0 0 1 1"><path d="M0 0#"/></svg>');
    expect(src.startsWith("data:image/svg+xml;charset=utf-8,")).toBe(true);
    expect(src).not.toMatch(/[<>"#]/);
  });
});

describe("addressPieces (SET-32)", () => {
  it.each<[string, string[]]>([
    ["192.168.29.211:7864/backoffice/", ["192.168.29.211:", "7864/", "backoffice/"]],
    ["mez.local:7777/kitchen", ["mez.local:", "7777/", "kitchen"]],
    ["mez.local:7777", ["mez.local:", "7777"]],
    ["localhost", ["localhost"]],
    ["", []],
  ])("%s", (address, pieces) => {
    expect(addressPieces(address)).toEqual(pieces);
    expect(addressPieces(address).join("")).toBe(address);
  });
});

describe("secondDevices", () => {
  it("says what one of each is, for the code's line (SET-30)", () => {
    expect(secondDevices.map((d) => `For one ${d.one}.`)).toEqual(["For one till.", "For one kitchen display.", "For one back office computer."]);
  });
});

describe("serverAddresses", () => {
  it("is the server's answer, by name and by number, or none of either when it cannot be asked", async () => {
    const answer = { this_computer_only: false, named: address("mez.local", "").apps, addresses: [address("192.168.1.10", "Wi-Fi")] };
    const ok = { get: async () => answer } as unknown as ApiClient;
    expect(await serverAddresses(ok)).toEqual({ ...answer, container: false });
    const down = { get: async () => Promise.reject(new ApiError("network", "unreachable")) } as unknown as ApiClient;
    expect(await serverAddresses(down)).toEqual({ this_computer_only: false, container: false, named: [], addresses: [] });
  });

  // A server listening on this computer alone says so, and the step says it in place of an address
  // nothing answers at (SET-19). An older server, which does not say, is taken not to be.
  it("says when the server listens on this computer alone", async () => {
    const alone = { get: async () => ({ this_computer_only: true, named: [], addresses: [] }) } as unknown as ApiClient;
    expect((await serverAddresses(alone)).this_computer_only).toBe(true);
    const older = { get: async () => ({ named: [], addresses: [] }) } as unknown as ApiClient;
    expect((await serverAddresses(older)).this_computer_only).toBe(false);
  });

  // In a container the server offers the address it was told and no name, or nothing at all, and says it
  // is a container so the step can say how to set the address (ADR-741). A server not in one says no such key.
  it("says when the server runs in a container", async () => {
    const told = { container: true, this_computer_only: false, named: [], addresses: [address("192.168.29.40", "")] };
    const inOne = { get: async () => told } as unknown as ApiClient;
    expect(await serverAddresses(inOne)).toEqual(told);
    const notTold = { get: async () => ({ container: true, this_computer_only: false, named: [], addresses: [] }) } as unknown as ApiClient;
    expect((await serverAddresses(notTold)).container).toBe(true);
    const pc = { get: async () => ({ this_computer_only: false, named: [], addresses: [] }) } as unknown as ApiClient;
    expect((await serverAddresses(pc)).container).toBe(false);
  });
});

describe("makeCode", () => {
  it("asks for a code for that kind of device, by its starting name", async () => {
    const asked: unknown[] = [];
    const api = {
      post: async (path: string, body: unknown) => {
        asked.push(path, body);
        return { code: "ABCD-2345", expires_at: "2026-10-07T04:40:00Z" };
      },
    } as unknown as ApiClient;
    expect((await makeCode(api, secondDevice("kitchen"))).code).toBe("ABCD-2345");
    expect(asked).toEqual(["/api/v1/devices/codes", { name: "Kitchen", kind: "kitchen" }]);
  });
});

describe("untilWords", () => {
  it("is a time of day in the venue's zone, as every screen writes one, or ten minutes when the server's time cannot be read", () => {
    // ES-4: it was "until 0:00" on a computer whose locale has no AM or PM.
    expect(untilWords("2026-10-07T04:40:00Z", "Asia/Kolkata")).toBe("until 10:10 AM");
    expect(untilWords("2026-10-07T18:40:00Z", "Asia/Kolkata")).toBe("until 12:10 AM");
    expect(untilWords("2026-10-07T04:40:00Z")).toMatch(/^until \d{1,2}:\d{2} (AM|PM)$/);
    expect(untilWords("soon")).toBe("for 10 minutes");
  });
});

describe("codeError", () => {
  it.each<[unknown, string]>([
    [new ApiError("network", "unreachable"), "running on this computer"],
    [new ApiError("forbidden", "no", 403, "device.manage"), "under Devices"],
    [new ApiError("invalid_request", "a name of 1 to 40 characters is needed", 400, "name"), "a name of 1 to 40"],
    [new TypeError("x"), "Try again"],
  ])("%s", (err, says) => {
    expect(codeError(err, "localhost:7777")).toContain(says);
  });
});
