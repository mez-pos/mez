// The mez app for Android tablets, as a pairing screen offers it (ADR-748).
// A pairing code has one QR. A tablet's camera opens it in the tablet's
// browser, which would pair itself there and then, and a code is good once:
// the app, installed after, could not pair with it. So an Android browser is
// asked first, before the code is used, where the PC carries the app.

import type { AppKind } from "./storage";

/** Where the PC serves the app's package, and says which it carries (ADR-421). */
export const tabletAppPackage = "/app/mez.apk";
const tabletAppVersionRoute = "/api/v1/app";

/**
 * Whether this browser is one the app is for: Android, at a till or a kitchen
 * display, and not the app itself. The app is a WebView, and Android writes
 * "; wv)" in a WebView's name; a back office is a computer's work. A large
 * tablet's Chrome asks for the desktop site by default and then calls itself
 * Linux on X11, with no Android in it: taken for a tablet where the screen
 * is touched (`touchPoints`, the browser's `maxTouchPoints`) and it is not a
 * Chromebook. A Linux laptop with a touch screen is offered the app too,
 * which costs it one tap on "Use this browser instead".
 */
export function offersTabletApp(userAgent: string, app: AppKind, touchPoints = 0): boolean {
  if (app === "backoffice" || /;\s*wv\)/.test(userAgent)) return false;
  if (/\bAndroid\b/.test(userAgent)) return true;
  return /X11; Linux/.test(userAgent) && !/\bCrOS\b/.test(userAgent) && touchPoints > 0;
}

/** What the pairing screen has learnt of the app: still asking the PC, offered by it, or none. */
export type TabletAppOffer = "asking" | "offered" | "none";

/**
 * What stands where the pairing form does (ADR-748). With a code from a
 * scanned link: `waiting` while the PC is asked, with nothing to press, since
 * a Pair pressed then would spend the code the app is to have; the `offer`
 * where the PC carries the app; the `form` otherwise, the code tried at once.
 * With no code there is nothing to spend, and the form shows throughout.
 */
export function pairView(offer: TabletAppOffer, linked: string | null): "waiting" | "offer" | "form" {
  if (linked === null || offer === "none") return "form";
  return offer === "asking" ? "waiting" : "offer";
}

/** How long the PC is given to say which app it carries: a pairing does not wait on a slow answer. */
const ANSWER_MS = 4000;

/**
 * The version of the app this PC carries, or null: a build without it, a
 * venue reached from outside (the package is the venue's network's alone),
 * or no answer. Any doubt is none, and the code is tried as it always was.
 */
export async function tabletAppVersion(ask: typeof fetch = fetch): Promise<string | null> {
  // Not AbortSignal.timeout: an older tablet's Chrome has none, and would be taken for a PC with no app.
  const stop = new AbortController();
  const timer = setTimeout(() => stop.abort(), ANSWER_MS);
  try {
    const res = await ask(tabletAppVersionRoute, { signal: stop.signal });
    if (!res.ok) return null;
    const body: unknown = await res.json();
    const version = typeof body === "object" && body !== null && "version" in body ? body.version : null;
    return typeof version === "string" && version !== "" ? version : null;
  } catch {
    return null;
  } finally {
    clearTimeout(timer);
  }
}
