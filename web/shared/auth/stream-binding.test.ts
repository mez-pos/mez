import { describe, expect, it, vi } from "vitest";
import type { DeviceResponse } from "../api-types";
import type { RealtimeStatus } from "../realtime";
import type { AuthStatus } from "./auth-store";
import { bindStream, type BoundStore, type BoundStream } from "./stream-binding";

const till = { id: "dev_TILL0001", name: "Till", kind: "terminal" } as DeviceResponse;
const signedIn = {
  kind: "signed_in",
  device: till,
  staff: { id: "stf_MEERA001", name: "Meera Iyer", role: "Cashier" },
  permissions: [],
  expiresAt: "",
} as unknown as AuthStatus;

/** A store whose tokens a test sets, telling its listeners as the real one does. */
function fakeStore(device: string | null, staff: string | null) {
  const listeners = new Set<() => void>();
  const tokens = { device, staff };
  const credentialFailed = vi.fn();
  let status: AuthStatus = staff ? signedIn : { kind: "checking" };
  const store: BoundStore = {
    credentials: { deviceToken: () => tokens.device, staffToken: () => tokens.staff },
    current: () => status,
    subscribe: (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    credentialFailed,
  };
  const set = (next: Partial<typeof tokens>) => {
    Object.assign(tokens, next);
    for (const l of listeners) l();
  };
  const becomes = (next: AuthStatus) => (status = next);
  return { store, set, becomes, credentialFailed, listening: () => listeners.size };
}

/** A stream that records what it was told, and can speak first. */
function fakeStream() {
  const statusListeners = new Set<() => void>();
  const endedListeners = new Set<() => void>();
  let status: RealtimeStatus = { state: "live", since: 0 };
  const stream: BoundStream = {
    restart: vi.fn(),
    sessionChanged: vi.fn(),
    current: () => status,
    subscribe: (l) => {
      statusListeners.add(l);
      return () => statusListeners.delete(l);
    },
    onSessionEnded: (l) => {
      endedListeners.add(l);
      return () => endedListeners.delete(l);
    },
  };
  return {
    stream,
    becomes: (next: RealtimeStatus) => {
      status = next;
      for (const l of statusListeners) l();
    },
    sessionEnds: () => {
      for (const l of endedListeners) l();
    },
    listening: () => statusListeners.size + endedListeners.size,
  };
}

describe("bindStream (ADR-725)", () => {
  it("says a sign-in and a lock on the open socket, and never starts it again for them", () => {
    const s = fakeStore("nfd_till", null);
    const r = fakeStream();
    bindStream(s.store, r.stream);

    s.set({ staff: "nfs_meera" });
    s.set({ staff: null });
    s.set({ staff: null }); // nothing changed: nothing said

    expect(r.stream.sessionChanged).toHaveBeenCalledTimes(2);
    expect(r.stream.restart).not.toHaveBeenCalled();
  });

  it("starts the stream again for a new device, which says its person in its hello", () => {
    const s = fakeStore(null, null);
    const r = fakeStream();
    bindStream(s.store, r.stream);

    s.set({ device: "nfd_till", staff: "nfs_meera" });
    expect(r.stream.restart).toHaveBeenCalledTimes(1);
    expect(r.stream.sessionChanged).not.toHaveBeenCalled();

    s.set({ staff: "nfs_arjun" });
    expect(r.stream.sessionChanged).toHaveBeenCalledTimes(1);
  });

  it("locks the device when the stream says the session has ended", () => {
    const s = fakeStore("nfd_till", "nfs_meera");
    const r = fakeStream();
    bindStream(s.store, r.stream);
    r.sessionEnds();
    expect(s.credentialFailed).toHaveBeenCalledWith("sign_in_required");
  });

  it("leaves a refusal at boot to the stored session's own check, which says it expired", () => {
    const s = fakeStore("nfd_till", "nfs_stale");
    s.becomes({ kind: "checking" });
    const r = fakeStream();
    bindStream(s.store, r.stream);
    r.sessionEnds();
    expect(s.credentialFailed).not.toHaveBeenCalled();
  });

  it("still hears an unpairing first on the stream", () => {
    const s = fakeStore("nfd_till", null);
    const r = fakeStream();
    bindStream(s.store, r.stream);
    r.becomes({ state: "reconnecting", attempt: 1, retryAt: 0, reason: "checking" });
    expect(s.credentialFailed).not.toHaveBeenCalled();
    r.becomes({ state: "unpaired", code: "device_revoked" });
    expect(s.credentialFailed).toHaveBeenCalledWith("device_revoked");
  });

  it("lets both go", () => {
    const s = fakeStore("nfd_till", null);
    const r = fakeStream();
    const off = bindStream(s.store, r.stream);
    off();
    expect(s.listening()).toBe(0);
    expect(r.listening()).toBe(0);
    r.sessionEnds();
    expect(s.credentialFailed).not.toHaveBeenCalled();
  });
});
