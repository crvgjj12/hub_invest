import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import { ApiError, PAGE_SIZE, friendlyError, shouldRetry, unwrap } from "@/api/errors";
import type { components } from "@/api/schema.gen";

type S = components["schemas"];
export type ImportProfile = S["ImportProfile"];
export type ImportProfileCreate = S["ImportProfileCreate"];
export type ImportPreviewInput = S["ImportPreviewInput"];
export type ImportPreview = S["ImportPreview"];
export type ImportConfirmInput = S["ImportConfirmInput"];
export type ImportTargetKind = S["ImportTargetKind"];

export const MAX_BYTES = 5_000_000;

export function useProfiles() {
  return useQuery({
    queryKey: ["imports", "profiles"],
    queryFn: async () => unwrap(await apiClient.GET("/api/v1/imports/profiles")),
    retry: shouldRetry,
  });
}

export function useCreateProfile() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: ImportProfileCreate) =>
      unwrap(await apiClient.POST("/api/v1/imports/profiles", { body })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["imports", "profiles"] }),
  });
}

export function usePreview() {
  return useMutation({
    mutationFn: async (body: ImportPreviewInput) =>
      unwrap(await apiClient.POST("/api/v1/imports/preview", { body })),
  });
}

// Confirmar e desfazer mexem em saldos, faturas e transações: invalida tudo.
export function useConfirmImport() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: ImportConfirmInput) =>
      unwrap(await apiClient.POST("/api/v1/imports/confirm", { body })),
    onSuccess: () => queryClient.invalidateQueries(),
  });
}

export function useBatches() {
  return useInfiniteQuery({
    queryKey: ["imports", "batches"],
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) =>
      unwrap(
        await apiClient.GET("/api/v1/imports/batches", {
          params: { query: { ...(pageParam ? { cursor: pageParam } : {}), limit: PAGE_SIZE } },
        }),
      ),
    getNextPageParam: (last) => last.page?.nextCursor ?? undefined,
    retry: shouldRetry,
  });
}

export function useUndoBatch() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) =>
      unwrap(
        await apiClient.POST("/api/v1/imports/batches/{id}/undo", { params: { path: { id } } }),
      ),
    onSuccess: () => queryClient.invalidateQueries(),
  });
}

/** Nos 400 o servidor manda a causa em pt-BR e sem dado do extrato (contrato). */
export function importError(error: unknown): string {
  if (error instanceof ApiError && error.status === 400 && error.serverMessage) {
    return error.serverMessage;
  }
  return friendlyError(error);
}
