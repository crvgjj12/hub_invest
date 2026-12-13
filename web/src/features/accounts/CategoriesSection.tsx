import { useMemo, useState, type FormEvent } from "react";
import { Tags } from "lucide-react";
import { Button } from "@/components/ui/Button";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/Card";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { useToast } from "@/contexts/toast";
import {
  ApiError,
  isCursorInvalido,
  isNotFound,
  useCategoriesQuery,
  useCreateCategory,
  useDeleteCategory,
  useUpdateCategory,
  friendlyError,
  type Category,
  type CategoryCreate,
  type CategoryUpdate,
} from "./api";
import { Field } from "./Field";
import { describedBy, focarPrimeiroInvalido } from "./fieldA11y";
import { CATEGORY_KIND_LABELS, CATEGORY_NATURE_LABELS } from "./labels";

type CategoryKind = Category["kind"];
type CategoryNature = Category["nature"];

const COLOR_PATTERN = /^#[0-9A-Fa-f]{6}$/;

type FormState = { mode: "create" } | { mode: "edit"; category: Category };

export function CategoriesSection() {
  const [form, setForm] = useState<FormState | null>(null);
  const query = useCategoriesQuery();
  const categories = useMemo(() => query.data?.pages.flatMap((p) => p.items) ?? [], [query.data]);

  return (
    <Card>
      <CardHeader className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <CardTitle>Categorias</CardTitle>
          <CardDescription>Organize receitas e despesas.</CardDescription>
        </div>
        <Button size="sm" onClick={() => setForm({ mode: "create" })}>
          Nova categoria
        </Button>
      </CardHeader>

      <CardContent className="space-y-4">
        {form && (
          <CategoryForm
            key={form.mode === "edit" ? form.category.id : "new"}
            state={form}
            options={categories}
            onDone={() => setForm(null)}
          />
        )}

        {query.isPending && <LoadingSkeleton lines={3} label="Carregando categorias" />}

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

        {query.isSuccess && categories.length === 0 && (
          <EmptyState
            icon={<Tags className="h-5 w-5" aria-hidden="true" />}
            title="Nenhuma categoria cadastrada"
            description="Crie categorias para classificar suas transações."
          />
        )}

        {categories.length > 0 && (
          <ul className="divide-y divide-border rounded-lg border border-border">
            {categories.map((category) => (
              <CategoryRow
                key={category.id}
                category={category}
                parentName={categories.find((c) => c.id === category.parentId)?.name}
                onEdit={() => setForm({ mode: "edit", category })}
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
  );
}

function CategoryRow({
  category,
  parentName,
  onEdit,
}: {
  category: Category;
  parentName: string | undefined;
  onEdit: () => void;
}) {
  const deleteCategory = useDeleteCategory();
  const toast = useToast();
  const [confirming, setConfirming] = useState(false);

  async function handleDelete() {
    try {
      await deleteCategory.mutateAsync(category.id);
      toast.notify("Categoria excluída.", "success");
    } catch (error) {
      toast.notify(
        isNotFound(error) ? "Esta categoria já não está disponível." : friendlyError(error),
        "error",
      );
    } finally {
      setConfirming(false);
    }
  }

  return (
    <li className="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between">
      <div className="flex min-w-0 items-center gap-3">
        {category.color && (
          <span
            aria-hidden="true"
            className="h-3 w-3 shrink-0 rounded-full border border-border"
            style={{ backgroundColor: category.color }}
          />
        )}
        <div className="min-w-0">
          <p className="font-medium">{category.name}</p>
          <p className="text-sm text-muted">
            {CATEGORY_KIND_LABELS[category.kind]} · {CATEGORY_NATURE_LABELS[category.nature]}
            {parentName ? ` · em ${parentName}` : ""}
          </p>
        </div>
      </div>
      {confirming ? (
        <div className="flex items-center gap-2">
          <Button variant="destructive" size="sm" onClick={handleDelete} disabled={deleteCategory.isPending}>
            Confirmar exclusão
          </Button>
          <Button variant="ghost" size="sm" onClick={() => setConfirming(false)}>
            Cancelar
          </Button>
        </div>
      ) : (
        <div className="flex items-center gap-2">
          <Button variant="secondary" size="sm" onClick={onEdit}>
            Editar
          </Button>
          <Button variant="ghost" size="sm" onClick={() => setConfirming(true)}>
            Excluir
          </Button>
        </div>
      )}
    </li>
  );
}

function CategoryForm({
  state,
  options,
  onDone,
}: {
  state: FormState;
  options: Category[];
  onDone: () => void;
}) {
  const editing = state.mode === "edit" ? state.category : null;
  const createCategory = useCreateCategory();
  const updateCategory = useUpdateCategory();
  const toast = useToast();

  const [name, setName] = useState(editing?.name ?? "");
  const [kind, setKind] = useState<CategoryKind>(editing?.kind ?? "expense");
  const [nature, setNature] = useState<CategoryNature>(editing?.nature ?? "variable");
  const [color, setColor] = useState(editing?.color ?? "");
  const [parentId, setParentId] = useState(editing?.parentId ?? "");
  const [errors, setErrors] = useState<Record<string, string>>({});

  /* Task #29 item 2: mesma regra de contas, pela funcao compartilhada. */
  const ORDEM_CAMPOS = ["name", "kind", "nature", "parentId", "color"];
  /* Os ids seguem o htmlFor do Field, nao o nome do erro (parentId vira parent). */
  const IDS_CAMPOS: Record<string, string> = {
    name: "category-name",
    kind: "category-kind",
    nature: "category-nature",
    parentId: "category-parent",
    color: "category-color",
  };
  const descrito = (campo: string) => describedBy(errors, campo, IDS_CAMPOS[campo]);
  const [formError, setFormError] = useState<string | null>(null);
  const pending = createCategory.isPending || updateCategory.isPending;

  // Pai só pode ser outra categoria, nunca ela mesma.
  const parentOptions = options.filter((c) => c.id !== editing?.id);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending) return;

    const nextErrors: Record<string, string> = {};
    if (name.trim() === "") nextErrors.name = "Informe o nome da categoria.";
    if (color.trim() !== "" && !COLOR_PATTERN.test(color.trim())) {
      nextErrors.color = "Use uma cor no formato #RRGGBB.";
    }
    setErrors(nextErrors);
    setFormError(null);
    if (Object.keys(nextErrors).length > 0) {
      focarPrimeiroInvalido(nextErrors, ORDEM_CAMPOS, IDS_CAMPOS);
      return;
    }

    const colorValue = color.trim() === "" ? undefined : color.trim();
    try {
      if (editing) {
        const body: CategoryUpdate = {
          name: name.trim(),
          kind,
          nature,
          parentId: parentId === "" ? null : parentId,
          ...(colorValue !== undefined ? { color: colorValue } : {}),
        };
        await updateCategory.mutateAsync({ id: editing.id, body });
        toast.notify("Categoria atualizada.", "success");
      } else {
        const body: CategoryCreate = {
          name: name.trim(),
          kind,
          nature,
          ...(colorValue !== undefined ? { color: colorValue } : {}),
          ...(parentId !== "" ? { parentId } : {}),
        };
        await createCategory.mutateAsync(body);
        toast.notify("Categoria criada.", "success");
      }
      onDone();
    } catch (error) {
      if (error instanceof ApiError && error.fields.length > 0) {
        const daApi = Object.fromEntries(error.fields.map((f) => [f.field, f.message]));
        setErrors(daApi);
        focarPrimeiroInvalido(daApi, ORDEM_CAMPOS, IDS_CAMPOS);
      } else {
        setFormError(
          isNotFound(error) ? "Esta categoria já não está disponível." : friendlyError(error),
        );
      }
    }
  }

  return (
    <form
      onSubmit={handleSubmit}
      noValidate
      aria-labelledby="category-form-title"
      className="grid gap-4 rounded-lg border border-border bg-surface-elevated p-4 sm:grid-cols-2"
    >
      <h3 id="category-form-title" className="text-base font-semibold sm:col-span-2">
        {editing ? "Editar categoria" : "Nova categoria"}
      </h3>

      <Field label="Nome" htmlFor="category-name" error={errors.name}>
        <input
          id="category-name"
          value={name}
          maxLength={80}
          onChange={(e) => setName(e.target.value)}
          aria-invalid={Boolean(errors.name)}
          aria-describedby={descrito("name")}
          className={FIELD_INPUT}
        />
      </Field>

      <Field label="Tipo" htmlFor="category-kind" error={errors.kind}>
        <select
          id="category-kind"
          value={kind}
          onChange={(e) => setKind(e.target.value as CategoryKind)}
          aria-invalid={Boolean(errors.kind)}
          aria-describedby={descrito("kind")}
          className={FIELD_INPUT}
        >
          {(Object.keys(CATEGORY_KIND_LABELS) as CategoryKind[]).map((k) => (
            <option key={k} value={k}>
              {CATEGORY_KIND_LABELS[k]}
            </option>
          ))}
        </select>
      </Field>

      <Field label="Natureza" htmlFor="category-nature" error={errors.nature}>
        <select
          id="category-nature"
          value={nature}
          onChange={(e) => setNature(e.target.value as CategoryNature)}
          aria-invalid={Boolean(errors.nature)}
          aria-describedby={descrito("nature")}
          className={FIELD_INPUT}
        >
          {(Object.keys(CATEGORY_NATURE_LABELS) as CategoryNature[]).map((n) => (
            <option key={n} value={n}>
              {CATEGORY_NATURE_LABELS[n]}
            </option>
          ))}
        </select>
      </Field>

      <Field label="Categoria pai (opcional)" htmlFor="category-parent" error={errors.parentId}>
        <select
          id="category-parent"
          value={parentId}
          onChange={(e) => setParentId(e.target.value)}
          aria-invalid={Boolean(errors.parentId)}
          aria-describedby={descrito("parentId")}
          className={FIELD_INPUT}
        >
          <option value="">Nenhuma</option>
          {parentOptions.map((c) => (
            <option key={c.id} value={c.id}>
              {c.name}
            </option>
          ))}
        </select>
      </Field>

      <Field label="Cor (opcional)" htmlFor="category-color" error={errors.color}>
        <div className="flex items-center gap-2">
          <input
            type="color"
            aria-label="Seletor visual"
            value={/^#[0-9a-fA-F]{6}$/.test(color) ? color : "#1f7a5a"}
            onChange={(e) => setColor(e.target.value)}
            className="h-10 w-12 cursor-pointer rounded border border-border bg-surface p-1"
          />
          <input
            id="category-color"
            placeholder="#1f7a5a"
            value={color}
            maxLength={7}
            onChange={(e) => setColor(e.target.value)}
            aria-invalid={Boolean(errors.color)}
            aria-describedby={descrito("color")}
            className={FIELD_INPUT}
          />
        </div>
        <p className="mt-1 text-xs text-muted">Formato #RRGGBB (ex.: #1f7a5a).</p>
      </Field>

      {formError && (
        <p role="alert" className="text-sm text-destructive sm:col-span-2">
          {formError}
        </p>
      )}

      <div className="flex justify-end gap-2 sm:col-span-2">
        <Button variant="ghost" size="sm" onClick={onDone} disabled={pending}>
          Cancelar
        </Button>
        <Button type="submit" size="sm" disabled={pending}>
          {pending ? "Salvando…" : "Salvar"}
        </Button>
      </div>
    </form>
  );
}
