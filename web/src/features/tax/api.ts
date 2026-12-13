import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import { ApiError, shouldRetry, unwrap } from "@/api/errors";
import type { components } from "@/api/schema.gen";

export type TaxReport = components["schemas"]["TaxReport"];
export type TaxItem = components["schemas"]["TaxItem"];
export type TaxAttachment = components["schemas"]["TaxAttachment"];
export type TaxGroup = components["schemas"]["TaxGroup"];
export type TaxMarkChoice = components["schemas"]["TaxCategoryMarkUpdate"]["group"];

export const MIN_YEAR = 2000;
export const MAX_YEAR = 2100;

export const GROUP_LABELS = {
  health: "Saúde",
  education: "Educação",
  other: "Outros",
  none: "Não entra",
} as const;

export function isTaxYear(year: number): boolean {
  return Number.isInteger(year) && year >= MIN_YEAR && year <= MAX_YEAR;
}

export function isNotImplemented(error: unknown): boolean {
  return error instanceof ApiError && error.status === 501;
}

function retryNo501(failureCount: number, error: Error): boolean {
  if (error instanceof ApiError && error.status === 501) return false;
  return shouldRetry(failureCount, error);
}

export function useTaxReport(year: number) {
  return useQuery({
    queryKey: ["tax", "report", year],
    queryFn: async () =>
      unwrap(await apiClient.GET("/api/v1/tax/report", { params: { query: { year } } })),
    // O relatório muda por lançamentos e anexos de outras telas.
    refetchOnMount: "always",
    retry: retryNo501,
  });
}

export function useCategoryMarks() {
  return useQuery({
    queryKey: ["tax", "category-marks"],
    queryFn: async () => unwrap(await apiClient.GET("/api/v1/tax/category-marks")),
    retry: retryNo501,
  });
}

export function useSetCategoryMark(categoryId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (group: TaxMarkChoice) => {
      unwrap(
        await apiClient.PUT("/api/v1/tax/category-marks/{categoryId}", {
          params: { path: { categoryId } },
          body: { group },
        }),
      );
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["tax"] }),
  });
}

export function useTaxDocument(transactionId: string) {
  return useQuery({
    queryKey: ["tax", "document", transactionId],
    queryFn: async () =>
      unwrap(
        await apiClient.GET("/api/v1/tax/documents/{transactionId}", {
          params: { path: { transactionId } },
        }),
      ),
    retry: retryNo501,
  });
}

/** `year` marca o lançamento para aquele ano; `null` desmarca. */
export function useSetTaxDocument(transactionId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (year: number | null) => {
      const params = { path: { transactionId } };
      unwrap(
        year === null
          ? await apiClient.DELETE("/api/v1/tax/documents/{transactionId}", { params })
          : await apiClient.PUT("/api/v1/tax/documents/{transactionId}", {
              params,
              body: { year },
            }),
      );
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["tax"] }),
  });
}

export async function downloadTaxCsv(year: number): Promise<void> {
  const result = await apiClient.GET("/api/v1/tax/report/export", {
    params: { query: { year } },
    parseAs: "blob",
  });
  const blob = unwrap(result) as unknown as Blob;
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = `imposto-de-renda-${year}.csv`;
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}
