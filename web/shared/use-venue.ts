// What the status bar reads from the server: the venue it is in, its clock,
// and the server's own version. They are read once; none changes while a
// till is open, and none is worth a request on every screen. The back
// office's Settings, which can change the venue's zone and day start, read
// the venue again after a save (venueKey). The back office also reads the
// server's health again now and then, for a newer mez the relay named
// (ADR-659): one query, which each screen reads as often as it needs.

import { useQuery } from "@tanstack/react-query";
import { useMemo } from "react";
import type { HealthResponse, VenueNameResponse } from "./api-types";
import { useAuth, useAuthStore } from "./auth/use-auth";
import { venueClock, type VenueClock } from "./venue-clock";

/** Every device's read of the venue, for a save to ask for again. */
export const venueKey = ["venue"] as const;

export function useVenue(): VenueNameResponse | undefined {
  const store = useAuthStore();
  const auth = useAuth();
  // Keyed by the device: pair this browser to another venue without a reload and
  // the old venue's name must not be the one on the bar.
  const device = auth.kind === "signed_in" || auth.kind === "locked" ? auth.device.id : null;
  return useQuery({
    queryKey: [...venueKey, device],
    queryFn: ({ signal }) => store.api.get<VenueNameResponse>("/api/v1/venue", { signal }),
    staleTime: Infinity,
  }).data;
}

/** The venue's clock: its zone and when its trading day begins (ADR-385); the device's zone and 04:00 until it is read. */
export function useVenueClock(): VenueClock {
  const venue = useVenue();
  return useMemo(() => venueClock(venue), [venue]);
}

/** How often a screen that says a newer mez reads health again: the relay asks after one about once an hour (ADR-659). */
export const RELEASE_REFRESH_MS = 30 * 60_000;

/** Every read of the server's health, one query whoever reads it. */
const healthKey = ["server-health"] as const;

/**
 * The server's health: its version, and a newer release where the relay
 * named one (ADR-659). Read once, or every `refreshMs` while a screen that
 * asks so is open: a release reaches a venue within the hour.
 */
export function useServerHealth(refreshMs?: number): HealthResponse | undefined {
  const store = useAuthStore();
  return useQuery({
    queryKey: healthKey,
    queryFn: ({ signal }) => store.api.get<HealthResponse>("/api/v1/health", { signal }),
    staleTime: refreshMs ?? Infinity,
    refetchInterval: refreshMs ?? false,
  }).data;
}

/** The server's version string, or null until it has answered. */
export function useServerVersion(): string | null {
  return useServerHealth()?.version ?? null;
}
