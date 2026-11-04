import { describe, expect, it } from "vitest";
import { logoFileProblem, logoIdentity, logoSizeText, MAX_LOGO_BYTES } from "./logo-logic";

describe("the logo (ADR-468)", () => {
  it("sends a PNG or a JPEG of up to 2 MB", () => {
    expect(logoFileProblem({ type: "image/png", size: 40_000 })).toBeNull();
    expect(logoFileProblem({ type: "image/jpeg", size: MAX_LOGO_BYTES })).toBeNull();
  });

  it("says why it will not send another kind, or one too large", () => {
    expect(logoFileProblem({ type: "image/webp", size: 1000 })).toBe("Choose a PNG or a JPEG picture.");
    expect(logoFileProblem({ type: "", size: 1000 })).toBe("Choose a PNG or a JPEG picture.");
    expect(logoFileProblem({ type: "image/png", size: MAX_LOGO_BYTES + 1 })).toMatch(/over 2 MB/);
  });

  it("says how big it prints, at 8 dots to the millimetre", () => {
    expect(logoSizeText({ width: 384, height: 183 })).toBe("48 mm wide, 23 mm tall");
    expect(logoSizeText({ width: 3, height: 2 })).toBe("1 mm wide, 1 mm tall");
  });

  it("knows a new logo from the last, so the preview is asked again", () => {
    const a = { width: 384, height: 183, image: "data:image/png;base64,AAAA" };
    const b = { width: 384, height: 183, image: "data:image/png;base64,BBBB" };
    expect(logoIdentity(a)).not.toBe(logoIdentity(b));
    expect(logoIdentity(a)).toBe(logoIdentity({ ...a }));
    expect(logoIdentity(undefined)).toBe("none");
  });
});
