// The venue's staff, as the lock screen, an approval and the back office
// list them. One key and one shape: the list of people, never the response
// around it, so every screen reading the cache reads the same thing.

import { useQuery } from "@tanstack/react-query";
import type { StaffListResponse, StaffResponse } from "./api-types";
import { useAuthStore } from "./auth/use-auth";

export const staffListKey = ["staff"] as const;

/**
 * Which list, and under which key. The back office's lock screen asks for
 * only those whose role opens a section of it (EB-2, ADR-611); its key is
 * its own, so the audit's and the tips' lists of everyone are never the
 * short one, and under "staff" still, so refreshing one refreshes both.
 */
export function staffListQuery(backOffice: boolean): { key: readonly string[]; path: string } {
  return backOffice ? { key: [...staffListKey, "back_office"], path: "/api/v1/staff?for=back_office" } : { key: staffListKey, path: "/api/v1/staff" };
}

export interface StaffListOptions {
  /** "always" reads it afresh each time the screen shows, cached or not. */
  refetchOnMount?: boolean | "always";
  staleTime?: number;
  /** Only who can open the back office, for its lock screen. */
  backOffice?: boolean;
}

export function useStaffList({ backOffice = false, ...options }: StaffListOptions = {}) {
  const store = useAuthStore();
  const { key, path } = staffListQuery(backOffice);
  return useQuery<StaffResponse[]>({
    queryKey: key,
    queryFn: ({ signal }) => store.api.get<StaffListResponse>(path, { signal }).then((r) => r.staff),
    ...options,
  });
}
