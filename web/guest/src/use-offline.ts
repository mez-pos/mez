// Whether the phone says it has no connection (EG-8, ADR-668): said at
// once, where asking the venue waits for an ask to fail. The browser's word
// is trusted only for offline: online, the venue may still not answer, and
// asking finds that out.

import { useEffect, useState } from "react";

export function useOffline(): boolean {
  const [offline, setOffline] = useState(() => typeof navigator !== "undefined" && navigator.onLine === false);
  useEffect(() => {
    const on = () => setOffline(false);
    const off = () => setOffline(true);
    window.addEventListener("online", on);
    window.addEventListener("offline", off);
    return () => {
      window.removeEventListener("online", on);
      window.removeEventListener("offline", off);
    };
  }, []);
  return offline;
}
