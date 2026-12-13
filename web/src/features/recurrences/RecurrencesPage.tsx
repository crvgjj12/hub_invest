import { useMemo, useState } from "react";
import { Repeat } from "lucide-react";
import { friendlyError } from "@/api/errors";
import { Button } from "@/components/ui/Button";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { ChargesDialog } from "../bills/BillDialogs";
import { useRecurrences, useSetRecurrenceCharges, type Recurrence } from "./api";

export default function RecurrencesPage() {
  const query = useRecurrences();
  const charges = useSetRecurrenceCharges();
  const itens = useMemo(() => query.data?.pages.flatMap((p) => p.items) ?? [], [query.data]);
  const [alvo, setAlvo] = useState<Recurrence | null>(null);
  const [aviso, setAviso] = useState<string | null>(null);

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Recorrências</h1>
        <p className="text-sm text-muted">Salário, contas fixas e assinaturas mensais.</p>
      </div>

      {query.isPending && <LoadingSkeleton lines={3} label="Carregando recorrências" />}

      {query.isError && (
        <ErrorState
          title="Não foi possível carregar as recorrências"
          message={friendlyError(query.error)}
          onRetry={() => query.refetch()}
        />
      )}

      {query.isSuccess && itens.length === 0 && (
        <EmptyState
          icon={<Repeat className="h-5 w-5" aria-hidden="true" />}
          title="Nenhuma recorrência cadastrada"
          description="Suas contas fixas e receitas mensais aparecerão aqui quando forem cadastradas. Você também pode acompanhar e confirmar lançamentos na tela de Vencimentos."
        />
      )}

      {itens.length > 0 && (
        <ul className="divide-y divide-border rounded-lg border border-border bg-surface px-4">
          {itens.map((r) => {
            const nome = r.description ?? "Recorrência sem descrição";
            return (
              <li
                key={r.id}
                className="flex flex-col gap-2 py-3 sm:flex-row sm:items-center sm:justify-between"
              >
                <div className="min-w-0">
                  <p className="font-medium">{nome}</p>
                  <p className="text-xs text-muted">
                    Todo dia {r.dayOfMonth} · <MoneyValue cents={r.amount} />
                  </p>
                </div>
                <Button
                  variant="secondary"
                  size="sm"
                  aria-label={`Multa e juros de ${nome}`}
                  onClick={() => {
                    setAviso(null);
                    setAlvo(r);
                  }}
                >
                  Multa e juros
                </Button>
              </li>
            );
          })}
        </ul>
      )}

      {aviso && (
        <p role="status" className="text-sm text-success">
          {aviso}
        </p>
      )}

      {alvo && (
        <ChargesDialog
          titulo={`Multa e juros: ${alvo.description ?? "recorrência"}`}
          pending={charges.isPending}
          onClose={() => setAlvo(null)}
          onSubmit={async (body) => {
            await charges.mutateAsync({ id: alvo.id, body });
            setAlvo(null);
            setAviso("Multa e juros da recorrência atualizados.");
          }}
        />
      )}
    </div>
  );
}
