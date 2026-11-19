import { describe, expect, it } from "vitest";
import { approvalPath, approversKey } from "./use-approvals";

describe("approvalPath", () => {
  it("names the permission the approval gives", () => {
    expect(approvalPath("tip.approve")).toBe("/api/v1/approvals/tip.approve");
    expect(approvalPath("line.void")).toBe("/api/v1/approvals/line.void");
  });

  it("keeps each permission's approvers apart in the cache", () => {
    expect(approversKey("line.void")).not.toEqual(approversKey("line.comp"));
  });
});
