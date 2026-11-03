// The foot of the till's categories (T04): when the shift opened, the venue
// and which mez this is. The status bar carried the venue and the version
// until Phase 19 Task 3; the header carries its connection and clock now.
// Below `xl` the category list folds above the tiles (ADR-430), and the foot
// becomes one line after the last tile: there when looked for, never taking
// a row of dishes.

import { useServerVersion, useVenue } from "../../../shared/use-venue";
import { venueTime } from "../../../shared/venue-clock";
import { versionText } from "../../../shared/venue-text";
import { useTerminal } from "../shell/terminal-context";

export function TillFoot({ inline = false }: { inline?: boolean }) {
  const { shift } = useTerminal();
  const venue = useVenue();
  const version = useServerVersion();
  const opened = shift.shift?.opened_at;
  const since = opened ? venueTime(opened, venue?.timezone ?? null) : null;

  if (inline) {
    const parts = [since ? `Shift open since ${since}` : null, venue?.name ?? null, versionText(version)].filter(Boolean);
    return <p className="tabular-nums">{parts.join(" · ")}</p>;
  }
  return (
    <>
      {/* The time never breaks: in a 184px sidebar the line wraps before it, not inside it. */}
      {since && (
        <p className="tabular-nums">
          Shift open since <span className="whitespace-nowrap">{since}</span>
        </p>
      )}
      {venue?.name && <p className="truncate">{venue.name}</p>}
      <p className="truncate">{versionText(version)}</p>
    </>
  );
}
