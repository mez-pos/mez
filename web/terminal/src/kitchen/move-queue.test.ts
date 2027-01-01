import { describe, expect, it } from "vitest";
import { ApiError } from "../../../shared/api";
import { createMoveQueue, leavingOf, notSentText, pendingOn, comingToPass, type MoveQueue, type Tap } from "./move-queue";

/** An answer held back until the test lets it go. */
function held() {
  let yes = () => {};
  let no: (err: unknown) => void = () => {};
  const promise = new Promise<void>((resolve, reject) => {
    yes = resolve;
    no = reject;
  });
  return { promise, yes, no };
}

/** Lets every promise that can settle do so. */
const settle = () => new Promise((resolve) => setTimeout(resolve, 0));

const refused = new ApiError("invalid_transition", "x", 409);
const noAnswer = new ApiError("timeout", "x");

/** A queue, what it sent in order, each answer to let go, and what it said. */
function bench() {
  const sent: string[] = [];
  const answers = new Map<string, ReturnType<typeof held>>();
  const failures: { ticket: string; text: string; unsent?: string[] }[] = [];
  let kept: readonly Tap[] = [];
  const queue: MoveQueue = createMoveQueue({
    onChange: (next) => {
      kept = next;
    },
    onFailure: (tap, text, unsent) => failures.push({ ticket: tap.ticket, text, ...(unsent.length > 0 ? { unsent: unsent.map((u) => u.what) } : {}) }),
  });
  const tap = (ticket: string, over: Partial<Tap> = {}): Tap => {
    const name = `${ticket}:${over.row ?? over.button ?? "ready"}`;
    return {
      ticket,
      button: "ready",
      row: null,
      counts: false,
      goes: "pass",
      what: ticket,
      before: () => "send",
      send: () => {
        sent.push(name);
        const answer = held();
        answers.set(name, answer);
        return answer.promise;
      },
      failed: () => `${ticket} did not move.`,
      ...over,
    };
  };
  const dish = (ticket: string, row: string, over: Partial<Tap> = {}) => tap(ticket, { button: null, row, goes: null, what: `dosa on ${ticket}`, ...over });
  const answer = async (name: string, err?: unknown) => {
    const a = answers.get(name);
    if (!a) throw new Error(`${name} was not sent`);
    if (err === undefined) a.yes();
    else a.no(err);
    await settle();
  };
  return { queue, sent, failures, tap, dish, answer, tickets: () => kept.map((k) => k.ticket) };
}

describe("the kitchen's kept taps (ADR-763)", () => {
  it("shows a tap as taken at once, before anything is sent", () => {
    const b = bench();
    expect(b.queue.keep(b.tap("T1"))).toBe("kept");
    expect(b.tickets()).toEqual(["T1"]);
    expect(b.sent).toEqual([]);
  });

  it("sends one at a time, in the order they were tapped", async () => {
    const b = bench();
    for (const t of ["T1", "T2", "T3"]) b.queue.keep(b.tap(t));
    await settle();
    expect(b.sent).toEqual(["T1:ready"]);
    expect(b.tickets()).toEqual(["T1", "T2", "T3"]);
    await b.answer("T1:ready");
    expect(b.sent).toEqual(["T1:ready", "T2:ready"]);
    expect(b.tickets()).toEqual(["T2", "T3"]);
    await b.answer("T2:ready");
    await b.answer("T3:ready");
    expect(b.sent).toEqual(["T1:ready", "T2:ready", "T3:ready"]);
    expect(b.tickets()).toEqual([]);
    expect(b.failures).toEqual([]);
  });

  it("starts again after it has run dry", async () => {
    const b = bench();
    b.queue.keep(b.tap("T1"));
    await settle();
    await b.answer("T1:ready");
    b.queue.keep(b.tap("T2"));
    await settle();
    expect(b.sent).toEqual(["T1:ready", "T2:ready"]);
  });

  it("takes a second tap on the same button as one tap", async () => {
    const b = bench();
    b.queue.keep(b.tap("T1"));
    b.queue.keep(b.tap("T2"));
    expect(b.queue.keep(b.tap("T1"))).toBe("same");
    expect(b.queue.keep(b.tap("T2"))).toBe("same");
    await settle();
    await b.answer("T1:ready");
    await b.answer("T2:ready");
    expect(b.sent).toEqual(["T1:ready", "T2:ready"]);
  });

  it("does not take a Ready over a Start still waiting, its card having turned under the finger", () => {
    const b = bench();
    b.queue.keep(b.tap("T1", { button: "start", goes: null }));
    expect(b.queue.keep(b.tap("T1", { button: "ready" }))).toBe("closed");
  });

  it("closes a ticket to its other buttons once it is moving, and no other ticket", () => {
    const b = bench();
    b.queue.keep(b.tap("T1", { button: "serve" }));
    expect(b.queue.keep(b.tap("T1", { button: "recall" }))).toBe("closed");
    expect(b.queue.keep(b.dish("T1", "1-1"))).toBe("closed");
    expect(b.queue.keep(b.tap("T2", { button: "recall" }))).toBe("kept");
  });

  it("keeps a ticket's dishes, and then its Ready behind them", async () => {
    const b = bench();
    expect(b.queue.keep(b.dish("T1", "1-1"))).toBe("kept");
    expect(b.queue.keep(b.dish("T1", "2-1"))).toBe("kept");
    expect(b.queue.keep(b.tap("T1"))).toBe("kept");
    await settle();
    await b.answer("T1:1-1");
    await b.answer("T1:2-1");
    expect(b.sent).toEqual(["T1:1-1", "T1:2-1", "T1:ready"]);
  });

  it("takes a second tap on a dish as one, and on a line that counts as not taken", () => {
    const b = bench();
    b.queue.keep(b.dish("T1", "1-1"));
    expect(b.queue.keep(b.dish("T1", "1-1"))).toBe("same");
    b.queue.keep(b.dish("T1", "2-all", { counts: true }));
    expect(b.queue.keep(b.dish("T1", "2-all", { counts: true }))).toBe("closed");
  });

  it("sends the rest after one is refused", async () => {
    const b = bench();
    for (const t of ["T1", "T2", "T3"]) b.queue.keep(b.tap(t));
    await settle();
    await b.answer("T1:ready");
    await b.answer("T2:ready", refused);
    expect(b.failures).toEqual([{ ticket: "T2", text: "T2 did not move." }]);
    await b.answer("T3:ready");
    expect(b.sent).toEqual(["T1:ready", "T2:ready", "T3:ready"]);
    expect(b.tickets()).toEqual([]);
  });

  it("lets go of the rest when one gets no answer, and names them", async () => {
    const b = bench();
    for (const t of ["T1", "T2", "T3"]) b.queue.keep(b.tap(t));
    await settle();
    await b.answer("T1:ready", noAnswer);
    expect(b.sent).toEqual(["T1:ready"]);
    expect(b.tickets()).toEqual([]);
    expect(b.failures).toEqual([{ ticket: "T1", text: "T1 did not move.", unsent: ["T2", "T3"] }]);
  });

  it("lets go of the rest when a relay or a proxy answers for a server it cannot reach", async () => {
    const b = bench();
    b.queue.keep(b.tap("T1"));
    b.queue.keep(b.tap("T2"));
    await settle();
    await b.answer("T1:ready", new ApiError("bad_response", "x", 502));
    expect(b.sent).toEqual(["T1:ready"]);
  });

  it("is ready for the next tap after letting go", async () => {
    const b = bench();
    b.queue.keep(b.tap("T1"));
    b.queue.keep(b.tap("T2"));
    await settle();
    await b.answer("T1:ready", noAnswer);
    expect(b.queue.keep(b.tap("T2"))).toBe("kept");
    await settle();
    expect(b.sent).toEqual(["T1:ready", "T2:ready"]);
  });

  it("looks at each tap again as its turn comes, not when it was made", async () => {
    const b = bench();
    let now: ReturnType<Tap["before"]> = "send";
    b.queue.keep(b.tap("T1"));
    b.queue.keep(b.tap("T2", { before: () => now }));
    b.queue.keep(b.tap("T3"));
    await settle();
    now = { said: "T2 has already moved on another screen." };
    await b.answer("T1:ready");
    expect(b.sent).toEqual(["T1:ready", "T3:ready"]);
    expect(b.failures).toEqual([{ ticket: "T2", text: "T2 has already moved on another screen." }]);
  });

  it("neither sends nor says anything of a tap whose work is done already", async () => {
    const b = bench();
    b.queue.keep(b.tap("T1", { before: () => "done" }));
    b.queue.keep(b.tap("T2"));
    await settle();
    expect(b.sent).toEqual(["T2:ready"]);
    expect(b.failures).toEqual([]);
  });

  it("goes on after a check or a send that throws", async () => {
    const b = bench();
    const boom = () => {
      throw new Error("boom");
    };
    b.queue.keep(b.tap("T1", { before: boom }));
    b.queue.keep(b.tap("T2", { send: boom }));
    b.queue.keep(b.tap("T3"));
    await settle();
    expect(b.sent).toEqual(["T3:ready"]);
    expect(b.failures.map((f) => f.ticket)).toEqual(["T1", "T2"]);
  });

  it("closed, lets go of what waits, and lets the one that is out finish", async () => {
    const b = bench();
    b.queue.keep(b.tap("T1"));
    b.queue.keep(b.tap("T2"));
    await settle();
    b.queue.close();
    await b.answer("T1:ready");
    expect(b.sent).toEqual(["T1:ready"]);
    expect(b.queue.keep(b.tap("T3"))).toBe("left");
  });

  it("gives back each Undo that had no answer or was not sent, and none that was refused", async () => {
    const b = bench();
    const back: string[] = [];
    const undo = (t: string) => b.tap(t, { button: "undo", giveBack: () => back.push(t) });
    b.queue.keep(undo("T1"));
    b.queue.keep(undo("T2"));
    b.queue.keep(undo("T3"));
    await settle();
    await b.answer("T1:undo", refused);
    expect(back).toEqual([]);
    await b.answer("T2:undo", noAnswer);
    expect(back).toEqual(["T2", "T3"]);
  });

  it("opened again, as React does in development, takes taps again", async () => {
    const b = bench();
    b.queue.close();
    b.queue.open();
    expect(b.queue.keep(b.tap("T1"))).toBe("kept");
    await settle();
    expect(b.sent).toEqual(["T1:ready"]);
  });
});

describe("what waits, as the board draws it", () => {
  const b = bench();
  const kept = [b.tap("T1"), b.dish("T2", "1-1"), b.dish("T2", "2-all"), b.tap("T3", { button: "recall", goes: "off" }), b.tap("T4", { goes: null })];

  it("says each ticket's own move, or the rows of it that wait", () => {
    const on = pendingOn(kept);
    expect(on.get("T1")).toEqual({ button: "ready", rows: new Set() });
    expect(on.get("T2")).toEqual({ button: null, rows: new Set(["1-1", "2-all"]) });
    expect(on.get("T9")).toBeUndefined();
  });

  it("knows the tickets on their way out of their place, and not one only started", () => {
    expect(leavingOf(kept)).toEqual(new Set(["T1", "T3"]));
  });

  it("holds Backspace while a ticket is, or may be, on its way to the pass", () => {
    expect(comingToPass([b.tap("T1"), b.tap("T2"), b.tap("T3", { goes: "off" })])?.ticket).toBe("T2");
    // The last dish may ready its ticket (ADR-451).
    expect(comingToPass([b.dish("T1", "1-1")])?.ticket).toBe("T1");
    expect(comingToPass([b.tap("T1", { goes: "off" }), b.tap("T2", { goes: null })])).toBeNull();
    expect(comingToPass([])).toBeNull();
  });

  it("names what was not sent", () => {
    expect(notSentText(["T7"])).toBe("T7 was not sent: tap again.");
    expect(notSentText(["T7", "T9"])).toBe("T7 and T9 were not sent: tap again.");
    expect(notSentText(["T7", "Masala dosa on T9", "T2"])).toBe("T7, Masala dosa on T9 and T2 were not sent: tap again.");
    expect(notSentText(["T7", "T9", "T2", "P1", "P3"])).toBe("T7, T9 and 3 more were not sent: tap again.");
    // Two dishes of a ticket, or a dish and its Ready, are each named; the same words twice are once.
    expect(notSentText(["T7", "T7"])).toBe("T7 was not sent: tap again.");
  });
});
