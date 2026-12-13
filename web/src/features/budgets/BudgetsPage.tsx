import { useEffect, useMemo, useRef, useState, type FormEvent, type KeyboardEvent } from "react";
import { ChevronLeft, ChevronRight, PiggyBank } from "lucide-react";
import { friendlyError } from "@/api/errors";
import { Button } from "@/components/ui/Button";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { useToast } from "@/contexts/toast";
import { useDiscreteMode } from "@/contexts/discreteMode";
import { useValorOculto } from "./useValorOculto";
import { cn } from "@/lib/cn";
import { formatBRL, parseBRL } from "@/lib/money";
import { useCategoriesQuery } from "@/features/accounts/api";
import { Field } from "@/features/accounts/Field";
import {
  useAckBudget,
  useBudgetMonth,
  useDeleteBudget,
  useSaveBudget,
  type BudgetItem,
} from "./api";
import { BudgetYearTab } from "./BudgetYearTab";
import { Model503020Panel } from "./Model503020Panel";
import { SeasonalList } from "./SeasonalList";

function competenciaDe(data: Date): string {
  return `${data.getFullYear()}-${String(data.getMonth() + 1).padStart(2, "0")}`;
}

function partes(competencia: string): [number, number] {
  const [anoTexto, mesTexto] = competencia.split("-");
  return [Number(anoTexto ?? 0), Number(mesTexto ?? 1)];
}

function mesDeslocado(competencia: string, delta: number): string {
  const [ano, mes] = partes(competencia);
  const idx = ano * 12 + (mes - 1) + delta;
  return `${String(Math.floor(idx / 12)).padStart(4, "0")}-${String((idx % 12) + 1).padStart(2, "0")}`;
}

function rotuloDoMes(competencia: string): string {
  const [ano, mes] = partes(competencia);
  return new Intl.DateTimeFormat("pt-BR", { month: "long", year: "numeric" }).format(
    new Date(ano, mes - 1, 1),
  );
}

function limiarValido(limiar: number): limiar is 70 | 90 | 100 {
  return limiar === 70 || limiar === 90 || limiar === 100;
}

export default function BudgetsPage() {
  const [competencia, setCompetencia] = useState(() => competenciaDe(new Date()));
  const mesQuery = useBudgetMonth(competencia);
  const categoriesQuery = useCategoriesQuery();
  const salvar = useSaveBudget(competencia);
  const excluir = useDeleteBudget(competencia);
  const ack = useAckBudget(competencia);
  const { notify } = useToast();
  const { isDiscrete } = useDiscreteMode();

  const [editando, setEditando] = useState<BudgetItem | null>(null);
  const valorEdicao = useValorOculto(editando ? formatBRL(editando.orcado) : "");
  const [rolloverDigitado, setRolloverDigitado] = useState(false);
  const [erroValor, setErroValor] = useState<string | null>(null);
  const [novaCategoria, setNovaCategoria] = useState("");
  const [erroNovaCategoria, setErroNovaCategoria] = useState<string | null>(null);
  const [novoValor, setNovoValor] = useState("");
  const [novoRollover, setNovoRollover] = useState(false);
  const [erroNovoValor, setErroNovoValor] = useState<string | null>(null);
  const selectAdicionar = useRef<HTMLSelectElement>(null);
  const avisados = useRef(new Set<string>());
  const [aba, setAba] = useState<"mes" | "ano">("mes");
  const abaMes = useRef<HTMLButtonElement>(null);
  const abaAno = useRef<HTMLButtonElement>(null);

  const mes = mesQuery.data;
  const ano = partes(competencia)[0];

  const categoriasDeDespesa = useMemo(() => {
    const todas = categoriesQuery.data?.pages.flatMap((p) => p.items) ?? [];
    const comOrcamento = new Set((mes?.itens ?? []).map((item) => item.categoryId));
    return todas.filter((c) => c.kind === "expense" && !comOrcamento.has(c.id));
  }, [categoriesQuery.data, mes]);

  /* R4: mostra o aviso uma vez por (mês, categoria, limiar) e registra o ack.
     Sem a comparação `limiarAtual > limiarAvisado`, o aviso repetiria. */
  useEffect(() => {
    if (!mes) return;
    for (const item of mes.itens) {
      if (item.limiarAtual <= item.limiarAvisado || !limiarValido(item.limiarAtual)) continue;
      const chave = `${competencia}:${item.categoryId}:${item.limiarAtual}`;
      if (avisados.current.has(chave)) continue;
      avisados.current.add(chave);
      notify(`Você usou ${item.limiarAtual}% de ${item.categoryName}`);
      ack.mutate({ categoryId: item.categoryId, body: { threshold: item.limiarAtual } });
    }
  }, [mes, competencia, notify, ack]);

  function abrirEdicao(item: BudgetItem) {
    setEditando(item);
    valorEdicao.reiniciar();
    setRolloverDigitado(item.rollover);
    setErroValor(null);
  }

  /* WAI-ARIA tabs: setas trocam de aba e levam o foco junto. */
  function teclaAba(event: KeyboardEvent<HTMLButtonElement>) {
    if (event.key !== "ArrowLeft" && event.key !== "ArrowRight") return;
    event.preventDefault();
    const proxima = aba === "mes" ? "ano" : "mes";
    setAba(proxima);
    (proxima === "mes" ? abaMes : abaAno).current?.focus();
  }

  function submeterEdicao(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!editando) return;
    const centavos = parseBRL(valorEdicao.valor);
    if (centavos === null || centavos < 0) {
      setErroValor("Use um valor como 500,00.");
      return;
    }
    salvar.mutate(
      { categoryId: editando.categoryId, body: { amount: centavos, rollover: rolloverDigitado } },
      {
        onSuccess: () => {
          setEditando(null);
          notify(`Orçamento de ${editando.categoryName} atualizado`);
        },
        onError: () => setErroValor(friendlyError(null)),
      },
    );
  }

  function submeterNova(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!novaCategoria) {
      setErroNovaCategoria("Escolha uma categoria.");
      return;
    }
    setErroNovaCategoria(null);
    const centavos = parseBRL(novoValor);
    if (centavos === null || centavos < 0) {
      setErroNovoValor("Use um valor como 500,00.");
      return;
    }
    salvar.mutate(
      { categoryId: novaCategoria, body: { amount: centavos, rollover: novoRollover } },
      {
        onSuccess: () => {
          setNovaCategoria("");
          setNovoValor("");
          setNovoRollover(false);
          notify("Orçamento criado");
        },
        onError: () => setErroNovoValor(friendlyError(null)),
      },
    );
  }

  const cabecalho = (
    <div className="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Orçamento do mês</h1>
        <p className="text-sm text-muted">
          Envelopes por categoria, gasto do mês e aviso ao passar de 70, 90 ou 100%.
        </p>
      </div>
      <div className="flex items-center gap-2">
        <Button
          variant="secondary"
          size="icon"
          aria-label="Mês anterior"
          onClick={() => {
            setEditando(null);
            setCompetencia((atual) => mesDeslocado(atual, -1));
          }}
        >
          <ChevronLeft className="h-4 w-4" aria-hidden="true" />
        </Button>
        <span className="min-w-40 text-center text-sm font-medium capitalize">
          {rotuloDoMes(competencia)}
        </span>
        <Button
          variant="secondary"
          size="icon"
          aria-label="Próximo mês"
          onClick={() => {
            setEditando(null);
            setCompetencia((atual) => mesDeslocado(atual, 1));
          }}
        >
          <ChevronRight className="h-4 w-4" aria-hidden="true" />
        </Button>
      </div>
    </div>
  );

  if (mesQuery.isError || mesQuery.isPending || !mes) {
    return (
      <div className="space-y-6">
        {cabecalho}
        {mesQuery.isError ? (
          <ErrorState
            message={friendlyError(mesQuery.error)}
            onRetry={() => void mesQuery.refetch()}
          />
        ) : (
          <LoadingSkeleton lines={6} label="Carregando orçamento" />
        )}
      </div>
    );
  }

  const pendente = salvar.isPending;

  return (
    <div className="space-y-6">
      {cabecalho}

      <div
        role="tablist"
        aria-label="Visões do orçamento"
        className="flex gap-1 border-b border-border"
      >
        <button
          ref={abaMes}
          type="button"
          role="tab"
          id="aba-mes"
          aria-selected={aba === "mes"}
          aria-controls="painel-mes"
          tabIndex={aba === "mes" ? 0 : -1}
          onClick={() => setAba("mes")}
          onKeyDown={teclaAba}
          className={cn(
            "border-b-2 px-3 py-2 text-sm font-medium",
            aba === "mes" ? "border-accent text-foreground" : "border-transparent text-muted",
          )}
        >
          Mês
        </button>
        <button
          ref={abaAno}
          type="button"
          role="tab"
          id="aba-ano"
          aria-selected={aba === "ano"}
          aria-controls="painel-ano"
          tabIndex={aba === "ano" ? 0 : -1}
          onClick={() => setAba("ano")}
          onKeyDown={teclaAba}
          className={cn(
            "border-b-2 px-3 py-2 text-sm font-medium",
            aba === "ano" ? "border-accent text-foreground" : "border-transparent text-muted",
          )}
        >
          Ano
        </button>
      </div>

      <div
        role="tabpanel"
        id="painel-mes"
        aria-labelledby="aba-mes"
        hidden={aba === "ano"}
        className="space-y-6"
      >
      <dl className="grid gap-3 sm:grid-cols-3">
        <div className="rounded-lg border border-border bg-surface p-4">
          <dt className="text-xs uppercase tracking-wide text-muted">Renda do mês</dt>
          <dd className="mt-1 text-lg font-semibold">
            <MoneyValue cents={mes.renda} />
          </dd>
        </div>
        <div className="rounded-lg border border-border bg-surface p-4">
          <dt className="text-xs uppercase tracking-wide text-muted">Orçado total</dt>
          <dd className="mt-1 text-lg font-semibold">
            <MoneyValue cents={mes.orcadoTotal} />
          </dd>
        </div>
        <div className="rounded-lg border border-border bg-surface p-4">
          <dt className="text-xs uppercase tracking-wide text-muted">Falta distribuir</dt>
          <dd className="mt-1 text-lg font-semibold">
            <MoneyValue cents={mes.faltaDistribuir} />
          </dd>
        </div>
      </dl>

      {mes.itens.length === 0 ? (
        <EmptyState
          icon={<PiggyBank className="h-5 w-5" aria-hidden="true" />}
          title="Nenhum orçamento neste mês"
          description="Defina quanto quer gastar em cada categoria para acompanhar o envelope."
          action={
            <Button variant="secondary" onClick={() => selectAdicionar.current?.focus()}>
              Criar orçamento
            </Button>
          }
        />
      ) : (
        <ul className="space-y-3" aria-label="Orçamentos por categoria">
          {mes.itens.map((item) => {
            const percentualVisivel = Math.min(Math.max(item.percentual, 0), 100);
            const estourou = item.percentual >= 100;
            return (
              <li
                key={item.categoryId}
                className="rounded-lg border border-border bg-surface p-4 space-y-3"
              >
                <div className="flex flex-wrap items-start justify-between gap-2">
                  <div>
                    <h2 className="text-base font-semibold">{item.categoryName}</h2>
                    {item.rollover && (
                      <span className="mt-1 inline-flex rounded-full border border-accent/40 bg-surface-elevated px-2 py-0.5 text-xs font-medium">
                        Envelope
                      </span>
                    )}
                  </div>
                  <Button
                    variant="secondary"
                    size="sm"
                    aria-label={`Editar orçamento de ${item.categoryName}`}
                    onClick={() => abrirEdicao(item)}
                  >
                    Editar
                  </Button>
                </div>

                <dl className="grid grid-cols-3 gap-2 text-sm">
                  <div>
                    <dt className="text-muted">Orçado</dt>
                    <dd className="font-medium">
                      <MoneyValue cents={item.orcado} />
                    </dd>
                  </div>
                  <div>
                    <dt className="text-muted">Gasto</dt>
                    <dd className="font-medium">
                      <MoneyValue cents={item.gasto} />
                    </dd>
                  </div>
                  <div>
                    <dt className="text-muted">Disponível</dt>
                    <dd className="font-medium">
                      <MoneyValue cents={item.disponivel} />
                    </dd>
                  </div>
                </dl>

                <div className="flex items-center gap-3">
                  <div
                    role="progressbar"
                    aria-label={`Uso do orçamento de ${item.categoryName}`}
                    aria-valuemin={0}
                    aria-valuemax={100}
                    aria-valuenow={percentualVisivel}
                    className="h-2 flex-1 overflow-hidden rounded-full bg-surface-elevated"
                  >
                    <div
                      className={cn(
                        "h-full rounded-full",
                        estourou ? "bg-destructive" : "bg-accent",
                      )}
                      style={{ width: `${percentualVisivel}%` }}
                    />
                  </div>
                  <span className="w-12 text-right text-sm tabular-nums">{item.percentual}%</span>
                </div>

                {editando?.categoryId === item.categoryId && (
                  <form
                    aria-label={`Editar orçamento de ${item.categoryName}`}
                    className="space-y-3 border-t border-border pt-3"
                    onSubmit={submeterEdicao}
                  >
                    <Field
                      label="Novo valor"
                      htmlFor={`orcamento-valor-${item.categoryId}`}
                      error={erroValor ?? undefined}
                    >
                      <input
                        key={valorEdicao.chaveDoCampo}
                        id={`orcamento-valor-${item.categoryId}`}
                        className={FIELD_INPUT}
                        inputMode="decimal"
                        autoFocus={!valorEdicao.modoMudou}
                        value={valorEdicao.valor}
                        placeholder={isDiscrete ? "Informe o novo valor" : undefined}
                        onChange={(e) => valorEdicao.digitar(e.target.value)}
                        aria-invalid={erroValor ? true : undefined}
                        aria-describedby={
                          [
                            erroValor ? `orcamento-valor-${item.categoryId}-error` : "",
                            valorEdicao.dica ? `orcamento-valor-${item.categoryId}-dica` : "",
                          ]
                            .join(" ")
                            .trim() || undefined
                        }
                      />
                      <p
                        id={`orcamento-valor-${item.categoryId}-dica`}
                        role="status"
                        className="mt-1 text-xs text-fg"
                      >
                        {valorEdicao.dica}
                      </p>
                    </Field>
                    <div className="flex items-center gap-2 text-sm">
                      <input
                        id={`orcamento-envelope-${item.categoryId}`}
                        type="checkbox"
                        checked={rolloverDigitado}
                        onChange={(e) => setRolloverDigitado(e.target.checked)}
                      />
                      <label htmlFor={`orcamento-envelope-${item.categoryId}`}>
                        Envelope (leva a sobra para o próximo mês)
                      </label>
                    </div>
                    <div className="flex flex-wrap gap-2">
                      <Button type="submit" size="sm" disabled={pendente}>
                        Salvar
                      </Button>
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onClick={() => setEditando(null)}
                      >
                        Cancelar
                      </Button>
                      <Button
                        type="button"
                        variant="destructive"
                        size="sm"
                        disabled={pendente}
                        onClick={() => {
                          excluir.mutate(item.categoryId, {
                            onSuccess: () => {
                              setEditando(null);
                              notify(`Orçamento de ${item.categoryName} removido`);
                            },
                          });
                        }}
                      >
                        Remover
                      </Button>
                    </div>
                  </form>
                )}
              </li>
            );
          })}
        </ul>
      )}

      {mes.provisoes.length > 0 && (
        <section aria-labelledby="provisoes-titulo" className="space-y-2">
          <h2 id="provisoes-titulo" className="text-base font-semibold">
            Guardar para despesas sazonais
          </h2>
          <ul className="space-y-1" aria-label="Provisões de despesas sazonais">
            {mes.provisoes.map((provisao) => (
              <li
                key={provisao.seasonalExpenseId}
                className="flex items-center justify-between gap-2 rounded-lg border border-border bg-surface px-3 py-2 text-sm"
              >
                <span>Guardar para {provisao.name}</span>
                <MoneyValue cents={provisao.amount} className="font-medium" />
              </li>
            ))}
          </ul>
        </section>
      )}

      {categoriasDeDespesa.length > 0 && (
        <form
          aria-label="Adicionar orçamento"
          className="space-y-3 rounded-lg border border-dashed border-border bg-surface p-4"
          onSubmit={submeterNova}
        >
          <h2 className="text-base font-semibold">Adicionar categoria</h2>
          <div className="grid gap-3 sm:grid-cols-2">
            <Field
              label="Categoria"
              htmlFor="orcamento-nova-categoria"
              error={erroNovaCategoria ?? undefined}
            >
              <select
                id="orcamento-nova-categoria"
                ref={selectAdicionar}
                className={FIELD_INPUT}
                value={novaCategoria}
                aria-invalid={erroNovaCategoria ? true : undefined}
                aria-describedby={erroNovaCategoria ? "orcamento-nova-categoria-error" : undefined}
                onChange={(e) => {
                  setNovaCategoria(e.target.value);
                  setErroNovaCategoria(null);
                }}
              >
                <option value="">Escolha uma categoria de despesa</option>
                {categoriasDeDespesa.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
              </select>
            </Field>
            <Field label="Valor" htmlFor="orcamento-novo-valor" error={erroNovoValor ?? undefined}>
              <input
                id="orcamento-novo-valor"
                className={FIELD_INPUT}
                inputMode="decimal"
                value={novoValor}
                onChange={(e) => setNovoValor(e.target.value)}
                aria-invalid={erroNovoValor ? true : undefined}
              />
            </Field>
          </div>
          <div className="flex items-center gap-2 text-sm">
            <input
              id="orcamento-novo-envelope"
              type="checkbox"
              checked={novoRollover}
              onChange={(e) => setNovoRollover(e.target.checked)}
            />
            <label htmlFor="orcamento-novo-envelope">
              Envelope (leva a sobra para o próximo mês)
            </label>
          </div>
          <Button type="submit" size="sm" disabled={pendente || !novaCategoria}>
            Adicionar
          </Button>
        </form>
      )}
      </div>

      {aba === "ano" && (
        <div role="tabpanel" id="painel-ano" aria-labelledby="aba-ano" className="space-y-6">
          <BudgetYearTab ano={ano} />
          <Model503020Panel competencia={competencia} />
          <SeasonalList />
        </div>
      )}
    </div>
  );
}
