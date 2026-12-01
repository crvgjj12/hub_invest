import { useInfiniteQuery, useMutation, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import type { components } from "@/api/schema.gen";

export type Account = components["schemas"]["Account"];
export type AccountCreate = components["schemas"]["AccountCreate"];
export type AccountUpdate = components["schemas"]["AccountUpdate"];
export type Category = components["schemas"]["Category"];
export type CategoryCreate = components["schemas"]["CategoryCreate"];
export type CategoryUpdate = components["schemas"]["CategoryUpdate"];
type ErrorBody = components["schemas"]["Error"];

export const PAGE_SIZE = 50;

const GENERIC_MESSAGE = "Não foi possível concluir. Tente novamente.";

export interface FieldError {
  field: string;
  message: string;
}

/** Erro da API já normalizado: código estável, mensagem pt-BR e erros por campo. */
export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly fields: FieldError[];

  constructor(status: number, body?: ErrorBody) {
    super(GENERIC_MESSAGE);
    this.name = "ApiError";
    this.status = status;
    this.code = body?.error.code ?? "erro_desconhecido";
    this.fields = body?.error.fields ?? [];
  }
}

interface RawResult<T> {
  data?: T;
  error?: unknown;
  response: Response;
}

function unwrap<T>(result: RawResult<T>): T {
  if (result.error !== undefined || !result.response.ok) {
    throw new ApiError(result.response.status, result.error as ErrorBody | undefined);
  }
  return result.data as T;
}

/** Não repete em erros 4xx: a repetição só mudaria o resultado em falhas de rede ou 5xx. */
function shouldRetry(failureCount: number, error: Error): boolean {
  if (error instanceof ApiError && error.status >= 400 && error.status < 500) return false;
  return failureCount < 2;
}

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

/** Cursor inválido: a paginação antiga não vale mais e a lista precisa recomeçar. */
export function isCursorInvalido(error: unknown): boolean {
  return error instanceof ApiError && error.code === "cursor_invalido";
}

export function isNotFound(error: unknown): boolean {
  return error instanceof ApiError && error.status === 404;
}

/**
 * Mensagem segura para exibir ao usuário. Nunca usa `error.message` cru:
 * a mensagem é derivada do status e do código estável, em pt-BR.
 */
export function friendlyError(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.code === "cursor_invalido") return "A paginação ficou desatualizada. Recarregue a lista.";
    if (error.status === 404) return "Este item já não está disponível.";
    if (error.status === 401 || error.status === 403) return "Sua sessão expirou. Entre novamente.";
    if (error.status === 429) return "Muitas tentativas seguidas. Aguarde um instante.";
    if (error.status >= 500) return "O serviço está indisponível no momento. Tente novamente.";
    return GENERIC_MESSAGE;
  }
  if (error instanceof TypeError) return "Sem conexão com o servidor. Verifique a internet.";
  return GENERIC_MESSAGE;
}
