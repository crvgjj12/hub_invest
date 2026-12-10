import { useMemo, useState } from "react";
import { CreditCard } from "lucide-react";
import { Button } from "@/components/ui/Button";
import { Card as UICard, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/Card";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { useToast } from "@/contexts/toast";
import { friendlyError, isCursorInvalido, isNotFound } from "@/api/errors";
import { useBestPurchaseDay, useCards, useDeleteCard, type Card } from "./api";
import { CardForm, type CardFormState } from "./CardForm";
import { InvoicesPanel } from "./InvoicesPanel";

export function CardsSection() {
  const [form, setForm] = useState<CardFormState | null>(null);
  const [aberto, setAberto] = useState<string | null>(null);
  const query = useCards();
  const cards = useMemo(() => query.data?.pages.flatMap((p) => p.items) ?? [], [query.data]);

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
            {cards.map((card) => (
              <CardRow
                key={card.id}
                card={card}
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

function BestDay({ id }: { id: string }) {
  const best = useBestPurchaseDay(id);
  if (best.isPending) return <span>Melhor dia de compra: calculando…</span>;
  if (best.isError) return <span>Melhor dia de compra: indisponível</span>;
  return <span>Melhor dia de compra: dia {best.data.day}</span>;
}

function CardRow({
  card,
  aberto,
  onToggle,
  onEdit,
}: {
  card: Card;
  aberto: boolean;
  onToggle: () => void;
  onEdit: () => void;
}) {
  const deleteCard = useDeleteCard();
  const toast = useToast();
  const [confirming, setConfirming] = useState(false);
  const painelId = `card-${card.id}-faturas`;

  async function handleDelete() {
    try {
      await deleteCard.mutateAsync(card.id);
      toast.notify("Cartão excluído.", "success");
    } catch (error) {
      toast.notify(isNotFound(error) ? "Este cartão já não está disponível." : friendlyError(error), "error");
    } finally {
      setConfirming(false);
    }
  }

  return (
    <li className="space-y-3 p-4">
      <div className="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
        <div className="min-w-0 space-y-1">
          <p className="font-medium">
            {card.name}
            {card.brand && <span className="ml-2 text-sm font-normal text-muted">{card.brand}</span>}
          </p>
          <dl className="grid grid-cols-2 gap-x-4 gap-y-1 text-sm sm:flex sm:flex-wrap">
            <div className="flex gap-1">
              <dt className="text-muted">Limite</dt>
              <dd>
                <MoneyValue cents={card.limit} />
              </dd>
            </div>
            {card.availableLimit !== undefined && (
              <div className="flex gap-1">
                <dt className="text-muted">Disponível</dt>
                <dd>
                  <MoneyValue cents={card.availableLimit} />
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
            <Button variant="secondary" size="sm" aria-label={`Editar ${card.name}`} onClick={onEdit}>
              Editar
            </Button>
            <Button variant="ghost" size="sm" aria-label={`Excluir ${card.name}`} onClick={() => setConfirming(true)}>
              Excluir
            </Button>
          </div>
        )}
      </div>

      {aberto && (
        <div id={painelId}>
          <InvoicesPanel card={card} />
        </div>
      )}
    </li>
  );
}
