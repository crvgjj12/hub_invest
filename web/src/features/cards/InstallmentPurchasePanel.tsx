import { useEffect, useMemo, useRef, useState, type FormEvent } from "react";
import { Button } from "@/components/ui/Button";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { useToast } from "@/contexts/toast";
import { cn } from "@/lib/cn";
import { parseBRL } from "@/lib/money";
import { ApiError, friendlyError } from "@/api/errors";
import { useCategoriesQuery } from "../accounts/api";
import { Field } from "../accounts/Field";
import type { Card } from "./api";
import { erroDescrito, focarPrimeiro, hojeISO } from "./formA11y";
import {
  useCreateInstallments,
  usePreviewInstallments,
  type InstallmentCreate,
  type InstallmentPreview,
} from "./installmentsApi";

const ORDEM: [string, string][] = [
  ["description", "parc-description"],
  ["total", "parc-total"],
  ["count", "parc-count"],
  ["startNumber", "parc-start"],
  ["firstDate", "parc-date"],
];

function lerInteiro(texto: string, min: number, max: number): number | null {
  if (!/^\d{1,3}$/.test(texto.trim())) return null;
  const n = Number(texto.trim());
  return n >= min && n <= max ? n : null;
}

/** Compra parcelada no cartão: prévia das parcelas antes de confirmar (B09). */
export function InstallmentPurchasePanel({ card, onDone }: { card: Card; onDone: () => void }) {
  const toast = useToast();
  const preview = usePreviewInstallments();
  const create = useCreateInstallments();
  const categoriesQuery = useCategoriesQuery();
  const categories = useMemo(
    () => (categoriesQuery.data?.pages.flatMap((p) => p.items) ?? []).filter((c) => c.kind === "expense"),
    [categoriesQuery.data],
  );

  const [categoryId, setCategoryId] = useState("");
  const [description, setDescription] = useState("");
  const [totalTexto, setTotalTexto] = useState("");
  const [count, setCount] = useState("");
  const [startNumber, setStartNumber] = useState("1");
  const [firstDate, setFirstDate] = useState(hojeISO());
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);
  const [resultado, setResultado] = useState<InstallmentPreview | null>(null);
  const [pedido, setPedido] = useState<InstallmentCreate | null>(null);
  const previaRef = useRef<HTMLDivElement>(null);
  // Muda a cada edição: resposta de prévia antiga é descartada.
  const versao = useRef(0);
  const pending = preview.isPending || create.isPending;

  // Foco gerenciado: ao abrir a prévia o foco vai para ela.
  useEffect(() => {
    if (resultado) previaRef.current?.focus();
  }, [resultado]);

  function ler(): InstallmentCreate | null {
    const erros: Record<string, string> = {};
    const total = parseBRL(totalTexto);
    if (total === null || total <= 0) erros.total = "Use um valor como 1.200,00.";
    const n = lerInteiro(count, 1, 48);
    if (n === null) erros.count = "Use de 1 a 48 parcelas.";
    const inicio = lerInteiro(startNumber, 1, 48);
    if (inicio === null) erros.startNumber = "Use de 1 a 48.";
    else if (n !== null && inicio > n) erros.startNumber = "A parcela inicial não pode passar do total.";
    if (!/^\d{4}-\d{2}-\d{2}$/.test(firstDate)) erros.firstDate = "Informe a data da primeira compra.";
    setErrors(erros);
    setFormError(null);
    if (Object.keys(erros).length > 0 || total === null || n === null || inicio === null) {
      focarPrimeiro(erros, ORDEM);
      return null;
    }
    return {
      cardId: card.id,
      total,
      count: n,
      startNumber: inicio,
      firstDate,
      ...(categoryId !== "" ? { categoryId } : {}),
      ...(description.trim() !== "" ? { description: description.trim() } : {}),
    };
  }

  function mostrarErro(error: unknown) {
    if (error instanceof ApiError && error.fields.length > 0) {
      const daApi = Object.fromEntries(error.fields.map((f) => [f.field, f.message]));
      setErrors(daApi);
      focarPrimeiro(daApi, ORDEM);
    } else {
      setFormError(friendlyError(error));
    }
  }

  async function handlePreview(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending) return;
    const body = ler();
    if (!body) return;
    setResultado(null);
    const pedida = versao.current;
    try {
      const data = await preview.mutateAsync({
        total: body.total,
        count: body.count,
        startNumber: body.startNumber ?? 1,
      });
      if (pedida !== versao.current) return;
      setPedido(body);
      setResultado(data);
    } catch (error) {
      mostrarErro(error);
    }
  }

  async function handleConfirm() {
    if (pending || !pedido) return;
    try {
      await create.mutateAsync(pedido);
      toast.notify("Compra parcelada criada.", "success");
      onDone();
    } catch (error) {
      mostrarErro(error);
    }
  }

  // Qualquer mudança invalida a prévia: só se confirma o que está na tela.
  function descartarPrevia() {
    versao.current += 1;
    setResultado(null);
    setPedido(null);
  }

  function editar() {
    setResultado(null);
    setPedido(null);
    requestAnimationFrame(() => document.getElementById("parc-total")?.focus());
  }

  return (
    <form
      onSubmit={handlePreview}
      onChange={descartarPrevia}
      noValidate
      aria-labelledby={`parc-title-${card.id}`}
      className="grid gap-4 rounded-lg border border-border bg-surface-elevated p-4 sm:grid-cols-2"
    >
      <h3 id={`parc-title-${card.id}`} className="text-base font-semibold sm:col-span-2">
        Compra parcelada em {card.name}
      </h3>

      <Field label="Descrição (opcional)" error={errors.description} htmlFor="parc-description">
        <input
          id="parc-description"
          value={description}
          maxLength={500}
          onChange={(e) => setDescription(e.target.value)}
          aria-invalid={errors.description ? true : undefined}
          aria-describedby={erroDescrito(errors, "description", "parc-description")}
          className={FIELD_INPUT}
        />
      </Field>

      <Field label="Categoria (opcional)" error={errors.categoryId} htmlFor="parc-category">
        <select
          id="parc-category"
          value={categoryId}
          onChange={(e) => setCategoryId(e.target.value)}
          className={FIELD_INPUT}
        >
          <option value="">Sem categoria</option>
          {categories.map((c) => (
            <option key={c.id} value={c.id}>
              {c.name}
            </option>
          ))}
        </select>
      </Field>

      <Field label="Valor total" error={errors.total} htmlFor="parc-total">
        <input
          id="parc-total"
          inputMode="decimal"
          placeholder="R$ 0,00"
          value={totalTexto}
          onChange={(e) => setTotalTexto(e.target.value)}
          aria-invalid={errors.total ? true : undefined}
          aria-describedby={erroDescrito(errors, "total", "parc-total")}
          className={cn(FIELD_INPUT, "tabular-nums")}
        />
      </Field>

      <Field label="Total de parcelas (1 a 48)" error={errors.count} htmlFor="parc-count">
        <input
          id="parc-count"
          inputMode="numeric"
          maxLength={2}
          value={count}
          onChange={(e) => setCount(e.target.value)}
          aria-invalid={errors.count ? true : undefined}
          aria-describedby={erroDescrito(errors, "count", "parc-count")}
          className={FIELD_INPUT}
        />
      </Field>

      <Field label="Parcela inicial" error={errors.startNumber} htmlFor="parc-start">
        <input
          id="parc-start"
          inputMode="numeric"
          maxLength={2}
          value={startNumber}
          onChange={(e) => setStartNumber(e.target.value)}
          aria-invalid={errors.startNumber ? true : undefined}
          aria-describedby={erroDescrito(errors, "startNumber", "parc-start")}
          className={FIELD_INPUT}
        />
      </Field>

      <Field label="Data da 1ª compra" error={errors.firstDate} htmlFor="parc-date">
        <input
          id="parc-date"
          type="date"
          value={firstDate}
          onChange={(e) => setFirstDate(e.target.value)}
          aria-invalid={errors.firstDate ? true : undefined}
          aria-describedby={erroDescrito(errors, "firstDate", "parc-date")}
          className={FIELD_INPUT}
        />
      </Field>

      {preview.isPending && (
        <p role="status" className="text-sm text-muted sm:col-span-2">
          Calculando parcelas…
        </p>
      )}

      {resultado && pedido && (
        <div
          ref={previaRef}
          tabIndex={-1}
          role="region"
          aria-label="Prévia das parcelas"
          className="space-y-2 sm:col-span-2"
        >
          <table className="w-full text-sm">
            <caption className="pb-2 text-left font-medium">
              Prévia: {resultado.parts.length} parcela(s), total <MoneyValue cents={resultado.total} />
            </caption>
            <thead>
              <tr className="text-left text-muted">
                <th scope="col" className="py-1">Parcela</th>
                <th scope="col" className="py-1">Competência</th>
                <th scope="col" className="py-1 text-right">Valor</th>
              </tr>
            </thead>
            <tbody>
              {resultado.parts.map((p) => (
                <tr key={p.number} className="border-t border-border">
                  <td className="py-1">
                    {p.number}/{resultado.count}
                  </td>
                  <td className="py-1">{p.competencia}</td>
                  <td className="py-1 text-right">
                    <MoneyValue cents={p.amount} />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {formError && (
        <p role="alert" className="text-sm text-destructive sm:col-span-2">
          {formError}
        </p>
      )}

      <div className="flex flex-wrap justify-end gap-2 sm:col-span-2">
        <Button variant="ghost" size="sm" onClick={onDone} disabled={pending} className="min-h-11">
          Fechar
        </Button>
        {resultado ? (
          <>
            <Button variant="secondary" size="sm" onClick={editar} disabled={pending} className="min-h-11">
              Editar dados
            </Button>
            <Button size="sm" onClick={handleConfirm} disabled={pending} className="min-h-11">
              {create.isPending ? "Criando…" : "Confirmar compra"}
            </Button>
          </>
        ) : (
          <Button type="submit" size="sm" disabled={pending} className="min-h-11">
            {preview.isPending ? "Calculando…" : "Pré-visualizar"}
          </Button>
        )}
      </div>
    </form>
  );
}
