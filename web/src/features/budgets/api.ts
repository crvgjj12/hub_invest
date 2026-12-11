import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import { shouldRetry, unwrap } from "@/api/errors";
import type { components } from "@/api/schema.gen";

export type BudgetMonth = components["schemas"]["BudgetMonth"];
export type BudgetItem = components["schemas"]["BudgetItem"];
export type BudgetInput = components["schemas"]["BudgetInput"];
export type BudgetAck = components["schemas"]["BudgetAck"];
export type BudgetYear = components["schemas"]["BudgetYear"];
export type BudgetYearLine = components["schemas"]["BudgetYearLine"];
export type BudgetFill = components["schemas"]["BudgetFill"];
export type BudgetModel503020 = components["schemas"]["BudgetModel503020"];
export type SeasonalExpense = components["schemas"]["SeasonalExpense"];
export type SeasonalExpenseCreate = components["schemas"]["SeasonalExpenseCreate"];
export type SeasonalExpenseUpdate = components["schemas"]["SeasonalExpenseUpdate"];

export function useBudgetYear(ano: number) {
  return useQuery({
    queryKey: ["budgets", "year", ano],
    queryFn: async () =>
      unwrap(
        await apiClient.GET("/api/v1/budgets/year", {
          params: { query: { ano } },
        }),
      ),
    retry: shouldRetry,
  });
}

/* Grava o mesmo valor nos 12 meses; sobrescreve o que existir. */
export function useFillBudgetYear() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: BudgetFill) =>
      unwrap(await apiClient.POST("/api/v1/budgets/fill", { body })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["budgets"] }),
  });
}

export function useBudgetModel503020(competencia: string) {
  return useQuery({
    queryKey: ["budgets", "model-50-30-20", competencia],
    queryFn: async () =>
      unwrap(
        await apiClient.GET("/api/v1/budgets/{competencia}/model-50-30-20", {
          params: { path: { competencia } },
        }),
      ),
    retry: shouldRetry,
  });
}

export function useSeasonalExpenses() {
  return useQuery({
    queryKey: ["seasonal-expenses"],
    queryFn: async () =>
      unwrap(await apiClient.GET("/api/v1/seasonal-expenses", { params: { query: {} } })),
    retry: shouldRetry,
  });
}

export function useCreateSeasonalExpense() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: SeasonalExpenseCreate) =>
      unwrap(await apiClient.POST("/api/v1/seasonal-expenses", { body })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["seasonal-expenses"] }),
  });
}

export function useUpdateSeasonalExpense() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, body }: { id: string; body: SeasonalExpenseUpdate }) =>
      unwrap(
        await apiClient.PATCH("/api/v1/seasonal-expenses/{id}", {
          params: { path: { id } },
          body,
        }),
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["seasonal-expenses"] }),
  });
}

export function useDeleteSeasonalExpense() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) =>
      unwrap(
        await apiClient.DELETE("/api/v1/seasonal-expenses/{id}", {
          params: { path: { id } },
        }),
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["seasonal-expenses"] }),
  });
}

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
