// React binding for AuthStore, and the wiring between auth and the stream.

import { createContext, useContext, useEffect, useSyncExternalStore, type ReactNode } from "react";
import type { RealtimeConnection } from "../realtime";
import type { AuthStatus, AuthStore } from "./auth-store";
import { bindStream } from "./stream-binding";

const AuthContext = createContext<AuthStore | null>(null);

interface AuthProviderProps {
  store: AuthStore;
  realtime: RealtimeConnection;
  children: ReactNode;
}

export function AuthProvider({ store, realtime, children }: AuthProviderProps) {
  useEffect(() => {
    void store.boot();
  }, [store]);

  // The device's credentials and its stream, each told of the other's
  // changes: a new pairing, a sign-in or a lock, a session ended, an
  // unpairing heard first on the socket (stream-binding.ts).
  useEffect(() => bindStream(store, realtime), [store, realtime]);

  return <AuthContext.Provider value={store}>{children}</AuthContext.Provider>;
}

export function useAuthStore(): AuthStore {
  const store = useContext(AuthContext);
  if (!store) throw new Error("useAuth needs an AuthProvider above it");
  return store;
}

export function useAuth(): AuthStatus {
  const store = useAuthStore();
  return useSyncExternalStore(store.subscribe, store.current);
}
