import { describe, expect, it } from "vitest";
import { failedAt, failedOn, failureText, noFailures, withFailure, withoutTicket, withUnsent } from "./failures";

const ready = (ticket: string, what = ticket) => ({ ticket, button: "ready" as const, row: null, what });
const dish = (ticket: string, row: string, what: string) => ({ ticket, button: null, row, what });

describe("what failed on a board, in its head and on its tickets (ADR-764)", () => {
  const lost = withUnsent(withFailure(noFailures, "T2", "T2 did not move.", ready("T2")), [ready("P1"), dish("T5", "1-1", "Dosa on T5")]);

  it("says it in one line, what had no answer first and then what waited behind it", () => {
    expect(failureText(noFailures)).toBeNull();
    expect(failureText(lost)).toBe("T2 did not move. P1 and Dosa on T5 were not sent: tap again.");
  });

  it("marks the button or the dish each failed at, those not sent as well", () => {
    const on = failedOn(lost);
    expect(on.get("T2")).toEqual({ button: "ready", rows: new Set() });
    expect(on.get("P1")).toEqual({ button: "ready", rows: new Set() });
    expect(on.get("T5")).toEqual({ button: null, rows: new Set(["1-1"]) });
    expect(on.get("T9")).toBeUndefined();
  });

  it("lets a ticket tapped again take away its own words and mark, and no other's", () => {
    const first = withoutTicket(lost, "T2");
    expect(failureText(first)).toBe("P1 and Dosa on T5 were not sent: tap again.");
    const second = withoutTicket(first, "P1");
    expect(failureText(second)).toBe("Dosa on T5 was not sent: tap again.");
    expect(failedOn(second).has("P1")).toBe(false);
    expect(failureText(withoutTicket(second, "T5"))).toBeNull();
  });

  it("is the same list when the ticket had nothing, so nothing is drawn again", () => {
    expect(withoutTicket(lost, "T9")).toBe(lost);
  });

  it("keeps two of one ticket's, the newest first, and says the same words once", () => {
    const two = withFailure(withFailure(noFailures, "T1", "Dosa on T1 changed."), "T1", "Idli on T1 changed.");
    expect(failureText(two)).toBe("Idli on T1 changed. Dosa on T1 changed.");
    expect(failureText(withFailure(two, "T1", "Dosa on T1 changed."))).toBe("Dosa on T1 changed. Idli on T1 changed.");
  });

  it("marks both of two dishes with one name, and names them once", () => {
    const both = ["1-1", "1-2"].reduce((all, row) => withFailure(all, "T1", "Dosa on T1 changed.", dish("T1", row, "Dosa on T1")), noFailures);
    expect(failureText(both)).toBe("Dosa on T1 changed.");
    expect(failedOn(both).get("T1")?.rows).toEqual(new Set(["1-1", "1-2"]));
  });

  it("marks the button that was tapped, not the one that has taken its place", () => {
    const start = failedOn(withFailure(noFailures, "T1", "T1 did not move.", { ticket: "T1", button: "start", row: null, what: "T1" })).get("T1") ?? null;
    expect(failedAt(start, "start")).toBe(true);
    expect(failedAt(start, "ready")).toBe(false);
    expect(failedAt(null, "start")).toBe(false);
  });

  it("marks nothing for words that are of no tap", () => {
    expect(failedOn(withFailure(noFailures, "T1", "T1 has moved since.")).get("T1")).toBeUndefined();
  });
});
