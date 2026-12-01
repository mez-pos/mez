// The wiring between who is on a device and its live stream, as plain logic
// so it is tested without a screen. AuthProvider runs it for as long as it
// is mounted.

import type { Credentials } from "../api";
import type { RealtimeConnection } from "../realtime";
import type { AuthStore } from "./auth-store";

/** What the binding needs of the auth store. */
export type BoundStore = Pick<AuthStore, "subscribe" | "credentialFailed" | "current"> & { readonly credentials: Credentials };

/** What the binding needs of the stream. */
export type BoundStream = Pick<RealtimeConnection, "restart" | "sessionChanged" | "subscribe" | "current" | "onSessionEnded">;

/**
 * Binds the store and the stream both ways, and returns what lets them go.
 *
 * - A new device token (paired, or forgotten) is a new stream identity: the
 *   stream starts again.
 * - Someone signing in or out, the lock included, is said on the socket
 *   that is open: the stream hears the venue's orders only while someone is
 *   signed in on this device, and keeps its place meanwhile (ADR-725).
 * - The stream can learn first that the session has ended (signed out on
 *   another screen, its hours run out, its person let go): a device signed
 *   in locks, as a refused request would lock it. One still checking its
 *   stored session at boot leaves it to that check, which says "expired".
 * - The stream can learn first that the device was unpaired: a till left
 *   idle overnight makes no requests, but its socket is refused at once.
 */
export function bindStream(store: BoundStore, realtime: BoundStream): () => void {
  let device = store.credentials.deviceToken();
  let staff = store.credentials.staffToken();
  const offStore = store.subscribe(() => {
    const nextDevice = store.credentials.deviceToken();
    const nextStaff = store.credentials.staffToken();
    if (nextDevice !== device) {
      device = nextDevice;
      staff = nextStaff;
      realtime.restart();
      return;
    }
    if (nextStaff !== staff) {
      staff = nextStaff;
      realtime.sessionChanged();
    }
  });
  const offEnded = realtime.onSessionEnded(() => {
    if (store.current().kind === "signed_in") store.credentialFailed("sign_in_required");
  });
  const offStatus = realtime.subscribe(() => {
    const s = realtime.current();
    if (s.state === "unpaired") store.credentialFailed(s.code);
  });
  return () => {
    offStore();
    offEnded();
    offStatus();
  };
}
