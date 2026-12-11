import { useMemo, useState } from "react";
import { CalendarDays, CheckCircle2, ChevronLeft, ChevronRight, Clock, AlertTriangle, CalendarCheck } from "lucide-react";
import { Link } from "react-router";
import { friendlyError } from "@/api/errors";
import { Button } from "@/components/ui/Button";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { cn } from "@/lib/cn";
import { useBills, type BillItem, type BillStatus } from "./api";

const MESES = [
  "janeiro", "fevereiro", "março", "abril", "maio", "junho",
  "julho", "agosto", "setembro", "outubro", "novembro", "dezembro",
];

const STATUS_LABELS: Record<BillStatus, string> = {
  pendente: "Pendente",
  agendado: "Agendado",
  atrasado: "Atrasado",
  pago: "Pago",
};

const STATUS_STYLE: Record<BillStatus, { icon: typeof Clock; className: string }> = {
  pendente: { icon: Clock, className: "border-border text-fg" },
  agendado: { icon: CalendarCheck, className: "border-accent/50 text-accent" },
  atrasado: { icon: AlertTriangle, className: "border-destructive/50 text-destructive" },
  pago: { icon: CheckCircle2, className: "border-success/50 text-success" },
};

function competenciaAtual(): string {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}`;
}

function somarMes(competencia: string, delta: number): string {
  const [ano = 0, mes = 1] = competencia.split("-").map(Number);
  const total = ano * 12 + (mes - 1) + delta;
  return `${Math.floor(total / 12)}-${String((total % 12) + 1).padStart(2, "0")}`;
}

function nomeDoMes(competencia: string): string {
  const [ano = 0, mes = 1] = competencia.split("-").map(Number);
  return `${MESES[mes - 1]} de ${ano}`;
}

function dataBR(iso: string): string {
  const [ano, mes, dia] = iso.slice(0, 10).split("-");
  return `${dia}/${mes}/${ano}`;
}

function StatusBadge({ status }: { status: BillStatus }) {
  const { icon: Icon, className } = STATUS_STYLE[status];
  return (
    <span
      className={cn(
        "inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-xs font-medium",
        className,
      )}
    >
      <Icon className="h-3 w-3" aria-hidden="true" />
      {STATUS_LABELS[status]}
    </span>
  );
}

function Total({ label, cents, tone }: { label: string; cents: number; tone?: string }) {
  return (
    <div className="rounded-lg border border-border bg-surface p-4">
      <dt className="text-sm text-muted">{label}</dt>
      <dd className={cn("mt-1 text-xl font-semibold", tone)}>
        <MoneyValue cents={cents} />
      </dd>
    </div>
  );
}

function BillRow({ item }: { item: BillItem }) {
  const atrasado = item.status === "atrasado";
  return (
    <li className="flex flex-col gap-2 py-3 sm:flex-row sm:items-center sm:justify-between">
      <div className="min-w-0 space-y-1">
        <div className="flex flex-wrap items-center gap-2">
          <span className="font-medium">{item.descricao}</span>
          <StatusBadge status={item.status} />
          <span className="text-xs text-muted">
            {item.tipo === "receber" ? "A receber" : "A pagar"}
            {item.origem === "invoice" ? " · Fatura de cartão" : ""}
          </span>
        </div>
        {item.status === "agendado" && item.agendadoPara && (
          <p className="text-xs text-muted">Agendado para {dataBR(item.agendadoPara)}</p>
        )}
        {item.status === "pago" && item.pagoEm && (
          <p className="text-xs text-muted">Pago em {dataBR(item.pagoEm)}</p>
        )}
        {atrasado && (
          <p className="text-xs text-muted">
            {item.diasAtraso} {item.diasAtraso === 1 ? "dia" : "dias"} de atraso · multa{" "}
            <MoneyValue cents={item.multa} /> · juros <MoneyValue cents={item.juros} />
          </p>
        )}
        {item.origem === "invoice" && (
          <Link to="/cartoes" className="text-xs text-accent underline underline-offset-2">
            Ver fatura em Cartões
          </Link>
        )}
      </div>
      <div className="shrink-0 text-left sm:text-right">
        <div className="font-semibold">
          <MoneyValue cents={atrasado ? item.totalDevido : item.valor} />
        </div>
        {atrasado && (
          <div className="text-xs text-muted">
            Valor original <MoneyValue cents={item.valor} />
          </div>
        )}
      </div>
    </li>
  );
}

export default function BillsPage() {
  const [competencia, setCompetencia] = useState(competenciaAtual);
  const query = useBills(competencia);

  const grupos = useMemo(() => {
    const mapa = new Map<string, BillItem[]>();
    for (const item of query.data?.itens ?? []) {
      const dia = item.vencimento.slice(0, 10);
      mapa.set(dia, [...(mapa.get(dia) ?? []), item]);
    }
    return [...mapa.entries()].sort(([a], [b]) => a.localeCompare(b));
  }, [query.data]);

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Vencimentos</h1>
        <p className="text-sm text-muted">Contas e faturas do mês, por dia de vencimento.</p>
      </div>

      <div className="flex items-center gap-2" role="group" aria-label="Escolher mês">
        <Button
          variant="secondary"
          size="icon"
          aria-label="Mês anterior"
          onClick={() => setCompetencia((c) => somarMes(c, -1))}
        >
          <ChevronLeft className="h-4 w-4" aria-hidden="true" />
        </Button>
        <h2 className="min-w-40 text-center text-base font-semibold capitalize" aria-live="polite">
          {nomeDoMes(competencia)}
        </h2>
        <Button
          variant="secondary"
          size="icon"
          aria-label="Próximo mês"
          onClick={() => setCompetencia((c) => somarMes(c, 1))}
        >
          <ChevronRight className="h-4 w-4" aria-hidden="true" />
        </Button>
      </div>

      {query.isPending && <LoadingSkeleton lines={4} label="Carregando vencimentos" />}

      {query.isError && (
        <ErrorState
          title="Não foi possível carregar os vencimentos"
          message={friendlyError(query.error)}
          onRetry={() => query.refetch()}
        />
      )}

      {query.isSuccess && (
        <>
          <dl className="grid gap-3 sm:grid-cols-3" aria-label="Totais do mês">
            <Total label="A pagar" cents={query.data.aPagar} />
            <Total label="A receber" cents={query.data.aReceber} />
            <Total label="Em atraso" cents={query.data.atrasado} tone="text-destructive" />
          </dl>

          {grupos.length === 0 ? (
            <EmptyState
              icon={<CalendarDays className="h-5 w-5" aria-hidden="true" />}
              title="Nenhuma conta neste mês"
              description="Contas a pagar, a receber e faturas de cartão aparecem aqui."
            />
          ) : (
            <div className="space-y-4">
              {grupos.map(([dia, itens]) => (
                <section
                  key={dia}
                  aria-labelledby={`dia-${dia}`}
                  className="rounded-lg border border-border bg-surface px-4"
                >
                  <h3 id={`dia-${dia}`} className="border-b border-border py-2 text-sm font-semibold">
                    {dataBR(dia)}
                  </h3>
                  <ul className="divide-y divide-border">
                    {itens.map((item) => (
                      <BillRow key={`${item.origem}-${item.id}`} item={item} />
                    ))}
                  </ul>
                </section>
              ))}
            </div>
          )}
        </>
      )}
    </div>
  );
}
