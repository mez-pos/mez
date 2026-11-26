import { describe, expect, it } from "vitest";
import { ApiError } from "../../../shared/api";
import type { UpiCodeResponse } from "../../../shared/api-types";
import { asksUpiCode, offersUpiCode, upiCodePath, upiCodeView, type UpiCodeInput } from "./upi-code-logic";

const svg = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1 1"><rect width="1" height="1" fill="#fff"/></svg>';

function code(minor: number, currency = "INR"): UpiCodeResponse {
  return { link: "upi://pay?am=1", svg, address: "cafe@okbank", payee: "Filter Coffee", amount: { minor, currency } };
}

describe("the venue's UPI code on a payment's wait (ADR-656)", () => {
  it("is offered for a UPI payment at a venue that says a code can be made", () => {
    expect(offersUpiCode(true, "upi")).toBe(true);
  });
  it("is not offered for a card, at a venue with no address, or before the venue has said", () => {
    expect(offersUpiCode(true, "card")).toBe(false);
    expect(offersUpiCode(true, "cash")).toBe(false);
    expect(offersUpiCode(false, "upi")).toBe(false);
    expect(offersUpiCode(undefined, "upi")).toBe(false);
  });

  it("asks for the bill's part and the tip apart, in minor units", () => {
    expect(upiCodePath("ord_ABC123", 118500, 10000)).toBe("/api/v1/orders/ord_ABC123/upi-code?amount=118500&tip=10000");
    expect(upiCodePath("ord_ABC123", 20333, 0)).toBe("/api/v1/orders/ord_ABC123/upi-code?amount=20333&tip=0");
  });
  it("cannot be steered by an order's id", () => {
    expect(upiCodePath("ord/../x?amount=1&", 100, 0)).toBe("/api/v1/orders/ord%2F..%2Fx%3Famount%3D1%26/upi-code?amount=100&tip=0");
  });

  it("is asked for only where a payment could be recorded as it stands", () => {
    expect(asksUpiCode({ offered: true, needsManager: false, amount: 100 })).toBe(true);
    expect(asksUpiCode({ offered: false, needsManager: false, amount: 100 })).toBe(false);
    expect(asksUpiCode({ offered: true, needsManager: true, amount: 100 })).toBe(false);
    expect(asksUpiCode({ offered: true, needsManager: false, amount: 0 })).toBe(false);
  });
});

describe("what the wait shows of the code (ADR-657)", () => {
  // The bill's 1,185.00 and a tip of 100.00.
  const amount = 118500;
  const tip = 10000;
  const charge = amount + tip;
  const view = (over: Partial<UpiCodeInput>) =>
    upiCodeView({ offered: true, needsManager: false, amount, tip, currency: "INR", data: undefined, error: null, ...over });
  const notDrawn = { kind: "failed", words: "The code could not be drawn. The guest can scan the venue's own code.", again: true };
  const overLimit = {
    kind: "failed",
    words: "The tip is over the venue's limit for this payment now, so no code is shown.",
    again: false,
  };

  it("shows nothing of a code where none is offered, whatever came back or is needed", () => {
    expect(view({ offered: false, data: code(charge) })).toEqual({ kind: "none" });
    // A card with a tip over the ceiling says nothing of a UPI code.
    expect(view({ offered: false, needsManager: true })).toEqual({ kind: "none" });
    expect(view({ offered: false, amount: 0 })).toEqual({ kind: "none" });
  });

  it("says the code is being drawn until it has come", () => {
    expect(view({})).toEqual({ kind: "drawing" });
  });

  it("shows the server's drawing as an image, with whose account it pays", () => {
    const shown = view({ data: code(charge) });
    expect(shown.kind).toBe("shown");
    if (shown.kind !== "shown") return;
    expect(shown.image.startsWith("data:image/svg+xml;charset=utf-8,%3Csvg")).toBe(true);
    expect(shown.payee).toBe("Filter Coffee");
    expect(shown.address).toBe("cafe@okbank");
  });

  it("never shows a code for another sum than the one on the screen", () => {
    const tests: [string, UpiCodeResponse][] = [
      ["a paisa less", code(charge - 1)],
      ["a paisa more", code(charge + 1)],
      ["the bill without its tip", code(amount)],
      ["the tip alone", code(tip)],
      ["nothing", code(0)],
      ["the same figure in another currency", code(charge, "USD")],
    ];
    for (const [name, data] of tests) {
      expect(view({ data }), name).toEqual(notDrawn);
    }
  });

  it("shows no code for a payment that needs a manager nobody has asked, drawn already or not", () => {
    expect(view({ needsManager: true, data: code(charge) })).toEqual(overLimit);
    expect(view({ needsManager: true })).toEqual(overLimit);
  });

  it("says the bill changed, and never that a code is coming, once there is nothing of it to collect", () => {
    // A split gone stale under the wait: the plan takes nothing, and no code is asked for.
    const changed = { kind: "failed", words: "The bill changed under this payment, so no code is shown.", again: false };
    expect(view({ amount: 0 })).toEqual(changed);
    expect(view({ amount: 0, tip: 1800 })).toEqual(changed);
    expect(view({ amount: 0, data: code(tip) })).toEqual(changed);
  });

  it("keeps a code that is right in view when the server is merely not reached while asking again", () => {
    expect(view({ data: code(charge), error: new ApiError("network", "offline") }).kind).toBe("shown");
    expect(view({ data: code(charge), error: new ApiError("timeout", "no answer") }).kind).toBe("shown");
  });

  it("takes a code down when the server refuses it, though one was drawn before", () => {
    const refusals: [ApiError, string][] = [
      [new ApiError("over_tender", "less is owed", 409, "amount"), "failed"],
      [new ApiError("order_held", "on hold", 409), "failed"],
      [new ApiError("no_upi_code", "no address", 404), "none"],
      [new ApiError("order_not_found", "no such order", 404), "failed"],
    ];
    for (const [error, kind] of refusals) {
      expect(view({ data: code(charge), error }).kind, error.code).toBe(kind);
    }
  });

  it("is the card as it always was where the venue has no address after all", () => {
    expect(view({ error: new ApiError("no_upi_code", "This venue has no UPI address a code can be made from.", 404) })).toEqual({ kind: "none" });
  });

  it("says the bill owes less, and does not offer to ask for the same sum again", () => {
    expect(view({ error: new ApiError("over_tender", "The bill owes less than this now.", 409, "amount") })).toEqual({
      kind: "failed",
      words: "The bill owes less than this now, so no code is shown.",
      again: false,
    });
  });

  it("says an order put aside elsewhere, and does not offer to ask again", () => {
    expect(view({ error: new ApiError("order_held", "order is on hold", 409) })).toEqual({
      kind: "failed",
      words: "This order was put aside and takes no payment until it is brought back, so no code is shown.",
      again: false,
    });
  });

  it("says a server not reached, sends the guest to the venue's own code, and offers to try again", () => {
    expect(view({ error: new ApiError("network", "Failed to fetch") })).toEqual({
      kind: "failed",
      words: "The code could not be drawn: the server can't be reached. The guest can scan the venue's own code.",
      again: true,
    });
  });

  it("names no button in its words: each screen says its own next step", () => {
    const said = [
      view({ needsManager: true }),
      view({ amount: 0 }),
      view({ error: new ApiError("over_tender", "", 409) }),
      view({ error: new ApiError("order_held", "", 409) }),
      view({ error: new ApiError("network", "") }),
      view({ error: new Error("boom") }),
    ];
    for (const v of said) {
      expect(v.kind).toBe("failed");
      if (v.kind === "failed") expect(v.words).not.toMatch(/Cancel|Close|Done|Mark as paid/);
    }
  });

  it("never shows the server's own words for a refusal it has none for", () => {
    for (const error of [new ApiError("internal", "sql: no rows in result set", 500), new Error("boom"), "boom"]) {
      expect(view({ error })).toEqual(notDrawn);
    }
  });
});
