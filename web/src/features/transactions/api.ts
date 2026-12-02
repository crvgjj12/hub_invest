import { useInfiniteQuery } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import { PAGE_SIZE, friendlyError, isCursorInvalido, shouldRetry, unwrap } from "@/api/errors";
import type { components } from "@/api/schema.gen";

export type Transaction = components["schemas"]["Transaction"];
export type TransactionKind = components["schemas"]["TransactionKind"];
export type TransactionStatus = components["schemas"]["TransactionStatus"];

export interface TransactionFilters {
  competencia?: string;
  kind?: TransactionKind | "";
  status?: TransactionStatus | "";
}

export function useTransactionsQuery(filters: TransactionFilters) {
  const competencia = filters.competencia?.trim() || undefined;
  const kind = filters.kind || undefined;
  const status = filters.status || undefined;

  return useInfiniteQuery({
    queryKey: ["transactions", "list", { competencia, kind, status }],
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) =>
      unwrap(
        await apiClient.GET("/api/v1/transactions", {
          params: {
            query: {
              ...(pageParam ? { cursor: pageParam } : {}),
              limit: PAGE_SIZE,
              ...(competencia ? { competencia } : {}),
              ...(kind ? { kind } : {}),
              ...(status ? { status } : {}),
            },
          },
        }),
      ),
    getNextPageParam: (last) => last.page?.nextCursor ?? undefined,
    retry: shouldRetry,
  });
}

export { friendlyError, isCursorInvalido };
