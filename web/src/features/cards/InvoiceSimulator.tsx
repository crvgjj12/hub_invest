import { useState, type FormEvent } from "react";
import { Button } from "@/components/ui/Button";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { useDiscreteMode } from "@/contexts/discreteMode";
import { cn } from "@/lib/cn";
import { parseBRL } from "@/lib/money";
import { ApiError, friendlyError, isNotFound } from "@/api/errors";
import { Field } from "../accounts/Field";
import { useSimulateInvoice, type Card, type InvoiceSimulateRequest } from "./api";
import { erroDescrito, focarPrimeiro } from "./formA11y";
import { pctParaBps } from "./pctBps";

export const AVISO_SIMULACAO = "Simulação educativa; não inclui IOF nem tarifas do banco";

type Modo = "rotativo" | "parcelamento";

const ORDEM: [string, string][] = [
  ["revolvingRateBp", "sim-rate"],
  ["installmentRateBp", "sim-rate"],
  ["months", "sim-count"],
  ["installments", "sim-count"],
  ["paidNow", "sim-entrada"],
  ["downPayment", "sim-entrada"],
];

function lerInteiro(texto: string, min: number, max: number): number | null {
  if (!/^\d{1,3}$/.test(texto.trim())) return null;
  const n = Number(texto);
  return n >= min && n <= max ? n : null;
}

export function InvoiceSimulator({
  card,
  competencia,
  onDone,
}: {
  card: Card;
  competencia: string;
  onDone: () => void;
}) {
  const simulate = useSimulateInvoice();
  const { isDiscrete } = useDiscreteMode();
  const [modo, setModo] = useState<Modo>("rotativo");
  const [taxa, setTaxa] = useState("");
  const [contagem, setContagem] = useState(modo === "rotativo" ? "1" : "2");
  const [entrada, setEntrada] = useState("");
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);

  const rotativo = modo === "rotativo";
  const campoTaxa = rotativo ? "revolvingRateBp" : "installmentRateBp";
  const campoCount = rotativo ? "months" : "installments";
  const campoEntrada = rotativo ? "paidNow" : "downPayment";

  function trocarModo(novo: Modo) {
    setModo(novo);
    setContagem(novo === "rotativo" ? "1" : "2");
    setErrors({});
    setFormError(null);
    simulate.reset();
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (simulate.isPending) return;
    const erros: Record<string, string> = {};

    let bps = 0;
    if (taxa.trim() !== "") {
      const b = pctParaBps(taxa);
      if (b === null) erros[campoTaxa] = "Use uma taxa como 2,5 (% ao mês).";
      else bps = b;
    }
    const n = lerInteiro(contagem, rotativo ? 1 : 2, rotativo ? 120 : 36);
    if (n === null) {
      erros[campoCount] = rotativo ? "Use de 1 a 120 meses." : "Use de 2 a 36 parcelas.";
    }
    let cents = 0;
    if (entrada.trim() !== "") {
      const p = parseBRL(entrada);
      if (p === null || p < 0) erros[campoEntrada] = "Use um valor como 100,00.";
      else cents = p;
    }

    setErrors(erros);
    setFormError(null);
    if (Object.keys(erros).length > 0 || n === null) {
      focarPrimeiro(erros, ORDEM);
      return;
    }

    const body: InvoiceSimulateRequest = rotativo
      ? { months: n, revolvingRateBp: bps, paidNow: cents }
      : { months: 1, installments: n, installmentRateBp: bps, downPayment: cents };

    try {
      await simulate.mutateAsync({ cardId: card.id, competencia, body });
    } catch (error) {
      if (error instanceof ApiError && error.fields.length > 0) {
        const daApi = Object.fromEntries(error.fields.map((f) => [f.field, f.message]));
        setErrors(daApi);
        focarPrimeiro(daApi, ORDEM);
      } else {
        setFormError(isNotFound(error) ? "Esta fatura já não está disponível." : friendlyError(error));
      }
    }
  }

  const resultado = simulate.data;
  const tituloId = "sim-form-title";

  return (
    <form
      onSubmit={handleSubmit}
      noValidate
      aria-labelledby={tituloId}
      className="grid gap-4 rounded-lg border border-border bg-surface-elevated p-4 sm:grid-cols-3"
    >
      <h4 id={tituloId} className="text-sm font-semibold sm:col-span-3">
        Simular fatura {competencia}
      </h4>

      <fieldset className="flex flex-wrap gap-4 sm:col-span-3">
        <legend className="mb-1 text-sm font-medium">Tipo de simulação</legend>
        {(
          [
            ["rotativo", "Rotativo / Mínimo"],
            ["parcelamento", "Parcelamento"],
          ] as [Modo, string][]
        ).map(([valor, rotulo]) => (
          <label key={valor} className="flex min-h-11 items-center gap-2 text-sm">
            <input
              type="radio"
              name="sim-modo"
              value={valor}
              checked={modo === valor}
              onChange={() => trocarModo(valor)}
            />
            {rotulo}
          </label>
        ))}
      </fieldset>

      <Field label="Taxa mensal (% a.m.)" error={errors[campoTaxa]} htmlFor="sim-rate">
        <input
          id="sim-rate"
          inputMode="decimal"
          placeholder="0"
          value={taxa}
          onChange={(e) => setTaxa(e.target.value)}
          aria-invalid={errors[campoTaxa] ? true : undefined}
          aria-describedby={erroDescrito(errors, campoTaxa, "sim-rate")}
          className={cn(FIELD_INPUT, "tabular-nums")}
        />
      </Field>

      <Field
        label={rotativo ? "Meses no rotativo" : "Número de parcelas"}
        error={errors[campoCount]}
        htmlFor="sim-count"
      >
        <input
          id="sim-count"
          inputMode="numeric"
          value={contagem}
          maxLength={3}
          onChange={(e) => setContagem(e.target.value)}
          aria-invalid={errors[campoCount] ? true : undefined}
          aria-describedby={erroDescrito(errors, campoCount, "sim-count")}
          className={FIELD_INPUT}
        />
      </Field>

      <Field
        label={rotativo ? "Pagamento inicial (opcional)" : "Entrada (opcional)"}
        error={errors[campoEntrada]}
        htmlFor="sim-entrada"
      >
        <input
          id="sim-entrada"
          inputMode="decimal"
          placeholder={isDiscrete ? "Valor oculto" : "R$ 0,00"}
          value={entrada}
          onChange={(e) => setEntrada(e.target.value)}
          aria-invalid={errors[campoEntrada] ? true : undefined}
          aria-describedby={erroDescrito(errors, campoEntrada, "sim-entrada")}
          className={cn(FIELD_INPUT, "tabular-nums")}
        />
      </Field>

      {formError && (
        <p role="alert" className="text-sm text-destructive sm:col-span-3">
          {formError}
        </p>
      )}

      <div className="flex justify-end gap-2 sm:col-span-3">
        <Button variant="ghost" size="sm" onClick={onDone} disabled={simulate.isPending}>
          Fechar
        </Button>
        <Button type="submit" size="sm" disabled={simulate.isPending}>
          {simulate.isPending ? "Simulando…" : "Simular"}
        </Button>
      </div>

      {simulate.isPending && (
        <p role="status" className="text-sm text-muted sm:col-span-3">
          Calculando simulação…
        </p>
      )}

      {resultado && (
        <div className="space-y-3 sm:col-span-3" aria-live="polite">
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <caption className="sr-only">Cronograma da simulação</caption>
              <thead className="text-left text-muted">
                <tr>
                  <th scope="col" className="py-2 pr-3 font-medium">Parcela</th>
                  <th scope="col" className="py-2 pr-3 text-right font-medium">Valor</th>
                  <th scope="col" className="py-2 pr-3 text-right font-medium">Juros</th>
                  <th scope="col" className="py-2 text-right font-medium">Saldo</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-border">
                {resultado.schedule.map((p) => (
                  <tr key={p.number}>
                    <th scope="row" className="py-2 pr-3 text-left font-medium">{p.number}</th>
                    <td className="py-2 pr-3 text-right"><MoneyValue cents={p.amount} /></td>
                    <td className="py-2 pr-3 text-right"><MoneyValue cents={p.interest} /></td>
                    <td className="py-2 text-right"><MoneyValue cents={p.balanceAfter} /></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <dl className="flex flex-wrap gap-x-6 gap-y-1 text-sm">
            <div className="flex gap-1">
              <dt className="text-muted">Total pago</dt>
              <dd><MoneyValue cents={resultado.totalPaid} /></dd>
            </div>
            <div className="flex gap-1">
              <dt className="text-muted">Total de juros</dt>
              <dd><MoneyValue cents={resultado.totalInterest} /></dd>
            </div>
          </dl>
          <p className="text-xs text-muted">{AVISO_SIMULACAO}</p>
        </div>
      )}
    </form>
  );
}
