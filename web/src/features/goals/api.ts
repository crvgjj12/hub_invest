import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import { shouldRetry, unwrap } from "@/api/errors";
import type { components } from "@/api/schema.gen";

export type GoalSummary = components["schemas"]["GoalSummary"];
export type GoalList = components["schemas"]["GoalList"];
export type GoalKind = components["schemas"]["GoalKind"];
export type GoalCreate = components["schemas"]["GoalCreate"];
export type GoalContributionInput = components["schemas"]["GoalContributionInput"];
export type EmergencyFundView = components["schemas"]["EmergencyFundView"];
export type GoalSuggestions = components["schemas"]["GoalSuggestions"];
export type GoalAllocation = components["schemas"]["GoalAllocation"];

export function useGoals() {
  return useQuery({
    queryKey: ["goals", "list"],
    queryFn: async () => unwrap(await apiClient.GET("/api/v1/goals")),
    retry: shouldRetry,
  });
}

export function useEmergencyFund() {
  return useQuery({
    queryKey: ["goals", "emergency-fund"],
    queryFn: async () => unwrap(await apiClient.GET("/api/v1/goals/emergency-fund")),
    retry: shouldRetry,
  });
}

export function useGoalSuggestions(competencia: string) {
  return useQuery({
    queryKey: ["goals", "suggestions", competencia],
    queryFn: async () =>
      unwrap(
        await apiClient.GET("/api/v1/goals/suggestions", {
          params: { query: { competencia } },
        }),
      ),
    retry: shouldRetry,
  });
}

export function useUpdateEmergencyFund() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (emergencyMonths: number) =>
      unwrap(await apiClient.PUT("/api/v1/goals/emergency-fund", { body: { emergencyMonths } })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["goals"] }),
  });
}

export function useCreateGoal() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: GoalCreate) =>
      unwrap(await apiClient.POST("/api/v1/goals", { body })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["goals"] }),
  });
}

export function useCreateContribution() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, body }: { id: string; body: GoalContributionInput }) =>
      unwrap(
        await apiClient.POST("/api/v1/goals/{id}/contributions", {
          params: { path: { id } },
          body,
        }),
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["goals"] }),
  });
}
