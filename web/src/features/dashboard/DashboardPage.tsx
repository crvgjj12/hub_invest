import { useQuery } from "@tanstack/react-query";
import { LayoutDashboard, Wallet } from "lucide-react";
import { Link } from "react-router";
import { apiClient } from "@/api/client";
import { Button } from "@/components/ui/Button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/Card";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";

export default function DashboardPage() {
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
      <div className="flex flex-col gap-1 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Resumo do mês</h1>
          <p className="text-sm text-muted">
            Visão consolidada de receitas, despesas, saldo e faturas.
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
            <Card>
              <CardHeader>
                <CardDescription>Receitas do mês</CardDescription>
                <CardTitle className="text-xl">
                  <MoneyValue cents={0} />
                </CardTitle>
              </CardHeader>
              <CardContent className="text-xs text-muted">Previsto e realizado</CardContent>
            </Card>
            <Card>
              <CardHeader>
                <CardDescription>Despesas do mês</CardDescription>
                <CardTitle className="text-xl">
                  <MoneyValue cents={0} />
                </CardTitle>
              </CardHeader>
              <CardContent className="text-xs text-muted">Contas e faturas</CardContent>
            </Card>
            <Card>
              <CardHeader>
                <CardDescription>Saldo disponível</CardDescription>
                <CardTitle className="text-xl">
                  <MoneyValue cents={0} />
                </CardTitle>
              </CardHeader>
              <CardContent className="text-xs text-muted">0% comprometido</CardContent>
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
