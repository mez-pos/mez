// The words and the bookkeeping of the back office's leave guard
// (leave-guard.tsx), apart from React so they are tested directly.

/** The drafts open now: a key per form that holds one, and what it is, for the question. */
export type Drafts = ReadonlyMap<symbol, string>;

export const noDrafts: Drafts = new Map();

/**
 * The drafts once a form says it holds one (what) or no longer does (null).
 * The same map when nothing changed, so a form that says so again re-renders
 * nothing.
 */
export function holdDraft(drafts: Drafts, key: symbol, what: string | null): Drafts {
  if (what === null) {
    if (!drafts.has(key)) return drafts;
    const next = new Map(drafts);
    next.delete(key);
    return next;
  }
  if (drafts.get(key) === what) return drafts;
  return new Map(drafts).set(key, what);
}

/** "Your changes to the venue's details are not saved.", naming each draft once, in the order they began. */
export function leaveText(drafts: Drafts): string {
  const whats = [...new Set(drafts.values())];
  if (whats.length === 0) return "Your changes are not saved.";
  const list = whats.length === 1 ? whats[0] : `${whats.slice(0, -1).join(", ")} and ${whats[whats.length - 1]}`;
  return `Your changes to ${list} are not saved.`;
}

/** A click that opens the link in another tab or window: it leaves nothing here, so nothing is asked. */
export function opensElsewhere(e: { metaKey: boolean; ctrlKey: boolean; shiftKey: boolean; button: number }): boolean {
  return e.metaKey || e.ctrlKey || e.shiftKey || e.button !== 0;
}

/** What holding Back needs of the browser's history, so a test can stand in for it. */
export interface HistoryLike {
  readonly state: unknown;
  pushState(data: unknown, unused: string, url?: string | null): void;
  go(delta: number): void;
}

/** What holding Back listens to: the window's popstate. */
export interface PopSource {
  addEventListener(type: "popstate", listener: () => void): void;
  removeEventListener(type: "popstate", listener: () => void): void;
}

/** The mark on the step of history the guard owns. */
const guardStep = { mezLeaveGuard: true } as const;

/** Whether a history state is the guard's own step. */
export function isGuardStep(state: unknown): boolean {
  return typeof state === "object" && state !== null && (state as Record<string, unknown>).mezLeaveGuard === true;
}

/** A Back held while a draft is open: let go of it, or leave by another way, taking its step out first. */
export interface BackHold {
  /** The draft has ended (saved, discarded): its step comes back out if it is still the one in hand. */
  release(): void;
  /** Leaves by another way (a link, Sign out) once the step is out, so none is left behind. */
  leaveBy(go: () => void): void;
}

/**
 * Holds the browser's Back while a draft is open (EB-1). A step of the
 * guard's own goes on the history at the page's own address (`href()` when
 * the draft began), so Back takes that step and the page stays: the router
 * sees the same address and renders nothing new, which it would before any
 * listener could stop it. Back then asks, through `ask`, with a way to leave;
 * the step is put back first, so Keep editing needs nothing more and a second
 * Back asks again. Leaving goes back past the page, to where Back was going.
 *
 * A jump of several pages that lands elsewhere is not held: the page is gone
 * before the browser says so. Leaving by a link takes the step out first
 * (`leaveBy`), and a draft that ends takes it out too (`release`), so no step
 * is ever left behind for a later Back to land on.
 */
export function holdBack(history: HistoryLike, window: PopSource, href: () => string, ask: (leave: () => void) => void): BackHold {
  const here = href();
  // What the next popstate is: Back to be asked about, a Leave going on, or
  // the guard's own step coming out before a move by another way.
  let next: { kind: "held" } | { kind: "leaving" } | { kind: "stepping-out"; then: () => void } = { kind: "held" };
  history.pushState(guardStep, "", here);
  const onPop = () => {
    const was = next;
    next = { kind: "held" };
    if (was.kind === "leaving") return;
    if (was.kind === "stepping-out") {
      was.then();
      return;
    }
    if (href() !== here) return; // a jump elsewhere: the page is already gone
    history.pushState(guardStep, "", here);
    ask(() => {
      next = { kind: "leaving" };
      // Past the guard's step and the page, or the page alone if the step went meanwhile.
      history.go(isGuardStep(history.state) ? -2 : -1);
    });
  };
  window.addEventListener("popstate", onPop);
  return {
    release() {
      window.removeEventListener("popstate", onPop);
      if (next.kind === "held" && isGuardStep(history.state)) history.go(-1);
    },
    leaveBy(go) {
      if (!isGuardStep(history.state)) {
        go();
        return;
      }
      next = { kind: "stepping-out", then: go };
      history.go(-1);
    },
  };
}
