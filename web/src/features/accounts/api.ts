import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import {
  ApiError,
  PAGE_SIZE,
  friendlyError,
  isCursorInvalido,
  isNotFound,
  shouldRetry,
  unwrap,
  type FieldError,
} from "@/api/errors";
import type { components } from "@/api/schema.gen";

export type Account = components["schemas"]["Account"];
export type AccountCreate = components["schemas"]["AccountCreate"];
export type AccountUpdate = components["schemas"]["AccountUpdate"];
export type Category = components["schemas"]["Category"];
export type CategoryCreate = components["schemas"]["CategoryCreate"];
export type CategoryUpdate = components["schemas"]["CategoryUpdate"];

export { ApiError, PAGE_SIZE, friendlyError, isCursorInvalido, isNotFound, type FieldError };

export function useAccountsQuery(includeArchived: boolean) {
  return useInfiniteQuery({
    queryKey: ["accounts", "list", { includeArchived }],
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) =>
      unwrap(
        await apiClient.GET("/api/v1/accounts", {
          params: {
            query: {
              ...(pageParam ? { cursor: pageParam } : {}),
              limit: PAGE_SIZE,
              includeArchived,
            },
          },
        }),
      ),
    getNextPageParam: (last) => last.page?.nextCursor ?? undefined,
    retry: shouldRetry,
  });
}

export function useCategoriesQuery() {
  return useInfiniteQuery({
    queryKey: ["categories", "list"],
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) =>
      unwrap(
        await apiClient.GET("/api/v1/categories", {
          params: { query: { ...(pageParam ? { cursor: pageParam } : {}), limit: PAGE_SIZE } },
        }),
      ),
    getNextPageParam: (last) => last.page?.nextCursor ?? undefined,
    retry: shouldRetry,
  });
}

export function useCreateAccount() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: AccountCreate) =>
      unwrap(await apiClient.POST("/api/v1/accounts", { body })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["accounts"] }),
  });
}

export function useUpdateAccount() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, body }: { id: string; body: AccountUpdate }) =>
      unwrap(await apiClient.PATCH("/api/v1/accounts/{id}", { params: { path: { id } }, body })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["accounts"] }),
  });
}

export function useDeleteAccount() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) =>
      unwrap(await apiClient.DELETE("/api/v1/accounts/{id}", { params: { path: { id } } })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["accounts"] }),
  });
}

export function useCreateCategory() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: CategoryCreate) =>
      unwrap(await apiClient.POST("/api/v1/categories", { body })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["categories"] }),
  });
}

export function useUpdateCategory() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, body }: { id: string; body: CategoryUpdate }) =>
      unwrap(await apiClient.PATCH("/api/v1/categories/{id}", { params: { path: { id } }, body })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["categories"] }),
  });
}

export function useDeleteCategory() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) =>
      unwrap(await apiClient.DELETE("/api/v1/categories/{id}", { params: { path: { id } } })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["categories"] }),
  });
}
