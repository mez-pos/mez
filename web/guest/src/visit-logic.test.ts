import { describe, expect, it } from "vitest";
import type { GuestRoundProgress, GuestRoundResponse, GuestRoundStatus } from "../../shared/api-types";
import { ASK_AGAIN_MS, REMEMBER_MS, TRACK_READY_MS, lostWords, type Placed } from "./order-logic";
import {
  KEEP_ORDERS,
  SEEN_SHARE,
  backLine,
  billBreaks,
  dueAsks,
  keptOrders,
  liveOrders,
  needsSeeing,
  noVisit,
  offersBack,
  parseOrders,
  putsBack,
  seenEnough,
  stripOpensAt,
  settledAtLoad,
  stripWords,
  toneOf,
  withAnswer,
  withBack,
  withFailure,
  withPlaced,
  withSeen,
  wordsOf,
  type Visit,
} from "./visit-logic";

const inr = (minor: number) => ({ minor, currency: "INR" });
const now = 1_800_000_000_000;

/** An order placed some minutes ago, as the venue last answered it. */
function order(id: string, status: GuestRoundStatus, progress?: GuestRoundProgress, minutesAgo = 1): Placed {
  const round: GuestRoundResponse = {
    id,
    status,
    lines: [{ item_id: 5, name: "Filter coffee", qty: 1, choices: [], total: inr(9000) }],
    subtotal: inr(9000),
    ...(progress === undefined ? {} : { progress }),
  };
  return {
    key: `key-${id}`,
    request: { lines: [{ item_id: 5, modifier_ids: [], qty: 1 }] },
    round,
    at: now - minutesAgo * 60_000,
    paidFirst: false,
    tracked: status === "sent" && progress !== undefined,
    back: false,
    seen: false,
  };
}

const visitOf = (orders: Placed[], change: Partial<Visit> = {}): Visit => ({ ...noVisit, orders, ...change });

describe("parseOrders", () => {
  it("reads back the orders kept, newest first as they were written", () => {
    const kept = [order("rnd_B", "sent", "preparing"), order("rnd_A", "declined", undefined, 5)];
    expect(parseOrders(JSON.stringify(kept), now)).toEqual(kept);
  });
  it("reads the one order an older page kept as a list of one, and nothing if it is not one", () => {
    const one = order("rnd_A", "waiting");
    expect(parseOrders(JSON.stringify(one), now)).toEqual([one]);
    expect(parseOrders(JSON.stringify({ ...one, round: { ...one.round, status: "eaten" } }), now)).toEqual([]);
  });
  it("leaves out an entry that is not an order, or is from another sitting, and keeps the rest", () => {
    const good = order("rnd_A", "waiting");
    const old = order("rnd_OLD", "sent", "ready", REMEMBER_MS / 60_000 + 1);
    expect(parseOrders(JSON.stringify([{ key: 7 }, good, "x", null, old]), now)).toEqual([good]);
  });
  it("keeps an order once, the newer of two, and no more than KEEP_ORDERS", () => {
    const a = order("rnd_A", "waiting", undefined, 3);
    const newer = order("rnd_A", "sent", "preparing", 1);
    expect(parseOrders(JSON.stringify([newer, a]), now)).toEqual([newer]);
    const many = Array.from({ length: KEEP_ORDERS + 3 }, (_, i) => order(`rnd_${i}`, "sent", "ready", i));
    const back = parseOrders(JSON.stringify(many), now);
    expect(back).toHaveLength(KEEP_ORDERS);
    expect(back[0]?.round.id).toBe("rnd_0");
  });
  it.each([
    ["nothing", null],
    ["not JSON", "orders"],
    ["an empty list", "[]"],
  ])("is no order for %s", (_name, text) => {
    expect(parseOrders(text, now)).toEqual([]);
  });
});

describe("withPlaced", () => {
  it("puts a new order first and keeps the earlier ones (GST-25)", () => {
    const first = order("rnd_A", "waiting", undefined, 3);
    const second = order("rnd_B", "sent", undefined, 0);
    const next = withPlaced(visitOf([first], { failingSince: now - 30_000 }), second, now);
    expect(next.orders.map((o) => o.round.id)).toEqual(["rnd_B", "rnd_A"]);
    // The venue has just answered: whatever was failing is not now.
    expect(next.failingSince).toBeNull();
  });
  it("lets the oldest go past KEEP_ORDERS, and what was known of it", () => {
    const full = Array.from({ length: KEEP_ORDERS }, (_, i) => order(`rnd_${i}`, "sent", "ready", i + 1));
    const last = full[KEEP_ORDERS - 1]?.round.id ?? "";
    const next = withPlaced(visitOf(full, { lost: [last] }), order("rnd_NEW", "waiting", undefined, 0), now);
    expect(next.orders).toHaveLength(KEEP_ORDERS);
    expect(next.orders.map((o) => o.round.id)).not.toContain(last);
    expect(next.lost).toEqual([]);
  });
  it("lets an order from another sitting go when the next is placed", () => {
    const stale = order("rnd_OLD", "sent", "ready", REMEMBER_MS / 60_000 + 1);
    const next = withPlaced(visitOf([stale], { lost: ["rnd_OLD"] }), order("rnd_NEW", "waiting", undefined, 0), now);
    expect(next.orders.map((o) => o.round.id)).toEqual(["rnd_NEW"]);
    expect(next.lost).toEqual([]);
  });
});

describe("keptOrders", () => {
  it("keeps the orders in the order given, each once, none from another sitting", () => {
    const stale = order("rnd_OLD", "sent", "ready", REMEMBER_MS / 60_000 + 1);
    const b = order("rnd_B", "waiting", undefined, 1);
    const a = order("rnd_A", "declined", undefined, 2);
    expect(keptOrders([b, stale, a, b], now)).toEqual([b, a]);
  });
});

describe("withAnswer", () => {
  const first = order("rnd_A", "waiting", undefined, 4);
  const second = order("rnd_B", "sent", "sent", 1);

  it("puts the answer into its own order, an earlier one too, and no other", () => {
    const declined: GuestRoundResponse = { ...first.round, status: "declined" };
    const next = withAnswer(visitOf([second, first]), "rnd_A", declined);
    expect(next.orders[1]?.round.status).toBe("declined");
    expect(next.orders[0]).toBe(second);
  });
  it("marks a sent order as asked at its own address", () => {
    const sent = order("rnd_C", "sent");
    expect(sent.tracked).toBe(false);
    const next = withAnswer(visitOf([sent]), "rnd_C", { ...sent.round, progress: "preparing" });
    expect(next.orders[0]?.tracked).toBe(true);
    expect(next.orders[0]?.round.progress).toBe("preparing");
  });
  it("changes nothing when the answer says what was known: a ready order asked for hours writes nothing", () => {
    const ready = order("rnd_R", "sent", "ready");
    const visit = visitOf([ready]);
    expect(withAnswer(visit, "rnd_R", ready.round)).toBe(visit);
    const failing = visitOf([ready], { failingSince: now - 40_000 });
    const answered = withAnswer(failing, "rnd_R", ready.round);
    expect(answered.orders).toBe(failing.orders);
    expect(answered.failingSince).toBeNull();
  });
  it("drops an answer about an order no longer kept, and still says the venue answered", () => {
    const visit = visitOf([second], { failingSince: now - 40_000 });
    const next = withAnswer(visit, "rnd_GONE", { ...first.round, id: "rnd_GONE", status: "declined" });
    expect(next.orders).toBe(visit.orders);
    expect(next.failingSince).toBeNull();
    // Nothing to change at all: the same visit, so nothing is saved or drawn again.
    const quiet = visitOf([second]);
    expect(withAnswer(quiet, "rnd_GONE", first.round)).toBe(quiet);
  });
});

describe("withFailure", () => {
  const visit = visitOf([order("rnd_B", "sent", "sent"), order("rnd_A", "waiting", undefined, 4)]);

  it("marks an order the venue answered 'not found' for as lost, once", () => {
    const next = withFailure(visit, "rnd_A", true, now);
    expect(next.lost).toEqual(["rnd_A"]);
    expect(withFailure(next, "rnd_A", true, now)).toBe(next);
  });
  it("takes 'not found' as the venue answering: a connection that came back is not said to be down", () => {
    // Asking failed, then the venue answered 404 for the only order left to ask about:
    // nothing asks again, so a clock left running would say "can't reach" for good.
    const failing = { ...visit, failingSince: now - 30_000 };
    expect(withFailure(failing, "rnd_A", true, now).failingSince).toBeNull();
    expect(withFailure({ ...failing, lost: ["rnd_A"] }, "rnd_A", true, now).failingSince).toBeNull();
  });
  it("starts the clock on any other failure, and keeps when it started", () => {
    const next = withFailure(visit, "rnd_A", false, now - 5_000);
    expect(next.failingSince).toBe(now - 5_000);
    expect(withFailure(next, "rnd_B", false, now).failingSince).toBe(now - 5_000);
    expect(next.lost).toEqual([]);
  });
  it("changes nothing for an order no longer kept", () => {
    expect(withFailure(visit, "rnd_GONE", true, now)).toBe(visit);
    expect(withFailure(visit, "rnd_GONE", false, now)).toBe(visit);
  });
});

describe("asking about each order", () => {
  const waiting = order("rnd_W", "waiting");
  const ready = order("rnd_R", "sent", "ready", 10);
  const declined = order("rnd_D", "declined", undefined, 20);
  const done = order("rnd_X", "sent", "cancelled", 30);
  const lostOne = order("rnd_L", "waiting", undefined, 40);
  const visit = visitOf([waiting, ready, declined, done, lostOne], { lost: ["rnd_L"] });

  it("asks about each order with more to come, and not one declined, cancelled or lost", () => {
    expect(liveOrders(visit)).toEqual(["rnd_W", "rnd_R"]);
    expect(liveOrders(noVisit)).toEqual([]);
  });
  it("asks at once about an order never asked about", () => {
    expect(dueAsks(visit, new Map(), now)).toEqual(["rnd_W", "rnd_R"]);
  });
  it("asks soon about an order sent straight to the kitchen and not asked about since", () => {
    const sent = order("rnd_S", "sent");
    const asked = new Map([["rnd_S", now]]);
    expect(dueAsks(visitOf([sent]), asked, now + ASK_AGAIN_MS - 1)).toEqual([]);
    expect(dueAsks(visitOf([sent]), asked, now + ASK_AGAIN_MS)).toEqual(["rnd_S"]);
  });
  it("asks each at its own pace: a waiting order often, a ready one seldom", () => {
    const asked = new Map([
      ["rnd_W", now],
      ["rnd_R", now],
    ]);
    expect(dueAsks(visit, asked, now + ASK_AGAIN_MS - 1)).toEqual([]);
    expect(dueAsks(visit, asked, now + ASK_AGAIN_MS)).toEqual(["rnd_W"]);
    expect(dueAsks(visit, asked, now + TRACK_READY_MS)).toEqual(["rnd_W", "rnd_R"]);
  });
  it("asks a ready one again soon while asking fails, so a lost connection is said in seconds (EG-8, ADR-668)", () => {
    const asked = new Map([
      ["rnd_W", now],
      ["rnd_R", now],
    ]);
    const failing = { ...visit, failingSince: now };
    expect(dueAsks(failing, asked, now + ASK_AGAIN_MS)).toEqual(["rnd_W", "rnd_R"]);
  });
});

describe("orders dealt with before the page loaded (EG-8, ADR-668)", () => {
  const declined = { ...order("rnd_D", "declined", undefined, 20), seen: true };
  const sent = order("rnd_S", "sent", "preparing", 30);
  it("are the ones seen or put back, nothing of them coming", () => {
    expect([...settledAtLoad(visitOf([declined, sent, order("rnd_N", "declined")]))]).toEqual(["rnd_D"]);
  });
  it("count one the venue no longer had and the guest saw, though which were lost is not kept (the second reader's)", () => {
    const lostSeen = { ...order("rnd_L", "waiting", undefined, 40), seen: true };
    expect([...settledAtLoad(visitOf([lostSeen, sent]))]).toEqual(["rnd_L"]);
  });
  it("leave View to open where the strip says, past those left out", () => {
    const later = order("rnd_Z", "declined", undefined, 5);
    const visit = visitOf([declined, later, sent]);
    // The newest said is the declined one after the settled: View opens at the top, at it.
    expect(stripOpensAt(visit, settledAtLoad(visit))).toBeNull();
  });
  it("are left out of the strip: the newest of the rest is said, or nothing", () => {
    const settled = settledAtLoad(visitOf([declined, sent]));
    expect(stripWords(visitOf([declined, sent]), "Corner Cafe", false, settled)?.latest).toBe("Your order: Being made");
    expect(stripWords(visitOf([declined]), "Corner Cafe", false, settledAtLoad(visitOf([declined])))).toBeNull();
    // Dealt with on this visit, it is still said, quietly, with its View (GST-37).
    expect(stripWords(visitOf([declined]), "Corner Cafe")?.tone).toBe("quiet");
  });
});

describe("an order the venue no longer has (GST-30)", () => {
  const waiting = order("rnd_A", "waiting", undefined, 6);

  it("is said in its own words, in the danger tone, never as waiting", () => {
    expect(wordsOf(waiting, true, "Corner Cafe")).toBe(lostWords);
    expect(wordsOf(waiting, false, "Corner Cafe").title).toBe("Waiting for Corner Cafe to accept your order");
    expect(toneOf(waiting, true)).toBe("danger");
    expect(toneOf(waiting, false)).toBe("warning");
  });
  it.each<[string, Placed, boolean, boolean]>([
    ["declined", order("rnd_D", "declined"), false, true],
    ["cancelled", order("rnd_C", "sent", "cancelled"), false, true],
    ["lost while waiting", waiting, true, true],
    ["lost once sent", order("rnd_S", "sent", "preparing"), true, true],
    ["waiting", waiting, false, false],
    ["with the kitchen", order("rnd_S", "sent", "preparing"), false, false],
    ["held for its payment", order("rnd_U", "unpaid"), false, false],
  ])("offers its dishes back, or not, when %s", (_name, placed, lost, want) => {
    expect(putsBack(placed, lost)).toBe(want);
  });
});

describe("stripWords", () => {
  it("says nothing with no order", () => {
    expect(stripWords(noVisit, "Corner Cafe")).toBeNull();
  });
  it("says one order as before", () => {
    expect(stripWords(visitOf([order("rnd_A", "waiting")]), "Corner Cafe")).toEqual({
      latest: "Your order: Waiting to be accepted",
      tone: "warning",
      earlier: null,
    });
  });
  it("tells a dish declined while the next order went through, on a line in the danger tone (GST-25)", () => {
    const visit = visitOf([order("rnd_B", "sent", "sent"), order("rnd_A", "declined", undefined, 3)]);
    expect(stripWords(visit, "Corner Cafe")).toEqual({
      latest: "Latest order: Sent to the kitchen",
      tone: "info",
      earlier: { text: "1 earlier order not accepted", tone: "danger" },
    });
  });
  it("draws a newest that is ready as ready, whatever was declined before it (GST-37)", () => {
    const visit = visitOf([order("rnd_B", "sent", "ready"), order("rnd_A", "declined", undefined, 3)]);
    expect(stripWords(visit, "Corner Cafe")).toMatchObject({ latest: "Latest order: Ready", tone: "success", earlier: { tone: "danger" } });
  });
  it("counts the earlier orders that need seeing, and says each kind", () => {
    const two = visitOf([order("rnd_C", "sent", "ready"), order("rnd_B", "declined"), order("rnd_A", "declined")]);
    expect(stripWords(two, "Corner Cafe")?.earlier?.text).toBe("2 earlier orders not accepted");
    const mixed = visitOf([order("rnd_C", "sent", "ready"), order("rnd_B", "unpaid"), order("rnd_A", "declined")]);
    expect(stripWords(mixed, "Corner Cafe")?.earlier).toEqual({ text: "Earlier orders: 1 not accepted, 1 to pay for", tone: "danger" });
    const lost = visitOf([order("rnd_B", "waiting"), order("rnd_A", "waiting")], { lost: ["rnd_A"] });
    expect(stripWords(lost, "Corner Cafe")?.earlier?.text).toBe("1 earlier order not found");
    const cancelled = visitOf([order("rnd_B", "waiting"), order("rnd_A", "sent", "cancelled")]);
    expect(stripWords(cancelled, "Corner Cafe")?.earlier?.text).toBe("1 earlier order cancelled");
  });
  it("repeats no earlier order that is waiting, with the kitchen or ready, and takes the newest's tone", () => {
    const visit = visitOf([order("rnd_B", "sent", "preparing"), order("rnd_A", "sent", "ready"), order("rnd_0", "waiting")]);
    expect(stripWords(visit, "Corner Cafe")).toEqual({ latest: "Latest order: Being made", tone: "info", earlier: null });
  });
  it("draws an earlier order to pay for in the warning tone, under a newest that is well", () => {
    const visit = visitOf([order("rnd_B", "sent", "ready"), order("rnd_A", "unpaid")]);
    expect(stripWords(visit, "Corner Cafe")).toMatchObject({ tone: "success", earlier: { text: "1 earlier order to pay for", tone: "warning" } });
  });
  it("says an earlier order no more once its dishes went back or its card was seen (GST-37)", () => {
    const declined = order("rnd_A", "declined", undefined, 3);
    const newest = order("rnd_B", "sent", "ready");
    expect(stripWords(visitOf([newest, { ...declined, back: true }]), "Corner Cafe")?.earlier).toBeNull();
    expect(stripWords(visitOf([newest, { ...declined, seen: true }]), "Corner Cafe")?.earlier).toBeNull();
    const lost = { ...order("rnd_L", "waiting", undefined, 6), seen: true };
    expect(stripWords(visitOf([newest, lost], { lost: ["rnd_L"] }), "Corner Cafe")?.earlier).toBeNull();
    // One dealt with, another not: only the other is counted.
    const cancelled = order("rnd_C", "sent", "cancelled", 2);
    expect(stripWords(visitOf([newest, cancelled, { ...declined, seen: true }]), "Corner Cafe")?.earlier?.text).toBe("1 earlier order cancelled");
  });
  it("draws a newest order not made quiet once the guest has dealt with it, keeping its words and View (GST-37)", () => {
    const declined = order("rnd_A", "declined");
    expect(stripWords(visitOf([declined]), "Corner Cafe")?.tone).toBe("danger");
    expect(stripWords(visitOf([{ ...declined, back: true }]), "Corner Cafe")).toEqual({ latest: "Your order: Not accepted", tone: "quiet", earlier: null });
    expect(stripWords(visitOf([{ ...declined, seen: true }]), "Corner Cafe")?.tone).toBe("quiet");
    // A mark on an order that is coming changes nothing.
    expect(stripWords(visitOf([{ ...order("rnd_B", "sent", "ready"), seen: true }]), "Corner Cafe")?.tone).toBe("success");
  });
  it("keeps saying an earlier order to pay for once its card was seen: it waits on the guest", () => {
    const visit = visitOf([order("rnd_B", "sent", "ready"), { ...order("rnd_A", "unpaid"), seen: true }]);
    expect(stripWords(visit, "Corner Cafe")?.earlier?.text).toBe("1 earlier order to pay for");
  });
  it("says a newest order the venue no longer has as not found", () => {
    const visit = visitOf([order("rnd_A", "waiting")], { lost: ["rnd_A"] });
    expect(stripWords(visit, "Corner Cafe")).toEqual({ latest: "Your order: Not found", tone: "danger", earlier: null });
  });
  it("says a table that has paid is paid, after what the kitchen has done (GST-18)", () => {
    const paid = (o: Placed): Placed => ({ ...o, round: { ...o.round, bill_paid: true } });
    expect(stripWords(visitOf([paid(order("rnd_A", "sent", "sent"))]), "Corner Cafe")).toEqual({
      latest: "Your order: Sent to the kitchen · Paid",
      tone: "info",
      earlier: null,
    });
    expect(stripWords(visitOf([paid(order("rnd_A", "sent", "ready"))]), "Corner Cafe")?.latest).toBe("Your order: Ready · Paid");
    // A new order on the next bill is the newest: it says its own state, and the paid one needs nothing seen.
    const next = visitOf([order("rnd_B", "sent", "sent"), paid(order("rnd_A", "sent", "ready", 60))]);
    expect(stripWords(next, "Corner Cafe")).toEqual({ latest: "Latest order: Sent to the kitchen", tone: "info", earlier: null });
  });
  it("gives the newest order's code to be called by", () => {
    const collect = order("rnd_A", "sent", "preparing");
    const visit = visitOf([{ ...collect, round: { ...collect.round, pickup_code: "482" } }]);
    expect(stripWords(visit, "Corner Cafe", true)?.latest).toBe("Your order: Being made · 482");
  });
});

describe("stripOpensAt (GST-45)", () => {
  it("opens at the top with nothing earlier to see", () => {
    expect(stripOpensAt(noVisit)).toBeNull();
    expect(stripOpensAt(visitOf([order("rnd_A", "declined")]))).toBeNull();
    const fine = visitOf([order("rnd_C", "sent", "ready"), order("rnd_B", "sent", "preparing"), order("rnd_A", "waiting")]);
    expect(stripOpensAt(fine)).toBeNull();
  });
  it("opens at the earlier order the strip names, below the ones that need nothing", () => {
    // 23b3e's T6: three orders, the oldest declined, its card below the fold.
    const t6 = visitOf([order("rnd_C", "sent", "ready"), order("rnd_B", "sent", "sent", 2), order("rnd_A", "declined", undefined, 3)]);
    expect(stripWords(t6, "Corner Cafe")?.earlier?.text).toBe("1 earlier order not accepted");
    expect(stripOpensAt(t6)).toBe("rnd_A");
  });
  it("opens at the first of several down the screen, the rest below it", () => {
    const two = visitOf([order("rnd_D", "sent", "ready"), order("rnd_C", "sent", "sent"), order("rnd_B", "unpaid"), order("rnd_A", "declined")]);
    expect(stripOpensAt(two)).toBe("rnd_B");
    const lost = visitOf([order("rnd_C", "waiting"), order("rnd_B", "waiting"), order("rnd_A", "sent", "cancelled")], { lost: ["rnd_B"] });
    expect(stripOpensAt(lost)).toBe("rnd_B");
  });
  it("passes over an order dealt with, as the strip does, and keeps one to pay for", () => {
    const newest = order("rnd_C", "sent", "ready");
    const declined = order("rnd_B", "declined", undefined, 2);
    const cancelled = order("rnd_A", "sent", "cancelled", 3);
    expect(stripOpensAt(visitOf([newest, { ...declined, seen: true }, cancelled]))).toBe("rnd_A");
    expect(stripOpensAt(visitOf([newest, { ...declined, back: true }, { ...cancelled, seen: true }]))).toBeNull();
    expect(stripOpensAt(visitOf([newest, { ...order("rnd_B", "unpaid"), seen: true }]))).toBe("rnd_B");
  });
  it("never opens at the newest, which is at the top", () => {
    expect(stripOpensAt(visitOf([order("rnd_B", "declined"), order("rnd_A", "sent", "ready")]))).toBeNull();
  });
});

describe("an order dealt with (GST-37)", () => {
  const declined = order("rnd_A", "declined", undefined, 3);
  const sent = order("rnd_B", "sent", "ready");

  it("offers its dishes back once", () => {
    const visit = visitOf([sent, declined]);
    const back = withBack(visit, "rnd_A");
    expect(back.orders[1]).toMatchObject({ round: { id: "rnd_A" }, back: true });
    expect(offersBack(back.orders[1]!, false)).toBe(false);
    // A second tap finds them gone back, and the visit is the same one: nothing to put in the cart.
    expect(withBack(back, "rnd_A")).toBe(back);
  });
  it("puts back nothing of an order that is coming, or one it does not know", () => {
    const visit = visitOf([sent, declined]);
    expect(withBack(visit, "rnd_B")).toBe(visit);
    expect(withBack(visit, "rnd_X")).toBe(visit);
    expect(withBack(visitOf([{ ...order("rnd_U", "unpaid") }]), "rnd_U").orders[0]?.back).toBe(false);
  });
  it("puts back a lost order's dishes, as it offers them", () => {
    const visit = visitOf([order("rnd_L", "waiting", undefined, 6)], { lost: ["rnd_L"] });
    expect(withBack(visit, "rnd_L").orders[0]?.back).toBe(true);
  });
  it("says its dishes went back where it said what to do, keeping what happened to it", () => {
    const words = wordsOf({ ...declined, back: true }, false, "Corner Cafe");
    expect(words.title).toBe(wordsOf(declined, false, "Corner Cafe").title);
    expect(words.line).toBe(backLine);
    expect(wordsOf({ ...order("rnd_L", "waiting"), back: true }, true, "Corner Cafe")).toEqual({ ...lostWords, line: backLine });
    // A mark on an order that is coming changes nothing it says.
    expect(wordsOf({ ...sent, back: true }, false, "Corner Cafe")).toEqual(wordsOf(sent, false, "Corner Cafe"));
  });
  it("needs seeing until its card was seen or its dishes went back, and only if nothing of it is coming", () => {
    expect(needsSeeing(declined, false)).toBe(true);
    expect(needsSeeing({ ...declined, seen: true }, false)).toBe(false);
    expect(needsSeeing({ ...declined, back: true }, false)).toBe(false);
    expect(needsSeeing(order("rnd_W", "waiting"), true)).toBe(true);
    expect(needsSeeing(sent, false)).toBe(false);
    expect(needsSeeing(order("rnd_U", "unpaid"), false)).toBe(false);
  });
  it("is marked seen once, and only where it needed seeing", () => {
    const visit = visitOf([sent, declined]);
    const seen = withSeen(visit, "rnd_A");
    expect(seen.orders[1]?.seen).toBe(true);
    expect(withSeen(seen, "rnd_A")).toBe(seen);
    expect(withSeen(visit, "rnd_B")).toBe(visit);
    expect(withSeen(visit, "rnd_X")).toBe(visit);
  });
  it("counts a card seen once most of its words, or most of the screen, show them", () => {
    expect(seenEnough(SEEN_SHARE, 90, 844)).toBe(true);
    expect(seenEnough(1, 150, 844)).toBe(true);
    // A sliver at the foot of the screen is not seen.
    expect(seenEnough(0.05, 8, 844)).toBe(false);
    expect(seenEnough(0.5, 75, 844)).toBe(false);
    // Words taller than most of the screen: most of the screen showing them is enough.
    expect(seenEnough(0.5, 0.6 * 740, 740)).toBe(true);
    expect(seenEnough(0.5, 100, 0)).toBe(false);
  });
  it("keeps its marks through the venue's next answer", () => {
    const visit = visitOf([{ ...declined, back: true, seen: true }]);
    const answered = withAnswer(visit, "rnd_A", { ...declined.round });
    expect(answered.orders[0]).toMatchObject({ back: true, seen: true });
  });
});

describe("billBreaks (GST-38)", () => {
  const onBill = (o: Placed, bill: string, paid = false): Placed => ({ ...o, round: { ...o.round, bill, ...(paid ? { bill_paid: true } : {}) } });

  it("says where an earlier bill's orders begin, and whether it was paid", () => {
    const visit = visitOf([
      onBill(order("rnd_D", "sent", "sent"), "ord_2"),
      onBill(order("rnd_C", "sent", "ready", 40), "ord_1", true),
      order("rnd_B", "declined", undefined, 50),
      onBill(order("rnd_A", "sent", "ready", 60), "ord_1", true),
    ]);
    expect(billBreaks(visit)).toEqual([null, "Earlier bill · Paid", null, null]);
    const unpaid = visitOf([onBill(order("rnd_B", "sent", "sent"), "ord_2"), onBill(order("rnd_A", "sent", "ready", 60), "ord_1")]);
    expect(billBreaks(unpaid)).toEqual([null, "Earlier bill"]);
  });
  it("draws none for a visit on one bill, or for orders on no bill", () => {
    expect(billBreaks(visitOf([onBill(order("rnd_B", "sent", "sent"), "ord_1"), onBill(order("rnd_A", "sent", "ready"), "ord_1")]))).toEqual([null, null]);
    expect(billBreaks(visitOf([order("rnd_B", "waiting"), order("rnd_A", "declined")]))).toEqual([null, null]);
  });
  it("starts none from an order the venue no longer has", () => {
    const visit = visitOf([onBill(order("rnd_B", "sent", "sent"), "ord_2"), onBill(order("rnd_A", "sent", "ready", 60), "ord_1")], { lost: ["rnd_A"] });
    expect(billBreaks(visit)).toEqual([null, null]);
  });
});
