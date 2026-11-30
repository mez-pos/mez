import { describe, expect, it } from "vitest";
import type { PrintJobResponse } from "../../../shared/api-types";
import { actionsFor, detailOf, printingWords, receiptState, trouble } from "./print-queue";

const job = (extra: Partial<PrintJobResponse>): PrintJobResponse => ({
  id: 1,
  kind: "receipt",
  label: "Receipt INV/26-27/000001",
  state: "queued",
  printer: "Counter",
  attempts: 0,
  max_attempts: 10,
  created_at: "2026-09-25T13:00:00Z",
  ...extra,
});

const now = new Date("2026-09-25T13:00:00Z");

describe("trouble", () => {
  it("counts the jobs that need a person", () => {
    const jobs = [job({ state: "done" }), job({ state: "failed" }), job({ state: "dead" }), job({ state: "queued" }), job({ state: "printing" })];
    expect(trouble(jobs)).toBe(2);
    expect(trouble([])).toBe(0);
  });

  it("leaves out a job let go, and a test page however it went (SET-14, ADR-508)", () => {
    const jobs = [
      job({ state: "cancelled" }),
      job({ kind: "test", label: "Test page, Receipt printer 2", state: "dead" }),
      job({ kind: "test", label: "Test page, Counter", state: "failed" }),
      job({ kind: "kitchen", label: "Kitchen ticket, table 4", state: "dead" }),
      job({ kind: "z_report", label: "Z-report 3", state: "failed" }),
    ];
    expect(trouble(jobs)).toBe(2);
  });
});

describe("actionsFor", () => {
  const cases: [PrintJobResponse["state"], boolean, boolean][] = [
    ["queued", false, true],
    ["printing", false, false],
    ["done", false, false],
    ["failed", true, true],
    // A job given up on is cleared by letting it go (ADR-508).
    ["dead", true, true],
    ["cancelled", true, false],
  ];
  it.each(cases)("%s: retry %s, cancel %s", (state, retry, cancel) => {
    expect(actionsFor(job({ state }))).toEqual({ retry, cancel });
  });
  it("never retries a test page from the till, and lets one go", () => {
    expect(actionsFor(job({ kind: "test", state: "cancelled" }))).toEqual({ retry: false, cancel: false });
    expect(actionsFor(job({ kind: "test", state: "dead" }))).toEqual({ retry: false, cancel: true });
  });
});

describe("detailOf", () => {
  const cases: [string, Partial<PrintJobResponse>, string][] = [
    ["waiting", { state: "queued" }, "Waiting for Counter."],
    ["printing", { state: "printing" }, "Sending to Counter."],
    ["printed", { state: "done" }, "Printed on Counter."],
    [
      "failing, seconds away",
      { state: "failed", attempts: 3, last_error: "connection refused", next_attempt_at: "2026-09-25T13:00:08Z" },
      "Counter: connection refused. Try 3 of 10; next try in 8s.",
    ],
    [
      "failing, minutes away",
      { state: "failed", attempts: 9, last_error: "paper out", next_attempt_at: "2026-09-25T13:04:30Z" },
      "Counter: paper out. Try 9 of 10; next try in 5m.",
    ],
    ["failing, due", { state: "failed", attempts: 1, last_error: "x", next_attempt_at: "2026-09-25T12:59:00Z" }, "Counter: x. Try 1 of 10; trying again now."],
    [
      "no printer set up",
      { state: "dead", printer: "", last_error: "no printer is set up for this; set one up and retry" },
      // The server's words are for its log: a cashier is told who sets one up (TILL-19).
      "There is no printer for this. A manager adds one in the back office, under Printers; then Retry.",
    ],
    ["cancelled", { state: "cancelled", last_error: "cancelled by Asha" }, "Cancelled by Asha."],
    ["let go with its printer", { state: "cancelled", kind: "test", last_error: "the printer was retired" }, "The printer was retired."],
    ["cancelled, no reason", { state: "cancelled" }, "Cancelled."],
    [
      "its printer retired",
      { state: "dead", last_error: 'printer "Kitchen" has been retired' },
      'Printer "Kitchen" has been retired. Retry prints it on the printer set up for it now.',
    ],
  ];
  it.each(cases)("%s", (_name, extra, want) => {
    expect(detailOf(job(extra), now)).toBe(want);
  });
});

describe("a job held by a restore (EO-16, ADR-692)", () => {
  const held = job({
    kind: "kitchen",
    label: "Kitchen ticket #0007",
    state: "dead",
    last_error: "from before the restore: it may have printed before the failure",
    held_by_restore: true,
  });
  it("says it may have printed, and what each action does", () => {
    expect(detailOf(held, now)).toBe(
      "Held after the venue was restored: it may already have printed. Retry prints it again, headed REPEAT; Cancel lets it go.",
    );
  });
  it("needs a person, who may print it or let it go", () => {
    expect(trouble([held])).toBe(1);
    expect(actionsFor(held)).toEqual({ retry: true, cancel: true });
  });
});

describe("receiptState (TILL-19)", () => {
  const no = "INV/26-27/000001";
  it("says a receipt let go on the queue was cancelled, as no failure (ADR-508)", () => {
    expect(receiptState([job({ state: "cancelled", last_error: "cancelled by Asha" })], no)).toEqual({
      text: "The receipt was cancelled on the print queue. Retry it there to print it.",
      failed: false,
    });
  });
  it("says nothing until the queue has the receipt", () => {
    expect(receiptState([], no)).toBeNull();
    expect(receiptState([job({ label: "Receipt INV/26-27/000009" })], no)).toBeNull();
  });
  it("says it printed, or is printing, on its printer", () => {
    expect(receiptState([job({ state: "done" })], no)).toEqual({ text: "The receipt printed on Counter.", failed: false });
    expect(receiptState([job({ state: "printing" })], no)?.text).toBe("The receipt is printing on Counter.");
  });
  it("says it is trying again while it fails, and that it did not print once it gives up", () => {
    expect(receiptState([job({ state: "failed" })], no)?.failed).toBe(false);
    expect(receiptState([job({ state: "dead", last_error: "paper out" })], no)).toEqual({
      text: "The receipt did not print. Retry it from the print queue.",
      failed: true,
    });
  });
  it("says there is no receipt printer, and who adds one", () => {
    const none = job({ state: "dead", printer: "", last_error: "no printer is set up for this; set one up and retry" });
    expect(receiptState([none], no)).toEqual({
      text: "No receipt printed: this venue has no receipt printer. A manager adds one in the back office.",
      failed: true,
    });
  });
  it("reads the newest job for the receipt, and not a duplicate's", () => {
    const jobs = [job({ id: 1, state: "dead", last_error: "x" }), job({ id: 2, state: "done" }), job({ id: 3, label: `Duplicate ${no}`, state: "dead" })];
    expect(receiptState(jobs, no)?.text).toBe("The receipt printed on Counter.");
    // As the server lists them, newest first: still the newest (RT-18).
    expect(receiptState([...jobs].reverse(), no)?.text).toBe("The receipt printed on Counter.");
  });
  it("says what a bill paid again printed now, not its first payment's receipt (Phase 20 Task 65a, RT-18)", () => {
    const first = job({ id: 4, state: "done" });
    const again = job({ id: 9, label: `Receipt ${no}, paid again`, state: "printing" });
    for (const jobs of [
      [again, first],
      [first, again],
    ]) {
      expect(receiptState(jobs, no)).toEqual({ text: "The receipt for this payment is printing on Counter.", failed: false });
    }
    expect(receiptState([job({ id: 9, label: `Receipt ${no}, paid again`, state: "dead", last_error: "paper out" }), first], no)).toEqual({
      text: "The receipt for this payment did not print. Retry it from the print queue.",
      failed: true,
    });
    // Another invoice's copy is not this one's.
    expect(receiptState([job({ id: 9, label: "Receipt INV/26-27/000002, paid again" }), first], no)?.text).toBe("The receipt printed on Counter.");
  });
});

describe("printingWords (TBS-28, BO-30)", () => {
  it("says it is printing only where there is a receipt printer", () => {
    expect(printingWords(true)).toBe("It is printing.");
    expect(printingWords(false)).toBe("There is no receipt printer to print it on.");
    // The queue not read yet: as before.
    expect(printingWords(undefined)).toBe("It is printing.");
  });
});
