// Served and its Undo (ADR-452), for the expo's board and for a station's own
// pass where no expo serves (EK-1, ADR-580). Served answers with the order, not
// a board, so the board is read again after it, and after a refusal (another
// screen moved the ticket). A Served whose answer was lost goes out again under
// its key, so a tap through a wifi blip is one Served; but only while its
// tickets are still on the pass: once the board shows them gone it went
// through, and a later Served of the same tickets, after an Undo, is a new one.

import { useQueryClient, type QueryKey } from "@tanstack/react-query";
import { useEffect, useRef } from "react";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { newKey } from "../register/ticket-key";
import { tenderFailure } from "../tender/tender-logic";

export interface ServeApi {
  /** Takes these tickets of the order from the pass to the table, and reads the board again. */
  serve: (orderId: string, seqs: readonly number[]) => Promise<void>;
  /** Puts them back on the pass: a Served undone. */
  unserve: (orderId: string, seqs: readonly number[]) => Promise<void>;
}

/**
 * How long a Served waits for the board to be read after it. The answer is in by then, and the taps kept behind it
 * (ADR-763) must not wait out a read that is tried again and again on a network just lost.
 */
const REREAD_MS = 5000;

/** Whether the board, as read, still has every one of these tickets of the order on the pass. */
export type StillUp<B> = (board: B | undefined, orderId: string, seqs: readonly number[]) => boolean;

export function useServe<B>(key: QueryKey, board: B | undefined, stillUp: StillUp<B>): ServeApi {
  const store = useAuthStore();
  const queryClient = useQueryClient();
  const lostKeys = useRef(new Map<string, { orderId: string; seqs: readonly number[]; key: string }>());
  useEffect(() => {
    for (const [slot, lost] of lostKeys.current) if (!stillUp(board, lost.orderId, lost.seqs)) lostKeys.current.delete(slot);
  }, [board, stillUp]);

  const post = (verb: "served" | "unserved", orderId: string, seqs: readonly number[]) => {
    const slot = `${orderId}|${seqs.join(",")}`;
    // An Undo keeps no key: it is offered once, and a key kept would only be sent by a later, other Undo.
    const sent = (verb === "served" ? lostKeys.current.get(slot)?.key : undefined) ?? newKey();
    const reread = () => queryClient.invalidateQueries({ queryKey: key });
    return store.api
      .post(`/api/v1/kitchen/orders/${encodeURIComponent(orderId)}/${verb}`, { ticket_seqs: seqs }, { idempotencyKey: sent })
      .then(() => {
        if (verb === "served") lostKeys.current.delete(slot);
        // The answer is the order, not the board: read the board again, so the ticket moves now.
        return Promise.race([reread(), new Promise<void>((resolve) => setTimeout(resolve, REREAD_MS))]);
      })
      .catch((err: unknown) => {
        if (verb === "served" && tenderFailure(err) === "uncertain") lostKeys.current.set(slot, { orderId, seqs, key: sent });
        else if (verb === "served") lostKeys.current.delete(slot);
        // Refused, the board was out of date (another screen moved it): read it again now. A key kept is
        // looked at once that read is in: a board already read without the tickets, while the answer was
        // lost, reads the same again and wakes no effect, and the key would wait for the tickets to come
        // back and replay this Served's answer on a new one.
        void reread().then(() => {
          if (!stillUp(queryClient.getQueryData<B>(key), orderId, seqs)) lostKeys.current.delete(slot);
        });
        throw err;
      });
  };

  return {
    serve: (orderId, seqs) => post("served", orderId, seqs),
    unserve: (orderId, seqs) => post("unserved", orderId, seqs),
  };
}
