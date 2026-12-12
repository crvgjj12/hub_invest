import { useMemo, useState, type FormEvent } from "react";
import { Receipt } from "lucide-react";
import { Button } from "@/components/ui/Button";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { useToast } from "@/contexts/toast";
import { useDiscreteMode } from "@/contexts/discreteMode";
import { cn } from "@/lib/cn";
import { formatBRL, parseBRL } from "@/lib/money";
import { ApiError, friendlyError, isCursorInvalido, isNotFound } from "@/api/errors";
import { useAccountsQuery } from "../accounts/api";
import { Field } from "../accounts/Field";
import { useInvoices, usePayInvoice, type Card, type Invoice } from "./api";
import { erroDescrito, focarPrimeiro, hojeISO } from "./formA11y";
import { InvoiceSimulator } from "./InvoiceSimulator";
import { INVOICE_STATUS_LABELS } from "./labels";

function emAberto(inv: Invoice): number {
  return inv.openAmount ?? Math.max(inv.total - inv.paidAmount, 0);
}

export function InvoicesPanel({ card }: { card: Card }) {
  const query = useInvoices(card.id);
  const invoices = useMemo(() => query.data?.pages.flatMap((p) => p.items) ?? [], [query.data]);
  const [pagando, setPagando] = useState<string | null>(null);
  const [simulando, setSimulando] = useState<string | null>(null);
  const adicional = Boolean(card.parentCardId);
  const tituloId = `invoices-${card.id}-title`;

  return (
    <section aria-labelledby={tituloId} className="space-y-3 border-t border-border pt-3">
      <h3 id={tituloId} className="text-sm font-semibold">
        Faturas de {card.name}
      </h3>

      {query.isPending && <LoadingSkeleton lines={2} label="Carregando faturas" />}

      {query.isError && (
        <ErrorState
          title={isCursorInvalido(query.error) ? "A lista expirou" : "Não foi possível carregar as faturas"}
          message={
            isCursorInvalido(query.error)
              ? "A paginação ficou desatualizada. Recarregue a lista."
              : friendlyError(query.error)
          }
          onRetry={() => query.refetch()}
        />
      )}

      {query.isSuccess && invoices.length === 0 && (
        <EmptyState
          icon={<Receipt className="h-5 w-5" aria-hidden="true" />}
          title="Nenhuma fatura ainda"
          description="As faturas aparecem quando houver compras neste cartão."
        />
      )}

      {invoices.length > 0 && (
        <div className="overflow-x-auto">
          <table className="w-full text-sm">
            <caption className="sr-only">Faturas por competência</caption>
            <thead className="text-left text-muted">
              <tr>
                <th scope="col" className="py-2 pr-3 font-medium">Competência</th>
                <th scope="col" className="py-2 pr-3 font-medium">Status</th>
                <th scope="col" className="py-2 pr-3 text-right font-medium">Total</th>
                <th scope="col" className="py-2 pr-3 text-right font-medium">Pago</th>
                <th scope="col" className="py-2 pr-3 text-right font-medium">Em aberto</th>
                <th scope="col" className="py-2 font-medium">
                  <span className="sr-only">Ações</span>
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {invoices.map((inv) => (
                <tr key={inv.id} data-competencia={inv.competencia}>
                  <th scope="row" className="py-2 pr-3 text-left font-medium">
                    {inv.competencia}
                    {inv.dueDate && (
                      <span className="block text-xs font-normal text-muted">
                        vence {inv.dueDate}
                      </span>
                    )}
                  </th>
                  <td className="py-2 pr-3">{INVOICE_STATUS_LABELS[inv.status]}</td>
                  <td className="py-2 pr-3 text-right">
                    <MoneyValue cents={inv.total} />
                    {inv.additionalCardsTotal !== undefined && inv.additionalCardsTotal > 0 && (
                      <span className="block text-xs text-muted">
                        inclui adicionais <MoneyValue cents={inv.additionalCardsTotal} />
                      </span>
                    )}
                  </td>
                  <td className="py-2 pr-3 text-right">
                    <MoneyValue cents={inv.paidAmount} />
                  </td>
                  <td className="py-2 pr-3 text-right">
                    <MoneyValue cents={emAberto(inv)} />
                  </td>
                  <td className="py-2 text-right">
                    <div className="flex flex-wrap justify-end gap-2">
                      {emAberto(inv) > 0 && (
                        <Button
                          variant="ghost"
                          size="sm"
                          aria-label={`Simular fatura ${inv.competencia}`}
                          aria-expanded={simulando === inv.competencia}
                          onClick={() =>
                            setSimulando((atual) => (atual === inv.competencia ? null : inv.competencia))
                          }
                        >
                          Simular
                        </Button>
                      )}
                      {!adicional && inv.status !== "paid" && emAberto(inv) > 0 && (
                        <Button
                          variant="secondary"
                          size="sm"
                          aria-label={`Pagar fatura ${inv.competencia}`}
                          aria-expanded={pagando === inv.competencia}
                          onClick={() =>
                            setPagando((atual) => (atual === inv.competencia ? null : inv.competencia))
                          }
                        >
                          Pagar
                        </Button>
                      )}
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {pagando && !adicional && (
        <PayForm
          key={pagando}
          card={card}
          invoice={invoices.find((i) => i.competencia === pagando) ?? null}
          competencia={pagando}
          onDone={() => setPagando(null)}
        />
      )}

      {simulando && (
        <InvoiceSimulator
          key={simulando}
          card={card}
          competencia={simulando}
          onDone={() => setSimulando(null)}
        />
      )}

      {query.hasNextPage && (
        <div className="flex justify-center">
          <Button
            variant="secondary"
            size="sm"
            onClick={() => query.fetchNextPage()}
            disabled={query.isFetchingNextPage}
          >
            {query.isFetchingNextPage ? "Carregando…" : "Carregar mais faturas"}
          </Button>
        </div>
      )}
    </section>
  );
}

const ORDEM_PAGAR: [string, string][] = [
  ["accountId", "pay-account"],
  ["amount", "pay-amount"],
  ["date", "pay-date"],
];

function PayForm({
  card,
  invoice,
  competencia,
  onDone,
}: {
  card: Card;
  invoice: Invoice | null;
  competencia: string;
  onDone: () => void;
}) {
  const pay = usePayInvoice();
  const toast = useToast();
  const { isDiscrete } = useDiscreteMode();
  const accountsQuery = useAccountsQuery(false);
  const accounts = useMemo(
    () => accountsQuery.data?.pages.flatMap((p) => p.items) ?? [],
    [accountsQuery.data],
  );

  const [accountId, setAccountId] = useState(card.paymentAccountId ?? "");
  /* Sugestao do valor em aberto so' com o modo discreto desligado. */
  const sugestao = invoice && !isDiscrete ? formatBRL(emAberto(invoice)) : "";
  const [valorDigitado, setValorDigitado] = useState<string | null>(null);
  const valor = valorDigitado ?? sugestao;
  const [date, setDate] = useState(hojeISO());
  const [errors, setErrors] = useState<Record<string, string>>({});
  const [formError, setFormError] = useState<string | null>(null);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pay.isPending) return;
    const erros: Record<string, string> = {};
    if (accountId === "") erros.accountId = "Escolha a conta que paga a fatura.";
    const cents = parseBRL(valor);
    if (cents === null || cents <= 0) erros.amount = "Use um valor maior que zero, como 1.234,56.";
    if (!/^\d{4}-\d{2}-\d{2}$/.test(date)) erros.date = "Informe a data do pagamento.";
    setErrors(erros);
    setFormError(null);
    if (Object.keys(erros).length > 0 || cents === null) {
      focarPrimeiro(erros, ORDEM_PAGAR);
      return;
    }
    try {
      await pay.mutateAsync({ cardId: card.id, competencia, body: { accountId, amount: cents, date } });
      toast.notify(`Pagamento da fatura ${competencia} registrado.`, "success");
      onDone();
    } catch (error) {
      if (error instanceof ApiError && error.fields.length > 0) {
        const daApi = Object.fromEntries(error.fields.map((f) => [f.field, f.message]));
        setErrors(daApi);
        focarPrimeiro(daApi, ORDEM_PAGAR);
      } else {
        setFormError(isNotFound(error) ? "Esta fatura já não está disponível." : friendlyError(error));
      }
    }
  }

  return (
    <form
      onSubmit={handleSubmit}
      noValidate
      aria-labelledby="pay-form-title"
      className="grid gap-4 rounded-lg border border-border bg-surface-elevated p-4 sm:grid-cols-3"
    >
      <h4 id="pay-form-title" className="text-sm font-semibold sm:col-span-3">
        Pagar fatura {competencia}
      </h4>

      <Field label="Conta" error={errors.accountId} htmlFor="pay-account">
        <select
          id="pay-account"
          value={accountId}
          onChange={(e) => setAccountId(e.target.value)}
          aria-invalid={errors.accountId ? true : undefined}
          aria-describedby={erroDescrito(errors, "accountId", "pay-account")}
          className={FIELD_INPUT}
        >
          <option value="">Escolha uma conta</option>
          {accounts.map((a) => (
            <option key={a.id} value={a.id}>
              {a.name}
            </option>
          ))}
        </select>
      </Field>

      <Field label="Valor" error={errors.amount} htmlFor="pay-amount">
        <input
          id="pay-amount"
          inputMode="decimal"
          placeholder={isDiscrete ? "Valor oculto" : "R$ 0,00"}
          value={valor}
          onChange={(e) => setValorDigitado(e.target.value)}
          aria-invalid={errors.amount ? true : undefined}
          aria-describedby={erroDescrito(errors, "amount", "pay-amount")}
          className={cn(FIELD_INPUT, "tabular-nums")}
        />
      </Field>

      <Field label="Data" error={errors.date} htmlFor="pay-date">
        <input
          id="pay-date"
          type="date"
          value={date}
          onChange={(e) => setDate(e.target.value)}
          aria-invalid={errors.date ? true : undefined}
          aria-describedby={erroDescrito(errors, "date", "pay-date")}
          className={FIELD_INPUT}
        />
      </Field>

      {formError && (
        <p role="alert" className="text-sm text-destructive sm:col-span-3">
          {formError}
        </p>
      )}

      <div className="flex justify-end gap-2 sm:col-span-3">
        <Button variant="ghost" size="sm" onClick={onDone} disabled={pay.isPending}>
          Cancelar
        </Button>
        <Button type="submit" size="sm" disabled={pay.isPending}>
          {pay.isPending ? "Pagando…" : "Confirmar pagamento"}
        </Button>
      </div>
    </form>
  );
}
