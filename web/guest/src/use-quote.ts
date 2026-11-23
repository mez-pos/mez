// The venue's price for what is in the cart (EG-3, ADR-599): asked once the
// cart has been still for a moment, and only where the bill adds tax to the
// menu's prices. Where the prices hold it, or the venue charges none, the
// dishes are what is owed and nothing is asked.

import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useLayoutEffect, useRef, useState } from "react";
import type { GuestOrderRequest, Money } from "../../shared/api-types";
import { toPricing } from "./order-logic";
import { QUOTE_SETTLE_MS, quoteId, quoteStateOf, rereadsFor, type QuoteState } from "./quote-logic";
import type { CartApi } from "./use-cart";
import { menuKey, quoteCart, tableKey } from "./use-guest";

export function useCartQuote(code: string, cart: Pick<CartApi, "lines"> & { readonly total: Money }, asked: boolean): QuoteState {
  // Ids and counts only: typing a note asks nothing again.
  const request = toPricing(cart.lines);
  const id = quoteId(request, cart.total);
  const settled = useSettled<Asked>({ request, dishes: cart.total }, id, QUOTE_SETTLE_MS);
  const query = useQuery({
    queryKey: ["guest", "quote", code, settled.id],
    queryFn: ({ signal }) => quoteCart(code, settled.value.request, signal),
    enabled: asked && settled.value.request.lines.length > 0,
    // The table's bill moves under a cart (a round, a discount at the till): a price is never shown from a
    // cache, and a cart that comes back to what it was is asked again.
    staleTime: 0,
    gcTime: 0,
    refetchOnWindowFocus: true,
  });

  // Held against what the answer was asked for, not a cart that has changed since.
  const rereads = rereadsFor(query.data, settled.value.dishes, query.error);
  const queryClient = useQueryClient();
  useEffect(() => {
    if (rereads.menu) void queryClient.invalidateQueries({ queryKey: menuKey(code) });
  }, [rereads.menu, queryClient, code]);
  useEffect(() => {
    if (rereads.table) void queryClient.invalidateQueries({ queryKey: tableKey(code) });
  }, [rereads.table, queryClient, code]);

  return quoteStateOf({ settled: settled.id === id, data: query.data, failed: query.isError });
}

/** What a cart is priced by, and what the phone's menu says it comes to. */
interface Asked {
  readonly request: GuestOrderRequest;
  readonly dishes: Money;
}

/**
 * A value as it was once it had been still for `ms`, by its id: at once the
 * first time, then each time it stops changing. The value is the one of the
 * moment it settled.
 */
function useSettled<T>(value: T, id: string, ms: number): { readonly id: string; readonly value: T } {
  const [settled, setSettled] = useState({ id, value });
  const latest = useRef(value);
  useLayoutEffect(() => {
    latest.current = value;
  });
  useEffect(() => {
    if (id === settled.id) return;
    const t = setTimeout(() => setSettled({ id, value: latest.current }), ms);
    return () => clearTimeout(t);
  }, [id, settled.id, ms]);
  return settled;
}
