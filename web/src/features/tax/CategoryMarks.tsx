import { useEffect } from "react";
import { friendlyError } from "@/api/errors";
import { Card } from "@/components/ui/Card";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { useToast } from "@/contexts/toast";
import { useCategoriesQuery } from "@/features/accounts/api";
import {
  GROUP_LABELS,
  useCategoryMarks,
  useSetCategoryMark,
  type TaxMarkChoice,
} from "./api";

function MarkSelect({
  id,
  label,
  isChild,
  saved,
}: {
  id: string;
  label: string;
  isChild: boolean;
  saved: TaxMarkChoice;
}) {
  const mark = useSetCategoryMark(id);
  const { notify } = useToast();
  // Enquanto salva mostra a escolha; se falhar, volta ao que o servidor tem.
  const value = mark.isPending ? mark.variables : saved;
  const selectId = `tax-mark-${id}`;

  return (
    <li className="flex flex-col gap-1 py-2 sm:flex-row sm:items-center sm:justify-between sm:gap-4">
      <label htmlFor={selectId} className="min-w-0 break-words text-sm text-fg">
        {label}
      </label>
      <select
        id={selectId}
        className={`${FIELD_INPUT} sm:w-64 sm:shrink-0`}
        value={value}
        disabled={mark.isPending}
        onChange={(event) =>
          mark.mutate(event.target.value as TaxMarkChoice, {
            onError: (error) => notify(friendlyError(error), "error"),
          })
        }
      >
        {isChild && <option value="inherit">Igual à categoria principal</option>}
        {Object.entries(GROUP_LABELS).map(([group, text]) => (
          <option key={group} value={group}>
            {text}
          </option>
        ))}
      </select>
    </li>
  );
}

export function CategoryMarks() {
  const categories = useCategoriesQuery();
  const marks = useCategoryMarks();
  const { hasNextPage, isFetchingNextPage, isError, fetchNextPage } = categories;

  // A lista é paginada; aqui precisa de todas.
  useEffect(() => {
    if (hasNextPage && !isFetchingNextPage && !isError) void fetchNextPage();
  }, [hasNextPage, isFetchingNextPage, isError, fetchNextPage]);

  const all = categories.data?.pages.flatMap((page) => page.items) ?? [];
  const expenses = all.filter((category) => category.kind === "expense");
  const parents = expenses.filter((category) => !category.parentId);
  const ordered = parents.flatMap((parent) => [
    { category: parent, label: parent.name, isChild: false },
    ...expenses
      .filter((child) => child.parentId === parent.id)
      .map((child) => ({ category: child, label: `${parent.name} › ${child.name}`, isChild: true })),
  ]);
  const saved = new Map(marks.data?.items.map((item) => [item.categoryId, item.group]));
  const error = categories.error ?? marks.error;

  return (
    <Card className="space-y-3 p-4">
      <h2 className="text-base font-semibold text-fg">Escolher categorias</h2>
      <p className="text-sm text-muted">
        Só entra na soma o gasto das categorias que você escolher.
      </p>
      {error ? (
        <ErrorState
          message={friendlyError(error)}
          onRetry={() => {
            void categories.refetch();
            void marks.refetch();
          }}
        />
      ) : categories.isPending || marks.isPending || hasNextPage ? (
        <LoadingSkeleton lines={3} label="Carregando categorias" />
      ) : ordered.length === 0 ? (
        <p className="text-sm text-muted">Você ainda não tem categorias de despesa.</p>
      ) : (
        <ul className="divide-y divide-border">
          {ordered.map(({ category, label, isChild }) => (
            <MarkSelect
              key={category.id}
              id={category.id}
              label={label}
              isChild={isChild}
              saved={saved.get(category.id) ?? (isChild ? "inherit" : "none")}
            />
          ))}
        </ul>
      )}
    </Card>
  );
}
