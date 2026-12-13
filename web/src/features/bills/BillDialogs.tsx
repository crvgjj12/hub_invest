import { useState, type FormEvent } from "react";
import { Button } from "@/components/ui/Button";
import { Dialog } from "@/components/ui/Dialog";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { useDiscreteMode } from "@/contexts/discreteMode";
import { cn } from "@/lib/cn";
import { parseBRL } from "@/lib/money";
import { Field } from "../accounts/Field";
import { erroDescrito, focarPrimeiro, hojeISO } from "../cards/formA11y";
import type { BillItem, ChargesInput } from "./api";
import {
  LIMITE_JUROS_BP,
  LIMITE_MULTA_BP,
  centsToInput,
  mensagemDoErro,
  percentToBp,
} from "./charges";

const DATA_ISO = /^\d{4}-\d{2}-\d{2}$/;

function Rodape({
  pending,
  rotulo,
  pendingRotulo,
  onClose,
}: {
  pending: boolean;
  rotulo: string;
  pendingRotulo: string;
  onClose: () => void;
}) {
  return (
    <div className="flex justify-end gap-2">
      <Button variant="ghost" size="sm" onClick={onClose} disabled={pending}>
        Cancelar
      </Button>
      <Button type="submit" size="sm" disabled={pending}>
        {pending ? pendingRotulo : rotulo}
      </Button>
    </div>
  );
}

function ErroDoForm({ mensagem }: { mensagem: string | null }) {
  if (!mensagem) return null;
  return (
    <p role="alert" className="text-sm text-destructive">
      {mensagem}
    </p>
  );
}

/* ---------------------------------------------------------------- Pagar / Receber */

export function PayDialog({
  item,
  pending,
  onSubmit,
  onClose,
}: {
  item: BillItem;
  pending: boolean;
  onSubmit: (body: { paidOn: string; encargos?: number }) => Promise<void>;
  onClose: () => void;
}) {
  const verbo = item.tipo === "receber" ? "Receber" : "Pagar";
  const hoje = hojeISO();
  const [paidOn, setPaidOn] = useState(hoje);
  const { isDiscrete } = useDiscreteMode();
  // null = a pessoa não mexeu: vale a sugestão, que some no modo discreto.
  const [digitado, setEncargos] = useState<string | null>(null);
  const sugestao = isDiscrete ? "" : centsToInput(item.multa + item.juros);
  const encargos = digitado ?? sugestao;
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);

  const encargosCents = encargos.trim() === "" ? null : parseBRL(encargos);
  const total = encargosCents === null ? null : item.valor + encargosCents;

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending) return;
    const erros: Record<string, string> = {};
    if (!DATA_ISO.test(paidOn)) erros.paidOn = "Informe a data.";
    if (encargos.trim() !== "" && (encargosCents === null || encargosCents < 0)) {
      erros.encargos = "Use um valor em reais, como 12,34.";
    }
    setErrors(erros);
    setFormError(null);
    if (Object.keys(erros).length > 0) {
      focarPrimeiro(erros, [
        ["paidOn", "bill-pay-date"],
        ["encargos", "bill-pay-encargos"],
      ]);
      return;
    }
    try {
      await onSubmit({ paidOn, ...(encargosCents === null ? {} : { encargos: encargosCents }) });
    } catch (error) {
      setFormError(mensagemDoErro(error));
    }
  }

  return (
    <Dialog title={`${verbo}: ${item.descricao}`} onClose={onClose}>
      <form onSubmit={handleSubmit} noValidate className="space-y-4">
        <p className="text-sm text-muted">
          Valor original <MoneyValue cents={item.valor} />
        </p>
        <Field label="Data" error={errors.paidOn} htmlFor="bill-pay-date">
          <input
            id="bill-pay-date"
            type="date"
            value={paidOn}
            onChange={(e) => setPaidOn(e.target.value)}
            aria-invalid={errors.paidOn ? true : undefined}
            aria-describedby={erroDescrito(errors, "paidOn", "bill-pay-date")}
            className={FIELD_INPUT}
          />
        </Field>
        <Field label="Multa e juros (R$)" error={errors.encargos} htmlFor="bill-pay-encargos">
          <input
            id="bill-pay-encargos"
            inputMode="decimal"
            placeholder={isDiscrete ? "Valor oculto" : undefined}
            value={encargos}
            onChange={(e) => setEncargos(e.target.value)}
            aria-invalid={errors.encargos ? true : undefined}
            aria-describedby={
              [erroDescrito(errors, "encargos", "bill-pay-encargos"), "bill-pay-ajuda"]
                .filter(Boolean)
                .join(" ")
            }
            className={cn(FIELD_INPUT, "tabular-nums")}
          />
        </Field>
        <p id="bill-pay-ajuda" className="text-xs text-muted">
          {isDiscrete
            ? "Valor oculto no modo discreto. Deixe vazio para o servidor calcular na data do pagamento."
            : paidOn !== hoje
              ? "A data é diferente de hoje. Deixe o campo vazio para o servidor recalcular multa e juros nessa data."
              : "Sugestão do servidor. Deixe vazio para ele calcular na data do pagamento."}
        </p>
        {total !== null && (
          <p className="text-sm font-semibold">
            Total: <MoneyValue cents={total} />
          </p>
        )}
        <ErroDoForm mensagem={formError} />
        <Rodape
          pending={pending}
          rotulo={`Confirmar (${verbo.toLowerCase()})`}
          pendingRotulo="Enviando…"
          onClose={onClose}
        />
      </form>
    </Dialog>
  );
}

/* ---------------------------------------------------------------- Agendar */

export function ScheduleDialog({
  item,
  pending,
  onSubmit,
  onClose,
}: {
  item: BillItem;
  pending: boolean;
  onSubmit: (scheduledFor: string) => Promise<void>;
  onClose: () => void;
}) {
  const hoje = hojeISO();
  const [data, setData] = useState(hoje);
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending) return;
    const erros: Record<string, string> = {};
    if (!DATA_ISO.test(data)) erros.data = "Informe a data do agendamento.";
    else if (data < hoje) erros.data = "A data não pode ser anterior a hoje.";
    setErrors(erros);
    setFormError(null);
    if (Object.keys(erros).length > 0) {
      focarPrimeiro(erros, [["data", "bill-schedule-date"]]);
      return;
    }
    try {
      await onSubmit(data);
    } catch (error) {
      setFormError(mensagemDoErro(error));
    }
  }

  return (
    <Dialog title={`Agendar: ${item.descricao}`} onClose={onClose}>
      <form onSubmit={handleSubmit} noValidate className="space-y-4">
        <Field label="Data do agendamento" error={errors.data} htmlFor="bill-schedule-date">
          <input
            id="bill-schedule-date"
            type="date"
            min={hoje}
            value={data}
            onChange={(e) => setData(e.target.value)}
            aria-invalid={errors.data ? true : undefined}
            aria-describedby={erroDescrito(errors, "data", "bill-schedule-date")}
            className={FIELD_INPUT}
          />
        </Field>
        <ErroDoForm mensagem={formError} />
        <Rodape pending={pending} rotulo="Agendar" pendingRotulo="Agendando…" onClose={onClose} />
      </form>
    </Dialog>
  );
}

/* ---------------------------------------------------------------- Multa e juros */

/** Serve a conta (PUT /bills/{id}/charges) e a recorrencia (PUT /recurrences/{id}/charges). */
export function ChargesDialog({
  titulo,
  pending,
  onSubmit,
  onClose,
}: {
  titulo: string;
  pending: boolean;
  onSubmit: (body: ChargesInput) => Promise<void>;
  onClose: () => void;
}) {
  const [multa, setMulta] = useState("");
  const [juros, setJuros] = useState("");
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending) return;
    const lateFeeBp = percentToBp(multa);
    const interestMonthBp = percentToBp(juros);
    const erros: Record<string, string> = {};
    if (lateFeeBp === null || lateFeeBp > LIMITE_MULTA_BP) {
      erros.multa = "Informe a multa entre 0% e 20%, como 2 ou 2,5.";
    }
    if (interestMonthBp === null || interestMonthBp > LIMITE_JUROS_BP) {
      erros.juros = "Informe os juros entre 0% e 10% ao mês, como 1 ou 0,5.";
    }
    setErrors(erros);
    setFormError(null);
    if (Object.keys(erros).length > 0 || lateFeeBp === null || interestMonthBp === null) {
      focarPrimeiro(erros, [
        ["multa", "charges-multa"],
        ["juros", "charges-juros"],
      ]);
      return;
    }
    try {
      await onSubmit({ lateFeeBp, interestMonthBp });
    } catch (error) {
      setFormError(mensagemDoErro(error));
    }
  }

  return (
    <Dialog title={titulo} onClose={onClose}>
      <form onSubmit={handleSubmit} noValidate className="space-y-4">
        <Field label="Multa (%) · de 0 a 20" error={errors.multa} htmlFor="charges-multa">
          <input
            id="charges-multa"
            inputMode="decimal"
            value={multa}
            onChange={(e) => setMulta(e.target.value)}
            aria-invalid={errors.multa ? true : undefined}
            aria-describedby={erroDescrito(errors, "multa", "charges-multa")}
            className={cn(FIELD_INPUT, "tabular-nums")}
          />
        </Field>
        <Field label="Juros ao mês (%) · de 0 a 10" error={errors.juros} htmlFor="charges-juros">
          <input
            id="charges-juros"
            inputMode="decimal"
            value={juros}
            onChange={(e) => setJuros(e.target.value)}
            aria-invalid={errors.juros ? true : undefined}
            aria-describedby={erroDescrito(errors, "juros", "charges-juros")}
            className={cn(FIELD_INPUT, "tabular-nums")}
          />
        </Field>
        <ErroDoForm mensagem={formError} />
        <Rodape pending={pending} rotulo="Salvar" pendingRotulo="Salvando…" onClose={onClose} />
      </form>
    </Dialog>
  );
}
