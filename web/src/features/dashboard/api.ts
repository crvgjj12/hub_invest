import { useQuery } from "@tanstack/react-query";
import { apiClient } from "@/api/client";
import type { components } from "@/api/schema.gen";

export type DashboardData = components["schemas"]["Dashboard"];

export function getCurrentCompetencia(now = new Date()): string {
  const year = now.getFullYear();
  const month = String(now.getMonth() + 1).padStart(2, "0");
  return `${year}-${month}`;
}

export function shiftCompetencia(competencia: string, deltaMonths: number): string {
  const [yStr, mStr] = competencia.split("-");
  const year = Number(yStr);
  const month = Number(mStr);
  if (!Number.isFinite(year) || !Number.isFinite(month)) {
    return getCurrentCompetencia();
  }
  const date = new Date(year, month - 1 + deltaMonths, 1);
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, "0")}`;
}

export function formatCompetenciaLabel(competencia: string): string {
  const [yStr, mStr] = competencia.split("-");
  const year = Number(yStr);
  const month = Number(mStr);
  if (!Number.isFinite(year) || !Number.isFinite(month)) return competencia;
  const date = new Date(year, month - 1, 1);
  return new Intl.DateTimeFormat("pt-BR", { month: "long", year: "numeric" }).format(date);
}

export function useDashboardQuery(competencia: string) {
  return useQuery({
    queryKey: ["dashboard", competencia],
    queryFn: async () => {
      const { data, error } = await apiClient.GET("/api/v1/dashboard", {
        params: { query: { competencia } },
      });
      if (error || !data) {
        throw new Error("Não foi possível carregar o resumo do mês.");
      }
      return data;
    },
  });
}
