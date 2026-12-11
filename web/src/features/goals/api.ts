import { useQuery } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import { shouldRetry, unwrap } from "@/api/errors";
import type { components } from "@/api/schema.gen";

export type GoalSummary = components["schemas"]["GoalSummary"];
export type GoalList = components["schemas"]["GoalList"];
export type GoalKind = components["schemas"]["GoalKind"];

export function useGoals() {
  return useQuery({
    queryKey: ["goals", "list"],
    queryFn: async () => unwrap(await apiClient.GET("/api/v1/goals")),
    retry: shouldRetry,
  });
}
