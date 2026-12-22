import { describe, expect, it } from "vitest";
import { offersTabletApp, pairView, tabletAppVersion } from "./tablet-app";

const chrome = "Mozilla/5.0 (Linux; Android 13; SM-X200) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36";
const samsung = "Mozilla/5.0 (Linux; Android 14; SAMSUNG SM-X710) AppleWebKit/537.36 (KHTML, like Gecko) SamsungBrowser/26.0 Chrome/122.0.0.0 Safari/537.36";
const theApp =
  "Mozilla/5.0 (Linux; Android 13; SM-X200 Build/TP1A.220624.014; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/131.0.0.0 Safari/537.36";
const ipad = "Mozilla/5.0 (iPad; CPU OS 17_5 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.5 Mobile/15E148 Safari/604.1";
const desktopSite = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36";
const chromebook = "Mozilla/5.0 (X11; CrOS x86_64 14541.0.0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36";
const windows = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36";

describe("the mez app offered by a pairing screen (ADR-748)", () => {
  it("is offered to an Android tablet's browser, for a till or a kitchen display", () => {
    expect(offersTabletApp(chrome, "terminal")).toBe(true);
    expect(offersTabletApp(chrome, "kitchen")).toBe(true);
    expect(offersTabletApp(samsung, "terminal")).toBe(true);
  });

  it("is offered to a large tablet whose Chrome asks for the desktop site: Linux, and touched", () => {
    expect(offersTabletApp(desktopSite, "terminal", 5)).toBe(true);
    expect(offersTabletApp(desktopSite, "terminal", 1)).toBe(true);
    expect(offersTabletApp(desktopSite, "kitchen", 10)).toBe(true);
    expect(offersTabletApp(desktopSite, "terminal", 0)).toBe(false);
    expect(offersTabletApp(desktopSite, "terminal")).toBe(false);
    expect(offersTabletApp(chromebook, "terminal", 10)).toBe(false);
    expect(offersTabletApp(windows, "terminal", 10)).toBe(false);
    expect(offersTabletApp(desktopSite, "backoffice", 10)).toBe(false);
  });

  it("holds a scanned code while the PC is asked, with nothing to press", () => {
    expect(pairView("asking", "7K3M-9QX2")).toBe("waiting");
    expect(pairView("offered", "7K3M-9QX2")).toBe("offer");
    expect(pairView("none", "7K3M-9QX2")).toBe("form");
  });

  it("shows the form throughout where no code was scanned: there is none to spend", () => {
    expect(pairView("asking", null)).toBe("form");
    expect(pairView("offered", null)).toBe("form");
    expect(pairView("none", null)).toBe("form");
  });

  it("is not offered to the app itself, to another system, or for a back office", () => {
    expect(offersTabletApp(theApp, "terminal")).toBe(false);
    expect(offersTabletApp(ipad, "terminal")).toBe(false);
    expect(offersTabletApp(windows, "kitchen")).toBe(false);
    expect(offersTabletApp(chrome, "backoffice")).toBe(false);
    expect(offersTabletApp("", "terminal")).toBe(false);
  });

  const answers = (status: number, body: unknown) => (() => Promise.resolve(new Response(JSON.stringify(body), { status }))) as unknown as typeof fetch;

  it("reads which app the PC carries", async () => {
    expect(await tabletAppVersion(answers(200, { version: "v0.2.0-beta.7", version_code: 4100 }))).toBe("v0.2.0-beta.7");
  });

  it("is none on any doubt: a build without it, an answer that is not one, no answer", async () => {
    expect(await tabletAppVersion(answers(404, { error: { code: "app_not_built" } }))).toBeNull();
    expect(await tabletAppVersion(answers(403, { error: { code: "remote_not_allowed" } }))).toBeNull();
    expect(await tabletAppVersion(answers(200, { version: "" }))).toBeNull();
    expect(await tabletAppVersion(answers(200, ["v1"]))).toBeNull();
    expect(await tabletAppVersion((() => Promise.resolve(new Response("<html>", { status: 200 }))) as unknown as typeof fetch)).toBeNull();
    expect(await tabletAppVersion((() => Promise.reject(new TypeError("offline"))) as unknown as typeof fetch)).toBeNull();
  });
});
