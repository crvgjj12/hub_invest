import { useRef } from "react";
import { Repeat } from "lucide-react";
import { Button } from "@/components/ui/Button";
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/Card";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { useToast } from "@/contexts/toast";
import {
  friendlyError,
  isNotImplemented,
  useSetSubscriptionMark,
  useSubscriptionsQuery,
  type Subscription,
  type SubscriptionList,
  type SubscriptionMark,
} from "./api";

type Marcar = (item: Subscription, status: SubscriptionMark["status"]) => void;

export default function SubscriptionsPage() {
  const query = useSubscriptionsQuery();
  const mark = useSetSubscriptionMark();
  const toast = useToast();
  const titulo = useRef<HTMLHeadingElement>(null);

  const marcar: Marcar = (item, status) => {
    // o item pode trocar de grupo e o botão sumir: o foco não pode cair no nada
    if (status === "ignored" || item.status === "ignored") titulo.current?.focus();
    mark
      .mutateAsync({ key: item.key, status })
      .then(() => toast.notify("Marcação salva.", "success"))
      .catch((error: unknown) =>
        toast.notify(`Não deu para salvar, nada mudou. ${friendlyError(error)}`, "error"),
      );
  };

  return (
    <div className="space-y-6">
      <div>
        <h1 ref={titulo} tabIndex={-1} className="text-2xl font-semibold tracking-tight">
          Assinaturas
        </h1>
        <p className="text-sm text-muted">
          O app só aponta. Para cancelar, fale com a empresa.
        </p>
      </div>

      {query.isPending && <LoadingSkeleton lines={4} label="Carregando assinaturas" />}

      {query.isError && isNotImplemented(query.error) && (
        <EmptyState
          icon={<Repeat className="h-5 w-5" aria-hidden="true" />}
          title="Recurso em implementação"
          description="A detecção automática de assinaturas ainda não está disponível nesta versão."
        />
      )}

      {query.isError && !isNotImplemented(query.error) && (
        <ErrorState
          title="Não foi possível carregar as assinaturas"
          message={friendlyError(query.error)}
          onRetry={() => query.refetch()}
        />
      )}

      {query.data && query.data.items.length === 0 && (
        <EmptyState
          icon={<Repeat className="h-5 w-5" aria-hidden="true" />}
          title="Nenhuma assinatura por enquanto"
          description="Ainda não achamos cobranças que se repetem. Elas aparecem depois de 3 meses seguidos."
        />
      )}

      {query.data && query.data.items.length > 0 && (
        <Conteudo dados={query.data} marcar={marcar} />
      )}
    </div>
  );
}

function Conteudo({ dados, marcar }: { dados: SubscriptionList; marcar: Marcar }) {
  const ignoradas = dados.items.filter((i) => i.status === "ignored");
  const canceladas = dados.items.filter((i) => i.status !== "ignored" && !i.ativa);
  const ativas = dados.items.filter((i) => i.status !== "ignored" && i.ativa);
  const totais = [
    { rotulo: "Por mês", valor: dados.totalMensal },
    { rotulo: "Por ano", valor: dados.totalAnual },
    { rotulo: "Marcadas sem uso (por mês)", valor: dados.totalSemUso },
  ];
  return (
    <>
      <dl className="grid gap-3 sm:grid-cols-3">
        {totais.map((t) => (
          <Card key={t.rotulo} className="p-4">
            <dt className="text-sm text-muted">{t.rotulo}</dt>
            <dd className="text-2xl font-semibold">
              <MoneyValue cents={t.valor} />
            </dd>
          </Card>
        ))}
      </dl>

      <Card>
        <CardHeader>
          <CardTitle>Ativas</CardTitle>
        </CardHeader>
        <CardContent>
          {ativas.length > 0 ? (
            <Lista nome="Assinaturas ativas" itens={ativas} marcar={marcar} />
          ) : (
            <p className="text-sm text-muted">Nenhuma assinatura ativa.</p>
          )}
        </CardContent>
      </Card>

      <Grupo titulo="Parece cancelada" itens={canceladas} marcar={marcar} />
      <Grupo titulo="Não são assinaturas" itens={ignoradas} marcar={marcar} />
    </>
  );
}

function Grupo({ titulo, itens, marcar }: { titulo: string; itens: Subscription[]; marcar: Marcar }) {
  if (itens.length === 0) return null;
  return (
    <details className="rounded-lg border border-border bg-surface p-4">
      <summary className="cursor-pointer py-2 font-semibold">
        {titulo} ({itens.length})
      </summary>
      <div className="pt-3">
        <Lista nome={titulo} itens={itens} marcar={marcar} />
      </div>
    </details>
  );
}

function Lista({ nome, itens, marcar }: { nome: string; itens: Subscription[]; marcar: Marcar }) {
  return (
    <ul aria-label={nome} className="divide-y divide-border rounded-lg border border-border">
      {itens.map((item) => (
        <Linha key={item.key} item={item} marcar={marcar} />
      ))}
    </ul>
  );
}

function textoDoAlerta({ code, variacaoBp, quantidade }: Subscription["alerts"][number]): string {
  if (code === "reajuste") {
    // sem o percentual da API não se inventa 0%
    if (variacaoBp === undefined) return "Subiu de preço";
    return `Subiu ${(variacaoBp / 100).toLocaleString("pt-BR", { maximumFractionDigits: 2 })}%`;
  }
  return quantidade === undefined
    ? "Cobrada mais de uma vez neste mês"
    : `Cobrada ${quantidade} vezes neste mês`;
}

/** `AAAA-MM-DD` sem passar por Date: não muda de dia por fuso. */
function dataBR(data: string): string {
  return data.split("-").reverse().join("/");
}

function Linha({ item, marcar }: { item: Subscription; marcar: Marcar }) {
  return (
    <li className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
      <div className="min-w-0 space-y-1">
        <p className="break-words font-medium">{item.rotulo}</p>
        <p className="text-sm text-muted">
          <MoneyValue cents={item.ultimoValor} className="text-fg" /> · última cobrança em{" "}
          {dataBR(item.ultimaCobranca)}
        </p>
        {(item.alerts.length > 0 || item.status === "unused") && (
          <ul aria-label={`Avisos de ${item.rotulo}`} className="flex flex-wrap gap-2 text-sm">
            {item.alerts.map((alerta) => (
              <li key={alerta.code} className="rounded border border-border px-2 py-0.5">
                <span aria-hidden="true">⚠ </span>
                {textoDoAlerta(alerta)}
              </li>
            ))}
            {item.status === "unused" && (
              <li className="rounded border border-border px-2 py-0.5">Marcada sem uso</li>
            )}
          </ul>
        )}
      </div>
      <div className="flex flex-wrap gap-2">
        {item.status !== "normal" && (
          <Button
            variant="secondary"
            size="sm"
            onClick={() => marcar(item, "normal")}
            aria-label={`Desfazer marcação de ${item.rotulo}`}
          >
            Desfazer
          </Button>
        )}
        {item.status === "normal" && (
          <Button
            variant="secondary"
            size="sm"
            onClick={() => marcar(item, "unused")}
            aria-label={`Não uso mais: ${item.rotulo}`}
          >
            Não uso mais
          </Button>
        )}
        {item.status !== "ignored" && (
          <Button
            variant="ghost"
            size="sm"
            onClick={() => marcar(item, "ignored")}
            aria-label={`Não é assinatura: ${item.rotulo}`}
          >
            Não é assinatura
          </Button>
        )}
      </div>
    </li>
  );
}
