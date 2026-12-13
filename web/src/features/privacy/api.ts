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
