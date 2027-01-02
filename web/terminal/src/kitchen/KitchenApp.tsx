// The kitchen display's app (docs/design/screens/kitchen-display.md). It
// pairs as a kitchen device and asks for no PIN (ADR-090): unpaired, it
// shows the pairing screen; paired, the station chosen on this device, or
// the choice. It runs from the terminal's bundle at /kitchen (ADR-091).

import type { StationKind, StationResponse } from "../../../shared/api-types";
import { ArrowLeftIcon, LockIcon } from "lucide-react";
import { useLayoutEffect } from "react";
import { browserStorage } from "../../../shared/auth/storage";
import { useAuth } from "../../../shared/auth/use-auth";
import { NoVenueScreen } from "../../../shared/screens/NoVenueScreen";
import { PairScreen } from "../../../shared/screens/PairScreen";
import { Splash } from "../../../shared/screens/Splash";
import { EmptyState, InboxIcon } from "../../../shared/ui";
import { useMenu } from "../../../shared/use-menu";
import { paintSurface } from "../shell/home-screen";
import { paintTill, readTillPrefs, type TextSize } from "../shell/till-prefs";
import { readPrefs, surfaceOf } from "./board-prefs";
import type { SignedIn } from "./BoardHead";
import { KitchenBoard } from "./KitchenBoard";
import { ExpoBoard } from "./ExpoBoard";
import { readStationKind, topicsFor, writeStationKind } from "./expo-logic";
import { Button } from "../../../shared/ui/Button";
import { cx } from "../../../shared/ui/cx";
import { focusButton } from "../../../shared/ui/focus";

interface KitchenAppProps {
  /** The station this device shows, or null until one is chosen. */
  station: string | null;
  /**
   * Keeps a station on the device, with its kind, so the display listens to
   * it alone, or to the venue for an expo (ADR-453); null clears it. The page
   * reloads, to listen.
   */
  onStation: (code: string | null, kind?: StationKind) => void;
}

export function KitchenApp({ station, onStation }: KitchenAppProps) {
  const status = useAuth();
  if (status.kind === "checking") return <Splash />;
  if (status.kind === "unpaired") return <PairScreen app="kitchen" />;
  if (status.kind === "no_venue") return <NoVenueScreen />;
  // The wall display's stream is chosen when the page loads: a station found to be an expo after it was
  // chosen loads again, to listen to the venue (ADR-453). A terminal's stream is the venue's already.
  return <StationBoard station={station} onStation={onStation} onListenAgain={() => window.location.reload()} />;
}

interface StationBoardProps extends KitchenAppProps {
  /** Who is signed in, on a terminal: the wall display has nobody. */
  signedIn?: SignedIn | undefined;
  /** The station's kind, now kept, changes what the display listens to: the wall display loads again. */
  onListenAgain?: () => void;
}

/** The board of the station chosen, or the choice of one. */
export function StationBoard({ station, onStation, signedIn, onListenAgain }: StationBoardProps) {
  const menu = useMenu();
  const stations = menu.data?.stations ?? [];
  const chosen = stations.find((s) => s.code === station);
  // The choice of station is on the board's surface, so Change station at
  // night on /pass does not flash paper (KDS-18); the board sets it while it
  // is up. The board is drawn at the kitchen's own sizes, which were measured
  // for its tickets: a till's text size waits while it is up, as the till's
  // night does. Leaving the kitchen gives the page back to the till's choices:
  // on a terminal the next screen is the sign-in, dark only where the till has
  // night on (Task 22a).
  useLayoutEffect(() => {
    if (!chosen) paintSurface(document, surfaceOf(readPrefs(browserStorage("local"))));
  }, [chosen]);
  useLayoutEffect(() => {
    document.documentElement.dataset.textSize = "regular" satisfies TextSize;
    return () => paintTill(document, readTillPrefs(browserStorage("local")));
  }, []);
  // A station chosen before its kind was kept: kept now, so the next load listens right (ADR-453).
  useLayoutEffect(() => {
    const durable = browserStorage("local");
    const kept = readStationKind(durable);
    if (!chosen || kept === chosen.kind) return;
    writeStationKind(durable, chosen.kind);
    // Storage that refused it would load again for ever: listen again only once it is kept.
    if (readStationKind(durable) !== chosen.kind) return;
    if (topicsFor(chosen.code, kept).join() !== topicsFor(chosen.code, chosen.kind).join()) onListenAgain?.();
  }, [chosen, onListenAgain]);
  if (chosen) {
    const leave = () => {
      rememberStation(chosen.code);
      onStation(null);
    };
    // An expo makes nothing and sees every station: its own board (ADR-453).
    if (chosen.kind === "expo") return <ExpoBoard station={chosen} onChangeStation={leave} signedIn={signedIn} />;
    return <KitchenBoard station={chosen} onChangeStation={leave} signedIn={signedIn} />;
  }
  const previous = stations.find((s) => s.code === lastStation());

  return (
    <main className="flex min-h-screen flex-col gap-8 bg-canvas px-8 py-10 text-fg">
      <h1 className="font-title tracking-title text-display">Which station is this?</h1>
      {previous && (
        <Button className="w-fit" onClick={() => onStation(previous.code, previous.kind)}>
          <ArrowLeftIcon aria-hidden="true" size={18} />
          Back to {previous.name}
        </Button>
      )}
      {menu.isPending && <p className="text-kitchen text-fg-muted">Loading the stations</p>}
      {menu.isError && !menu.data && (
        <EmptyState icon={<InboxIcon />} line="Can't reach the mez server." action={{ label: "Try again", onClick: () => void menu.refetch() }} />
      )}
      {menu.data && stations.length === 0 && (
        <p className="text-kitchen text-fg-muted">This venue has no stations yet. Add them in the back office, under Menu.</p>
      )}
      <div className="grid grid-cols-[repeat(auto-fill,minmax(16rem,1fr))] gap-4">
        {stations.map((s: StationResponse) => (
          <button
            key={s.code}
            type="button"
            onClick={() => onStation(s.code, s.kind)}
            className={cx(
              "min-h-24 rounded-card border-2 border-line-strong bg-raised px-6 text-left font-title tracking-title text-display shadow-card hover:bg-raised-high",
              focusButton,
            )}
          >
            {s.name}
          </button>
        ))}
      </div>
      {stations.length > 0 && (
        // Said where a display is set up, when a keyboard or a bump bar is plugged in: the board says
        // nothing of its keys until one is pressed (KDS-31, ADR-506; docs/hardware.md).
        <p className="max-w-3xl text-lg text-fg-2">
          On a station&apos;s board, a keyboard or a bump bar works the tickets: 1 to 9, and 0 for the tenth, pick one, Enter starts it or marks it ready (with
          none picked, the first on the screen), the arrows step from one to the next, Backspace undoes a Ready for five seconds and after that brings back the
          last one sent to the pass, and Escape lets go. On the expo&apos;s board the same keys pick an order, Enter serves it (with none picked, the first with
          food on the pass), and Backspace undoes the last Served for five seconds, unless the screen is touched.
        </p>
      )}
      {signedIn && (
        // A cook who is signed in and cannot choose (no stations, the server
        // not reached) must still be able to lock the screen.
        <div className="mt-auto flex justify-end">
          <Button onClick={signedIn.onLock}>
            <LockIcon aria-hidden="true" size={18} />
            Lock
          </Button>
        </div>
      )}
    </main>
  );
}

// The station a display left by "Change station", for the picker to offer a
// way back: the page reloads between the two, so it is kept for the tab.
const lastStationKey = "mez.kitchen.last_station";

function rememberStation(code: string): void {
  try {
    sessionStorage.setItem(lastStationKey, code);
  } catch {
    // refused storage: no way back is offered
  }
}

function lastStation(): string | null {
  try {
    return sessionStorage.getItem(lastStationKey);
  } catch {
    return null;
  }
}
