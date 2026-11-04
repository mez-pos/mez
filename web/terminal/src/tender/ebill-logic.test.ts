import { describe, expect, it } from "vitest";
import { EBILL_SHOWN_MS, offersEBill, svgImage } from "./ebill-logic";

describe("Send the e-bill (ADR-462)", () => {
  it("is offered for an invoiced bill at a venue whose e-bills reach a phone", () => {
    expect(offersEBill(true, true)).toBe(true);
  });
  it("is not offered without the venue's e-bills, before it says, or before the invoice", () => {
    expect(offersEBill(false, true)).toBe(false);
    expect(offersEBill(undefined, true)).toBe(false);
    expect(offersEBill(true, false)).toBe(false);
  });
  it("shows the server's drawing as an image, escaped", () => {
    const src = svgImage('<svg viewBox="0 0 1 1"><rect width="1" height="1"/></svg>');
    expect(src.startsWith("data:image/svg+xml;charset=utf-8,%3Csvg")).toBe(true);
    expect(src).not.toContain("<");
    expect(src).not.toContain('"');
  });
  it("escapes what would end or bend a data address: a hash, a percent, and letters past ASCII", () => {
    const src = svgImage('<svg><path d="M0 0h1"/><title>#1 100% café ₹</title></svg>');
    const body = src.slice("data:image/svg+xml;charset=utf-8,".length);
    expect(body).not.toMatch(/[#\s]/);
    expect(body).not.toMatch(/%(?![0-9A-F]{2})/);
    expect(decodeURIComponent(body)).toBe('<svg><path d="M0 0h1"/><title>#1 100% café ₹</title></svg>');
  });
  it("takes the e-bill off the till's screen within a minute or two, never at once", () => {
    expect(EBILL_SHOWN_MS).toBeGreaterThanOrEqual(30_000);
    expect(EBILL_SHOWN_MS).toBeLessThanOrEqual(120_000);
  });
});
