import { useState, type FormEvent } from "react";
import { ShieldCheck } from "lucide-react";
import { ApiError, friendlyError } from "@/api/errors";
import { Button } from "@/components/ui/Button";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { useToast } from "@/contexts/toast";
import { Field } from "../accounts/Field";
import { useEmergencyFund, useUpdateEmergencyFund } from "./api";

const MIN_MONTHS = 1;
const MAX_MONTHS = 36;

function EmergencyFundForm({ initialMonths }: { initialMonths: number }) {
  const toast = useToast();
  const update = useUpdateEmergencyFund();
  const [months, setMonths] = useState(String(initialMonths));
  const [error, setError] = useState<string | null>(null);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (update.isPending) return;
    const value = Number(months);
    if (!Number.isInteger(value) || value < MIN_MONTHS || value > MAX_MONTHS) {
      setError(`Informe de ${MIN_MONTHS} a ${MAX_MONTHS} meses.`);
      return;
    }
    setError(null);
    try {
      await update.mutateAsync(value);
      toast.notify("Reserva de emergência atualizada.");
    } catch (err) {
      toast.notify(friendlyError(err), "error");
    }
  }

  return (
    <form onSubmit={(e) => void handleSubmit(e)} noValidate className="flex flex-wrap items-end gap-3">
      <div className="w-40">
        <Field label="Meses de reserva" htmlFor="emergency-months" error={error ?? undefined}>
          <input
            id="emergency-months"
            type="number"
            inputMode="numeric"
            min={MIN_MONTHS}
            max={MAX_MONTHS}
            value={months}
            onChange={(e) => setMonths(e.target.value)}
            aria-invalid={error ? true : undefined}
            aria-describedby={error ? "emergency-months-error" : undefined}
            className={FIELD_INPUT}
          />
        </Field>
      </div>
      <Button type="submit" disabled={update.isPending}>
        {update.isPending ? "Salvando…" : "Salvar reserva"}
      </Button>
    </form>
  );
}

export function EmergencyFundCard() {
  const query = useEmergencyFund();

  return (
    <section
      aria-labelledby="emergency-title"
      className="space-y-3 rounded-lg border border-border bg-surface p-5"
    >
      <div className="flex items-center gap-2">
        <ShieldCheck className="h-4 w-4 text-muted" aria-hidden="true" />
        <h2 id="emergency-title" className="text-base font-semibold">
          Reserva de emergência
        </h2>
      </div>
      {query.isPending ? (
        <LoadingSkeleton label="Carregando reserva…" />
      ) : query.isError ? (
        <ErrorState
          message={query.error instanceof ApiError ? friendlyError(query.error) : "Não foi possível carregar a reserva."}
          onRetry={() => void query.refetch()}
        />
      ) : (
        <>
          {query.data.monthsWithData < 6 && (
            <p role="note" className="rounded-md border border-border bg-surface-elevated p-3 text-sm">
              Só há {query.data.monthsWithData} {query.data.monthsWithData === 1 ? "mês" : "meses"} com
              dados: a média de gastos considera apenas meses fechados (o mês atual ainda em aberto
              não entra) e pode mudar.
            </p>
          )}
          <dl className="grid gap-2 text-sm sm:grid-cols-2">
            <div>
              <dt className="text-muted">Média de gastos (6 meses)</dt>
              <dd>
                <MoneyValue cents={query.data.averageMonthlyExpense} />
              </dd>
            </div>
            <div>
              <dt className="text-muted">Alvo da reserva</dt>
              <dd>
                <MoneyValue cents={query.data.targetAmount} />
              </dd>
            </div>
            <div>
              <dt className="text-muted">Já reservado</dt>
              <dd>
                <MoneyValue cents={query.data.currentAmount} />
              </dd>
            </div>
            <div>
              <dt className="text-muted">Falta</dt>
              <dd>
                <MoneyValue cents={query.data.deficit} />
              </dd>
            </div>
          </dl>
          <EmergencyFundForm
            key={query.data.goal?.id ?? "new"}
            initialMonths={
              query.data.averageMonthlyExpense > 0
                ? Math.min(MAX_MONTHS, Math.max(MIN_MONTHS, Math.round(query.data.targetAmount / query.data.averageMonthlyExpense)))
                : 6
            }
          />
        </>
      )}
    </section>
  );
}
