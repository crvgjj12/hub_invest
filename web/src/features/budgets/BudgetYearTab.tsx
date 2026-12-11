import { useState } from "react";
import { CalendarRange } from "lucide-react";
import { friendlyError } from "@/api/errors";
import { Button } from "@/components/ui/Button";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { useToast } from "@/contexts/toast";
import { formatBRL } from "@/lib/money";
import { useBudgetYear, useFillBudgetYear, type BudgetYearLine } from "./api";

const MESES = ["jan", "fev", "mar", "abr", "mai", "jun", "jul", "ago", "set", "out", "nov", "dez"];

/* Repete o último valor definido na linha; sobrescreve os 12 meses. */
function valorParaRepetir(linha: BudgetYearLine): number {
  const comOrcado = linha.meses.filter((m) => m.orcado > 0);
  return comOrcado.length > 0 ? comOrcado[comOrcado.length - 1]!.orcado : 0;
}

export function BudgetYearTab({ ano }: { ano: number }) {
  const anoQuery = useBudgetYear(ano);
  const repetir = useFillBudgetYear();
  const { notify } = useToast();
  const [confirmando, setConfirmando] = useState<BudgetYearLine | null>(null);

  if (anoQuery.isPending) {
    return <LoadingSkeleton lines={6} label="Carregando orçamento do ano" />;
  }
  if (anoQuery.isError) {
    return (
      <ErrorState
        message={friendlyError(anoQuery.error)}
        onRetry={() => void anoQuery.refetch()}
      />
    );
  }

  const linhas = anoQuery.data?.linhas ?? [];

  if (linhas.length === 0) {
    return (
      <EmptyState
        icon={<CalendarRange className="h-5 w-5" aria-hidden="true" />}
        title="Nenhum orçamento no ano"
        description="Defina orçamentos na aba Mês para ver a grade do ano aqui."
      />
    );
  }

  return (
    <section aria-labelledby="orcamento-ano-titulo" className="space-y-3">
      <h2 id="orcamento-ano-titulo" className="text-base font-semibold">
        Grade do ano {ano}
      </h2>
      <div className="overflow-x-auto rounded-lg border border-border bg-surface">
        <table className="w-full min-w-[52rem] border-collapse text-sm">
          <caption className="sr-only">
            Orçado e gasto por categoria em cada mês de {ano}
          </caption>
          <thead>
            <tr>
              <th scope="col" className="p-2 text-left font-medium text-muted">
                Categoria
              </th>
              {MESES.map((mes) => (
                <th key={mes} scope="col" className="p-2 text-right font-medium text-muted">
                  {mes}
                </th>
              ))}
              <th scope="col" className="p-2 text-right font-medium text-muted">
                Ação
              </th>
            </tr>
          </thead>
          <tbody>
            {linhas.map((linha) => (
              <tr key={linha.categoryId} className="border-t border-border align-top">
                <th scope="row" className="p-2 text-left font-medium">
                  {linha.categoryName}
                </th>
                {linha.meses.map((mes) => (
                  <td key={mes.competencia} className="p-2 text-right tabular-nums">
                    <MoneyValue cents={mes.orcado} />
                    <span className="block text-xs text-muted">
                      <MoneyValue cents={mes.gasto} />
                    </span>
                  </td>
                ))}
                <td className="p-2 text-right">
                  <Button
                    variant="secondary"
                    size="sm"
                    aria-label={`Repetir valor nos 12 meses de ${linha.categoryName}`}
                    onClick={() => setConfirmando(linha)}
                    disabled={repetir.isPending}
                  >
                    Repetir
                  </Button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {confirmando && (
        <div
          role="alertdialog"
          aria-label={`Repetir orçamento de ${confirmando.categoryName}`}
          className="space-y-2 rounded-lg border border-border bg-surface-elevated p-4"
        >
          <p className="text-sm">
            Repetir {formatBRL(valorParaRepetir(confirmando))} nos 12 meses de {ano}? Isso
            sobrescreve o orçado de {confirmando.categoryName}.
          </p>
          <div className="flex flex-wrap gap-2">
            <Button
              size="sm"
              disabled={repetir.isPending}
              onClick={() => {
                const alvo = confirmando;
                repetir.mutate(
                  {
                    categoryId: alvo.categoryId,
                    ano,
                    amount: valorParaRepetir(alvo),
                    rollover: false,
                  },
                  {
                    onSuccess: () => {
                      setConfirmando(null);
                      notify(`Orçamento de ${alvo.categoryName} repetido nos 12 meses`);
                    },
                    onError: (erro) => notify(friendlyError(erro)),
                  },
                );
              }}
            >
              Confirmar
            </Button>
            <Button
              variant="ghost"
              size="sm"
              onClick={() => setConfirmando(null)}
              disabled={repetir.isPending}
            >
              Cancelar
            </Button>
          </div>
        </div>
      )}
    </section>
  );
}


