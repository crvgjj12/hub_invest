import { useId, useMemo, useState, type FormEvent } from "react";
import { Lightbulb, ListChecks } from "lucide-react";
import { Button } from "@/components/ui/Button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/Card";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { useToast } from "@/contexts/toast";
import { useCategoriesQuery } from "@/features/accounts/api";
import {
  friendlyError,
  ruleErrorMessage,
  useCategoryRuleSuggestionsQuery,
  useCategoryRulesQuery,
  useCreateCategoryRule,
  useDeleteCategoryRule,
  useDismissCategoryRuleSuggestion,
  type CategoryRule,
  type CategoryRuleSuggestion,
} from "./api";

const PATTERN_MIN = 3;
const PATTERN_MAX = 80;

type CategoryNames = Map<string, string>;

function useCategoryNames() {
  const query = useCategoriesQuery();
  const categories = useMemo(() => query.data?.pages.flatMap((p) => p.items) ?? [], [query.data]);
  const names: CategoryNames = useMemo(
    () => new Map(categories.map((c) => [c.id, c.name])),
    [categories],
  );
  return { categories, names };
}

export default function CategoryRulesPage() {
  const { categories, names } = useCategoryNames();
  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Regras de categorização</h1>
        <p className="text-sm text-muted">
          Quando a descrição de uma transação contém o texto da regra, você recebe a categoria
          automaticamente.
        </p>
      </div>
      <RulesSection categories={categories} names={names} />
      <SuggestionsSection names={names} />
    </div>
  );
}

function RulesSection({
  categories,
  names,
}: {
  categories: { id: string; name: string }[];
  names: CategoryNames;
}) {
  const query = useCategoryRulesQuery();
  const [creating, setCreating] = useState(false);
  const rules = query.data?.itens ?? [];

  return (
    <Card>
      <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <CardTitle>Regras</CardTitle>
          <CardDescription>Texto da descrição → categoria.</CardDescription>
        </div>
        {!creating && (
          <Button size="sm" onClick={() => setCreating(true)}>
            Nova regra
          </Button>
        )}
      </CardHeader>
      <CardContent className="space-y-4">
        {creating && <RuleForm categories={categories} onDone={() => setCreating(false)} />}

        {query.isPending && <LoadingSkeleton lines={3} label="Carregando regras" />}

        {query.isError && (
          <ErrorState
            title="Não foi possível carregar as regras"
            message={friendlyError(query.error)}
            onRetry={() => query.refetch()}
          />
        )}

        {query.isSuccess && rules.length === 0 && (
          <EmptyState
            icon={<ListChecks className="h-5 w-5" aria-hidden="true" />}
            title="Nenhuma regra cadastrada"
            description="Crie uma regra ou aceite uma sugestão para categorizar suas transações."
          />
        )}

        {rules.length > 0 && (
          <ul aria-label="Regras cadastradas" className="divide-y divide-border rounded-lg border border-border">
            {rules.map((rule) => (
              <RuleRow key={rule.id} rule={rule} categoryName={names.get(rule.categoryId)} />
            ))}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}

function RuleRow({ rule, categoryName }: { rule: CategoryRule; categoryName: string | undefined }) {
  const deleteRule = useDeleteCategoryRule();
  const toast = useToast();
  const [confirming, setConfirming] = useState(false);

  async function handleDelete() {
    try {
      await deleteRule.mutateAsync(rule.id);
      toast.notify("Regra apagada.", "success");
    } catch (error) {
      toast.notify(friendlyError(error), "error");
    } finally {
      setConfirming(false);
    }
  }

  return (
    <li className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
      <p className="min-w-0 break-words">
        <span className="font-medium">“{rule.pattern}”</span>
        <span className="text-muted"> → {categoryName ?? "Categoria indisponível"}</span>
      </p>
      {confirming ? (
        <div className="flex items-center gap-2">
          <Button
            variant="destructive"
            size="sm"
            onClick={handleDelete}
            disabled={deleteRule.isPending}
            aria-label={`Confirmar exclusão da regra “${rule.pattern}”`}
          >
            Confirmar exclusão
          </Button>
          <Button variant="ghost" size="sm" onClick={() => setConfirming(false)}>
            Cancelar
          </Button>
        </div>
      ) : (
        <Button
          variant="ghost"
          size="sm"
          onClick={() => setConfirming(true)}
          aria-label={`Apagar regra “${rule.pattern}”`}
        >
          Apagar
        </Button>
      )}
    </li>
  );
}

function RuleForm({
  categories,
  onDone,
}: {
  categories: { id: string; name: string }[];
  onDone: () => void;
}) {
  const createRule = useCreateCategoryRule();
  const toast = useToast();
  const ids = useId();
  const patternId = `${ids}-pattern`;
  const categoryId = `${ids}-category`;
  const errorId = `${ids}-error`;
  const [pattern, setPattern] = useState("");
  const [category, setCategory] = useState("");
  const [error, setError] = useState<string | null>(null);

  async function handleSubmit(event: FormEvent) {
    event.preventDefault();
    const trimmed = pattern.trim();
    if (trimmed.length < PATTERN_MIN || trimmed.length > PATTERN_MAX) {
      setError(`O texto precisa ter de ${PATTERN_MIN} a ${PATTERN_MAX} caracteres.`);
      return;
    }
    if (!category) {
      setError("Escolha uma categoria.");
      return;
    }
    setError(null);
    try {
      await createRule.mutateAsync({ pattern: trimmed, categoryId: category });
      toast.notify("Regra criada.", "success");
      onDone();
    } catch (err) {
      setError(ruleErrorMessage(err));
    }
  }

  return (
    <form
      onSubmit={handleSubmit}
      noValidate
      aria-label="Nova regra"
      className="space-y-3 rounded-lg border border-border p-4"
    >
      <div className="grid gap-3 sm:grid-cols-2">
        <div className="space-y-1">
          <label htmlFor={patternId} className="text-sm font-medium">
            Texto da descrição
          </label>
          <input
            id={patternId}
            className={FIELD_INPUT}
            value={pattern}
            maxLength={PATTERN_MAX}
            onChange={(e) => setPattern(e.target.value)}
            aria-invalid={error ? true : undefined}
            aria-describedby={error ? errorId : undefined}
            required
          />
        </div>
        <div className="space-y-1">
          <label htmlFor={categoryId} className="text-sm font-medium">
            Categoria
          </label>
          <select
            id={categoryId}
            className={FIELD_INPUT}
            value={category}
            onChange={(e) => setCategory(e.target.value)}
            required
          >
            <option value="">Escolha…</option>
            {categories.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </select>
        </div>
      </div>
      {error && (
        <p id={errorId} role="alert" className="text-sm text-destructive">
          {error}
        </p>
      )}
      <div className="flex gap-2">
        <Button type="submit" size="sm" disabled={createRule.isPending}>
          {createRule.isPending ? "Salvando…" : "Salvar regra"}
        </Button>
        <Button type="button" variant="ghost" size="sm" onClick={onDone}>
          Cancelar
        </Button>
      </div>
    </form>
  );
}

function SuggestionsSection({ names }: { names: CategoryNames }) {
  const query = useCategoryRuleSuggestionsQuery();
  const suggestions = query.data?.itens ?? [];

  return (
    <Card>
      <CardHeader>
        <CardTitle>Sugestões</CardTitle>
        <CardDescription>Correções que você repetiu e podem virar regra.</CardDescription>
      </CardHeader>
      <CardContent className="space-y-4">
        {query.isPending && <LoadingSkeleton lines={2} label="Carregando sugestões" />}

        {query.isError && (
          <ErrorState
            title="Não foi possível carregar as sugestões"
            message={friendlyError(query.error)}
            onRetry={() => query.refetch()}
          />
        )}

        {query.isSuccess && suggestions.length === 0 && (
          <EmptyState
            icon={<Lightbulb className="h-5 w-5" aria-hidden="true" />}
            title="Nenhuma sugestão por enquanto"
            description="Quando você corrigir a mesma categoria algumas vezes, a sugestão aparece aqui."
          />
        )}

        {suggestions.length > 0 && (
          <ul aria-label="Sugestões de regra" className="divide-y divide-border rounded-lg border border-border">
            {suggestions.map((s) => (
              <SuggestionRow
                key={`${s.pattern}|${s.categoryId}`}
                suggestion={s}
                categoryName={names.get(s.categoryId)}
              />
            ))}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}

function SuggestionRow({
  suggestion,
  categoryName,
}: {
  suggestion: CategoryRuleSuggestion;
  categoryName: string | undefined;
}) {
  const createRule = useCreateCategoryRule();
  const dismiss = useDismissCategoryRuleSuggestion();
  const toast = useToast();
  const busy = createRule.isPending || dismiss.isPending;

  async function handleAccept() {
    try {
      await createRule.mutateAsync({
        pattern: suggestion.pattern,
        categoryId: suggestion.categoryId,
      });
      toast.notify("Sugestão aceita: regra criada.", "success");
    } catch (error) {
      toast.notify(ruleErrorMessage(error), "error");
    }
  }

  async function handleDismiss() {
    try {
      await dismiss.mutateAsync({ pattern: suggestion.pattern, categoryId: suggestion.categoryId });
      toast.notify("Sugestão dispensada.", "success");
    } catch (error) {
      toast.notify(friendlyError(error), "error");
    }
  }

  return (
    <li className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
      <div className="min-w-0">
        <p className="break-words">
          <span className="font-medium">“{suggestion.pattern}”</span>
          <span className="text-muted"> → {categoryName ?? "Categoria indisponível"}</span>
        </p>
        <p className="text-sm text-muted">
          Você corrigiu {suggestion.corrections} {suggestion.corrections === 1 ? "vez" : "vezes"}.
        </p>
      </div>
      <div className="flex items-center gap-2">
        <Button
          size="sm"
          onClick={handleAccept}
          disabled={busy}
          aria-label={`Aceitar sugestão “${suggestion.pattern}”`}
        >
          Aceitar
        </Button>
        <Button
          variant="ghost"
          size="sm"
          onClick={handleDismiss}
          disabled={busy}
          aria-label={`Dispensar sugestão “${suggestion.pattern}”`}
        >
          Dispensar
        </Button>
      </div>
    </li>
  );
}
