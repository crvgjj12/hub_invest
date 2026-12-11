import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import { PAGE_SIZE, shouldRetry, unwrap } from "@/api/errors";
import type { components } from "@/api/schema.gen";

export type Recurrence = components["schemas"]["Recurrence"];
export type ChargesInput = components["schemas"]["ChargesInput"];

/** GET /recurrences */
export function useRecurrences() {
  return useInfiniteQuery({
    queryKey: ["recurrences", "list"],
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) =>
      unwrap(
        await apiClient.GET("/api/v1/recurrences", {
          params: { query: { ...(pageParam ? { cursor: pageParam } : {}), limit: PAGE_SIZE } },
        }),
      ),
    getNextPageParam: (last) => last.page?.nextCursor ?? undefined,
    retry: shouldRetry,
  });
}

/** PUT /recurrences/{id}/charges: as proximas contas geradas herdam os encargos. */
export function useSetRecurrenceCharges() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, body }: { id: string; body: ChargesInput }) =>
      unwrap(
        await apiClient.PUT("/api/v1/recurrences/{id}/charges", { params: { path: { id } }, body }),
      ),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["bills"] });
      void queryClient.invalidateQueries({ queryKey: ["recurrences"] });
    },
  });
}
