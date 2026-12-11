import { useState, type FormEvent } from "react";
import { ApiError, friendlyError } from "@/api/errors";
import { Button } from "@/components/ui/Button";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { useToast } from "@/contexts/toast";
import { parseBRL } from "@/lib/money";
import { Field } from "../accounts/Field";
import { useCreateContribution } from "./api";
import { todayISO } from "./dates";

export const INSUFFICIENT_FUNDS_MESSAGE = "Saldo insuficiente: o resgate é maior que o valor guardado.";

export function ContributionForm({ goalId, onDone }: { goalId: string; onDone: () => void }) {
  const toast = useToast();
  const contribute = useCreateContribution();
  const [kind, setKind] = useState<"deposit" | "withdraw">("deposit");
  const [amount, setAmount] = useState("");
  const [error, setError] = useState<string | null>(null);
  const fieldId = `contribution-amount-${goalId}`;

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (contribute.isPending) return;
    const cents = parseBRL(amount);
    if (cents === null || cents <= 0) {
      setError("Use um valor maior que zero, como 150,00.");
      return;
    }
    setError(null);
    try {
      await contribute.mutateAsync({
        id: goalId,
        body: { kind, amount: cents, occurredOn: todayISO() },
      });
      toast.notify(kind === "deposit" ? "Aporte registrado." : "Resgate registrado.");
      onDone();
    } catch (err) {
      if (err instanceof ApiError && err.status === 409) {
        setError(INSUFFICIENT_FUNDS_MESSAGE);
      } else {
        toast.notify(friendlyError(err), "error");
      }
    }
  }

  return (
    <form
      aria-label="Aporte ou resgate"
      onSubmit={(e) => void handleSubmit(e)}
      noValidate
      className="flex flex-wrap items-end gap-3 border-t border-border pt-3"
    >
      <div className="w-36">
        <Field label="Operação" htmlFor={`contribution-kind-${goalId}`}>
          <select
            id={`contribution-kind-${goalId}`}
            value={kind}
            onChange={(e) => setKind(e.target.value as "deposit" | "withdraw")}
            className={FIELD_INPUT}
          >
            <option value="deposit">Aporte</option>
            <option value="withdraw">Resgate</option>
          </select>
        </Field>
      </div>
      <div className="w-40">
        <Field label="Valor" htmlFor={fieldId} error={error ?? undefined}>
          <input
            id={fieldId}
            inputMode="decimal"
            value={amount}
            onChange={(e) => setAmount(e.target.value)}
            aria-invalid={error ? true : undefined}
            aria-describedby={error ? `${fieldId}-error` : undefined}
            className={FIELD_INPUT}
          />
        </Field>
      </div>
      <Button type="submit" disabled={contribute.isPending}>
        {contribute.isPending ? "Enviando…" : "Confirmar"}
      </Button>
      <Button variant="secondary" onClick={onDone} disabled={contribute.isPending}>
        Cancelar
      </Button>
    </form>
  );
}
