import { useMutation } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import { unwrap } from "@/api/errors";
import type { components } from "@/api/schema.gen";

export type UserDataExport = components["schemas"]["UserDataExport"];
export type ExportAttachment = components["schemas"]["ExportAttachment"];

/** Mutation (nunca useQuery): o export tem dado pessoal e não pode ficar em cache. */
export function useExportData() {
  return useMutation({
    mutationFn: async () =>
      unwrap(
        await apiClient.GET("/api/v1/privacy/export", {
          params: { header: { "Idempotency-Key": crypto.randomUUID() } },
        }),
      ),
    gcTime: 0,
  });
}

export const FRASE_DE_EXCLUSAO = "EXCLUIR TUDO";

/** Exclusão irreversível: sem retentativa automática e chave nova a cada tentativa. */
export function useDeleteAccount() {
  return useMutation({
    mutationFn: async () =>
      unwrap(
        await apiClient.DELETE("/api/v1/privacy/account", {
          params: { header: { "Idempotency-Key": crypto.randomUUID() } },
          body: { confirmation: FRASE_DE_EXCLUSAO },
        }),
      ),
    retry: false,
  });
}
