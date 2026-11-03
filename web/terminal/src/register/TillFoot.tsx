// The foot of the till's categories (T04): when the shift opened, the venue
// and which mez this is. The status bar carried the venue and the version
// until Phase 19 Task 3; the header carries its connection and clock now.

import { useServerVersion, useVenue } from "../../../shared/use-venue";
import { venueTime } from "../../../shared/venue-clock";
import { versionText } from "../../../shared/venue-text";
import { useTerminal } from "../shell/terminal-context";

export function TillFoot() {
  const { shift } = useTerminal();
  const venue = useVenue();
  const version = useServerVersion();
  const opened = shift.shift?.opened_at;

  return (
    <>
      {/* The time never breaks: in a 184px sidebar the line wraps before it, not inside it. */}
      {opened && (
        <p className="tabular-nums">
          Shift open since <span className="whitespace-nowrap">{venueTime(opened, venue?.timezone ?? null)}</span>
        </p>
      )}
      {venue?.name && <p className="truncate">{venue.name}</p>}
      <p className="truncate">{versionText(version)}</p>
    </>
  );
}
