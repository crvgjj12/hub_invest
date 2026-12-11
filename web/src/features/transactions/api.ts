import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import { ApiError, PAGE_SIZE, friendlyError, isCursorInvalido, shouldRetry, unwrap } from "@/api/errors";
import type { components } from "@/api/schema.gen";

export type Transaction = components["schemas"]["Transaction"];
export type TransactionKind = components["schemas"]["TransactionKind"];
export type TransactionStatus = components["schemas"]["TransactionStatus"];

export interface TransactionFilters {
  competencia?: string;
  kind?: TransactionKind | "";
  status?: TransactionStatus | "";
}

export function useTransactionsQuery(filters: TransactionFilters) {
  const competencia = filters.competencia?.trim() || undefined;
  const kind = filters.kind || undefined;
  const status = filters.status || undefined;

  return useInfiniteQuery({
    queryKey: ["transactions", "list", { competencia, kind, status }],
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) =>
      unwrap(
        await apiClient.GET("/api/v1/transactions", {
          params: {
            query: {
              ...(pageParam ? { cursor: pageParam } : {}),
              limit: PAGE_SIZE,
              ...(competencia ? { competencia } : {}),
              ...(kind ? { kind } : {}),
              ...(status ? { status } : {}),
            },
          },
        }),
      ),
    getNextPageParam: (last) => last.page?.nextCursor ?? undefined,
    retry: shouldRetry,
  });
}

export { friendlyError, isCursorInvalido };

export type DuplicateCheckInput = components["schemas"]["TransactionDuplicateCheck"];
export type DuplicateCandidate = components["schemas"]["Transaction"];

// checarDuplicadas só avisa: a API responde 200 mesmo com candidatas. Quem
// decide falhar aberto (lista vazia) é o hook.
export async function checarDuplicadas(entrada: DuplicateCheckInput): Promise<DuplicateCandidate[]> {
  const dados = unwrap(
    await apiClient.POST("/api/v1/transactions/duplicate-check", { body: entrada }),
  );
  return dados.candidates ?? [];
}

export type TransactionCreate = components["schemas"]["TransactionCreate"];
export type TransactionSplit = components["schemas"]["TransactionSplit"];
export type Necessity = components["schemas"]["Necessity"];
export type CostCenter = components["schemas"]["CostCenter"];

export function useCreateTransaction() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: TransactionCreate) =>
      unwrap(await apiClient.POST("/api/v1/transactions", { body })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["transactions"] }),
  });
}

export function useCostCenters() {
  return useQuery({
    queryKey: ["cost-centers", "list"],
    queryFn: async () => unwrap(await apiClient.GET("/api/v1/cost-centers")),
    retry: shouldRetry,
  });
}

export function useCreateCostCenter() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (name: string) =>
      unwrap(await apiClient.POST("/api/v1/cost-centers", { body: { name } })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["cost-centers"] }),
  });
}

export type TransactionBatchInput = components["schemas"]["TransactionBatch"];
export type Attachment = components["schemas"]["Attachment"];

/** Lote atômico (R6): 204 aplicou tudo; 404/422 não mudou nada. */
export function useBatchTransactions() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: TransactionBatchInput) => {
      const result = await apiClient.POST("/api/v1/transactions/batch", { body });
      if (result.error !== undefined || !result.response.ok) {
        throw new ApiError(result.response.status, result.error as never);
      }
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["transactions"] }),
  });
}

export function useAttachments(transactionId: string) {
  return useQuery({
    queryKey: ["transactions", "attachments", transactionId],
    queryFn: async () =>
      unwrap(
        await apiClient.GET("/api/v1/transactions/{id}/attachments", {
          params: { path: { id: transactionId } },
        }),
      ),
    retry: shouldRetry,
  });
}

export function useUploadAttachment(transactionId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (file: File) => {
      const form = new FormData();
      form.append("file", file);
      return unwrap(
        await apiClient.POST("/api/v1/transactions/{id}/attachments", {
          params: { path: { id: transactionId } },
          body: { file: "" },
          bodySerializer: () => form,
        }),
      );
    },
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: ["transactions", "attachments", transactionId] }),
  });
}

export function useDeleteAttachment(transactionId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (attId: string) => {
      const result = await apiClient.DELETE("/api/v1/transactions/{id}/attachments/{attId}", {
        params: { path: { id: transactionId, attId } },
      });
      if (result.error !== undefined || !result.response.ok) {
        throw new ApiError(result.response.status, result.error as never);
      }
    },
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: ["transactions", "attachments", transactionId] }),
  });
}

/** Baixa o anexo como arquivo (nunca abre pré-visualização no navegador). */
export async function downloadAttachment(transactionId: string, att: Attachment): Promise<void> {
  const result = await apiClient.GET("/api/v1/transactions/{id}/attachments/{attId}", {
    params: { path: { id: transactionId, attId: att.id } },
    parseAs: "blob",
  });
  const blob = unwrap(result) as unknown as Blob;
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = att.filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}
