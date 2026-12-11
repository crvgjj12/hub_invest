import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import { shouldRetry, unwrap } from "@/api/errors";
import type { components } from "@/api/schema.gen";

export type BudgetMonth = components["schemas"]["BudgetMonth"];
export type BudgetItem = components["schemas"]["BudgetItem"];
export type BudgetInput = components["schemas"]["BudgetInput"];
export type BudgetAck = components["schemas"]["BudgetAck"];

export function useBudgetMonth(competencia: string) {
  return useQuery({
    queryKey: ["budgets", competencia],
    queryFn: async () =>
      unwrap(
        await apiClient.GET("/api/v1/budgets", {
          params: { query: { competencia } },
        }),
      ),
    retry: shouldRetry,
  });
}

export function useSaveBudget(competencia: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ categoryId, body }: { categoryId: string; body: BudgetInput }) =>
      unwrap(
        await apiClient.PUT("/api/v1/budgets/{competencia}/{categoryId}", {
          params: { path: { competencia, categoryId } },
          body,
        }),
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["budgets"] }),
  });
}

export function useDeleteBudget(competencia: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (categoryId: string) =>
      unwrap(
        await apiClient.DELETE("/api/v1/budgets/{competencia}/{categoryId}", {
          params: { path: { competencia, categoryId } },
        }),
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["budgets"] }),
  });
}

/* O ack só registra o limiar já visto: o aviso não repete ao recarregar. */
export function useAckBudget(competencia: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ categoryId, body }: { categoryId: string; body: BudgetAck }) =>
      unwrap(
        await apiClient.POST("/api/v1/budgets/{competencia}/{categoryId}/ack", {
          params: { path: { competencia, categoryId } },
          body,
        }),
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["budgets"] }),
  });
}
