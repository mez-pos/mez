import { describe, expect, it } from "vitest";
import { leftWords } from "./left-ticket";

const meeras = { orderId: "ord_7K3M9QX2", by: { id: "stf_MEERA001", name: "Meera Iyer" } };
const nobodys = { orderId: "ord_7K3M9QX2", by: null };
const line = { id: 2 } as never;
const order = (extra: Partial<{ status: "open" | "held" | "settling" | "closed" | "reopened"; number: number; lines: never[] }> = {}) => ({
  status: "open" as const,
  number: 21,
  lines: [line],
  ...extra,
});

describe("leftWords", () => {
  it("names who left which order open (ADR-573)", () => {
    expect(leftWords(meeras, order(), null)).toBe("Meera Iyer left order #0021 open.");
  });
  it("names a table's order by its table", () => {
    expect(leftWords(meeras, order(), "T4")).toBe("Meera Iyer left T4's order open.");
  });
  it("says it plainly when nobody's name was kept", () => {
    expect(leftWords(nobodys, order(), null)).toBe("Order #0021 was left open.");
    expect(leftWords(nobodys, order(), "T4")).toBe("T4's order was left open.");
    expect(leftWords({ orderId: "ord_1", by: { id: "stf_1", name: "  " } }, order(), null)).toBe("Order #0021 was left open.");
  });
  it("says it of a bill being paid, or reopened", () => {
    expect(leftWords(meeras, order({ status: "settling" }), null)).toBe("Meera Iyer left order #0021 open.");
    expect(leftWords(meeras, order({ status: "reopened" }), null)).toBe("Meera Iyer left order #0021 open.");
  });
  it("says nothing of an order closed since, or one with nothing on it", () => {
    expect(leftWords(meeras, order({ status: "closed" }), null)).toBeNull();
    expect(leftWords(meeras, order({ lines: [] }), null)).toBeNull();
  });
});
