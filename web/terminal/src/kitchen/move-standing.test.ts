import { describe, expect, it } from "vitest";
import type { ExpoBoardResponse, KitchenBoardResponse, KitchenTicketResponse } from "../../../shared/api-types";
import { dishStanding, servedStanding, ticketStanding, undoStanding, type TicketAsk } from "./move-standing";

type Line = KitchenTicketResponse["lines"][number];
const line = (over: Partial<Line> = {}) =>
  ({ id: 1, name: "Masala dosa", qty: 1, status: "sent", done: false, done_units: [], modifiers: [], notes: [], ...over }) as unknown as Line;
const ticket = (status: string, lines: Line[] = [line()], seq = 1) => ({ order_id: "o1", ticket_seq: seq, status, lines }) as unknown as KitchenTicketResponse;
const board = (...tickets: KitchenTicketResponse[]) => ({ tickets }) as unknown as KitchenBoardResponse;
const voided = [line({ status: "voided" })];
const gone = board();
const t = ticket("fired");

describe("a kept tap against the board as its turn comes (ADR-763)", () => {
  const cases: [TicketAsk, string, KitchenBoardResponse, string][] = [
    ["start", "still New", board(ticket("fired")), "send"],
    ["start", "started elsewhere", board(ticket("in_progress")), "done"],
    ["start", "already on the pass", board(ticket("ready")), "done"],
    ["start", "gone", gone, "T6 is no longer on the board."],
    ["ready", "still being made", board(ticket("in_progress")), "send"],
    ["ready", "recalled elsewhere, so New: the server would take it", board(ticket("fired")), "T6 has already moved on another screen."],
    ["ready", "readied elsewhere, or by its last dish", board(ticket("ready")), "done"],
    ["ready", "gone", gone, "T6 is no longer on the board."],
    ["readyNew", "still New", board(ticket("fired")), "send"],
    ["readyNew", "started elsewhere: Ready is still what was asked", board(ticket("in_progress")), "send"],
    ["readyNew", "readied elsewhere", board(ticket("ready")), "done"],
    ["clear", "every dish voided, as it was", board(ticket("fired", voided)), "send"],
    ["clear", "on the pass, voided", board(ticket("ready", voided)), "send"],
    ["clear", "cleared elsewhere", gone, "done"],
    ["recall", "still on the pass", board(ticket("ready")), "send"],
    ["recall", "recalled elsewhere", board(ticket("fired")), "done"],
    ["recall", "served elsewhere", gone, "T6 is no longer on the board."],
    ["recallDone", "off the pass, as the drawer shows it", gone, "send"],
    ["recallDone", "back on the board already", board(ticket("fired")), "done"],
    ["serve", "still on the pass", board(ticket("ready")), "send"],
    ["serve", "served elsewhere", gone, "done"],
    ["serve", "recalled elsewhere", board(ticket("fired")), "T6 has already moved on another screen."],
    ["start", "every dish voided since", board(ticket("fired", voided)), "Every dish on T6 was voided since: it did not move."],
    ["ready", "every dish voided since", board(ticket("in_progress", voided)), "Every dish on T6 was voided since: it did not move."],
    ["serve", "every dish voided since", board(ticket("ready", voided)), "Every dish on T6 was voided since: it did not move."],
  ];
  it.each(cases)("%s, %s", (ask, _when, now, want) => {
    const got = ticketStanding(now, t, ask, "T6");
    expect(typeof got === "string" ? got : got.said).toBe(want);
  });

  it("is sent when the board was never read", () => {
    expect(ticketStanding(undefined, t, "ready", "T6")).toBe("send");
    expect(dishStanding(undefined, t, { id: 1, unit: 1, name: "Dosa" }, true, "T6")).toBe("send");
  });

  it("reads its own ticket of the order, not another", () => {
    expect(ticketStanding(board(ticket("ready", undefined, 2), ticket("in_progress")), t, "ready", "T6")).toBe("send");
  });
});

describe("a kept dish", () => {
  const dosa = { id: 1, unit: 1, name: "Dosa" };
  const at = (b: KitchenBoardResponse, done = true, of = dosa) => {
    const got = dishStanding(b, t, of, done, "T6");
    return typeof got === "string" ? got : got.said;
  };
  it("is sent while it is as it was", () => {
    expect(at(board(ticket("fired")))).toBe("send");
    expect(at(board(ticket("in_progress", [line({ done: true })])), false)).toBe("send");
  });
  it("is nothing to do when another screen did it", () => {
    expect(at(board(ticket("fired", [line({ done: true })])))).toBe("done");
    expect(at(board(ticket("fired")), false)).toBe("done");
    expect(at(board(ticket("ready")))).toBe("done");
  });
  it("is read by its portion", () => {
    const two = board(ticket("fired", [line({ qty: 2, done_units: [1] })]));
    expect(at(two)).toBe("done");
    expect(at(two, true, { ...dosa, unit: 2 })).toBe("send");
  });
  it("says so when it cannot be marked now", () => {
    expect(at(board(ticket("ready")), false)).toBe("Dosa on T6 changed on another screen.");
    expect(at(gone)).toBe("Dosa on T6 is no longer on the board.");
    expect(at(board(ticket("fired", voided)))).toBe("Dosa on T6 is no longer on the board.");
  });
});

describe("a kept Undo", () => {
  const at = (b: KitchenBoardResponse, of: "ready" | "recall" | "serve") => {
    const got = undoStanding(b, t, of, "T6");
    return typeof got === "string" ? got : got.said;
  };
  const since = "T6 has moved since: nothing to undo.";
  it("is for a ticket still where its move put it", () => {
    expect(at(board(ticket("ready")), "ready")).toBe("send");
    expect(at(board(ticket("fired")), "recall")).toBe("send");
    expect(at(gone, "serve")).toBe("send");
  });
  it("says the ticket has moved since", () => {
    expect(at(gone, "ready")).toBe(since);
    expect(at(board(ticket("fired")), "ready")).toBe(since);
    expect(at(board(ticket("ready")), "recall")).toBe(since);
    expect(at(board(ticket("ready")), "serve")).toBe(since);
  });
});

describe("a kept Served on the expo's board", () => {
  const expo = (...tickets: KitchenTicketResponse[]) => ({ orders: tickets.length ? [{ order_id: "o1", tickets }] : [] }) as unknown as ExpoBoardResponse;
  const at = (b: ExpoBoardResponse | undefined) => {
    const got = servedStanding(b, "o1", [1, 2], "T6");
    return typeof got === "string" ? got : got.said;
  };
  it("is sent while all it took is on the pass, whatever else has come up since", () => {
    expect(at(expo(ticket("ready"), ticket("ready", undefined, 2), ticket("ready", undefined, 3)))).toBe("send");
    expect(at(undefined)).toBe("send");
  });
  it("is done when another screen served it", () => {
    expect(at(expo())).toBe("done");
    expect(at(expo(ticket("fired", undefined, 3)))).toBe("done");
  });
  it("is not sent when some of it has gone, or is being made again", () => {
    const moved = "T6 has already moved on another screen.";
    expect(at(expo(ticket("ready")))).toBe(moved);
    expect(at(expo(ticket("ready"), ticket("fired", undefined, 2)))).toBe(moved);
  });
});
