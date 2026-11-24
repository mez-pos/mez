// Staff Login (D01): tap your profile, enter your PIN. The first screen anyone
// sees on a shift, on the terminal and as the back office sign-in, one screen for
// everyone; where they land after it depends on their role (ADR-148).

import type { UseQueryResult } from "@tanstack/react-query";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type { StaffResponse } from "../api-types";
import { formatWait } from "../auth/format";
import { signInError, unreachableMessage } from "../auth/messages";
import { useAuth, useAuthStore } from "../auth/use-auth";
import { ConnectionIndicator } from "../ConnectionIndicator";
import { applyPinKey, Button, EmptyState, InboxIcon, Logo, type NumKey } from "../ui";
import { keyFromKeyboard } from "../ui/numpad-keys";
import { useClock } from "../use-clock";
import { useStaffList } from "../use-staff-list";
import { useVenue, useVenueClock } from "../use-venue";
import { headClock } from "../venue-text";
import { LoginPad } from "./login/LoginPad";
import { ProfileTiles } from "./login/ProfileTiles";
import { minPin } from "./PinDots";

const maxPin = 8;
/** What a key pressed before a name says (TILL-22). */
const chooseFirst = "Tap your name first.";

export interface LockScreenProps {
  /** The back office's: only those whose role opens a section of it are listed (EB-2). */
  backOffice?: boolean;
}

export function LockScreen({ backOffice = false }: LockScreenProps = {}) {
  const status = useAuth();
  const store = useAuthStore();
  // The person chosen, by id: the list is read afresh, and someone removed or
  // deactivated meanwhile must stop being chosen, not linger as a stale copy.
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [page, setPage] = useState(0);
  const [pin, setPin] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [lockedUntil, setLockedUntil] = useState<number | null>(null);
  const [busy, setBusy] = useState(false);
  // The clock, once a second, while a lockout countdown is showing.
  const now = useClock(1000, lockedUntil !== null);
  const locked = lockedUntil !== null && lockedUntil > now;

  // Read afresh every time the lock screen shows: it is where someone is
  // about to sign in, and the back office may have just added, renamed or
  // deactivated them (ADR-115). A cached list hid a new person until reload.
  const staff = useStaffList({ refetchOnMount: "always", backOffice });

  const people = staff.data;
  const selected = useMemo(() => people?.find((p) => p.id === selectedId) ?? null, [people, selectedId]);

  // One name on the list: nothing to choose, so it is chosen. A person chosen
  // who is no longer on the list is no longer chosen, and what was typed goes.
  useEffect(() => {
    if (!people) return;
    const only = people.length === 1 ? people[0] : undefined;
    if (only && selectedId !== only.id) {
      setSelectedId(only.id);
    } else if (selectedId !== null && !people.some((p) => p.id === selectedId)) {
      setSelectedId(null);
      setPin("");
    }
  }, [people, selectedId]);

  useEffect(() => {
    if (lockedUntil !== null && lockedUntil <= now) {
      setLockedUntil(null);
      setError(null);
    }
  }, [lockedUntil, now]);

  const canType = selected !== null && !locked && !busy;
  const canSubmit = canType && pin.length >= minPin;

  const submit = useCallback(async () => {
    if (!canSubmit || !selected) return;
    setBusy(true);
    setError(null);
    try {
      await store.signIn(selected.id, pin);
    } catch (err) {
      const failure = signInError(err, window.location.host, Date.now());
      setError(failure.message);
      setLockedUntil(failure.lockedUntil);
      setPin("");
      setBusy(false);
    }
  }, [canSubmit, selected, store, pin]);

  const key = useCallback(
    (k: NumKey) => {
      // The pad is live before a name is chosen, and says what to do first:
      // dimmed and silent, it looked broken (TILL-22, ADR-381, ADR-393).
      if (selected === null && !locked && !busy) {
        setError(chooseFirst);
        return;
      }
      if (!canType) return;
      setError((e) => (locked ? e : null));
      setPin((p) => applyPinKey(p, k, maxPin));
    },
    [canType, locked, busy, selected],
  );

  // A keyboard anywhere on the screen types into the PIN. Enter signs in, except
  // on a focused button or link, where it is that control's own click: a tile it
  // chooses, More it pages, Try again it retries.
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.defaultPrevented || event.target instanceof HTMLInputElement) return;
      if (event.key === "Enter") {
        if (event.target instanceof HTMLButtonElement || event.target instanceof HTMLAnchorElement) return;
        event.preventDefault();
        void submit();
        return;
      }
      const k = keyFromKeyboard(event.key);
      if (k) {
        event.preventDefault();
        key(k);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [key, submit]);

  const padRef = useRef<HTMLElement>(null);
  const choose = (member: StaffResponse) => {
    // The tile keeps the focus of the tap; Enter would then be its click,
    // choosing again and wiping the PIN just typed. Off the tile, Enter
    // signs in.
    if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
    setSelectedId(member.id);
    setPin("");
    if (!locked) setError(null);
    // Where the pad is under the profiles (a phone, an upright tablet) it is
    // brought into view: it was 600px under a pick, the page unmoved (BO-35).
    // Beside them it is in view already, and nothing moves.
    const still = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
    requestAnimationFrame(() => padRef.current?.scrollIntoView({ block: "nearest", behavior: still ? "auto" : "smooth" }));
  };

  const notice = status.kind === "locked" && status.notice === "expired" ? "Your session ended. Sign in again to carry on." : null;
  const tick = useClock(15_000);
  const venueClock = useVenueClock();
  const clock = headClock(new Date(tick), venueClock);
  const venue = useVenue();

  // T02: the mark, the venue and the day, one question and the profiles on the
  // canvas; the pad in a panel of its own, a rail's width, with the time over
  // it. No brand panel, slogan or script: a screen staff use forty times a day.
  return (
    <main className="flex min-h-screen flex-col bg-canvas text-fg lg:flex-row">
      <section aria-labelledby="lock-title" className="flex min-w-0 flex-1 flex-col p-8 short:p-5">
        <header className="flex items-center justify-between gap-4">
          <Logo className="h-9 short:h-7" />
          <ConnectionIndicator />
        </header>
        <p className="mt-10 text-base text-fg-2 short:mt-5">
          {venue?.name ? `${venue.name} · ` : ""}
          {clock.date}
        </p>
        <h1 id="lock-title" className="mt-1 text-title leading-tight font-title">
          Who&rsquo;s signing in?
        </h1>
        {notice && (
          <p
            role="status"
            className="mt-4 max-w-md rounded border border-chip-warning-border bg-chip-warning-bg px-4 py-3 text-base text-chip-warning-fg short:mt-3 short:py-2"
          >
            {notice}
          </p>
        )}
        <StaffPicker query={staff} selected={selected} page={page} onChoose={choose} onPage={setPage} backOffice={backOffice} />
        <p className="sr-only" aria-live="polite">
          {selected ? `${selected.name} is chosen. Enter your PIN.` : "Choose your profile."}
        </p>
      </section>

      <section
        ref={padRef}
        aria-label="Your PIN"
        className="flex shrink-0 flex-col border-t border-line bg-raised p-8 short:p-5 lg:w-rail lg:border-t-0 lg:border-l"
      >
        <p className="self-end text-base font-semibold">{clock.time}</p>
        <div className="mx-auto flex w-full max-w-120 flex-1 flex-col justify-center py-6 short:py-3">
          <LoginPad
            name={selected?.name ?? null}
            length={pin.length}
            disabled={locked || busy}
            canSubmit={canSubmit}
            busy={busy}
            onKey={key}
            onSubmit={() => void submit()}
          />
          <p role="alert" className="mt-2 min-h-6 text-center text-base text-danger short:mt-1">
            {error}
            {/* It ticks each second: said once with the error, not again at every tick. */}
            {locked && lockedUntil !== null && <span aria-live="off"> Try again in {formatWait(lockedUntil - now)}.</span>}
          </p>
        </div>
        <p className="text-center text-sm text-fg-3">Forgot your PIN? A manager resets it in the back office, under Staff.</p>
      </section>
    </main>
  );
}

interface StaffPickerProps {
  query: UseQueryResult<StaffResponse[]>;
  /** The back office's list: its empty line says why nobody is on it. */
  backOffice: boolean;
  selected: StaffResponse | null;
  page: number;
  onChoose: (member: StaffResponse) => void;
  onPage: (page: number) => void;
}

function StaffPicker({ query, selected, page, onChoose, onPage, backOffice }: StaffPickerProps) {
  if (query.isPending) return <p className="mt-8 text-base text-fg-3">Loading staff&hellip;</p>;
  if (query.isError) {
    return (
      <div role="alert" className="mt-8 flex max-w-md flex-col items-start gap-3">
        <p className="text-base text-danger">{unreachableMessage(window.location.host)}</p>
        <Button onClick={() => void query.refetch()}>Try again</Button>
      </div>
    );
  }
  if (query.data.length === 0) {
    // On the back office's, someone works here but no role opens any of it (EB-2).
    const line = backOffice
      ? "Nobody here can open the back office: no role holds a permission any of it needs."
      : "Nobody can sign in here yet. Add staff in the back office.";
    return <EmptyState icon={<InboxIcon />} line={line} className="mt-8 items-start px-0 text-left" />;
  }
  return <ProfileTiles people={query.data} selectedId={selected?.id ?? null} page={page} onChoose={onChoose} onPage={onPage} />;
}
