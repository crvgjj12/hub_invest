import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import { PAGE_SIZE, shouldRetry, unwrap } from "@/api/errors";
import type { components } from "@/api/schema.gen";

export type Card = components["schemas"]["Card"];
export type CardCreate = components["schemas"]["CardCreate"];
export type CardUpdate = components["schemas"]["CardUpdate"];
export type BestPurchaseDay = components["schemas"]["BestPurchaseDay"];
export type Invoice = components["schemas"]["Invoice"];
export type InvoiceStatus = components["schemas"]["InvoiceStatus"];
export type InvoicePaymentCreate = components["schemas"]["InvoicePaymentCreate"];

export function useCards() {
  return useInfiniteQuery({
    queryKey: ["cards", "list"],
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) =>
      unwrap(
        await apiClient.GET("/api/v1/cards", {
          params: { query: { ...(pageParam ? { cursor: pageParam } : {}), limit: PAGE_SIZE } },
        }),
      ),
    getNextPageParam: (last) => last.page?.nextCursor ?? undefined,
    retry: shouldRetry,
  });
}

export function useCreateCard() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (body: CardCreate) =>
      unwrap(await apiClient.POST("/api/v1/cards", { body })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["cards"] }),
  });
}

export function useUpdateCard() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, body }: { id: string; body: CardUpdate }) =>
      unwrap(await apiClient.PATCH("/api/v1/cards/{id}", { params: { path: { id } }, body })),
    onSuccess: (_data, { id }) =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: ["cards"] }),
        queryClient.invalidateQueries({ queryKey: ["invoices", id] }),
      ]),
  });
}

export function useDeleteCard() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) =>
      unwrap(await apiClient.DELETE("/api/v1/cards/{id}", { params: { path: { id } } })),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["cards"] }),
  });
}

export function useBestPurchaseDay(id: string) {
  return useQuery({
    queryKey: ["cards", "best-purchase-day", id],
    queryFn: async () =>
      unwrap(
        await apiClient.GET("/api/v1/cards/{id}/best-purchase-day", {
          params: { path: { id } },
        }),
      ),
    retry: shouldRetry,
  });
}

export function useInvoices(id: string) {
  return useInfiniteQuery({
    queryKey: ["invoices", id],
    initialPageParam: undefined as string | undefined,
    queryFn: async ({ pageParam }) =>
      unwrap(
        await apiClient.GET("/api/v1/cards/{id}/invoices", {
          params: {
            path: { id },
            query: { ...(pageParam ? { cursor: pageParam } : {}), limit: PAGE_SIZE },
          },
        }),
      ),
    getNextPageParam: (last) => last.page?.nextCursor ?? undefined,
    retry: shouldRetry,
  });
}

/** Pagar vira uma transferencia: fatura, cartao (disponivel) e contas (saldo) mudam. */
export function usePayInvoice() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({
      cardId,
      competencia,
      body,
    }: {
      cardId: string;
      competencia: string;
      body: InvoicePaymentCreate;
    }) =>
      unwrap(
        await apiClient.POST("/api/v1/cards/{id}/invoices/{competencia}/pay", {
          params: { path: { id: cardId, competencia } },
          body,
        }),
      ),
    onSuccess: (_data, { cardId }) =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: ["invoices", cardId] }),
        queryClient.invalidateQueries({ queryKey: ["cards"] }),
        queryClient.invalidateQueries({ queryKey: ["accounts"] }),
      ]),
  });
}

export type ClosingAlertItem = components["schemas"]["ClosingAlertItem"];
export type InvoiceSimulateRequest = components["schemas"]["InvoiceSimulateRequest"];
export type InvoiceSimulateResponse = components["schemas"]["InvoiceSimulateResponse"];

export function useClosingAlerts() {
  return useQuery({
    queryKey: ["cards", "closing-alerts"],
    queryFn: async () => unwrap(await apiClient.GET("/api/v1/cards/closing-alerts")),
    retry: shouldRetry,
  });
}

/** Simulacao e' calculo puro no servidor: nada e' gravado, entao nao invalida cache. */
export function useSimulateInvoice() {
  return useMutation({
    mutationFn: async ({
      cardId,
      competencia,
      body,
    }: {
      cardId: string;
      competencia: string;
      body: InvoiceSimulateRequest;
    }) =>
      unwrap(
        await apiClient.POST("/api/v1/cards/{id}/invoices/{competencia}/simulate", {
          params: { path: { id: cardId, competencia } },
          body,
        }),
      ),
  });
}
