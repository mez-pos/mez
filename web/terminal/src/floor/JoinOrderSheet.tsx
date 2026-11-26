// "Join T7's order to T4's bill?" (terminal-floor.md, "Joining a table with
// guests"; ADR-644, 14): asked once, before anything is sent, since two
// parties made one bill are never made two again. It reads the order that
// would go, so the cashier agrees to what is on it and not to a table's name.

import { useRef, useState } from "react";
import { Button, Sheet } from "../../../shared/ui";
import { newKey } from "../register/ticket-key";
import { useTerminal } from "../shell/terminal-context";
import { joinQuestion, joinRefusal, joinUnread, type JoinAsk } from "./join-logic";
import { useTableOrder } from "./use-table-order";

export interface JoinOrderSheetProps {
  ask: JoinAsk;
  /** Sends the join under the question's own key, so asking again is the same join. Rejects with the server's refusal. */
  onJoin: (idempotencyKey: string) => Promise<void>;
  /** One of the two orders is not as the floor showed it: read the floor again. */
  onStale: () => void;
  /** The join is done. Without it the sheet closes, which is all the floor needs. */
  onJoined?: () => void;
  onClose: () => void;
}

const stay = () => {};

export function JoinOrderSheet({ ask, onJoin, onStale, onJoined, onClose }: JoinOrderSheetProps) {
  const bill = useTableOrder(ask.bill.orders[0] ?? "");
  const goes = useTableOrder(ask.goes.orders[0] ?? "");
  const [busy, setBusy] = useState(false);
  const [refused, setRefused] = useState<string | null>(null);
  // The question is of orders that are no longer there: it is answered, and cannot be agreed to.
  const [gone, setGone] = useState(false);
  // One key for the question's whole life: an answer lost on the way, asked for again, is the same join and not a second one refused.
  const key = useRef(newKey());
  const sending = useRef(false);
  const { names } = useTerminal();
  const question = joinQuestion(ask, bill.order, goes.order, names);
  const unread = goes.order === undefined && goes.error != null;

  const join = async () => {
    if (sending.current) return;
    sending.current = true;
    setBusy(true);
    setRefused(null);
    try {
      await onJoin(key.current);
      (onJoined ?? onClose)();
    } catch (err) {
      const refusal = joinRefusal(err, ask.goes.name, ask.bill.name);
      setRefused(refusal.text);
      if (refusal.stale) {
        setGone(true);
        onStale();
      }
      sending.current = false;
      setBusy(false);
    }
  };

  const footer = (
    <div className="flex flex-col gap-2">
      <p className="min-h-6 text-sm text-danger" role="alert">
        {refused}
      </p>
      {unread ? (
        <Button variant="secondary" size="charge" className="w-full" onClick={goes.refetch}>
          Try again
        </Button>
      ) : (
        <Button variant="primary" size="charge" className="w-full" disabled={busy || gone || question.goes === null} onClick={() => void join()}>
          {busy ? "Joining" : question.confirm}
        </Button>
      )}
    </div>
  );

  return (
    // While the join is on its way the sheet stays: closed then, a refusal would be said to nobody.
    <Sheet open onClose={busy ? stay : onClose} title={question.title} footer={footer} holdsForm={busy}>
      <p className="text-base">{unread ? joinUnread(ask.goes.name) : (question.goes ?? `Reading ${ask.goes.name}'s order`)}</p>
      {!unread && <p className="mt-2 text-base">{question.ends}</p>}
      {question.printed && <p className="mt-2 text-base font-semibold text-highlight-text">{question.printed}</p>}
      <p className="mt-4 text-base text-fg-2">{question.undone}</p>
    </Sheet>
  );
}
