import { useMemo, useRef, useState } from "react";
import { ArrowLeftRight, Plus } from "lucide-react";
import { Button } from "@/components/ui/Button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/Card";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { cn } from "@/lib/cn";
import {
  friendlyError,
  isCursorInvalido,
  useTransactionsQuery,
  type Transaction,
  type TransactionKind,
  type TransactionStatus,
} from "./api";
import { TaxDocumentControl } from "@/features/tax/TaxDocumentControl";
import { AttachmentsPanel } from "./AttachmentsPanel";
import { BatchActions } from "./BatchActions";
import { TransactionForm } from "./TransactionForm";
import { CancelInstallmentButton } from "./CancelInstallmentButton";
import { TRANSACTION_KIND_LABELS, TRANSACTION_STATUS_LABELS } from "./labels";

const TRANSACTION_KINDS = Object.keys(TRANSACTION_KIND_LABELS) as TransactionKind[];
const TRANSACTION_STATUSES = Object.keys(TRANSACTION_STATUS_LABELS) as TransactionStatus[];

export default function TransactionsPage() {
  const [competencia, setCompetencia] = useState("");
  const [kind, setKind] = useState<TransactionKind | "">("");
  const [status, setStatus] = useState<TransactionStatus | "">("");
  const [creating, setCreating] = useState(false);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const competenciaRef = useRef<HTMLInputElement>(null);

  const query = useTransactionsQuery({ competencia, kind, status });
  const transactions = useMemo(
    () => query.data?.pages.flatMap((page) => page.items) ?? [],
    [query.data],
  );

  const allSelected = transactions.length > 0 && transactions.every((t) => selected.has(t.id));

  function toggleOne(id: string) {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  }

  function togglePage() {
    setSelected((prev) => {
      const next = new Set(prev);
      if (allSelected) transactions.forEach((t) => next.delete(t.id));
      else transactions.forEach((t) => next.add(t.id));
      return next;
    });
  }

  const hasFilters = Boolean(competencia || kind || status);

  function clearFilters() {
    setCompetencia("");
    setKind("");
    setStatus("");
    competenciaRef.current?.focus();
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Transações</h1>
          <p className="text-sm text-muted">Receitas, despesas, estornos e transferências.</p>
        </div>
        {!creating && (
          <Button onClick={() => setCreating(true)}>
            <Plus className="h-4 w-4" aria-hidden="true" />
            Novo lançamento
          </Button>
        )}
      </div>
      {creating && <TransactionForm onDone={() => setCreating(false)} />}

      <Card>
        <CardHeader className="space-y-4">
          <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <CardTitle>Lançamentos</CardTitle>
              <CardDescription>Movimentações registradas nas contas e cartões.</CardDescription>
            </div>
            {hasFilters && (
              <Button variant="secondary" size="sm" onClick={clearFilters}>
                Limpar filtros
              </Button>
            )}
          </div>

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-3">
            <div className="space-y-1">
              <label htmlFor="tx-filter-competencia" className="block text-xs font-medium text-muted">
                Competência
              </label>
              <input
                ref={competenciaRef}
                id="tx-filter-competencia"
                type="month"
                value={competencia}
                onChange={(e) => setCompetencia(e.target.value)}
                className={FIELD_INPUT}
              />
            </div>

            <div className="space-y-1">
              <label htmlFor="tx-filter-kind" className="block text-xs font-medium text-muted">
                Tipo
              </label>
              <select
                id="tx-filter-kind"
                value={kind}
                onChange={(e) => setKind(e.target.value as TransactionKind | "")}
                className={FIELD_INPUT}
              >
                <option value="">Todos os tipos</option>
                {TRANSACTION_KINDS.map((value) => (
                  <option key={value} value={value}>
                    {TRANSACTION_KIND_LABELS[value]}
                  </option>
                ))}
              </select>
            </div>

            <div className="space-y-1">
              <label htmlFor="tx-filter-status" className="block text-xs font-medium text-muted">
                Status
              </label>
              <select
                id="tx-filter-status"
                value={status}
                onChange={(e) => setStatus(e.target.value as TransactionStatus | "")}
                className={FIELD_INPUT}
              >
                <option value="">Todos os status</option>
                {TRANSACTION_STATUSES.map((value) => (
                  <option key={value} value={value}>
                    {TRANSACTION_STATUS_LABELS[value]}
                  </option>
                ))}
              </select>
            </div>
          </div>
        </CardHeader>

        <CardContent className="space-y-4">
          {query.isPending && <LoadingSkeleton lines={4} label="Carregando transações" />}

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

          {query.isSuccess && transactions.length === 0 && (
            <EmptyState
              icon={<ArrowLeftRight className="h-5 w-5" aria-hidden="true" />}
              title="Nenhuma transação registrada"
              description={
                hasFilters
                  ? "Nenhuma transação corresponde aos filtros selecionados."
                  : "Quando houver lançamentos, eles aparecerão aqui."
              }
              action={
                hasFilters ? (
                  <Button variant="secondary" size="sm" onClick={clearFilters}>
                    Limpar filtros
                  </Button>
                ) : undefined
              }
            />
          )}

          {transactions.length > 0 && (
            <label className="flex items-center gap-2 text-sm text-fg">
              <input
                type="checkbox"
                checked={allSelected}
                onChange={togglePage}
                className="h-4 w-4"
              />
              Selecionar página
            </label>
          )}

          {transactions.length > 0 && (
            <ul
              aria-label="Lista de transações"
              className="divide-y divide-border rounded-lg border border-border"
            >
              {transactions.map((tx) => (
                <TransactionRow
                  key={tx.id}
                  transaction={tx}
                  selected={selected.has(tx.id)}
                  onToggle={() => toggleOne(tx.id)}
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
      </Card>
      {selected.size > 0 && (
        <BatchActions selectedIds={[...selected]} onClear={() => setSelected(new Set())} />
      )}
    </div>
  );
}

function TransactionRow({
  transaction,
  selected,
  onToggle,
}: {
  transaction: Transaction;
  selected: boolean;
  onToggle: () => void;
}) {
  const [showAttachments, setShowAttachments] = useState(false);
  const isPositive = transaction.kind === "income" || transaction.kind === "refund";
  const label = transaction.description?.trim() || TRANSACTION_KIND_LABELS[transaction.kind];

  return (
    <li className="space-y-3 p-4">
      <div className="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <div className="flex min-w-0 items-start gap-3">
          <input
            type="checkbox"
            checked={selected}
            onChange={onToggle}
            aria-label={`Selecionar ${label}`}
            className="mt-1 h-4 w-4"
          />
          <div className="min-w-0 space-y-1">
            <div className="flex flex-wrap items-center gap-2">
              <p className="font-medium text-fg">{label}</p>
              <span className="rounded bg-surface-elevated px-2 py-0.5 text-xs text-muted">
                {TRANSACTION_KIND_LABELS[transaction.kind]}
              </span>
              <span className="rounded bg-surface-elevated px-2 py-0.5 text-xs text-muted">
                {TRANSACTION_STATUS_LABELS[transaction.status]}
              </span>
            </div>
            <p className="text-xs text-muted">
              Data: {transaction.date} · Competência: {transaction.competencia}
            </p>
          </div>
        </div>
        <div className="flex items-center gap-3">
          <Button
            variant="ghost"
            size="sm"
            aria-expanded={showAttachments}
            onClick={() => setShowAttachments((v) => !v)}
          >
            Anexos<span className="sr-only"> de {label}</span>
          </Button>
          <div
            className={cn(
              "text-sm font-semibold tabular-nums sm:text-right",
              isPositive ? "text-success" : "text-fg",
            )}
          >
            <MoneyValue cents={transaction.amount} />
          </div>
        </div>
      </div>
      {showAttachments && (
        <>
          <AttachmentsPanel transactionId={transaction.id} />
          <TaxDocumentControl transactionId={transaction.id} occurredOn={transaction.date} />
        </>
      )}
      {transaction.installmentPlanId && (
        <CancelInstallmentButton planId={transaction.installmentPlanId} label={label} />
      )}
    </li>
  );
}
