import { useMemo, useState } from "react";
import { CreditCard } from "lucide-react";
import { Button } from "@/components/ui/Button";
import { Card as UICard, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/Card";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { cn } from "@/lib/cn";
import { useToast } from "@/contexts/toast";
import { ApiError, friendlyError, isCursorInvalido, isNotFound } from "@/api/errors";
import { useBestPurchaseDay, useCards, useClosingAlerts, useDeleteCard, type Card } from "./api";
import { CardForm, type CardFormState } from "./CardForm";
import { InstallmentPurchasePanel } from "./InstallmentPurchasePanel";
import { InvoicesPanel } from "./InvoicesPanel";

export function CardsSection() {
  const [form, setForm] = useState<CardFormState | null>(null);
  const [aberto, setAberto] = useState<string | null>(null);
  const query = useCards();
  const cards = useMemo(() => query.data?.pages.flatMap((p) => p.items) ?? [], [query.data]);
  /* Titulares (e adicionais sem titular carregado) primeiro; cada adicional logo abaixo do titular. */
  const linhas = useMemo(() => {
    const ids = new Set(cards.map((c) => c.id));
    const raizes = cards.filter((c) => !c.parentCardId || !ids.has(c.parentCardId));
    return raizes.flatMap((titular) => {
      const filhos = cards.filter((c) => c.parentCardId === titular.id);
      return [{ card: titular, titular: null as Card | null }, ...filhos.map((f) => ({ card: f, titular }))];
    });
  }, [cards]);

  return (
    <UICard>
      <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <CardTitle>Cartões</CardTitle>
          <CardDescription>Limite, fechamento, vencimento e faturas por competência.</CardDescription>
        </div>
        <Button size="sm" onClick={() => setForm({ mode: "create" })}>
          Novo cartão
        </Button>
      </CardHeader>

      <CardContent className="space-y-4">
        {form && (
          <CardForm
            key={form.mode === "edit" ? form.card.id : "new"}
            state={form}
            onDone={() => setForm(null)}
          />
        )}

        <ClosingAlerts />

        {query.isPending && <LoadingSkeleton lines={3} label="Carregando cartões" />}

        {query.isError && (
          <ErrorState
            title={isCursorInvalido(query.error) ? "A lista expirou" : "Não foi possível carregar"}
            message={
              isCursorInvalido(query.error)
                ? "A paginação ficou desatualizada. Recarregue a lista."
                : friendlyError(query.error)
            }
            onRetry={() => query.refetch()}
          />
        )}

        {query.isSuccess && cards.length === 0 && (
          <EmptyState
            icon={<CreditCard className="h-5 w-5" aria-hidden="true" />}
            title="Nenhum cartão cadastrado"
            description="Cadastre um cartão para acompanhar limite e faturas."
          />
        )}

        {cards.length > 0 && (
          <ul className="divide-y divide-border rounded-lg border border-border">
            {linhas.map(({ card, titular }) => (
              <CardRow
                key={card.id}
                card={card}
                titular={titular}
                aberto={aberto === card.id}
                onToggle={() => setAberto((a) => (a === card.id ? null : card.id))}
                onEdit={() => setForm({ mode: "edit", card })}
              />
            ))}
          </ul>
        )}

        {query.hasNextPage && (
          <div className="flex justify-center">
            <Button
              variant="secondary"
              size="sm"
              onClick={() => query.fetchNextPage()}
              disabled={query.isFetchingNextPage}
            >
              {query.isFetchingNextPage ? "Carregando…" : "Carregar mais"}
            </Button>
          </div>
        )}
      </CardContent>
    </UICard>
  );
}

function ClosingAlerts() {
  const alerts = useClosingAlerts();
  if (alerts.isPending) return null;
  if (alerts.isError) {
    return (
      <ErrorState
        title="Não foi possível carregar os alertas de fechamento"
        message={friendlyError(alerts.error)}
        onRetry={() => alerts.refetch()}
      />
    );
  }
  const items = alerts.data.items;
  if (items.length === 0) return null;
  return (
    <section
      aria-labelledby="closing-alerts-title"
      className="space-y-2 rounded-lg border border-border bg-surface-elevated p-4"
    >
      <h3 id="closing-alerts-title" className="text-sm font-semibold">
        Alertas de fechamento
      </h3>
      <ul className="space-y-1 text-sm">
        {items.map((item) => (
          <li key={item.cardId} className="flex flex-wrap gap-x-3 gap-y-1">
            <span className="font-medium">{item.cardName}</span>
            <span>
              {item.daysUntilClosing <= 0
                ? "Fecha hoje"
                : item.daysUntilClosing === 1
                  ? "Fecha em 1 dia"
                  : `Fecha em ${item.daysUntilClosing} dias`}
            </span>
            <span className="text-muted">vence {item.dueDate}</span>
            <span>
              Total <MoneyValue cents={item.currentInvoiceTotal} />
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}

function BestDay({ id }: { id: string }) {
  const best = useBestPurchaseDay(id);
  if (best.isPending) return <span>Melhor dia de compra: calculando…</span>;
  if (best.isError) return <span>Melhor dia de compra: indisponível</span>;
  return <span>Melhor dia de compra: dia {best.data.day}</span>;
}

function CardRow({
  card,
  titular,
  aberto,
  onToggle,
  onEdit,
}: {
  card: Card;
  titular: Card | null;
  aberto: boolean;
  onToggle: () => void;
  onEdit: () => void;
}) {
  const deleteCard = useDeleteCard();
  const toast = useToast();
  const [confirming, setConfirming] = useState(false);
  const [parcelando, setParcelando] = useState(false);
  const painelId = `card-${card.id}-faturas`;
  const adicional = Boolean(card.parentCardId);

  async function handleDelete() {
    try {
      await deleteCard.mutateAsync(card.id);
      toast.notify("Cartão excluído.", "success");
    } catch (error) {
      toast.notify(
        error instanceof ApiError && error.status === 409
          ? "Este cartão titular tem adicionais. Exclua os adicionais antes."
          : isNotFound(error)
            ? "Este cartão já não está disponível."
            : friendlyError(error),
        "error",
      );
    } finally {
      setConfirming(false);
    }
  }

  return (
    <li className={cn("space-y-3 p-4", adicional && "ml-6 border-l-2 border-border bg-surface-elevated/40")}>
      <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div className="min-w-0 space-y-1">
          <p className="font-medium">
            {card.name}
            {card.brand && <span className="ml-2 text-sm font-normal text-muted">{card.brand}</span>}
            {adicional && (
              <span className="ml-2 rounded border border-border px-1.5 py-0.5 text-xs font-medium">Adicional</span>
            )}
          </p>
          {adicional && card.holderName && (
            <p className="text-sm text-muted">Portador: {card.holderName}</p>
          )}
          <dl className="grid grid-cols-2 gap-x-4 gap-y-1 text-sm sm:flex sm:flex-wrap">
            {(!adicional || card.limit > 0) && (
              <div className="flex gap-1">
                <dt className="text-muted">{adicional ? "Sublimite" : "Limite"}</dt>
                <dd>
                  <MoneyValue cents={card.limit} />
                </dd>
              </div>
            )}
            {(adicional ? titular?.availableLimit : card.availableLimit) !== undefined && (
              <div className="flex gap-1">
                <dt className="text-muted">{adicional ? "Disponível compartilhado" : "Disponível"}</dt>
                <dd>
                  <MoneyValue cents={(adicional ? titular?.availableLimit : card.availableLimit) ?? 0} />
                </dd>
              </div>
            )}
            <div className="flex gap-1">
              <dt className="text-muted">Fecha</dt>
              <dd>dia {card.closingDay}</dd>
            </div>
            <div className="flex gap-1">
              <dt className="text-muted">Vence</dt>
              <dd>dia {card.dueDay}</dd>
            </div>
          </dl>
          <p className="text-sm text-muted">
            <BestDay id={card.id} />
          </p>
        </div>

        {confirming ? (
          <div className="flex items-center gap-2" role="group" aria-label={`Excluir ${card.name}?`}>
            <Button variant="destructive" size="sm" onClick={handleDelete} disabled={deleteCard.isPending}>
              Confirmar exclusão
            </Button>
            <Button variant="ghost" size="sm" onClick={() => setConfirming(false)}>
              Cancelar
            </Button>
          </div>
        ) : (
          <div className="flex flex-wrap items-center gap-2">
            <Button
              variant="secondary"
              size="sm"
              aria-expanded={aberto}
              aria-controls={aberto ? painelId : undefined}
              aria-label={`Faturas de ${card.name}`}
              onClick={onToggle}
            >
              Faturas
            </Button>
            <Button
              variant="secondary"
              size="sm"
              aria-expanded={parcelando}
              aria-label={`Compra parcelada em ${card.name}`}
              onClick={() => setParcelando((v) => !v)}
            >
              Compra parcelada
            </Button>
            <Button variant="secondary" size="sm" aria-label={`Editar ${card.name}`} onClick={onEdit}>
              Editar
            </Button>
            <Button variant="ghost" size="sm" aria-label={`Excluir ${card.name}`} onClick={() => setConfirming(true)}>
              Excluir
            </Button>
          </div>
        )}
      </div>

      {parcelando && <InstallmentPurchasePanel card={card} onDone={() => setParcelando(false)} />}

      {aberto && (
        <div id={painelId}>
          <InvoicesPanel card={card} />
        </div>
      )}
    </li>
  );
}
