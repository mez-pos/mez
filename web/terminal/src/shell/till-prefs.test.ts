import { describe, expect, it } from "vitest";
import type { SurfaceDoc } from "./home-screen";
import { defaultTillPrefs, paintTill, readTillPrefs, textSizes, tillPrefsKey, writeTillPrefs, type TillPrefs } from "./till-prefs";
import tokensCss from "../../../shared/tokens.css?raw";

/** Storage holding [raw] under the till's key, or nothing. */
const holding = (raw: string | null): Pick<Storage, "getItem"> => ({ getItem: (k) => (k === tillPrefsKey ? raw : null) });

describe("the till's choices, as kept on the device", () => {
  it.each<[string, Pick<Storage, "getItem"> | null, TillPrefs]>([
    ["no storage at all", null, defaultTillPrefs],
    ["nothing kept", holding(null), defaultTillPrefs],
    ["something unreadable", holding("{not json"), defaultTillPrefs],
    ["a number", holding("3"), defaultTillPrefs],
    ["null", holding("null"), defaultTillPrefs],
    ["both kept", holding('{"textSize":"large","night":true}'), { textSize: "large", night: true }],
    ["Compact on paper", holding('{"textSize":"compact","night":false}'), { textSize: "compact", night: false }],
    ["a size this build does not know", holding('{"textSize":"huge","night":true}'), { textSize: "regular", night: true }],
    ["night that is not a yes or no", holding('{"textSize":"large","night":"yes"}'), { textSize: "large", night: false }],
    ["a size that is not a word", holding('{"textSize":2}'), defaultTillPrefs],
  ])("reads %s", (_, storage, want) => {
    expect(readTillPrefs(storage)).toEqual(want);
  });

  it("starts at Regular, on paper", () => {
    expect(defaultTillPrefs).toEqual({ textSize: "regular", night: false });
  });

  it("reads the default from storage that refuses to be read", () => {
    const refusing: Pick<Storage, "getItem"> = {
      getItem: () => {
        throw new Error("SecurityError");
      },
    };
    expect(readTillPrefs(refusing)).toEqual(defaultTillPrefs);
  });

  it("reads back what it kept", () => {
    const map = new Map<string, string>();
    const storage = { getItem: (k: string) => map.get(k) ?? null, setItem: (k: string, v: string) => void map.set(k, v) };
    for (const textSize of textSizes) {
      for (const night of [true, false]) {
        writeTillPrefs(storage, { textSize, night });
        expect(readTillPrefs(storage)).toEqual({ textSize, night });
      }
    }
    expect([...map.keys()]).toEqual([tillPrefsKey]);
  });

  it("keeps nothing, and does not fail, where storage is blocked or missing", () => {
    const blocked: Pick<Storage, "setItem"> = {
      setItem: () => {
        throw new Error("QuotaExceededError");
      },
    };
    expect(() => writeTillPrefs(blocked, { textSize: "large", night: true })).not.toThrow();
    expect(() => writeTillPrefs(null, { textSize: "large", night: true })).not.toThrow();
  });
});

describe("the till's choices, on the page", () => {
  /** A root and the head's tags, recording what is written. */
  function page() {
    const set: Record<string, string> = {};
    const dataset: Record<string, string | undefined> = {};
    const doc: SurfaceDoc = {
      documentElement: { dataset },
      querySelector: (selector) => ({ setAttribute: (name, value) => void (set[`${selector} ${name}`] = value) }),
    };
    return { doc, set, dataset };
  }

  it("puts the size on the root and night on the page and its bars", () => {
    const { doc, set, dataset } = page();
    paintTill(doc, { textSize: "large", night: true });
    expect(dataset.textSize).toBe("large");
    expect(dataset.surface).toBe("ink");
    expect(set['meta[name="theme-color"] content']).toBe("#1B1916");
    paintTill(doc, defaultTillPrefs);
    expect(dataset.textSize).toBe("regular");
    expect(dataset.surface).toBe("paper");
    expect(set['meta[name="theme-color"] content']).toBe("#F6F4EF");
  });

  // tokens.md, Floors: Compact 0.93, Regular 1 (the root's own), Large 1.12.
  it.each([
    ["compact", "0.93"],
    ["large", "1.12"],
  ])("has tokens.css scale the type for %s", (size, scale) => {
    expect(tokensCss).toMatch(new RegExp(`:root\\[data-text-size="${size}"\\] \\{\\s*--text-scale: ${scale.replace(".", "\\.")};\\s*\\}`));
  });

  it("has a rule in tokens.css for every size but Regular, and none for a size it does not offer", () => {
    const named = [...tokensCss.matchAll(/data-text-size="(\w+)"/g)].map((m) => m[1]);
    expect(new Set(named)).toEqual(new Set(textSizes.filter((s) => s !== "regular")));
  });
});
