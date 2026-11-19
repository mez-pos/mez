// A manager's approval, as the server knows it (ADR-570): who may give one
// for a permission, so the approval sheet lists only them (ET-8, TILL-26),
// and an approval checked when it is given, for a sheet whose action comes
// later (a card keyed with a tip, ET-1). The check acts on nothing: the
// command the approval goes with is checked again, and only that counts.

import { useQuery } from "@tanstack/react-query";
import type { ApprovalResponse, Override, Permission, StaffListResponse, StaffResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";

/** Where the server answers for one permission's approvals. */
export function approvalPath(permission: Permission): string {
  return `/api/v1/approvals/${encodeURIComponent(permission)}`;
}

export const approversKey = (permission: Permission) => ["approvers", permission] as const;

/** The staff who may give this approval, read afresh each time the sheet asks: a role can change. */
export function useApprovers(permission: Permission) {
  const store = useAuthStore();
  return useQuery<StaffResponse[]>({
    queryKey: approversKey(permission),
    queryFn: ({ signal }) => store.api.get<StaffListResponse>(approvalPath(permission), { signal }).then((r) => r.staff),
    refetchOnMount: "always",
  });
}

/** Checks an approval now; resolves with who gave it, or rejects as the command would. */
export function useApprovalCheck(): (permission: Permission, approval: Override) => Promise<StaffResponse> {
  const store = useAuthStore();
  return (permission, approval) => store.api.post<ApprovalResponse>(approvalPath(permission), approval).then((r) => r.approved_by);
}
