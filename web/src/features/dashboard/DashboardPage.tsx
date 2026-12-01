import { useQuery } from "@tanstack/react-query";
import { Eye, EyeOff, LayoutDashboard, Wallet } from "lucide-react";
import { Link } from "react-router";
import { apiClient } from "@/api/client";
import { Button } from "@/components/ui/Button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/Card";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { useDiscreteMode } from "@/contexts/discreteMode";

// Sem /api/v1/dashboard ainda: um zero fixo passaria por dado real.
function Indisponivel() {
  return (
    <span>
      <span aria-hidden="true">—</span>
      <span className="sr-only">Valor ainda indisponível</span>
    </span>
  );
}

export default function DashboardPage() {
  const { isDiscrete, toggleDiscrete } = useDiscreteMode();
  const healthQuery = useQuery({
    queryKey: ["health"],
    queryFn: async () => {
      const { data, error } = await apiClient.GET("/api/health");
      if (error || !data) throw new Error("Não foi possível conectar à API local.");
      return data;
    },
  });

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Resumo do mês</h1>
          <p className="text-sm text-muted">
            Visão consolidada de saldo, receitas, despesas e faturas.
          </p>
        </div>
        <Link to="/contas">
          <Button variant="secondary" size="sm">
            <Wallet className="h-4 w-4" aria-hidden="true" />
            Gerenciar contas
          </Button>
        </Link>
      </div>

      {healthQuery.isPending && <LoadingSkeleton lines={3} label="Carregando resumo do mês" />}

      {healthQuery.isError && (
        <ErrorState
          message="A API local não respondeu. Verifique se o servidor Go está em execução."
          onRetry={() => void healthQuery.refetch()}
        />
      )}

      {healthQuery.isSuccess && (
        <>
          <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
            <Card className="bg-hero text-hero-fg border-transparent">
              <CardHeader className="flex-row items-start justify-between space-y-0">
                <div className="space-y-1">
                  <CardDescription className="text-hero-fg/75">Saldo em contas</CardDescription>
                  <CardTitle className="text-2xl sm:text-3xl font-semibold">
                    <Indisponivel />
                  </CardTitle>
                </div>
                <button
                  type="button"
                  onClick={toggleDiscrete}
                  aria-label={isDiscrete ? "Mostrar saldo" : "Ocultar saldo"}
                  className="inline-flex min-h-11 min-w-11 items-center justify-center rounded-lg text-hero-fg/80 hover:bg-white/10 hover:text-hero-fg transition-colors cursor-pointer sm:min-h-9 sm:min-w-9"
                >
                  {isDiscrete ? (
                    <EyeOff className="h-4 w-4" aria-hidden="true" />
                  ) : (
                    <Eye className="h-4 w-4" aria-hidden="true" />
                  )}
                </button>
              </CardHeader>
              <CardContent className="text-xs text-hero-fg/75">Resumo ainda não ligado à API</CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardDescription>Receitas do mês</CardDescription>
                <CardTitle className="text-2xl font-semibold">
                  <Indisponivel />
                </CardTitle>
              </CardHeader>
              <CardContent className="text-xs text-muted">Previsto e realizado</CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardDescription>Despesas do mês</CardDescription>
                <CardTitle className="text-2xl font-semibold">
                  <Indisponivel />
                </CardTitle>
              </CardHeader>
              <CardContent className="text-xs text-muted">Contas e faturas</CardContent>
            </Card>
          </div>

          <EmptyState
            icon={<LayoutDashboard className="h-5 w-5" aria-hidden="true" />}
            title="Nenhum lançamento neste mês"
            description="Cadastre suas contas ou importe seu planejamento para começar a acompanhar o fluxo mensal."
            action={
              <Link to="/importar">
                <Button variant="primary">Importar planejamento</Button>
              </Link>
            }
          />
        </>
      )}
    </div>
  );
}
