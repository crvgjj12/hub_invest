import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import { ApiError, friendlyError, shouldRetry, unwrap } from "@/api/errors";
import type { components } from "@/api/schema.gen";

export type CategoryRule = components["schemas"]["CategoryRule"];
export type CategoryRuleCreate = components["schemas"]["CategoryRuleCreate"];
export type CategoryRuleSuggestion = components["schemas"]["CategoryRuleSuggestion"];
export type CategoryRuleSuggestionDismiss = components["schemas"]["CategoryRuleSuggestionDismiss"];

const RULES_KEY = ["category-rules"] as const;

/** 501 (rota ainda sem implementação) não muda ao repetir: mostra o erro na hora. */
function retryRules(failureCount: number, error: Error): boolean {
  if (error instanceof ApiError && error.status === 501) return false;
  return shouldRetry(failureCount, error);
}

export function useCategoryRulesQuery() {
  return useQuery({
    queryKey: [...RULES_KEY, "list"],
    queryFn: async () => unwrap(await apiClient.GET("/api/v1/category-rules")),
    retry: retryRules,
  });
}

export function useCategoryRuleSuggestionsQuery() {
  return useQuery({
    queryKey: [...RULES_KEY, "suggestions"],
    queryFn: async () => unwrap(await apiClient.GET("/api/v1/category-rules/suggestions")),
    retry: retryRules,
  });
}

export function useCreateCategoryRule() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: CategoryRuleCreate) =>
      unwrap(await apiClient.POST("/api/v1/category-rules", { body })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: RULES_KEY }),
  });
}

export function useDeleteCategoryRule() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) =>
      unwrap(await apiClient.DELETE("/api/v1/category-rules/{id}", { params: { path: { id } } })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: RULES_KEY }),
  });
}

export function useDismissCategoryRuleSuggestion() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: CategoryRuleSuggestionDismiss) =>
      unwrap(await apiClient.POST("/api/v1/category-rules/suggestions/dismiss", { body })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: [...RULES_KEY, "suggestions"] }),
  });
}

/** 409 do contrato: o padrão normalizado já tem regra. */
export function ruleErrorMessage(error: unknown): string {
  if (error instanceof ApiError && error.status === 409) {
    return "Já existe uma regra com esse texto.";
  }
  return friendlyError(error);
}

export { friendlyError };
