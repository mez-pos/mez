// The venue's stock as the Stock screen reads and writes it
// (backoffice-stock.md). Every write reads the list again: on hand is the
// server's sum of the ledger, never worked out here.

import { useInfiniteQuery, useQuery, useQueryClient } from "@tanstack/react-query";
import type {
  MovementsResponse,
  RecipeBook,
  RecipeRequest,
  RecipesImport,
  StockEditResponse,
  StockItemInput,
  StockItemsImport,
  StockItemsResponse,
  StockMovementInput,
  StockRecorded,
} from "../../../shared/api-types";
import { useAuthStore } from "../../../shared/auth/use-auth";
import { menuQueryKey } from "../../../shared/menu";

export const stockKey = ["stock"] as const;
export const recipesKey = ["stock-recipes"] as const;
/** The start of every wastage report's key, whichever days it covers. */
export const wastageKey = ["wastage"] as const;
const historyKey = (id: number) => ["stock-history", id] as const;

export interface StockApi {
  items: ReturnType<typeof useQuery<StockItemsResponse>>;
  recipes: ReturnType<typeof useQuery<RecipeBook>>;
  createItem: (input: StockItemInput) => Promise<number>;
  updateItem: (id: number, input: StockItemInput) => Promise<void>;
  setActive: (id: number, active: boolean) => Promise<void>;
  record: (id: number, input: StockMovementInput) => Promise<StockRecorded>;
  setItemRecipe: (itemId: number, req: RecipeRequest) => Promise<void>;
  setModifierRecipe: (modifierId: number, req: RecipeRequest) => Promise<void>;
  /** What a CSV file of ingredients would add. Writes nothing. */
  previewItems: (file: Blob) => Promise<StockItemsImport>;
  /** Adds them, with nothing in stock. `imported` is false when the file had nothing new. */
  importItems: (file: Blob) => Promise<StockItemsImport>;
  /** The recipes a CSV file would give. Writes nothing. */
  previewRecipes: (file: Blob) => Promise<RecipesImport>;
  /** Gives them. `imported` is false when the file gave none. */
  importRecipes: (file: Blob) => Promise<RecipesImport>;
}

export function useStock(): StockApi {
  const store = useAuthStore();
  const queryClient = useQueryClient();
  const items = useQuery({
    queryKey: stockKey,
    queryFn: ({ signal }) => store.api.get<StockItemsResponse>("/api/v1/stock", { signal }),
  });
  const recipes = useQuery({
    queryKey: recipesKey,
    queryFn: ({ signal }) => store.api.get<RecipeBook>("/api/v1/stock/recipes", { signal }),
  });

  // Reads again whether the write landed or not: a refusal can mean the
  // screen's copy is behind. The menu too: a movement, an edit or a recipe
  // can sell a dish out or bring it back (ADR-618), and the table says
  // which (ADR-620). The stream says so as well, often first: its read,
  // begun after the write, is joined rather than cancelled, and the
  // server's ETag makes an unchanged one a 304.
  const after = async <T>(p: Promise<T>, also: readonly unknown[][] = []): Promise<T> => {
    try {
      return await p;
    } finally {
      await Promise.all([
        ...[stockKey, ...also].map((queryKey) => queryClient.invalidateQueries({ queryKey })),
        queryClient.invalidateQueries({ queryKey: menuQueryKey }, { cancelRefetch: false }),
      ]);
    }
  };

  return {
    items,
    recipes,
    createItem: (input) => after(store.api.post<StockEditResponse>("/api/v1/stock/items", input)).then((r) => r.id),
    updateItem: (id, input) => after(store.api.put<StockEditResponse>(`/api/v1/stock/items/${id}`, input)).then(() => undefined),
    setActive: (id, active) => after(store.api.post<StockEditResponse>(`/api/v1/stock/items/${id}/${active ? "restore" : "retire"}`)).then(() => undefined),
    // A write-off is on the wastage card beside the table, so that reads again too.
    record: (id, input) => after(store.api.post<StockRecorded>(`/api/v1/stock/items/${id}/movements`, input), [[...historyKey(id)], [...wastageKey]]),
    setItemRecipe: (itemId, req) =>
      after(store.api.put<StockEditResponse>(`/api/v1/stock/recipes/items/${itemId}`, req), [[...recipesKey]]).then(() => undefined),
    setModifierRecipe: (modifierId, req) =>
      after(store.api.put<StockEditResponse>(`/api/v1/stock/recipes/modifiers/${modifierId}`, req), [[...recipesKey]]).then(() => undefined),
    previewItems: (file) => store.api.post<StockItemsImport>("/api/v1/stock/import/preview", file, { timeoutMs: 30_000 }),
    importItems: (file) => after(store.api.post<StockItemsImport>("/api/v1/stock/import", file, { timeoutMs: 30_000 })),
    previewRecipes: (file) => store.api.post<RecipesImport>("/api/v1/stock/recipes/import/preview", file, { timeoutMs: 30_000 }),
    importRecipes: (file) => after(store.api.post<RecipesImport>("/api/v1/stock/recipes/import", file, { timeoutMs: 30_000 }), [[...recipesKey]]),
  };
}

/**
 * The stock list alone, for the dashboard's Needs attention and the
 * sidebar's count. Same key as the screen's, so they agree; read every
 * minute, since each sale takes from it.
 */
export function useStockItems(enabled: boolean) {
  const store = useAuthStore();
  return useQuery({
    queryKey: stockKey,
    queryFn: ({ signal }) => store.api.get<StockItemsResponse>("/api/v1/stock", { signal }),
    enabled,
    refetchInterval: 60_000,
  });
}

/** An item's history, a page at a time, newest first. */
export function useHistory(id: number) {
  const store = useAuthStore();
  return useInfiniteQuery({
    queryKey: historyKey(id),
    initialPageParam: 0,
    queryFn: ({ pageParam, signal }) =>
      store.api.get<MovementsResponse>(`/api/v1/stock/items/${id}/movements?limit=25${pageParam ? `&before=${pageParam}` : ""}`, { signal }),
    getNextPageParam: (last) => last.next_before,
  });
}
