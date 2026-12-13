import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import { ApiError, friendlyError, shouldRetry, unwrap } from "@/api/errors";
import type { components } from "@/api/schema.gen";

export type Subscription = components["schemas"]["Subscription"];
export type SubscriptionList = components["schemas"]["SubscriptionList"];
export type SubscriptionMark = components["schemas"]["SubscriptionMark"];

const KEY = ["subscriptions"] as const;

export function isNotImplemented(error: unknown): boolean {
  return error instanceof ApiError && error.status === 501;
}

/** 501 (rota ainda sem implementação) não muda ao repetir: mostra o estado na hora. */
function retry(failureCount: number, error: Error): boolean {
  if (isNotImplemented(error)) return false;
  return shouldRetry(failureCount, error);
}

export function useSubscriptionsQuery() {
  return useQuery({
    queryKey: KEY,
    queryFn: async () => unwrap(await apiClient.GET("/api/v1/subscriptions")),
    retry,
  });
}

/** Marca na hora e volta atrás se o servidor recusar. Os totais só mudam com a resposta da API. */
export function useSetSubscriptionMark() {
  const queryClient = useQueryClient();
  const trocar = (key: string, status: SubscriptionMark["status"]) =>
    queryClient.setQueryData<SubscriptionList>(
      KEY,
      (atual) =>
        atual && {
          ...atual,
          items: atual.items.map((i) => (i.key === key ? { ...i, status } : i)),
        },
    );
  return useMutation({
    // a `key` é texto da pessoa: vai no corpo, nunca na URL
    mutationFn: async (body: SubscriptionMark) =>
      unwrap(await apiClient.PUT("/api/v1/subscriptions/marks", { body })),
    onMutate: async ({ key, status }) => {
      await queryClient.cancelQueries({ queryKey: KEY });
      const anterior = queryClient
        .getQueryData<SubscriptionList>(KEY)
        ?.items.find((i) => i.key === key)?.status;
      trocar(key, status);
      return { anterior };
    },
    // desfaz só o item que falhou: outra marcação em andamento continua valendo
    onError: (_error, { key }, context) => {
      if (context?.anterior) trocar(key, context.anterior);
    },
    // sem devolver a promessa: o aviso de erro não espera a lista recarregar
    onSettled: () => void queryClient.invalidateQueries({ queryKey: KEY }),
  });
}

export { friendlyError };
