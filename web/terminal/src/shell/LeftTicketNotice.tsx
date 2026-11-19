// Names the ticket another person left in front, as the till opens for
// whoever signed in (ET-11, ADR-573), with Open it to bring it to the front.
// The till itself starts on this person's own ticket, or a blank one
// (ticketOnSignIn): taps never land on another person's order unasked.

import { useEffect, useRef } from "react";
import { useLocation } from "wouter";
import type { OrderResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { useToast } from "../../../shared/ui";
import { leftWords } from "./left-ticket";
import { route } from "./routes";
import { useTerminal } from "./terminal-context";

export function LeftTicketNotice(): null {
  const { ticket, names } = useTerminal();
  const store = useAuthStore();
  const toast = useToast();
  const [, navigate] = useLocation();
  const left = ticket.left;
  // The floor's names as they are when the order arrives, not as the till opened.
  const tableNames = useRef(names);
  useEffect(() => {
    tableNames.current = names;
  });

  useEffect(() => {
    if (!left) return;
    // Set when this till closes (a lock): the toast can outlive it, and its
    // button must not act through a ticket book nobody has in front.
    let gone = false;
    store.api.get<OrderResponse>(`/api/v1/orders/${encodeURIComponent(left.orderId)}`).then(
      (order) => {
        if (gone) return;
        const table = order.table_id ? (tableNames.current.get(order.table_id) ?? null) : null;
        const words = leftWords(left, order, table);
        if (!words) return;
        toast(words, {
          button: {
            label: "Open it",
            run: () => {
              if (gone) return;
              ticket.switchTo(left.orderId);
              navigate(route.order);
            },
          },
        });
      },
      // Gone from the server, or the server not reached: nothing to name.
      // The order, if it is open, is in Open orders all the same.
      () => undefined,
    );
    return () => {
      gone = true;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps -- once, as the till opens for this person
  }, [left]);

  return null;
}
