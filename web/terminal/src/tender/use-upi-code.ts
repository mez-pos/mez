// The venue's UPI code for the payment being waited on (Phase 20 Task 38b,
// ADR-656 and ADR-657), read from the server for exactly the sums on the
// screen.

import { useQuery } from "@tanstack/react-query";
import type { UpiCodeResponse } from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { asksUpiCode, upiCodePath, upiCodeView, type UpiCodeView } from "./upi-code-logic";

interface UpiCodeAsk {
  /** The order's id, "ord_...". */
  orderId: string;
  /** What this payment takes of the bill, in minor units. */
  amount: number;
  /** The tip on top of it. */
  tip: number;
  currency: string;
  /** A UPI payment is being waited on at a venue that shows a code. */
  offered: boolean;
  /** The payment as it stands needs a manager who has not been asked (ADR-261). */
  needsManager: boolean;
}

export function useUpiCode({ orderId, amount, tip, currency, offered, needsManager }: UpiCodeAsk): { view: UpiCodeView; again: () => void } {
  const store = useAuthStore();
  const code = useQuery({
    // Keyed by the sums: a balance that moves, a tip or another share is another code, asked afresh.
    queryKey: ["upi-code", orderId, amount, tip],
    queryFn: ({ signal }) => store.api.get<UpiCodeResponse>(upiCodePath(orderId, amount, tip), { signal }),
    enabled: asksUpiCode({ offered, needsManager, amount }),
    // Never an earlier sum's code while the next is on its way: another sum is another key, with nothing
    // of its own yet. The same sums collected again may show their last code while it is asked afresh;
    // what the server then says of it is what the view goes by (upiCodeView).
    staleTime: 0,
    gcTime: 0,
    retry: false,
  });
  return {
    view: upiCodeView({ offered, needsManager, amount, tip, currency, data: code.data, error: code.error }),
    again: () => void code.refetch(),
  };
}
