import { describe, expect, it } from "vitest";
import { holdBack, holdDraft, isGuardStep, leaveText, noDrafts, opensElsewhere } from "./leave-logic";

const receipt = Symbol("receipt");
const coffee = Symbol("coffee");

describe("holdDraft", () => {
  it("adds a draft, and lets it go, without changing the drafts it was given", () => {
    const one = holdDraft(noDrafts, receipt, "the receipt");
    expect([...one.values()]).toEqual(["the receipt"]);
    expect(noDrafts.size).toBe(0);
    const none = holdDraft(one, receipt, null);
    expect(none.size).toBe(0);
    expect(one.size).toBe(1);
  });

  it("answers the same drafts when nothing changed, so a form saying it again re-renders nothing", () => {
    const one = holdDraft(noDrafts, receipt, "the receipt");
    expect(holdDraft(one, receipt, "the receipt")).toBe(one);
    expect(holdDraft(one, coffee, null)).toBe(one);
  });

  it("renames a draft whose words changed", () => {
    const one = holdDraft(noDrafts, coffee, "Filter coffee");
    expect([...holdDraft(one, coffee, "Filter coffee, large").values()]).toEqual(["Filter coffee, large"]);
  });
});

describe("leaveText", () => {
  it("names what would be lost, each once (BO-2, BO-5)", () => {
    const one = holdDraft(noDrafts, receipt, "Venue");
    expect(leaveText(one)).toBe("Your changes to Venue are not saved.");
    const two = holdDraft(one, coffee, "Filter coffee");
    expect(leaveText(two)).toBe("Your changes to Venue and Filter coffee are not saved.");
    const same = holdDraft(two, Symbol("again"), "Venue");
    expect(leaveText(same)).toBe("Your changes to Venue and Filter coffee are not saved.");
    expect(leaveText(holdDraft(two, Symbol("third"), "Tax"))).toBe("Your changes to Venue, Filter coffee and Tax are not saved.");
  });

  it("still says something with none", () => {
    expect(leaveText(noDrafts)).toBe("Your changes are not saved.");
  });
});

describe("opensElsewhere", () => {
  const click = { metaKey: false, ctrlKey: false, shiftKey: false, button: 0 };
  it("lets a click to another tab or window through, and asks about a plain one", () => {
    expect(opensElsewhere(click)).toBe(false);
    expect(opensElsewhere({ ...click, ctrlKey: true })).toBe(true);
    expect(opensElsewhere({ ...click, metaKey: true })).toBe(true);
    expect(opensElsewhere({ ...click, shiftKey: true })).toBe(true);
    expect(opensElsewhere({ ...click, button: 1 })).toBe(true);
  });
});

// A history that keeps its entries and its place, as a browser's does, and
// fires popstate when the place moves by go(), as Back and a jump do.
function fakeHistory(start: string) {
  let entries: { state: unknown; url: string }[] = [{ state: null, url: start }];
  let at = 0;
  const listeners = new Set<() => void>();
  const history = {
    get state() {
      return entries[at]!.state;
    },
    pushState(state: unknown, _unused: string, url?: string | null) {
      entries = [...entries.slice(0, at + 1), { state, url: url ?? entries[at]!.url }];
      at = entries.length - 1;
    },
    go(delta: number) {
      at = Math.max(0, Math.min(entries.length - 1, at + delta));
      for (const l of [...listeners]) l();
    },
  };
  const window = {
    addEventListener: (_type: "popstate", l: () => void) => void listeners.add(l),
    removeEventListener: (_type: "popstate", l: () => void) => void listeners.delete(l),
  };
  const url = () => entries[at]!.url;
  return { history, window, url, urls: () => entries.map((e) => e.url), listeners };
}

describe("holdBack (EB-1)", () => {
  it("takes Back on a step of its own at the page's address, asks, and asks again on a second Back", () => {
    const b = fakeHistory("/dashboard");
    b.history.pushState(null, "", "/menu");
    let asked = 0;
    holdBack(b.history, b.window, b.url, () => void asked++);
    expect(isGuardStep(b.history.state)).toBe(true);
    b.history.go(-1); // the browser's Back
    expect(asked).toBe(1);
    expect(b.url()).toBe("/menu"); // still on the draft
    b.history.go(-1);
    expect(asked).toBe(2);
    expect(b.urls()).toEqual(["/dashboard", "/menu", "/menu"]);
  });

  it("leaves to where Back was going, and holds a later Back again if it stayed", () => {
    const b = fakeHistory("/dashboard");
    b.history.pushState(null, "", "/menu");
    let leave: (() => void) | null = null;
    let asked = 0;
    const held = holdBack(b.history, b.window, b.url, (go) => {
      asked++;
      leave = go;
    });
    b.history.go(-1);
    leave!();
    expect(b.url()).toBe("/dashboard");
    expect(asked).toBe(1);
    held.release(); // the form unmounts on the page left to
    expect(b.url()).toBe("/dashboard");
  });

  it("takes its step back out once the draft ends, so the next Back is the page's own", () => {
    const b = fakeHistory("/dashboard");
    b.history.pushState(null, "", "/menu");
    let asked = 0;
    const held = holdBack(b.history, b.window, b.url, () => void asked++);
    held.release();
    expect(isGuardStep(b.history.state)).toBe(false);
    expect(b.listeners.size).toBe(0);
    b.history.go(-1);
    expect(asked).toBe(0);
    expect(b.url()).toBe("/dashboard");
  });

  it("takes its step out before leaving by a link, so one Back from there is one page", () => {
    const b = fakeHistory("/dashboard");
    b.history.pushState(null, "", "/menu");
    const held = holdBack(b.history, b.window, b.url, () => {});
    held.leaveBy(() => b.history.pushState(null, "", "/settings")); // the sidebar, after Leave
    held.release(); // the form unmounts there
    expect(b.urls()).toEqual(["/dashboard", "/menu", "/settings"]);
    b.history.go(-1);
    expect(b.url()).toBe("/menu");
  });

  it("does not hold a jump that already landed on another page", () => {
    const b = fakeHistory("/sales");
    b.history.pushState(null, "", "/dashboard");
    b.history.pushState(null, "", "/menu");
    let asked = 0;
    holdBack(b.history, b.window, b.url, () => void asked++);
    b.history.go(-3); // a long press on Back, past the page
    expect(asked).toBe(0);
    expect(b.url()).toBe("/sales");
  });

  it("leaves past the page alone when the step went while the question was open", () => {
    const b = fakeHistory("/dashboard");
    b.history.pushState(null, "", "/menu");
    let leave: (() => void) | null = null;
    const held = holdBack(b.history, b.window, b.url, (go) => (leave = go));
    b.history.go(-1); // asked
    held.release(); // the draft ended meanwhile: the step comes out
    leave!();
    expect(b.url()).toBe("/dashboard");
  });
});
