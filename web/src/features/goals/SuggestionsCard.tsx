import { Sparkles } from "lucide-react";
import { friendlyError } from "@/api/errors";
import { Button } from "@/components/ui/Button";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { useToast } from "@/contexts/toast";
import { useCreateContribution, useGoalSuggestions, type GoalAllocation } from "./api";
import { currentCompetencia, todayISO } from "./dates";

function AllocationRow({ allocation }: { allocation: GoalAllocation }) {
  const toast = useToast();
  const contribute = useCreateContribution();

  async function confirm() {
    if (contribute.isPending) return;
    try {
      await contribute.mutateAsync({
        id: allocation.goalId,
        body: { kind: "deposit", amount: allocation.suggestedAmount, occurredOn: todayISO() },
      });
      toast.notify(`Aporte em ${allocation.name} registrado.`);
    } catch (err) {
      toast.notify(friendlyError(err), "error");
    }
  }

  return (
    <li className="flex flex-wrap items-center justify-between gap-3 py-2 text-sm">
      <span className="min-w-0">
        <span className="block font-medium">{allocation.name}</span>
        <span className="block text-muted">{allocation.reason}</span>
      </span>
      <span className="flex items-center gap-3">
        <MoneyValue cents={allocation.suggestedAmount} className="font-semibold" />
        <Button
          size="sm"
          disabled={contribute.isPending || allocation.suggestedAmount <= 0}
          aria-label={`Confirmar aporte em ${allocation.name}`}
          onClick={() => void confirm()}
        >
          {contribute.isPending ? "Enviando…" : "Confirmar aporte"}
        </Button>
      </span>
    </li>
  );
}

export function SuggestionsCard() {
  const competencia = currentCompetencia();
  const query = useGoalSuggestions(competencia);

  return (
    <section
      aria-labelledby="suggestions-title"
      className="space-y-3 rounded-lg border border-border bg-surface p-5"
    >
      <div className="flex items-center gap-2">
        <Sparkles className="h-4 w-4 text-muted" aria-hidden="true" />
        <h2 id="suggestions-title" className="text-base font-semibold">
          Sugestões do mês
        </h2>
      </div>
      {query.isPending ? (
        <LoadingSkeleton label="Carregando sugestões…" />
      ) : query.isError ? (
        <ErrorState message={friendlyError(query.error)} onRetry={() => void query.refetch()} />
      ) : (
        <>
          <dl className="grid gap-2 text-sm sm:grid-cols-2">
            <div>
              <dt className="text-muted">Troco do arredondamento virtual</dt>
              <dd>
                <MoneyValue cents={query.data.roundingTotal} />
              </dd>
            </div>
            <div>
              <dt className="text-muted">Sobra disponível no mês</dt>
              <dd>
                <MoneyValue cents={query.data.availableSurplus} />
              </dd>
            </div>
          </dl>
          {query.data.allocations.length === 0 ? (
            <p className="text-sm text-muted">Sem aporte sugerido neste mês.</p>
          ) : (
            <ul aria-label="Aportes sugeridos" className="divide-y divide-border">
              {query.data.allocations.map((a) => (
                <AllocationRow key={a.goalId} allocation={a} />
              ))}
            </ul>
          )}
        </>
      )}
    </section>
  );
}
