import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import { shouldRetry, unwrap } from "@/api/errors";
import type { components } from "@/api/schema.gen";

export type BillMonth = components["schemas"]["BillMonth"];
export type BillItem = components["schemas"]["BillItem"];
export type BillStatus = BillItem["status"];
export type BillPay = components["schemas"]["BillPay"];
export type ChargesInput = components["schemas"]["ChargesInput"];

/** GET /bills?competencia=YYYY-MM */
export function useBills(competencia: string) {
  return useQuery({
    queryKey: ["bills", competencia],
    queryFn: async () =>
      unwrap(await apiClient.GET("/api/v1/bills", { params: { query: { competencia } } })),
    retry: shouldRetry,
  });
}

/** Depois de qualquer acao, o mes (e os totais) vem de novo do servidor. */
function useInvalidarMeses() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: ["bills"] });
}

/** POST /bills/{id}/pay */
export function usePayBill() {
  const invalidar = useInvalidarMeses();
  return useMutation({
    mutationFn: async ({ id, body }: { id: string; body: BillPay }) =>
      unwrap(await apiClient.POST("/api/v1/bills/{id}/pay", { params: { path: { id } }, body })),
    onSuccess: invalidar,
  });
}

/** POST /bills/{id}/schedule */
export function useScheduleBill() {
  const invalidar = useInvalidarMeses();
  return useMutation({
    mutationFn: async ({ id, scheduledFor }: { id: string; scheduledFor: string }) =>
      unwrap(
        await apiClient.POST("/api/v1/bills/{id}/schedule", {
          params: { path: { id } },
          body: { scheduledFor },
        }),
      ),
    onSuccess: invalidar,
  });
}

/** DELETE /bills/{id}/schedule */
export function useUnscheduleBill() {
  const invalidar = useInvalidarMeses();
  return useMutation({
    mutationFn: async ({ id }: { id: string }) =>
      unwrap(await apiClient.DELETE("/api/v1/bills/{id}/schedule", { params: { path: { id } } })),
    onSuccess: invalidar,
  });
}

/** PUT /bills/{id}/charges */
export function useSetBillCharges() {
  const invalidar = useInvalidarMeses();
  return useMutation({
    mutationFn: async ({ id, body }: { id: string; body: ChargesInput }) =>
      unwrap(await apiClient.PUT("/api/v1/bills/{id}/charges", { params: { path: { id } }, body })),
    onSuccess: invalidar,
  });
}
