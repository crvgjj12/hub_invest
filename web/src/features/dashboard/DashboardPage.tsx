import { useState } from "react";
import {
  ChevronLeft,
  ChevronRight,
  CreditCard,
  Eye,
  EyeOff,
  Landmark,
  LayoutDashboard,
  Receipt,
  Tag,
  Wallet,
} from "lucide-react";
import { Link } from "react-router";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/Card";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { useDiscreteMode } from "@/contexts/discreteMode";
import {
  formatCompetenciaLabel,
  getCurrentCompetencia,
  shiftCompetencia,
  useDashboardQuery,
  type DashboardData,
} from "./api";

const INVOICE_STATUS_LABEL: Record<string, string> = {
  open: "Aberta",
  closed: "Fechada",
  paid: "Paga",
  partial: "Parcial",
};

function hasActivity(data: DashboardData): boolean {
  const accounts = data.accounts ?? [];
  const cards = data.cards ?? [];
  const invoices = data.invoices ?? [];
  const categories = data.categoryTotals ?? [];
  const realized = data.realized;
  const planned = data.planned;
  const hasTotals =
    (realized?.income ?? 0) !== 0 ||
    (realized?.expense ?? 0) !== 0 ||
    (planned?.income ?? 0) !== 0 ||
    (planned?.expense ?? 0) !== 0;

  return (
    accounts.length > 0 ||
    cards.length > 0 ||
    invoices.length > 0 ||
    categories.length > 0 ||
    hasTotals
  );
}

export default function DashboardPage() {
  const { isDiscrete, toggleDiscrete } = useDiscreteMode();
  const [competencia, setCompetencia] = useState(() => getCurrentCompetencia());
  const dashboardQuery = useDashboardQuery(competencia);

  const data = dashboardQuery.data;
  const accounts = data?.accounts ?? [];
  const cards = data?.cards ?? [];
  const invoices = data?.invoices ?? [];
  const categoryTotals = data?.categoryTotals ?? [];
  const totalAccountsBalance = accounts.reduce((sum, account) => sum + account.balance, 0);

  return (
    <div className="space-y-6">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Resumo do mês</h1>
          <p className="text-sm text-muted">
            Visão consolidada de saldo, receitas, despesas e faturas.
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <div
            className="inline-flex items-center rounded-lg border border-border bg-surface"
            role="group"
            aria-label="Seletor de competência"
          >
            <button
              type="button"
              onClick={() => setCompetencia((c) => shiftCompetencia(c, -1))}
              aria-label="Mês anterior"
              className="inline-flex min-h-11 min-w-11 items-center justify-center rounded-l-lg text-fg hover:bg-surface-elevated transition-colors cursor-pointer sm:min-h-9 sm:min-w-9"
            >
              <ChevronLeft className="h-4 w-4" aria-hidden="true" />
            </button>
            <span className="px-3 text-sm font-medium capitalize min-w-[9.5rem] text-center">
              {formatCompetenciaLabel(competencia)}
            </span>
            <button
              type="button"
              onClick={() => setCompetencia((c) => shiftCompetencia(c, 1))}
              aria-label="Próximo mês"
              className="inline-flex min-h-11 min-w-11 items-center justify-center rounded-r-lg text-fg hover:bg-surface-elevated transition-colors cursor-pointer sm:min-h-9 sm:min-w-9"
            >
              <ChevronRight className="h-4 w-4" aria-hidden="true" />
            </button>
          </div>

          <Link
            to="/contas"
            className="inline-flex items-center justify-center gap-2 rounded-md font-medium transition-colors cursor-pointer bg-surface text-fg border border-border hover:bg-surface-elevated min-h-10 sm:min-h-8 px-3 text-sm"
          >
            <Wallet className="h-4 w-4" aria-hidden="true" />
            Gerenciar contas
          </Link>
        </div>
      </div>

      {dashboardQuery.isPending && <LoadingSkeleton lines={4} label="Carregando resumo do mês" />}

      {dashboardQuery.isError && (
        <ErrorState
          message="Não foi possível carregar o resumo do mês. Verifique sua conexão e tente novamente."
          onRetry={() => void dashboardQuery.refetch()}
        />
      )}

      {dashboardQuery.isSuccess && data && (
        <>
          <Card className="bg-hero text-hero-fg border-transparent">
            <CardHeader className="flex-row items-start justify-between space-y-0">
              <div className="space-y-1">
                <CardDescription className="text-hero-fg/75">Saldo em contas</CardDescription>
                <CardTitle className="text-2xl sm:text-3xl font-semibold">
                  <MoneyValue cents={totalAccountsBalance} />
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
            <CardContent className="flex flex-wrap items-center justify-between gap-2 text-xs text-hero-fg/80">
              <span>
                {accounts.length === 1
                  ? "1 conta consolidada"
                  : `${accounts.length} contas consolidadas`}
              </span>
              {typeof data.committedPercent === "number" && (
                <span>
                  Comprometimento do salário:{" "}
                  <strong className="font-semibold text-hero-fg">
                    {isDiscrete ? "••%" : `${data.committedPercent.toFixed(0)}%`}
                  </strong>
                </span>
              )}
            </CardContent>
          </Card>

          {!hasActivity(data) ? (
            <EmptyState
              icon={<LayoutDashboard className="h-5 w-5" aria-hidden="true" />}
              title="Nenhum lançamento neste mês"
              description="Cadastre suas contas ou importe seu planejamento para começar a acompanhar o fluxo mensal."
              action={
                <Link
                  to="/importar"
                  className="inline-flex items-center justify-center gap-2 rounded-md font-medium transition-colors cursor-pointer bg-accent text-accent-fg hover:opacity-95 border border-transparent min-h-11 sm:min-h-9 px-4 text-sm"
                >
                  Importar planejamento
                </Link>
              }
            />
          ) : (
            <>
              <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
                <Card>
                  <CardHeader className="pb-2">
                    <CardDescription>Receitas</CardDescription>
                    <CardTitle className="text-xl font-semibold">
                      <MoneyValue cents={data.realized?.income ?? 0} />
                    </CardTitle>
                  </CardHeader>
                  <CardContent className="text-xs text-muted flex items-center justify-between">
                    <span>Realizado</span>
                    <span>
                      Previsto: <MoneyValue cents={data.planned?.income ?? 0} />
                    </span>
                  </CardContent>
                </Card>

                <Card>
                  <CardHeader className="pb-2">
                    <CardDescription>Despesas</CardDescription>
                    <CardTitle className="text-xl font-semibold">
                      <MoneyValue cents={data.realized?.expense ?? 0} />
                    </CardTitle>
                  </CardHeader>
                  <CardContent className="text-xs text-muted flex items-center justify-between">
                    <span>Realizado</span>
                    <span>
                      Previsto: <MoneyValue cents={data.planned?.expense ?? 0} />
                    </span>
                  </CardContent>
                </Card>

                <Card>
                  <CardHeader className="pb-2">
                    <CardDescription>Resultado do mês</CardDescription>
                    <CardTitle className="text-xl font-semibold">
                      <MoneyValue cents={data.realized?.net ?? 0} />
                    </CardTitle>
                  </CardHeader>
                  <CardContent className="text-xs text-muted flex items-center justify-between">
                    <span>Realizado</span>
                    <span>
                      Previsto: <MoneyValue cents={data.planned?.net ?? 0} />
                    </span>
                  </CardContent>
                </Card>
              </div>

              <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
                <Card>
                  <CardHeader>
                    <CardTitle className="flex items-center gap-2 text-base">
                      <Tag className="h-4 w-4 text-muted" aria-hidden="true" />
                      Despesas por categoria
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    {categoryTotals.length === 0 ? (
                      <p className="text-sm text-muted">Sem despesas categorizadas nesta competência.</p>
                    ) : (
                      <ul className="space-y-2.5">
                        {categoryTotals.map((cat) => (
                          <li
                            key={cat.categoryId}
                            className="flex items-center justify-between gap-3 text-sm"
                          >
                            <span className="flex items-center gap-2 truncate">
                              <span
                                className="h-2.5 w-2.5 shrink-0 rounded-full bg-muted"
                                style={cat.color ? { backgroundColor: cat.color } : undefined}
                                aria-hidden="true"
                              />
                              <span className="truncate">{cat.name || "Sem categoria"}</span>
                            </span>
                            <MoneyValue cents={cat.amount} className="font-medium shrink-0" />
                          </li>
                        ))}
                      </ul>
                    )}
                  </CardContent>
                </Card>

                <Card>
                  <CardHeader>
                    <CardTitle className="flex items-center gap-2 text-base">
                      <Receipt className="h-4 w-4 text-muted" aria-hidden="true" />
                      Faturas do mês
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    {invoices.length === 0 ? (
                      <p className="text-sm text-muted">Nenhuma fatura nesta competência.</p>
                    ) : (
                      <ul className="space-y-3">
                        {invoices.map((inv) => (
                          <li
                            key={inv.id}
                            className="flex items-center justify-between gap-3 text-sm border-b border-border/60 pb-2 last:border-b-0 last:pb-0"
                          >
                            <div className="min-w-0">
                              <p className="font-medium truncate">
                                Fatura {INVOICE_STATUS_LABEL[inv.status] ?? inv.status}
                              </p>
                              {inv.dueDate && (
                                <p className="text-xs text-muted">Vencimento: {inv.dueDate}</p>
                              )}
                            </div>
                            <div className="text-right shrink-0">
                              <MoneyValue cents={inv.total} className="font-medium block" />
                              {typeof inv.openAmount === "number" && inv.openAmount > 0 && (
                                <span className="text-xs text-muted">
                                  Em aberto: <MoneyValue cents={inv.openAmount} />
                                </span>
                              )}
                            </div>
                          </li>
                        ))}
                      </ul>
                    )}
                  </CardContent>
                </Card>

                <Card>
                  <CardHeader>
                    <CardTitle className="flex items-center gap-2 text-base">
                      <CreditCard className="h-4 w-4 text-muted" aria-hidden="true" />
                      Limite dos cartões
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    {cards.length === 0 ? (
                      <p className="text-sm text-muted">Nenhum cartão cadastrado.</p>
                    ) : (
                      <ul className="space-y-3">
                        {cards.map((card) => (
                          <li
                            key={card.cardId}
                            className="flex items-center justify-between gap-3 text-sm border-b border-border/60 pb-2 last:border-b-0 last:pb-0"
                          >
                            <span className="font-medium truncate">{card.name || "Cartão"}</span>
                            <div className="text-right shrink-0">
                              <span className="block font-medium">
                                Disponível: <MoneyValue cents={card.availableLimit} />
                              </span>
                              <span className="text-xs text-muted">
                                Limite: <MoneyValue cents={card.limit} />
                              </span>
                            </div>
                          </li>
                        ))}
                      </ul>
                    )}
                  </CardContent>
                </Card>

                <Card>
                  <CardHeader>
                    <CardTitle className="flex items-center gap-2 text-base">
                      <Landmark className="h-4 w-4 text-muted" aria-hidden="true" />
                      Contas
                    </CardTitle>
                  </CardHeader>
                  <CardContent>
                    {accounts.length === 0 ? (
                      <p className="text-sm text-muted">Nenhuma conta cadastrada.</p>
                    ) : (
                      <ul className="space-y-2.5">
                        {accounts.map((acc) => (
                          <li
                            key={acc.accountId}
                            className="flex items-center justify-between gap-3 text-sm"
                          >
                            <span className="truncate font-medium">{acc.name || "Conta"}</span>
                            <MoneyValue cents={acc.balance} className="font-medium shrink-0" />
                          </li>
                        ))}
                      </ul>
                    )}
                  </CardContent>
                </Card>
              </div>
            </>
          )}
        </>
      )}
    </div>
  );
}
