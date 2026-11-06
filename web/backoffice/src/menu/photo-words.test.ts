import { describe, expect, it } from "vitest";
import { photoWhere } from "./photo-words";

describe("where an item's photo shows", () => {
  it("is the till and the guests' phones while the till shows photos", () => {
    expect(photoWhere(true, true)).toEqual({
      line: "The till shows it across the top of the item's tile, and guests see it on their phones.",
      settings: false,
    });
    // Nothing to change, so no way to Settings, whoever is asking.
    expect(photoWhere(true, false).settings).toBe(false);
  });

  it("is the guests' phones alone while the till's setting is off, with the way to it for whoever may change it", () => {
    expect(photoWhere(false, true)).toEqual({
      line: "Guests see it on their phones. The till shows no photos: Show photos on the till is off.",
      settings: true,
    });
  });

  it("says who can turn it on to someone who may not open Settings", () => {
    expect(photoWhere(false, false)).toEqual({
      line: "Guests see it on their phones. The till shows no photos: Show photos on the till is off, and whoever keeps the venue's settings can turn it on.",
      settings: false,
    });
  });
});
