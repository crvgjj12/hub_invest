import { useMemo, useState, type FormEvent } from "react";
import { CalendarClock } from "lucide-react";
import { friendlyError } from "@/api/errors";
import { Button } from "@/components/ui/Button";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { useToast } from "@/contexts/toast";
import { useDiscreteMode } from "@/contexts/discreteMode";
import { formatBRL, parseBRL } from "@/lib/money";
import { useCategoriesQuery } from "@/features/accounts/api";
import { Field } from "@/features/accounts/Field";
import {
  useCreateSeasonalExpense,
  useDeleteSeasonalExpense,
  useSeasonalExpenses,
  useUpdateSeasonalExpense,
  type SeasonalExpense,
} from "./api";
import { useValorOculto } from "./useValorOculto";

interface Formulario {
  id: string | null;
  nome: string;
  categoria: string;
  inicio: string;
  vencimento: string;
}

const FORM_VAZIO: Formulario = {
  id: null,
  nome: "",
  categoria: "",
  inicio: "",
  vencimento: "",
};

export function SeasonalList() {
  const listaQuery = useSeasonalExpenses();
  const categoriesQuery = useCategoriesQuery();
  const criar = useCreateSeasonalExpense();
  const editar = useUpdateSeasonalExpense();
  const excluir = useDeleteSeasonalExpense();
  const { notify } = useToast();
  const { isDiscrete } = useDiscreteMode();
  const [form, setForm] = useState<Formulario | null>(null);
  const [erro, setErro] = useState<string | null>(null);
  const emEdicao = listaQuery.data?.items.find((item) => item.id === form?.id);
  const campoValor = useValorOculto(emEdicao ? formatBRL(emEdicao.amount) : "");

  const categorias = useMemo(
    () => (categoriesQuery.data?.pages.flatMap((p) => p.items) ?? []).filter((c) => c.kind === "expense"),
    [categoriesQuery.data],
  );
  const nomeCategoria = (id: string) => categorias.find((c) => c.id === id)?.name ?? "Categoria";

  function abrirNovo() {
    setErro(null);
    campoValor.reiniciar();
    setForm({ ...FORM_VAZIO });
  }

  function abrirEdicao(item: SeasonalExpense) {
    setErro(null);
    campoValor.reiniciar();
    setForm({
      id: item.id,
      nome: item.name,
      categoria: item.categoryId,
      inicio: item.inicio,
      vencimento: item.vencimento,
    });
  }

  function submeter(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!form) return;
    const centavos = parseBRL(campoValor.valor);
    if (!form.nome.trim() || !form.categoria || centavos === null || centavos < 1) {
      setErro("Informe nome, categoria e um valor a partir de R$ 0,01.");
      return;
    }
    if (!form.inicio || !form.vencimento || form.vencimento < form.inicio) {
      setErro("O vencimento precisa ser igual ou depois do início.");
      return;
    }
    const body = {
      name: form.nome.trim(),
      categoryId: form.categoria,
      amount: centavos,
      inicio: form.inicio,
      vencimento: form.vencimento,
    };
    const aoConcluir = () => {
      setForm(null);
      notify(form.id ? "Despesa sazonal atualizada" : "Despesa sazonal criada");
    };
    const aoFalhar = () => setErro(friendlyError(null));
    if (form.id) {
      editar.mutate({ id: form.id, body }, { onSuccess: aoConcluir, onError: aoFalhar });
    } else {
      criar.mutate(body, { onSuccess: aoConcluir, onError: aoFalhar });
    }
  }

  if (listaQuery.isPending) {
    return <LoadingSkeleton lines={3} label="Carregando despesas sazonais" />;
  }
  if (listaQuery.isError) {
    return (
      <ErrorState
        message={friendlyError(listaQuery.error)}
        onRetry={() => void listaQuery.refetch()}
      />
    );
  }

  const itens = listaQuery.data?.items ?? [];
  const salvando = criar.isPending || editar.isPending;

  return (
    <section aria-labelledby="sazonais-titulo" className="space-y-3">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 id="sazonais-titulo" className="text-base font-semibold">
          Despesas sazonais
        </h2>
        {!form && (
          <Button variant="secondary" size="sm" onClick={abrirNovo}>
            Nova despesa sazonal
          </Button>
        )}
      </div>
      <p className="text-sm text-muted">
        IPTU, IPVA e matrícula: a provisão de cada mês aparece no orçamento do mês.
      </p>

      {itens.length === 0 && !form ? (
        <EmptyState
          icon={<CalendarClock className="h-5 w-5" aria-hidden="true" />}
          title="Nenhuma despesa sazonal"
          description="Cadastre uma despesa que vence uma vez por ano para guardar um pouco por mês."
          action={
            <Button variant="secondary" onClick={abrirNovo}>
              Cadastrar
            </Button>
          }
        />
      ) : (
        <ul className="space-y-2" aria-label="Despesas sazonais">
          {itens.map((item) => (
            <li
              key={item.id}
              className="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border bg-surface p-3"
            >
              <div>
                <h3 className="text-sm font-semibold">{item.name}</h3>
                <p className="text-xs text-muted">
                  {nomeCategoria(item.categoryId)} · {item.inicio} a {item.vencimento}
                </p>
              </div>
              <div className="flex items-center gap-2">
                <MoneyValue cents={item.amount} className="text-sm font-medium" />
                <Button
                  variant="secondary"
                  size="sm"
                  aria-label={`Editar ${item.name}`}
                  onClick={() => abrirEdicao(item)}
                >
                  Editar
                </Button>
                <Button
                  variant="destructive"
                  size="sm"
                  aria-label={`Excluir ${item.name}`}
                  disabled={excluir.isPending}
                  onClick={() =>
                    excluir.mutate(item.id, {
                      onSuccess: () => notify(`${item.name} removida`),
                      onError: () => notify(friendlyError(null)),
                    })
                  }
                >
                  Excluir
                </Button>
              </div>
            </li>
          ))}
        </ul>
      )}

      {form && (
        <form
          aria-label={form.id ? "Editar despesa sazonal" : "Nova despesa sazonal"}
          className="space-y-3 rounded-lg border border-dashed border-border bg-surface p-4"
          onSubmit={submeter}
        >
          <div className="grid gap-3 sm:grid-cols-2">
            <Field label="Nome" htmlFor="sazonal-nome">
              <input
                id="sazonal-nome"
                className={FIELD_INPUT}
                value={form.nome}
                onChange={(e) => setForm({ ...form, nome: e.target.value })}
              />
            </Field>
            <Field label="Categoria" htmlFor="sazonal-categoria">
              <select
                id="sazonal-categoria"
                className={FIELD_INPUT}
                value={form.categoria}
                onChange={(e) => setForm({ ...form, categoria: e.target.value })}
              >
                <option value="">Escolha uma categoria de despesa</option>
                {categorias.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
              </select>
            </Field>
            <Field label="Valor" htmlFor="sazonal-valor" error={erro ?? undefined}>
              <input
                key={campoValor.chaveDoCampo}
                id="sazonal-valor"
                className={FIELD_INPUT}
                inputMode="decimal"
                value={campoValor.valor}
                placeholder={isDiscrete ? "Informe o valor" : undefined}
                onChange={(e) => campoValor.digitar(e.target.value)}
                aria-describedby={
                  [erro ? "sazonal-valor-error" : "", campoValor.dica ? "sazonal-valor-dica" : ""]
                    .join(" ")
                    .trim() || undefined
                }
              />
              <p id="sazonal-valor-dica" role="status" className="mt-1 text-xs text-fg">
                {campoValor.dica}
              </p>
            </Field>
            <Field label="Início" htmlFor="sazonal-inicio">
              <input
                id="sazonal-inicio"
                type="month"
                className={FIELD_INPUT}
                value={form.inicio}
                onChange={(e) => setForm({ ...form, inicio: e.target.value })}
              />
            </Field>
            <Field label="Vencimento" htmlFor="sazonal-vencimento">
              <input
                id="sazonal-vencimento"
                type="month"
                className={FIELD_INPUT}
                value={form.vencimento}
                onChange={(e) => setForm({ ...form, vencimento: e.target.value })}
              />
            </Field>
          </div>
          <div className="flex flex-wrap gap-2">
            <Button type="submit" size="sm" disabled={salvando}>
              Salvar
            </Button>
            <Button variant="ghost" size="sm" onClick={() => setForm(null)} disabled={salvando}>
              Cancelar
            </Button>
          </div>
        </form>
      )}
    </section>
  );
}
