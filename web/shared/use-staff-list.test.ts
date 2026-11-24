import { describe, expect, it } from "vitest";
import { staffListKey, staffListQuery } from "./use-staff-list";

describe("staffListQuery", () => {
  it("is everyone who works here, for the till's lock screen, an approval and the back office's lists", () => {
    expect(staffListQuery(false)).toEqual({ key: staffListKey, path: "/api/v1/staff" });
  });
  it("is only who can open the back office, for its lock screen, under a key of its own (EB-2)", () => {
    const q = staffListQuery(true);
    expect(q.path).toBe("/api/v1/staff?for=back_office");
    expect(q.key).toEqual(["staff", "back_office"]);
    // Under the same first word, so a change to anyone refreshes both lists.
    expect(q.key[0]).toBe(staffListKey[0]);
  });
});
