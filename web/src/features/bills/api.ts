import { useQuery } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import { shouldRetry, unwrap } from "@/api/errors";
import type { components } from "@/api/schema.gen";

export type BillMonth = components["schemas"]["BillMonth"];
export type BillItem = components["schemas"]["BillItem"];
export type BillStatus = BillItem["status"];

/** GET /bills?competencia=YYYY-MM */
export function useBills(competencia: string) {
  return useQuery({
    queryKey: ["bills", competencia],
    queryFn: async () =>
      unwrap(await apiClient.GET("/api/v1/bills", { params: { query: { competencia } } })),
    retry: shouldRetry,
  });
}
