// The way to try the server again, in the top bar while it is down: a full
// 48px target, because the person who wants it has a tray in the other hand.
// The connection word beside it says what is wrong; this is what to do about it. Nothing
// shows while the link is up. In a bar with no room its word is the last to
// give way (bar-fit.ts), and its name stays.

import { WifiOffIcon } from "lucide-react";
import { describeConnection } from "../../../shared/connection-status";
import { useRealtime } from "../../../shared/use-realtime";
import { Button } from "../../../shared/ui/Button";
import { folded } from "../../../shared/shell/bar-fit";

export function ConnectionRetry() {
  const { status, reconnectNow } = useRealtime();
  if (!describeConnection(status, 0).retryable) return null;
  return (
    <Button onClick={reconnectNow} aria-label="Retry now">
      <WifiOffIcon aria-hidden="true" size={17} />
      <span className={folded.retry}>Retry now</span>
    </Button>
  );
}
