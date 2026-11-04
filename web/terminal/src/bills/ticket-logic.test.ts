import { describe, expect, it } from "vitest";
import type { LineResponse, TicketResponse } from "../../../shared/api-types";
import { reprintable, stationWords } from "./ticket-logic";

const line = (id: number, qty: number, name: string, status: LineResponse["status"] = "active") => ({ id, qty, name, status }) as LineResponse;
const ticket = (seq: number, station: string, line_ids: number[]) =>
  ({ seq, station, line_ids, at: `2026-11-04T12:${String(seq).padStart(2, "0")}:00Z`, status: "fired" }) as TicketResponse;

describe("reprint a kitchen ticket (ADR-467)", () => {
  const lines = [line(2, 2, "Masala dosa"), line(3, 1, "Espresso"), line(4, 1, "Idli vada", "voided"), line(5, 1, "Vada", "voided")];

  it("lists the sent tickets newest first, each with what is still on it", () => {
    const got = reprintable({ lines, tickets: [ticket(6, "kitchen", [2, 4]), ticket(7, "bar", [3])] });
    expect(got.map((t) => [t.seq, t.station, t.items])).toEqual([
      [7, "Bar", "1 × Espresso"],
      [6, "Kitchen", "2 × Masala dosa"],
    ]);
  });

  it("leaves out a ticket whose every line was voided: there is nothing to print", () => {
    expect(reprintable({ lines, tickets: [ticket(8, "kitchen", [4, 5])] })).toEqual([]);
  });

  it("has nothing for an order with no ticket sent", () => {
    expect(reprintable({ lines, tickets: [] })).toEqual([]);
  });

  it("names a station in words, as the printer heads it", () => {
    expect(stationWords("kitchen")).toBe("Kitchen");
    expect(stationWords("cold_kitchen")).toBe("Cold kitchen");
    expect(stationWords("")).toBe("Kitchen");
  });
});
