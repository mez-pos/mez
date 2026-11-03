// Printing the bill before payment (ADR-434), one request at a time: a double
// tap prints one bill, not two. Each tap after the answer is another copy,
// which is the point: a guest who loses the bill gets one more.
import { useRef, useState } from "react";
import { useToast } from "../../../shared/ui";
import type { Ticket } from "./use-ticket";

export interface PrintBill {
  /** A request is out: Print stays shut until it answers. */
  readonly printing: boolean;
  readonly print: () => void;
}

export function usePrintBill(ticket: Pick<Ticket, "printBill">, onError: (err: unknown) => void): PrintBill {
  const toast = useToast();
  // The ref closes the gap before the re-render that shuts the button.
  const inFlight = useRef(false);
  const [printing, setPrinting] = useState(false);
  const print = () => {
    if (inFlight.current) return;
    inFlight.current = true;
    setPrinting(true);
    ticket
      .printBill()
      .then(() => toast("The bill is on its way to the printer."))
      .catch(onError)
      .finally(() => {
        inFlight.current = false;
        setPrinting(false);
      });
  };
  return { printing, print };
}
