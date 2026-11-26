import { describe, expect, it } from "vitest";
import { ApiError } from "../../shared/api";
import type { GuestOrderRequest, GuestRoundProgress, GuestRoundResponse } from "../../shared/api-types";
import {
  ASK_AGAIN_MS,
  UNREACHED_AFTER_MS,
  REMEMBER_MS,
  TRACK_MS,
  TRACK_READY_MS,
  askAfterMs,
  billSettled,
  checkNote,
  closesOrdering,
  drawKey,
  dueOf,
  keyFor,
  parseKey,
  kitchenSteps,
  lostWords,
  orderGone,
  orderTone,
  orderWords,
  paidLine,
  parsePlaced,
  pickupCodeOf,
  placedText,
  progressWords,
  refusalOf,
  sentNote,
  statusWords,
  stepIndex,
  toRequest,
  waitingNudge,
  withRound,
  type Placed,
} from "./order-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });

const request: GuestOrderRequest = {
  lines: [
    { item_id: 5, modifier_ids: [51, 60], qty: 2 },
    { item_id: 9, modifier_ids: [], qty: 1 },
  ],
};

const round: GuestRoundResponse = {
  id: "rnd_7K3M9QX2",
  status: "waiting",
  lines: [{ item_id: 5, name: "Flat white", qty: 2, choices: ["Oat"], total: inr(44000) }],
  subtotal: inr(44000),
};

describe("toRequest", () => {
  it("sends ids and counts, and no name or price", () => {
    const line = (id: number, mods: number[], qty: number) => ({
      item: { id, category_id: 1, name: "x", price: inr(100), modifier_groups: [] },
      modifiers: mods.map((m) => ({ modifier_id: m, name: "y", price: inr(10) })),
      qty,
    });
    const got = toRequest([line(5, [51, 60], 2), line(9, [], 1)]);
    expect(got).toEqual(request);
    expect(JSON.stringify(got)).not.toMatch(/name|price|minor/);
  });
});

describe("keyFor", () => {
  const draw = () => "fresh";
  it("draws a key for a cart never sent", () => {
    expect(keyFor(null, request, draw)).toEqual({ key: "fresh", body: JSON.stringify(request) });
  });
  it("keeps the key for the same cart sent again", () => {
    const first = keyFor(null, request, () => "first");
    expect(keyFor(first, request, draw)).toBe(first);
  });
  it("draws another when the cart has changed", () => {
    const first = keyFor(null, request, () => "first");
    const more: GuestOrderRequest = { lines: [...request.lines.slice(0, 1), { item_id: 9, modifier_ids: [], qty: 2 }] };
    expect(keyFor(first, more, draw).key).toBe("fresh");
    expect(keyFor(first, { lines: request.lines.slice(0, 1) }, draw).key).toBe("fresh");
  });
});

describe("parseKey", () => {
  it("reads back what was kept", () => {
    const kept = keyFor(null, request, () => "k");
    expect(parseKey(JSON.stringify(kept))).toEqual(kept);
  });
  it.each([
    ["nothing", null],
    ["not JSON", "{"],
    ["a list", "[]"],
    ["no key", '{"body":"x"}'],
    ["an empty key", '{"key":"","body":"x"}'],
    ["no body", '{"key":"k"}'],
  ])("is nothing for %s", (_name, text) => {
    expect(parseKey(text)).toBeNull();
  });
});

describe("drawKey", () => {
  it("is 32 hex characters, and not the same twice", () => {
    expect(drawKey()).toMatch(/^[0-9a-f]{32}$/);
    expect(drawKey()).not.toBe(drawKey());
  });
});

describe("parsePlaced", () => {
  const now = 1_800_000_000_000;
  const placed: Placed = { key: "k", request, round, at: now - 60_000, paidFirst: false, tracked: false, back: false, seen: false };
  const stored = (change: object = {}) => JSON.stringify({ ...placed, ...change });

  it("reads back an order placed this sitting", () => {
    expect(parsePlaced(stored(), now)).toEqual(placed);
  });
  it("reads an order written before paying first, tracking, or its marks were known as one with none", () => {
    const { paidFirst: _dropped, tracked: _also, back: _back, seen: _seen, ...older } = placed;
    expect(parsePlaced(JSON.stringify(older), now)).toEqual(placed);
  });
  it("keeps that its dishes were put back and its card seen, through a reload and the venue's next answer (GST-37)", () => {
    const declined = { ...round, status: "declined" as const };
    const read = parsePlaced(stored({ round: declined, back: true, seen: true }), now);
    expect(read?.back).toBe(true);
    expect(read?.seen).toBe(true);
    expect(read && withRound(read, declined, true)).toMatchObject({ back: true, seen: true });
    // Only true is a mark: anything else storage holds is none.
    expect(parsePlaced(stored({ back: "yes", seen: 1 }), now)).toMatchObject({ back: false, seen: false });
  });
  it("keeps how far the kitchen had come, and that it was asked", () => {
    const sent = { ...round, status: "sent" as const, progress: "preparing" as const };
    const back = parsePlaced(stored({ round: sent, tracked: true }), now);
    expect(back?.round.progress).toBe("preparing");
    expect(back?.tracked).toBe(true);
    // An order that is not sent was never tracked, whatever storage says.
    expect(parsePlaced(stored({ tracked: true }), now)?.tracked).toBe(false);
  });
  it("keeps that an order was held for its payment, and what it asks", () => {
    const held = { ...round, status: "unpaid" as const, due: inr(58800) };
    const back = parsePlaced(stored({ round: held }), now);
    expect(back?.paidFirst).toBe(true);
    expect(back && dueOf(back.round)).toEqual(inr(58800));
    // Sent since, it is still an order that was paid first.
    expect(parsePlaced(stored({ round, paidFirst: true }), now)?.paidFirst).toBe(true);
  });
  it("forgets one from another day, or from a clock far ahead", () => {
    expect(parsePlaced(stored({ at: now - REMEMBER_MS - 1 }), now)).toBeNull();
    expect(parsePlaced(stored({ at: now + REMEMBER_MS + 1 }), now)).toBeNull();
    expect(parsePlaced(stored({ at: now - REMEMBER_MS }), now)).not.toBeNull();
  });
  it.each([
    ["nothing", null],
    ["not JSON", "placed"],
    ["no key", stored({ key: 7 })],
    ["no time", stored({ at: "now" })],
    ["no request", stored({ request: null })],
    ["a status the app does not know", stored({ round: { ...round, status: "eaten" } })],
    ["a line with no name", stored({ round: { ...round, lines: [{ qty: 1, choices: [], total: inr(1) }] } })],
    ["a choice that is not words", stored({ round: { ...round, lines: [{ ...round.lines[0], choices: [3] }] } })],
    ["a subtotal that is not whole", stored({ round: { ...round, subtotal: { minor: 1.5, currency: "INR" } } })],
    ["an amount to pay that is not money", stored({ round: { ...round, status: "unpaid", due: "588.00" } })],
    ["a step the app does not know", stored({ round: { ...round, status: "sent", progress: "eaten" } })],
  ])("is nothing for %s", (_name, text) => {
    expect(parsePlaced(text, now)).toBeNull();
  });
});

describe("askAfterMs", () => {
  const of = (status: GuestRoundResponse["status"], progress?: GuestRoundProgress, tracked = false): Placed => ({
    key: "k",
    request,
    round: progress === undefined ? { ...round, status } : { ...round, status, progress },
    at: 0,
    paidFirst: false,
    tracked,
    back: false,
    seen: false,
  });
  it("asks while an order waits for staff or for its payment", () => {
    expect(askAfterMs(of("waiting"))).toBe(ASK_AGAIN_MS);
    expect(askAfterMs(of("unpaid"))).toBe(ASK_AGAIN_MS);
  });
  it("asks nothing of an order that was declined, or of none", () => {
    expect(askAfterMs(of("declined"))).toBeNull();
    expect(askAfterMs(null)).toBeNull();
  });
  it("asks soon of an order just sent, to learn where it is", () => {
    expect(askAfterMs(of("sent"))).toBe(ASK_AGAIN_MS);
  });
  it("follows the kitchen while it has more to do, and slows once it is ready", () => {
    expect(askAfterMs(of("sent", "accepted", true))).toBe(TRACK_MS);
    expect(askAfterMs(of("sent", "sent", true))).toBe(TRACK_MS);
    expect(askAfterMs(of("sent", "preparing", true))).toBe(TRACK_MS);
    // A recall takes ready back, so it is still asked, and seldom.
    expect(askAfterMs(of("sent", "ready", true))).toBe(TRACK_READY_MS);
    // Served, the bill being paid is still to come (ADR-667).
    expect(askAfterMs(of("sent", "served", true))).toBe(TRACK_READY_MS);
    expect(TRACK_READY_MS).toBeGreaterThan(TRACK_MS);
  });
  it("stops when nothing more is coming", () => {
    expect(askAfterMs(of("sent", "cancelled", true))).toBeNull();
    // Asked, and the venue says nothing of the kitchen: sent before orders were tracked.
    expect(askAfterMs(of("sent", undefined, true))).toBeNull();
  });
});

describe("an order whose table has paid (GST-18)", () => {
  const of = (progress: GuestRoundProgress | undefined, billPaid: boolean, paidFirst = false): Placed => ({
    key: "k",
    request,
    round: { ...round, status: "sent", ...(progress === undefined ? {} : { progress }), ...(billPaid ? { bill_paid: true } : {}) },
    at: 0,
    paidFirst,
    tracked: true,
    back: false,
    seen: false,
  });
  it("is settled once its bill is paid, if it was not paid first", () => {
    expect(billSettled(of("ready", true))).toBe(true);
    expect(billSettled(of("ready", false))).toBe(false);
    // Paid first: its bill is paid while it cooks, and that is no news.
    expect(billSettled(of("sent", true, true))).toBe(false);
    expect(billSettled({ ...of("ready", true), round: { ...round, status: "declined", bill_paid: true } })).toBe(false);
  });
  it("keeps the kitchen's words, for a table that paid early and waits for its food, and says the bill is paid", () => {
    expect(orderWords(of("ready", true), "Demo Cafe")).toEqual({
      title: "Your order is ready",
      line: `A member of staff will bring it to your table. ${paidLine}`,
      brief: "Ready · Paid",
    });
    expect(orderWords(of("preparing", true), "Demo Cafe").brief).toBe("Being made · Paid");
    expect(orderWords(of("sent", true), "Demo Cafe")).toEqual({
      title: "Paid, and with the kitchen",
      line: `Nobody has started on it yet. ${paidLine}`,
      brief: "Sent to the kitchen · Paid",
    });
    // "It is on your table's bill" is what paid says now.
    expect(orderWords(of("accepted", true), "Demo Cafe")).toEqual({ title: "Your order is accepted", line: paidLine, brief: "Accepted · Paid" });
    expect(orderWords(of(undefined, true), "Demo Cafe")).toEqual({ title: "Paid, and with the kitchen", line: paidLine, brief: "Sent to the kitchen · Paid" });
    for (const progress of [undefined, "accepted", "sent", "preparing", "ready"] as const) {
      expect(orderWords(of(progress, true), "Demo Cafe").line).not.toMatch(/ready to leave|on your table's bill/);
    }
  });
  it("says a cancelled order as before: it is not on the bill", () => {
    expect(orderWords(of("cancelled", true), "Demo Cafe")).toEqual(orderWords(of("cancelled", false), "Demo Cafe"));
  });
  it("keeps the words as they were where it was paid first, or is to collect", () => {
    expect(orderWords(of("sent", true, true), "Demo Cafe")).toEqual(orderWords(of("sent", false, true), "Demo Cafe"));
    expect(orderWords(of("ready", true), "Demo Cafe", true)).toEqual(progressWords("ready", true));
  });
  it("never settles an order to collect, which is held until it is paid (ADR-248)", () => {
    const held = withRound({ key: "k", request, at: 0 }, { ...round, status: "unpaid" });
    const sent = withRound(held, { ...round, status: "sent", progress: "ready", bill_paid: true }, true);
    expect(sent.paidFirst).toBe(true);
    expect(billSettled(sent)).toBe(false);
  });
  it("says what is ordered next goes on a new bill, not that it pays on leaving (ADR-513)", () => {
    expect(sentNote(false, false, true)).toBe("You can order more from the menu at any time. It goes on a new bill.");
    expect(sentNote(false, false, true)).not.toMatch(/ready to leave/);
    expect(sentNote(true, true, true)).toContain("code");
  });
  it("is asked about as before, so food not yet ready is still followed", () => {
    expect(askAfterMs(of("sent", true))).toBe(TRACK_MS);
    expect(askAfterMs(of("preparing", true))).toBe(TRACK_MS);
    expect(askAfterMs(of("ready", true))).toBe(TRACK_READY_MS);
    expect(askAfterMs(of("cancelled", true))).toBeNull();
  });
});

describe("withRound", () => {
  const before = { key: "k", request, at: 0 };
  it("marks an order tracked only by an answer from its own address, once it is sent", () => {
    const sent = { ...round, status: "sent" as const };
    expect(withRound(before, sent).tracked).toBe(false);
    expect(withRound(before, sent, true).tracked).toBe(true);
    expect(withRound(before, round, true).tracked).toBe(false);
    expect(withRound({ ...before, tracked: true }, sent).tracked).toBe(true);
  });
});

describe("the kitchen's steps", () => {
  const all: GuestRoundProgress[] = ["accepted", "sent", "preparing", "ready", "cancelled"];
  it("has words for every step the server can answer", () => {
    for (const p of all) {
      const w = progressWords(p);
      expect(w.title).not.toBe("");
      expect(w.line).not.toBe("");
      expect(w.brief).not.toBe("");
    }
  });
  it("never promises a time", () => {
    for (const p of all) expect(`${progressWords(p).title} ${progressWords(p).line}`).not.toMatch(/minute|soon|shortly|\d/);
  });
  it("places an order on the row, and off it when it is on none of the steps", () => {
    expect(kitchenSteps.map((s) => s.step)).toEqual(["sent", "preparing", "ready"]);
    expect(stepIndex("sent")).toBe(0);
    expect(stepIndex("ready")).toBe(2);
    expect(stepIndex("accepted")).toBe(-1);
    expect(stepIndex("cancelled")).toBe(-1);
    expect(stepIndex(undefined)).toBe(-1);
  });
  it("says the kitchen's step for a sent order, and the order's status for any other", () => {
    const of = (status: GuestRoundResponse["status"], progress?: GuestRoundProgress, paidFirst = false) => ({
      round: progress === undefined ? { ...round, status } : { ...round, status, progress },
      paidFirst,
    });
    expect(orderWords(of("sent", "preparing"), "Demo Cafe").title).toBe("Your order is being made");
    expect(orderWords(of("sent", "ready"), "Demo Cafe").brief).toBe("Ready");
    // Sent with nothing known of the kitchen: the title, and no line to repeat the note under it.
    expect(orderWords(of("sent"), "Demo Cafe")).toEqual({ ...statusWords("sent", "Demo Cafe"), line: "" });
    expect(orderWords(of("waiting", "ready"), "Demo Cafe")).toEqual(statusWords("waiting", "Demo Cafe"));
    expect(orderWords(of("sent", "sent", true), "Demo Cafe").title).toBe("Paid, and with the kitchen");
  });
  it("tells an order that paid first nothing of paying on leaving", () => {
    expect(sentNote(false)).toContain("You pay when you are ready to leave");
    expect(sentNote(true)).not.toContain("pay");
  });
});

describe("orderTone", () => {
  // tokens.md: mustard asks, blue is with the kitchen and being made, green is
  // ready and done, red is what went wrong. Every tone sits beside the words.
  it.each<[GuestRoundResponse["status"], GuestRoundProgress | undefined, ReturnType<typeof orderTone>]>([
    ["waiting", undefined, "warning"],
    ["unpaid", undefined, "warning"],
    ["declined", undefined, "danger"],
    ["sent", undefined, "info"],
    ["sent", "sent", "info"],
    ["sent", "preparing", "info"],
    ["sent", "ready", "success"],
    ["sent", "served", "success"],
    ["sent", "accepted", "success"],
    ["sent", "cancelled", "danger"],
  ])("gives %s, %s the %s tone", (status, progress, want) => {
    expect(orderTone(status, progress, false)).toBe(want);
  });

  it("gives a payment taken and not usable the danger tone, whatever the order says", () => {
    expect(orderTone("unpaid", undefined, true)).toBe("danger");
    expect(orderTone("sent", "preparing", true)).toBe("danger");
  });
});

describe("statusWords", () => {
  it("names the venue while waiting, and never says an unaccepted order is being made", () => {
    const waiting = statusWords("waiting", "Demo Cafe");
    expect(waiting.title).toBe("Waiting for Demo Cafe to accept your order");
    expect(waiting.line).toContain("Nothing is being made yet");
    expect(statusWords("declined", "Demo Cafe").line).toContain("ask a member of staff");
    expect(statusWords("sent", "Demo Cafe").brief).toBe("Sent to the kitchen");
    expect(statusWords("unpaid", "Demo Cafe").line).toContain("until this order is paid for");
  });
  it("does not tell a guest who paid first that they pay on leaving", () => {
    expect(statusWords("sent", "Demo Cafe").line).toContain("You pay when you are ready to leave");
    const paid = statusWords("sent", "Demo Cafe", true);
    expect(paid.title).toBe("Paid, and with the kitchen");
    expect(paid.line).not.toContain("pay");
  });
});

describe("refusalOf", () => {
  it("says a note the kitchen cannot take in the venue's words, as one to change and not to try again (ADR-600)", () => {
    const says = "Keep the note on Masala Dosa to 140 characters.";
    expect(refusalOf(new ApiError("note_invalid", says, 400))).toEqual({ text: says, readMenu: false });
  });
  it("uses the server's words where it wrote them for a guest, and reads the menu again when a dish moved", () => {
    expect(refusalOf(new ApiError("dish_unavailable", "Brownie is no longer available.", 409))).toEqual({
      text: "Brownie is no longer available.",
      readMenu: true,
    });
    expect(refusalOf(new ApiError("choices_invalid", "The choices for Latte have changed.", 409)).readMenu).toBe(true);
    // A menu change took the choices below nothing since the phone read it (ADR-546).
    const below = "The choices for Latte take it below nothing. Take it out of your cart and choose again.";
    expect(refusalOf(new ApiError("line_below_zero", below, 409))).toEqual({ text: below, readMenu: true });
    expect(refusalOf(new ApiError("no_open_shift", "Ordering is closed right now. Ask a member of staff.", 409))).toEqual({
      text: "Ordering is closed right now. Ask a member of staff.",
      readMenu: false,
    });
    // Still refused after the landing was read again and the order sent once more (ADR-262).
    expect(refusalOf(new ApiError("guest_session_required", "Scan the code on your table again to continue.", 401))).toEqual({
      text: "Scan the code on your table again to continue.",
      readMenu: false,
    });
  });
  it("knows a refusal that means the table takes no orders now (GST-16)", () => {
    expect(closesOrdering(new ApiError("no_open_shift", "Ordering is closed right now.", 409))).toBe(true);
    expect(closesOrdering(new ApiError("table_not_ordering", "This table's bill is being settled.", 409))).toBe(true);
    expect(closesOrdering(new ApiError("dish_unavailable", "Brownie is no longer available.", 409))).toBe(false);
    expect(closesOrdering(new ApiError("network", "offline"))).toBe(false);
    expect(closesOrdering(new Error("no_open_shift"))).toBe(false);
  });
  it("says so when the venue cannot be reached, by the phone or by the relay (GST-36)", () => {
    expect(refusalOf(new ApiError("network", "offline")).text).toContain("Can't reach the venue");
    expect(refusalOf(new ApiError("bad_response", "bad gateway", 502)).text).toContain("Can't reach the venue");
    expect(refusalOf(new ApiError("rate_limited", "slow down", 429)).text).toContain("Wait a moment");
  });
  it("never shows a guest the server's insides", () => {
    for (const err of [new ApiError("internal", "pq: deadlock at seq 4", 500), new Error("boom"), "boom"]) {
      const { text } = refusalOf(err);
      expect(text).toContain("order at the counter");
      expect(text).not.toMatch(/seq|boom/);
    }
  });
});

describe("withRound and dueOf", () => {
  const base = { key: "k", request, at: 5 };
  it("marks an order held for its payment, and keeps the mark once it is sent", () => {
    const held = withRound(base, { ...round, status: "unpaid", due: inr(58800) });
    expect(held.paidFirst).toBe(true);
    const sent = withRound(held, { ...round, status: "sent" });
    expect(sent.paidFirst).toBe(true);
    expect(sent.round.status).toBe("sent");
    expect(sent.key).toBe("k");
  });
  it("leaves a request for staff unmarked", () => {
    expect(withRound(base, { ...round, status: "waiting" }).paidFirst).toBe(false);
    expect(withRound(withRound(base, { ...round, status: "waiting" }), { ...round, status: "sent" }).paidFirst).toBe(false);
  });
  it("asks for the server's figure, and only of an unpaid order", () => {
    expect(dueOf({ ...round, status: "unpaid", due: inr(58800) })).toEqual(inr(58800));
    expect(dueOf({ ...round, status: "unpaid" })).toBeNull();
    expect(dueOf({ ...round, status: "unpaid", due: inr(0) })).toBeNull();
    expect(dueOf({ ...round, status: "sent", due: inr(58800) })).toBeNull();
  });
});

describe("an order to collect", () => {
  const all: GuestRoundProgress[] = ["accepted", "sent", "preparing", "ready", "cancelled"];
  const now = 1_800_000_000_000;
  const sent: GuestRoundResponse = { ...round, status: "sent", progress: "ready", pickup_code: "B7K" };
  const stored = (r: object) => JSON.stringify({ key: "k", request, round: r, at: now - 60_000, paidFirst: true, tracked: true });

  it("says nothing of a table, a bill, or of anything being brought", () => {
    for (const p of all) {
      const w = progressWords(p, true);
      expect(`${w.title} ${w.line} ${w.brief}`).not.toMatch(/table|bill|bring|member of staff/i);
      // The step is the kitchen's, whoever is waiting for it.
      expect(w.title).toBe(progressWords(p).title);
      expect(w.brief).toBe(progressWords(p).brief);
    }
    expect(sentNote(true, true)).not.toMatch(/table|bill|order more/i);
    expect(sentNote(true, true)).toContain("code");
  });

  it("sends a ready order's guest to the counter", () => {
    expect(progressWords("ready", true).line).toContain("counter");
    expect(orderWords({ round: sent, paidFirst: true }, "Demo Cafe", true).line).toContain("counter");
    // A table's is still brought to it.
    expect(orderWords({ round: sent, paidFirst: true }, "Demo Cafe").line).toContain("your table");
  });

  it("is paid, and with the kitchen, until a cook starts it", () => {
    expect(orderWords({ round: { ...sent, progress: "sent" }, paidFirst: true }, "Demo Cafe", true).title).toBe("Paid, and with the kitchen");
  });

  it.each(["B7K", "2222", "M4Q9"])("reads the pickup code %s", (code) => {
    expect(pickupCodeOf({ ...sent, pickup_code: code })).toBe(code);
  });

  it.each([undefined, "", "b7k", "B7", "B7K2X", "B 7", "<b>"])("reads no pickup code in %s", (code) => {
    expect(pickupCodeOf({ ...round, ...(code === undefined ? {} : { pickup_code: code }) })).toBeNull();
  });

  it("keeps the code with the order it remembers", () => {
    expect(parsePlaced(stored(sent), now)?.round.pickup_code).toBe("B7K");
  });

  it.each([7, "<b>x</b>", "B7K2X"])("does not trust a stored code of %s", (code) => {
    expect(parsePlaced(stored({ ...sent, pickup_code: code }), now)).toBeNull();
  });

  it("stops asking about an order the venue no longer finds, and not for a failure that may pass", () => {
    expect(orderGone(new ApiError("request_not_found", "That order is not one placed to collect here.", 404))).toBe(true);
    expect(orderGone(new ApiError("pickup_code_unknown", "This code does not lead anywhere.", 404))).toBe(true);
    expect(orderGone(new ApiError("network", "offline"))).toBe(false);
    expect(orderGone(new ApiError("rate_limited", "wait", 429))).toBe(false);
    expect(orderGone(new ApiError("internal", "internal error", 500))).toBe(false);
    expect(orderGone(new Error("anything"))).toBe(false);
  });

  it("uses the server's words when the venue stops taking orders to collect", () => {
    const off = "This venue is not taking orders to collect online. Order at the counter.";
    expect(refusalOf(new ApiError("pickup_off", off, 409))).toEqual({ text: off, readMenu: false });
    expect(refusalOf(new ApiError("pickup_code_unknown", "This code does not lead anywhere.", 404)).text).toBe("This code does not lead anywhere.");
  });
});

describe("an order screen that tells the truth (GST-3)", () => {
  it("says nothing of a check that failed for a moment, and that the venue cannot be reached once the next fails too (ADR-668)", () => {
    expect(checkNote(null, 50_000)).toBeNull();
    expect(checkNote(40_000, 40_000 + UNREACHED_AFTER_MS - 1)).toBeNull();
    expect(checkNote(40_000, 40_000 + UNREACHED_AFTER_MS)).toMatch(/^Can't reach the venue right now/);
    // Asked again within it: the second failure says it.
    expect(UNREACHED_AFTER_MS).toBeLessThanOrEqual(ASK_AGAIN_MS);
  });
  it("says at once that a phone without a connection cannot reach the venue (EG-8)", () => {
    expect(checkNote(null, 50_000, true)).toMatch(/^Can't reach the venue right now/);
  });
  it("marks a refusal for not reaching the venue, whose words go once it answers (EG-8)", () => {
    expect(refusalOf(new ApiError("network", "offline")).unreachable).toBe(true);
    expect(refusalOf(new ApiError("rate_limited", "slow down", 429)).unreachable).toBeUndefined();
  });
  it("says of an order the venue no longer has only that, and never that it is waiting (GST-30)", () => {
    expect(lostWords.title).toBe("The venue no longer has this order");
    expect(`${lostWords.title} ${lostWords.line} ${lostWords.brief}`).not.toMatch(/wait|accept|kitchen|being made/i);
    expect(lostWords.line).toContain("member of staff");
  });
  it("says when it was placed, by the phone's clock", () => {
    const at = new Date("2026-10-31T13:12:00Z").getTime();
    expect(placedText(at, at + 20_000)).toBe("Placed at 6:42 PM · just now");
    expect(placedText(at, at + 61_000)).toBe("Placed at 6:42 PM · 1 minute ago");
    expect(placedText(at, at + 3 * 60_000)).toBe("Placed at 6:42 PM · 3 minutes ago");
  });
  it("tells a guest kept waiting five minutes to ask, and no one else", () => {
    const waiting = { at: 0, round: { status: "waiting" } } as unknown as Placed;
    expect(waitingNudge(waiting, 4 * 60_000)).toBeNull();
    expect(waitingNudge(waiting, 5 * 60_000)).toMatch(/ask a member of staff/);
    expect(waitingNudge({ ...waiting, round: { ...waiting.round, status: "sent" } }, 10 * 60_000)).toBeNull();
  });
});

// An order served (ADR-667): every ticket of it taken from the pass.
describe("served", () => {
  it("says it is at the table, or with the guest to collect", () => {
    expect(progressWords("served")).toEqual({ title: "Your order is at your table", line: "Enjoy it.", brief: "Served" });
    // To collect, the pass hands it to the counter, not the guest: it is ready until its code is called.
    expect(progressWords("served", true)).toEqual(progressWords("ready", true));
  });
  it("draws every step of the row done, and none of them current", () => {
    expect(stepIndex("served")).toBe(kitchenSteps.length);
    expect(stepIndex("served", true)).toBe(kitchenSteps.length - 1);
    expect(stepIndex("ready")).toBe(kitchenSteps.length - 1);
    expect(stepIndex("cancelled")).toBe(-1);
  });
});
