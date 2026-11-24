// The frame around every back office screen (Phase 19 Task 17a, ADR-470): a
// 56px bar with the logo, the venue's date and time, whether the server is
// there and who is signed in; the section navigation on the left, with the
// backup's state at its foot; and the `g` chords that move between sections,
// shown beside each on asking (the "?" or the ? key). Each screen fills the
// rest and scrolls inside itself.
//
// On a mirror (ADR-329) the bar also says so, and as of when: "Mirror, as of
// 11:10 PM". Under 768px, where the bar has no room for it, it is a line of its
// own under the bar.
//
// The design's bar also draws a search and a bell. Nothing answers either, and
// a control that does nothing is not drawn (rebuild.md, rule 3).

import { useQueryClient } from "@tanstack/react-query";
import { HistoryIcon, LogOutIcon, MenuIcon, MonitorIcon } from "lucide-react";
import { useEffect, useRef, useState, type ReactNode } from "react";
import { useLocation } from "wouter";
import type { Permission } from "../../../shared/api-types";
import { useAuth, useAuthStore } from "../../../shared/auth/use-auth";
import { askMirror, mirrorAskEveryMs, mirrorText } from "../../../shared/mirror";
import { ConnectionWord } from "../../../shared/shell/ConnectionWord";
import { ProfileMenu } from "../../../shared/shell/ProfileMenu";
import { Button, Card, Logo } from "../../../shared/ui";
import { cx } from "../../../shared/ui/cx";
import { useClock } from "../../../shared/use-clock";
import { useMirror } from "../../../shared/use-mirror";
import { useAway, useRealtimeNotices } from "../../../shared/use-realtime";
import { useVenue, useVenueClock } from "../../../shared/use-venue";
import { barClock } from "../../../shared/venue-text";
import { LeaveGuardProvider, useLeave } from "./leave-guard";
import { chord, notTheirsText, opensBackOffice, sectionForPath, tillPath, type ChordState } from "./nav-logic";
import { SectionNav, sectionNavId } from "./SectionNav";
import { focusButton } from "../../../shared/ui/focus";

/** The signed-in staff member's permissions; none while not signed in. */
export function usePermissions(): readonly Permission[] {
  const status = useAuth();
  return status.kind === "signed_in" ? status.permissions : [];
}

export function BackOfficeShell({ children }: { children: ReactNode }) {
  // Every way out of a screen the frame offers asks first when a form holds a draft.
  return (
    <LeaveGuardProvider>
      <Frame>{children}</Frame>
    </LeaveGuardProvider>
  );
}

function Frame({ children }: { children: ReactNode }) {
  const auth = useAuth();
  const store = useAuthStore();
  const [path] = useLocation();
  // Under 768px the sections are a drawer, and this is whether it is open.
  const [navOpen, setNavOpen] = useState(false);
  const navButton = useRef<HTMLButtonElement>(null);
  // Closed, the drawer gives focus back to the button that opened it (BO-18).
  const closeNav = () => {
    setNavOpen(false);
    navButton.current?.focus();
  };
  const leave = useLeave();
  // The chords beside each section: hidden until asked for, by the "?" or the ? key.
  const [keysShown, setKeysShown] = useState(false);
  const toggleKeys = () => setKeysShown((k) => !k);
  useQuestionMark(toggleKeys);
  useChords();
  useFreshWhenAway();
  useMirrorKeptUp();
  useEscape(navOpen, closeNav);
  if (auth.kind !== "signed_in") return null; // the Gate never lets this happen
  const till = tillPath(auth.device);

  return (
    <div className="flex h-screen flex-col overflow-hidden bg-canvas text-fg">
      <header className="flex h-14 shrink-0 items-center gap-2 border-b border-line bg-chrome px-3 md:gap-6 md:px-5 2xl:px-7">
        {/* Under 768px: the way to the sections, which are a drawer there. */}
        <button
          ref={navButton}
          type="button"
          aria-label="Menu"
          aria-expanded={navOpen}
          aria-controls={sectionNavId}
          onClick={() => setNavOpen((o) => !o)}
          className={cx("flex size-12 shrink-0 items-center justify-center rounded hover:bg-raised-high md:hidden", focusButton)}
        >
          <MenuIcon aria-hidden="true" size={24} />
        </button>
        {/* The mark alone under 640px, where the wordmark would cost the connection its words;
            never squeezed either way: a flex row shrinks an svg to nothing. */}
        <Logo variant="mark" className="h-7 shrink-0 sm:hidden" />
        <Logo className="hidden h-7 shrink-0 sm:block md:h-8" />
        <div className="ml-auto flex min-w-0 items-center gap-2 whitespace-nowrap md:gap-5">
          <MirrorNote className="hidden rounded-pill border px-3 py-1 md:inline-flex" />
          <ConnectionWord brief className="min-w-0 text-sm" />
          <VenueClock />
          {/* Opened from the till, the way back to it: a plain link, since the
              terminal is another bundle. Only where there is a till to go to. */}
          {till && (
            <a
              href={till}
              className={cx(
                "inline-flex min-h-tap items-center gap-2 rounded-pill border border-line-strong bg-raised px-4 text-base font-semibold hover:bg-raised-high",
                focusButton,
              )}
            >
              <MonitorIcon aria-hidden="true" size={18} />
              <span className="hidden sm:inline">Till</span>
              <span className="sr-only sm:hidden">Back to the till</span>
            </a>
          )}
          <ProfileMenu
            compact
            name={auth.staff.name}
            role={auth.staff.role}
            actions={[
              ...(till ? [{ icon: MonitorIcon, label: "Back to the till", onClick: () => window.location.assign(till) }] : []),
              { icon: LogOutIcon, label: "Sign out", onClick: () => leave(() => void store.signOut()) },
            ]}
          />
        </div>
      </header>
      <MirrorNote className="flex shrink-0 justify-center border-b px-3 py-1.5 md:hidden" />
      {opensBackOffice(auth.permissions) ? (
        <div className="flex min-h-0 min-w-0 flex-1 flex-col md:flex-row">
          <SectionNav
            current={sectionForPath(path)}
            held={auth.permissions}
            open={navOpen}
            onClose={closeNav}
            keysShown={keysShown}
            onToggleKeys={toggleKeys}
          />
          {/* Positioned, so anything absolute in a screen (every sr-only label) scrolls
              and clips with it. Left to the page, one below the fold makes the whole
              page scroll, bar and navigation with it. */}
          <main className="relative min-h-0 min-w-0 flex-1 overflow-y-auto p-4 short:pt-4 xl:p-6">{children}</main>
        </div>
      ) : (
        // Signed in with a role that opens nothing here (EB-2, ADR-611): a cashier
        // who followed the till's link, or a session from before the lock screen
        // listed only its own. No sections and no dashboard, whose "Nothing needs
        // attention" would be untrue: where their work is instead.
        <main className="flex min-h-0 flex-1 items-start justify-center overflow-y-auto p-4 md:items-center xl:p-6">
          <Card padding="lg" className="max-w-prose">
            <h1 className="font-title text-title leading-tight">The back office is for running the venue</h1>
            <p className="mt-2 text-base text-fg-2">{notTheirsText(auth.staff.name, till !== null)}</p>
            <div className="mt-4 flex flex-wrap gap-3">
              {till && (
                <Button variant="primary" onClick={() => window.location.assign(till)}>
                  Back to the till
                </Button>
              )}
              <Button variant={till ? "secondary" : "primary"} onClick={() => void store.signOut()}>
                Sign out
              </Button>
            </div>
          </Card>
        </main>
      )}
    </div>
  );
}

/**
 * Away from the venue nothing tells a screen that something changed: the
 * relay carries no stream (ADR-309). The connection says "read again" when
 * someone comes back to the page, and here that means every query, since
 * only four of them listen for it themselves. At the venue this does
 * nothing: there the stream names what moved.
 */
function useFreshWhenAway() {
  const away = useAway();
  const queryClient = useQueryClient();
  useRealtimeNotices((notice) => {
    if (away && notice.kind === "resync") void queryClient.invalidateQueries();
  });
}

/**
 * A mirror follows its backup only while it is being asked things (ADR-328),
 * and a screen left open asks nothing. So while the page is on a mirror and
 * in view, it is asked something small now and then; and when its copy turns
 * out to be a newer one, every query is read again, so that no screen is of
 * an older copy than the bar says.
 */
function useMirrorKeptUp() {
  const store = useAuthStore();
  const queryClient = useQueryClient();
  const mirror = useMirror();
  const on = mirror !== null;
  const asOf = mirror?.asOf ?? null;

  useEffect(() => {
    if (!on) return;
    const id = setInterval(() => {
      if (document.visibilityState === "visible") void askMirror(store.api);
    }, mirrorAskEveryMs);
    return () => clearInterval(id);
  }, [on, store]);

  const shown = useRef(asOf);
  useEffect(() => {
    const before = shown.current;
    shown.current = asOf;
    // Not the first time it is known: the screens were read from this copy.
    if (before !== null && asOf !== null && asOf > before) void queryClient.invalidateQueries();
  }, [asOf, queryClient]);
}

/** "Mirror, as of 11:10 PM", in the venue's zone; nothing when this is not a mirror. */
function MirrorNote({ className }: { className?: string }) {
  const mirror = useMirror();
  const venue = useVenue();
  // The day is said when it is not today's, and today turns over.
  const now = useClock(60_000, mirror !== null);
  if (!mirror) return null;
  return (
    <span
      className={cx(
        "items-center gap-1.5 whitespace-nowrap border-chip-info-border bg-chip-info-bg text-sm font-semibold tabular-nums text-chip-info-fg",
        className,
      )}
    >
      <HistoryIcon aria-hidden="true" size={15} className="shrink-0" />
      {mirrorText(mirror, now, venue?.timezone ?? null)}
    </span>
  );
}

/** Escape closes what is open, while it is. */
function useEscape(active: boolean, close: () => void) {
  const latest = useRef(close);
  useEffect(() => {
    latest.current = close;
  }, [close]);
  useEffect(() => {
    if (!active) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape") latest.current();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [active]);
}

/**
 * The date and time in the venue's zone, so the bar is right on a laptop set
 * to another; between midnight and the day start, the trading day it still is
 * (BO-3). Under 1024px, where there is no room, the trading day alone.
 */
function VenueClock() {
  const clock = useVenueClock();
  const now = useClock(1000);
  const bar = barClock(new Date(now), clock);
  return (
    <>
      {/* Words, not a pill with a calendar: drawn as the range button is, it read as a control (BO-40). */}
      <span title={bar.label} className="hidden text-sm font-semibold tabular-nums text-fg-2 lg:inline">
        {bar.text}
      </span>
      <span title={bar.label} className="text-sm font-semibold tabular-nums lg:hidden">
        <span className="sr-only">Trading day </span>
        {bar.short}
      </span>
    </>
  );
}

/** Listens for `g` chords on the whole page while the shell is mounted. */
function useChords() {
  const [location, navigate] = useLocation();
  const held = usePermissions();
  const leave = useLeave();
  const state = useRef<ChordState>(null);
  // Kept in a ref so the listener is added once, not on every sign-in change.
  const latest = useRef({ held, navigate, leave, location });
  useEffect(() => {
    latest.current = { held, navigate, leave, location };
  }, [held, navigate, leave, location]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const r = chord(
        state.current,
        { key: e.key, modified: e.ctrlKey || e.altKey || e.metaKey, typing: isTyping(e.target), now: e.timeStamp },
        latest.current.held,
      );
      state.current = r.state;
      const to = r.go;
      if (to) {
        e.preventDefault();
        // A chord to the screen already open leaves nothing, and asks nothing.
        const { leave, navigate, location } = latest.current;
        if (to !== location) leave(() => navigate(to));
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);
}

/** The ? key, outside a field, with no modifier but the shift it takes to type it. */
function useQuestionMark(toggle: () => void) {
  const latest = useRef(toggle);
  useEffect(() => {
    latest.current = toggle;
  }, [toggle]);
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== "?" || e.ctrlKey || e.altKey || e.metaKey || isTyping(e.target)) return;
      e.preventDefault();
      latest.current();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);
}

/** Whether a key pressed here is text being typed rather than a command. */
function isTyping(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;
  return target.isContentEditable || ["INPUT", "SELECT", "TEXTAREA"].includes(target.tagName);
}
