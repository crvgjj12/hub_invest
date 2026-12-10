import { useMemo, useState, type FormEvent } from "react";
import { Button } from "@/components/ui/Button";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { useToast } from "@/contexts/toast";
import { useDiscreteMode } from "@/contexts/discreteMode";
import { cn } from "@/lib/cn";
import { formatBRL, parseBRL } from "@/lib/money";
import { ApiError, friendlyError, isNotFound } from "@/api/errors";
import { useAccountsQuery } from "../accounts/api";
import { Field } from "../accounts/Field";
import { useCreateCard, useUpdateCard, type Card, type CardCreate, type CardUpdate } from "./api";
import { erroDescrito, focarPrimeiro, lerDia } from "./formA11y";

export type CardFormState = { mode: "create" } | { mode: "edit"; card: Card };

const ORDEM: [string, string][] = [
  ["name", "card-name"],
  ["brand", "card-brand"],
  ["limit", "card-limit"],
  ["closingDay", "card-closing"],
  ["dueDay", "card-due"],
  ["paymentAccountId", "card-account"],
];

export function CardForm({ state, onDone }: { state: CardFormState; onDone: () => void }) {
  const editing = state.mode === "edit" ? state.card : null;
  const createCard = useCreateCard();
  const updateCard = useUpdateCard();
  const toast = useToast();
  const { isDiscrete } = useDiscreteMode();
  const accountsQuery = useAccountsQuery(false);
  const accounts = useMemo(
    () => accountsQuery.data?.pages.flatMap((p) => p.items) ?? [],
    [accountsQuery.data],
  );

  const [name, setName] = useState(editing?.name ?? "");
  const [brand, setBrand] = useState(editing?.brand ?? "");
  const [closingDay, setClosingDay] = useState(editing ? String(editing.closingDay) : "");
  const [dueDay, setDueDay] = useState(editing ? String(editing.dueDay) : "");
  const [accountId, setAccountId] = useState(editing?.paymentAccountId ?? "");
  /* Limite: em edicao com o modo discreto o valor do servidor nunca vai ao DOM.
     Ligar o modo no meio da edicao descarta o rascunho (pode ter vindo do valor salvo). */
  const [limitDigitado, setLimitDigitado] = useState<string | null>(null);
  const [modoAnterior, setModoAnterior] = useState(isDiscrete);
  if (modoAnterior !== isDiscrete) {
    setModoAnterior(isDiscrete);
    if (isDiscrete && editing) setLimitDigitado(null);
  }
  const limitDoServidor = editing ? formatBRL(editing.limit) : "";
  const oculto = isDiscrete && editing !== null;
  const limitTexto = oculto ? (limitDigitado ?? "") : (limitDigitado ?? limitDoServidor);

  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);
  const pending = createCard.isPending || updateCard.isPending;

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending) return;

    const erros: Record<string, string> = {};
    if (name.trim() === "") erros.name = "Informe o nome do cartão.";
    let limitCents: number | undefined;
    if (limitTexto.trim() === "") {
      if (!editing) erros.limit = "Informe o limite.";
    } else {
      const parsed = parseBRL(limitTexto);
      if (parsed === null || parsed < 0) erros.limit = "Use um valor como 5.000,00.";
      else limitCents = parsed;
    }
    const fecha = lerDia(closingDay);
    if (fecha === null) erros.closingDay = "Use um dia entre 1 e 31.";
    const vence = lerDia(dueDay);
    if (vence === null) erros.dueDay = "Use um dia entre 1 e 31.";

    setErrors(erros);
    setFormError(null);
    if (Object.keys(erros).length > 0 || fecha === null || vence === null) {
      focarPrimeiro(erros, ORDEM);
      return;
    }

    try {
      if (editing) {
        const body: CardUpdate = {
          name: name.trim(),
          brand: brand.trim(),
          closingDay: fecha,
          dueDay: vence,
          paymentAccountId: accountId === "" ? null : accountId,
          ...(limitCents !== undefined ? { limit: limitCents } : {}),
        };
        await updateCard.mutateAsync({ id: editing.id, body });
        toast.notify("Cartão atualizado.", "success");
      } else {
        const body: CardCreate = {
          name: name.trim(),
          limit: limitCents ?? 0,
          closingDay: fecha,
          dueDay: vence,
          ...(brand.trim() !== "" ? { brand: brand.trim() } : {}),
          ...(accountId !== "" ? { paymentAccountId: accountId } : {}),
        };
        await createCard.mutateAsync(body);
        toast.notify("Cartão criado.", "success");
      }
      onDone();
    } catch (error) {
      if (error instanceof ApiError && error.fields.length > 0) {
        const daApi = Object.fromEntries(error.fields.map((f) => [f.field, f.message]));
        setErrors(daApi);
        focarPrimeiro(daApi, ORDEM);
      } else {
        setFormError(isNotFound(error) ? "Este cartão já não está disponível." : friendlyError(error));
      }
    }
  }

  return (
    <form
      onSubmit={handleSubmit}
      noValidate
      aria-labelledby="card-form-title"
      className="grid gap-4 rounded-lg border border-border bg-surface-elevated p-4 sm:grid-cols-2"
    >
      <h3 id="card-form-title" className="text-base font-semibold sm:col-span-2">
        {editing ? "Editar cartão" : "Novo cartão"}
      </h3>

      <Field label="Nome" error={errors.name} htmlFor="card-name">
        <input
          id="card-name"
          value={name}
          maxLength={120}
          onChange={(e) => setName(e.target.value)}
          aria-invalid={errors.name ? true : undefined}
          aria-describedby={erroDescrito(errors, "name", "card-name")}
          className={FIELD_INPUT}
        />
      </Field>

      <Field label="Bandeira (opcional)" error={errors.brand} htmlFor="card-brand">
        <input
          id="card-brand"
          value={brand}
          maxLength={60}
          onChange={(e) => setBrand(e.target.value)}
          aria-invalid={errors.brand ? true : undefined}
          aria-describedby={erroDescrito(errors, "brand", "card-brand")}
          className={FIELD_INPUT}
        />
      </Field>

      <Field label="Limite" error={errors.limit} htmlFor="card-limit">
        <input
          key={oculto ? "oculto" : "visivel"}
          id="card-limit"
          inputMode="decimal"
          placeholder={oculto ? "Valor oculto" : "R$ 0,00"}
          value={limitTexto}
          onChange={(e) => setLimitDigitado(e.target.value)}
          aria-invalid={errors.limit ? true : undefined}
          aria-describedby={
            [erroDescrito(errors, "limit", "card-limit"), oculto ? "card-limit-hint" : undefined]
              .filter(Boolean)
              .join(" ") || undefined
          }
          className={cn(FIELD_INPUT, "tabular-nums")}
        />
        <p id="card-limit-hint" role="status" className="mt-1 text-xs text-fg">
          {oculto ? "Valor oculto; digite para alterar." : null}
        </p>
      </Field>

      <Field label="Dia de fechamento" error={errors.closingDay} htmlFor="card-closing">
        <input
          id="card-closing"
          inputMode="numeric"
          value={closingDay}
          maxLength={2}
          onChange={(e) => setClosingDay(e.target.value)}
          aria-invalid={errors.closingDay ? true : undefined}
          aria-describedby={erroDescrito(errors, "closingDay", "card-closing")}
          className={FIELD_INPUT}
        />
      </Field>

      <Field label="Dia de vencimento" error={errors.dueDay} htmlFor="card-due">
        <input
          id="card-due"
          inputMode="numeric"
          value={dueDay}
          maxLength={2}
          onChange={(e) => setDueDay(e.target.value)}
          aria-invalid={errors.dueDay ? true : undefined}
          aria-describedby={erroDescrito(errors, "dueDay", "card-due")}
          className={FIELD_INPUT}
        />
      </Field>

      <Field
        label="Conta de pagamento (opcional)"
        error={errors.paymentAccountId}
        htmlFor="card-account"
      >
        <select
          id="card-account"
          value={accountId}
          onChange={(e) => setAccountId(e.target.value)}
          aria-invalid={errors.paymentAccountId ? true : undefined}
          aria-describedby={erroDescrito(errors, "paymentAccountId", "card-account")}
          className={FIELD_INPUT}
        >
          <option value="">Nenhuma</option>
          {accounts.map((a) => (
            <option key={a.id} value={a.id}>
              {a.name}
            </option>
          ))}
        </select>
      </Field>

      {formError && (
        <p role="alert" className="text-sm text-destructive sm:col-span-2">
          {formError}
        </p>
      )}

      <div className="flex justify-end gap-2 sm:col-span-2">
        <Button variant="ghost" size="sm" onClick={onDone} disabled={pending}>
          Cancelar
        </Button>
        <Button type="submit" size="sm" disabled={pending}>
          {pending ? "Salvando…" : "Salvar"}
        </Button>
      </div>
    </form>
  );
}
