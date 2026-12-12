import { useMutation, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import { unwrap } from "@/api/errors";
import type { components } from "@/api/schema.gen";

export type InstallmentPreviewRequest = components["schemas"]["InstallmentPreviewRequest"];
export type InstallmentPreview = components["schemas"]["InstallmentPreview"];
export type InstallmentCreate = components["schemas"]["InstallmentCreate"];
export type InstallmentPlan = components["schemas"]["InstallmentPlan"];

/** Prévia não grava nada: não invalida cache. */
export function usePreviewInstallments() {
  return useMutation({
    mutationFn: async (body: InstallmentPreviewRequest) =>
      unwrap(await apiClient.POST("/api/v1/installments/preview", { body })),
  });
}

function invalidarTudo(queryClient: ReturnType<typeof useQueryClient>) {
  return Promise.all([
    queryClient.invalidateQueries({ queryKey: ["transactions"] }),
    queryClient.invalidateQueries({ queryKey: ["invoices"] }),
    queryClient.invalidateQueries({ queryKey: ["cards"] }),
  ]);
}

export function useCreateInstallments() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: InstallmentCreate) =>
      unwrap(await apiClient.POST("/api/v1/installments", { body })),
    onSuccess: () => invalidarTudo(queryClient),
  });
}

export function useCancelInstallments() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) =>
      unwrap(await apiClient.DELETE("/api/v1/installments/{id}", { params: { path: { id } } })),
    onSuccess: () => invalidarTudo(queryClient),
  });
}
