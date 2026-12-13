import { useQuery } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import { shouldRetry, unwrap } from "@/api/errors";
import type { components } from "@/api/schema.gen";

export type HistoryMonth = components["schemas"]["HistoryMonth"];
export type MonthSummary = components["schemas"]["MonthSummary"];

export interface HistoryFilter {
  from: string;
  to: string;
  accountId?: string;
  cardId?: string;
}

export function useHistoryMonths(query: HistoryFilter) {
  return useQuery({
    queryKey: ["history", "months", query],
    queryFn: async () =>
      unwrap(await apiClient.GET("/api/v1/history/months", { params: { query } })),
    retry: shouldRetry,
  });
}

export function useMonthSummary(competencia: string | undefined) {
  return useQuery({
    queryKey: ["history", "summary", competencia],
    enabled: competencia !== undefined,
    queryFn: async () =>
      unwrap(
        await apiClient.GET("/api/v1/history/months/{competencia}/summary", {
          params: { path: { competencia: competencia ?? "" } },
        }),
      ),
    retry: shouldRetry,
  });
}
