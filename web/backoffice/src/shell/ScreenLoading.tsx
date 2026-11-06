// What stands in a screen's place while its code is fetched (Phase 19 Task
// 18c4c, ADR-486): nothing for a moment, then one quiet line. From the
// venue's own computer a screen arrives in a few milliseconds and the line
// would only flash; from away, or on a slow line, it says the screen is on
// its way. The shell's header and way out stay standing around it.

import { useEffect, useState } from "react";

/** How long a fetch may take before the line is shown. */
const loadingAfterMs = 300;

export function ScreenLoading() {
  const [shown, setShown] = useState(false);
  useEffect(() => {
    const id = setTimeout(() => setShown(true), loadingAfterMs);
    return () => clearTimeout(id);
  }, []);
  return shown ? (
    <p role="status" className="text-base text-fg-muted">
      Loading the screen
    </p>
  ) : null;
}
