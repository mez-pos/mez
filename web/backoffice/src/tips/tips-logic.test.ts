import { describe, expect, it } from "vitest";
import { ApiError } from "../../../shared/api";
import type { ErrorCode, TipPoolResponse } from "../../../shared/api-types";
import { headWords, membersOf, poolWords, ruleWords, startingRows, tipProblem, toMinutes } from "./tips-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });

const pool: TipPoolResponse = {
  shift_id: 1,
  pooled: false,
  rule: "hours",
  total: inr(7000),
  members: [
    { staff_id: "stf_RAVI0001", name: "Ravi", role: "cashier", in_pool: true, minutes: 0, weight: 1, taken: inr(5000), share: inr(0) },
    { staff_id: "stf_PRIYA001", name: "Priya", role: "manager", in_pool: true, minutes: 270, weight: 2, taken: inr(2000), share: inr(0) },
  ],
};

describe("toMinutes", () => {
  it("turns hours and minutes into minutes", () => {
    expect(toMinutes("8", "30")).toBe(510);
    expect(toMinutes("", "45")).toBe(45);
    expect(toMinutes("4", "")).toBe(240);
    expect(toMinutes("", "")).toBe(0);
  });
  it("refuses what is not a time", () => {
    expect(toMinutes("8.5", "")).toBeNull();
    expect(toMinutes("-1", "")).toBeNull();
    expect(toMinutes("1", "60")).toBeNull();
    expect(toMinutes("37", "")).toBeNull();
    expect(toMinutes("eight", "")).toBeNull();
  });
});

describe("startingRows and membersOf", () => {
  it("starts with the suggested people in, then the rest of the staff out", () => {
    const rows = startingRows(pool, [
      { id: "stf_PRIYA001", name: "Priya", role: "owner" },
      { id: "stf_ASHA0001", name: "Asha", role: "cashier" },
    ]);
    expect(rows.map((r) => [r.staffId, r.inPool])).toEqual([
      ["stf_RAVI0001", true],
      ["stf_PRIYA001", true],
      ["stf_ASHA0001", false],
    ]);
    expect(rows[1]).toMatchObject({ hours: "4", minutes: "30" });
    expect(membersOf(rows)).toEqual([
      { staff_id: "stf_RAVI0001", minutes: 0 },
      { staff_id: "stf_PRIYA001", minutes: 270 },
    ]);
  });
  it("sends nothing while someone's hours are not a time", () => {
    const rows = startingRows(pool, []).map((r) => ({ ...r, minutes: "75" }));
    expect(membersOf(rows)).toBeNull();
  });
});

describe("words", () => {
  it("names the rules", () => {
    expect(ruleWords("even")).toBe("Split evenly");
    expect(ruleWords("hours")).toBe("Split by hours worked");
  });
  it("says why a pool was refused", () => {
    const refused = (code: ErrorCode, message = "") => new ApiError(code, message, 409);
    expect(tipProblem(refused("already_pooled"), "even")).toMatch(/already pooled/);
    expect(tipProblem(refused("invalid_tip_pool", "invalid tip pool: staff 3 has no hours"), "hours")).toBe("Enter hours for everyone in the pool.");
    // The code decides, not the server's developer words: an empty pool is caught before it is sent.
    expect(tipProblem(refused("invalid_tip_pool", "invalid tip pool: nobody is in it"), "hours")).toBe("Enter hours for everyone in the pool.");
    expect(tipProblem(refused("invalid_tip_pool", "invalid tip pool: nobody is in it"), "even")).toBe("These people can't be pooled. Check who is in.");
    // A role at 0 takes no share (Phase 20 Task 52): a pool of only such people gives the tips to nobody.
    expect(tipProblem(refused("invalid_tip_pool", "Nobody in it has a role that takes a share."), "role_weight")).toBe(
      "Everyone in the pool has a role at 0, which takes no share. Put in someone whose role weighs more.",
    );
    expect(tipProblem(new ApiError("bad_response", "bad gateway", 502), "even")).toBe("Can't reach the mez server to load the tips.");
    expect(tipProblem(new ApiError("network", "x"), "even")).toBe("Can't reach the mez server to load the tips.");
    expect(tipProblem(refused("forbidden"), "even")).toMatch(/permission/);
  });
});

// Kept by whoever took them (Phase 19 Task 18c2).
describe("tips kept by whoever took them", () => {
  const kept: TipPoolResponse = { ...pool, rule: "kept" };
  const staff = [
    { id: "stf_RAVI0001", name: "Ravi", role: "cashier", active: true },
    { id: "stf_ASHA0001", name: "Asha", role: "cashier", active: true },
  ] as unknown as Parameters<typeof startingRows>[1];

  it("names the rule", () => {
    expect(ruleWords("kept")).toBe("Kept by whoever took them");
  });

  it("starts from the takers alone, each in: nobody else is the rule's to add", () => {
    expect(startingRows(kept, staff).map((r) => [r.name, r.inPool])).toEqual([
      ["Ravi", true],
      ["Priya", true],
    ]);
    // The other rules still offer the rest of the staff, out.
    expect(startingRows(pool, staff).map((r) => r.name)).toEqual(["Ravi", "Priya", "Asha"]);
  });

  it("records rather than pools, in its words", () => {
    expect(poolWords("kept", inr(7000), 2)).toEqual({
      button: "Record the tips",
      confirm: "Each keeps the tips on their own payments: ₹70.00 among 2 people. Once recorded it can't be changed.",
      done: "The tips are recorded.",
      when: "Recorded",
    });
    expect(poolWords("even", inr(7000), 1)).toEqual({
      button: "Pool the tips",
      confirm: "Pool ₹70.00 among 1 person? A pool can't be changed once it's made.",
      done: "The tips are pooled.",
      when: "Pooled",
    });
  });
});

describe("the head (EB-19, Task 49e2)", () => {
  it("says which day the tips are for, then the rule", () => {
    expect(headWords({ trading_day: "2026-11-20", rule: "even" })).toEqual(["Shift of 20 Nov 2026", "Split evenly"]);
  });
  it("says the rule alone from a server that does not send the day", () => {
    expect(headWords({ rule: "even" })).toEqual(["Split evenly"]);
  });
});
