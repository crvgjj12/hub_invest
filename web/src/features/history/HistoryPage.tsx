import { History } from "lucide-react";
import { useState } from "react";
import { friendlyError } from "@/api/errors";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/Card";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { useDiscreteMode } from "@/contexts/discreteMode";
import { useAccountsQuery } from "@/features/accounts/api";
import { useCards } from "@/features/cards/api";
import { cn } from "@/lib/cn";
import { useHistoryMonths, useMonthSummary, type HistoryMonth } from "./api";

const MESES = 24;

const NOMES_DOS_MESES = [
  "janeiro", "fevereiro", "março", "abril", "maio", "junho",
  "julho", "agosto", "setembro", "outubro", "novembro", "dezembro",
];

function nomeDoMes(competencia: string) {
  const [ano, mes] = competencia.split("-");
  return `${NOMES_DOS_MESES[Number(mes) - 1] ?? mes} de ${ano}`;
}

function intervalo(hoje = new Date()) {
  const competencia = (d: Date) =>
    `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}`;
  return {
    from: competencia(new Date(hoje.getFullYear(), hoje.getMonth() - (MESES - 1), 1)),
    to: competencia(hoje),
  };
}

/* O contrato devolve 0 também quando não há mês anterior para comparar. */
function variacao(bp: number) {
  if (bp === 0) return "sem variação ou sem base de comparação";
  const pct = (Math.abs(bp) / 100).toLocaleString("pt-BR", { maximumFractionDigits: 2 });
  return `${bp > 0 ? "subiu" : "caiu"} ${pct}% em relação ao mês anterior`;
}

export default function HistoryPage() {
  const [filtro, setFiltro] = useState("");
  const [escolhido, setEscolhido] = useState<string>();
  const [tipo, id] = filtro.split(":");
  const meses = useHistoryMonths({
    ...intervalo(),
    ...(tipo === "conta" ? { accountId: id } : {}),
    ...(tipo === "cartao" ? { cardId: id } : {}),
  });
  const contas = useAccountsQuery(true);
  const cartoes = useCards();

  const lista = [...(meses.data?.months ?? [])].sort((a, b) =>
    b.competencia.localeCompare(a.competencia),
  );
  const selecionado = (lista.find((m) => m.competencia === escolhido) ?? lista[0])?.competencia;

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Histórico</h1>
        <p className="text-sm text-muted">Meses com movimento nos últimos {MESES} meses.</p>
      </div>

      <div className="max-w-sm space-y-1">
        <label htmlFor="historico-filtro" className="text-sm font-medium">
          Conta ou cartão
        </label>
        <select
          id="historico-filtro"
          className={FIELD_INPUT}
          value={filtro}
          onChange={(e) => setFiltro(e.target.value)}
        >
          <option value="">Todas as contas e cartões</option>
          <optgroup label="Contas">
            {contas.data?.pages.flatMap((p) => p.items).map((c) => (
              <option key={c.id} value={`conta:${c.id}`}>
                {c.name}
              </option>
            ))}
          </optgroup>
          <optgroup label="Cartões">
            {cartoes.data?.pages.flatMap((p) => p.items).map((c) => (
              <option key={c.id} value={`cartao:${c.id}`}>
                {c.name}
              </option>
            ))}
          </optgroup>
        </select>
        {(contas.isError || cartoes.isError) && (
          <p role="alert" className="text-sm text-destructive">
            Não foi possível carregar todas as opções do filtro.
          </p>
        )}
      </div>

      {meses.isPending && <LoadingSkeleton lines={4} label="Carregando histórico" />}
      {meses.isError && (
        <ErrorState message={friendlyError(meses.error)} onRetry={() => void meses.refetch()} />
      )}
      {meses.isSuccess && !selecionado && (
        <EmptyState
          icon={<History className="h-5 w-5" aria-hidden="true" />}
          title="Nenhum histórico consolidado no período"
          description="Lance ou importe transações para ver os meses aqui."
        />
      )}

      {selecionado && (
        <div className="grid grid-cols-1 gap-4 xl:grid-cols-2 xl:items-start">
          <ul aria-label="Linha do tempo mensal" className="space-y-3">
            {lista.map((mes) => (
              <li key={mes.competencia}>
                <Mes
                  mes={mes}
                  ativo={mes.competencia === selecionado}
                  onSelecionar={() => setEscolhido(mes.competencia)}
                />
              </li>
            ))}
          </ul>
          <Resumo competencia={selecionado} filtrado={filtro !== ""} />
        </div>
      )}
    </div>
  );
}

function Mes({
  mes,
  ativo,
  onSelecionar,
}: {
  mes: HistoryMonth;
  ativo: boolean;
  onSelecionar: () => void;
}) {
  return (
    <button
      type="button"
      aria-pressed={ativo}
      onClick={onSelecionar}
      className={cn(
        "w-full cursor-pointer rounded-2xl border bg-surface p-4 text-left text-sm",
        "focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-accent",
        ativo ? "border-accent bg-accent-soft" : "border-border-control",
      )}
    >
      <span className="block font-semibold first-letter:uppercase">
        {nomeDoMes(mes.competencia)}
      </span>
      <span className="mt-2 flex flex-wrap gap-x-4 gap-y-1">
        <span>
          Receitas <MoneyValue cents={mes.receitas} />
        </span>
        <span>
          Despesas <MoneyValue cents={mes.despesas} />
        </span>
        <span>
          Saldo <MoneyValue cents={mes.saldo} />
        </span>
      </span>
      {mes.topCategorias.length > 0 && (
        <span className="mt-2 block text-muted">
          Maiores gastos: {mes.topCategorias.map((c) => c.name ?? "Sem nome").join(", ")}
        </span>
      )}
    </button>
  );
}

function Resumo({ competencia, filtrado }: { competencia: string; filtrado: boolean }) {
  const { isDiscrete } = useDiscreteMode();
  const resumo = useMonthSummary(competencia);
  const dados = resumo.data;

  return (
    <Card aria-labelledby="historico-resumo">
      <CardHeader>
        <CardTitle id="historico-resumo">Resumo de {nomeDoMes(competencia)}</CardTitle>
        {filtrado && (
          <p className="text-sm text-muted">O resumo considera todas as contas e cartões.</p>
        )}
      </CardHeader>
      <CardContent className="space-y-4 text-sm">
        {resumo.isPending && <LoadingSkeleton lines={3} label="Carregando resumo do mês" />}
        {resumo.isError && (
          <ErrorState message={friendlyError(resumo.error)} onRetry={() => void resumo.refetch()} />
        )}
        {dados && (
          <>
            <dl className="space-y-2">
              <div>
                <dt className="text-muted">Receitas</dt>
                <dd>
                  <MoneyValue cents={dados.receitas} className="font-semibold" />,{" "}
                  {variacao(dados.comparacaoMesAnterior.receitasBp)}
                </dd>
              </div>
              <div>
                <dt className="text-muted">Despesas</dt>
                <dd>
                  <MoneyValue cents={dados.despesas} className="font-semibold" />,{" "}
                  {variacao(dados.comparacaoMesAnterior.despesasBp)}
                </dd>
              </div>
              <div>
                <dt className="text-muted">Sobra</dt>
                <dd>
                  <MoneyValue cents={dados.sobra} className="font-semibold" />
                </dd>
              </div>
              <div>
                <dt className="text-muted">Média dos 3 meses anteriores</dt>
                <dd>
                  Receitas <MoneyValue cents={dados.media3Meses.receitas} />, despesas{" "}
                  <MoneyValue cents={dados.media3Meses.despesas} />
                </dd>
              </div>
            </dl>

            <h3 className="font-semibold">Despesas por categoria</h3>
            {dados.porCategoria.length === 0 ? (
              <p className="text-muted">Nenhuma despesa com categoria neste mês.</p>
            ) : (
              <ul className="space-y-1">
                {dados.porCategoria.map((c) => (
                  <li key={c.categoryId} className="flex justify-between gap-3">
                    <span>{c.name ?? "Sem nome"}</span>
                    <MoneyValue cents={c.amount} />
                  </li>
                ))}
              </ul>
            )}

            <h3 className="font-semibold">Observações do mês</h3>
            {dados.insights.length === 0 ? (
              <p className="text-muted">Ainda não há observações automáticas para este mês.</p>
            ) : (
              <ul className="list-disc space-y-1 pl-5">
                {dados.insights.map((i) => (
                  <li key={i.code + i.texto}>
                    {/* A frase vem pronta do servidor e pode trazer valores. */}
                    {isDiscrete ? i.texto.replace(/R\$\s*-?[\d.,]*\d/g, "R$ •••••") : i.texto}
                  </li>
                ))}
              </ul>
            )}
          </>
        )}
      </CardContent>
    </Card>
  );
}
