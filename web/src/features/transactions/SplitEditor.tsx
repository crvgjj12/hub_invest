import { Button } from "@/components/ui/Button";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { MoneyValue } from "@/components/ui/MoneyValue";
import { parseBRL } from "@/lib/money";
import { MAX_SPLITS, MIN_SPLITS, splitStatus } from "./splits";

export interface SplitRow {
  key: number;
  categoryId: string;
  amount: string;
}

export function SplitEditor({
  total,
  rows,
  categories,
  onChange,
  nextKey,
}: {
  total: number;
  rows: SplitRow[];
  categories: { id: string; name: string }[];
  onChange: (rows: SplitRow[]) => void;
  nextKey: () => number;
}) {
  const parts = rows.map((r) => parseBRL(r.amount) ?? 0);
  const { diff, matches } = splitStatus(total, parts);

  function update(key: number, patch: Partial<SplitRow>) {
    onChange(rows.map((r) => (r.key === key ? { ...r, ...patch } : r)));
  }

  return (
    <fieldset className="space-y-2 rounded-md border border-border p-3">
      <legend className="px-1 text-sm font-medium">Divisão em categorias</legend>
      {rows.map((row, index) => (
        <div key={row.key} className="flex flex-wrap items-end gap-2">
          <div className="flex min-w-40 flex-1 flex-col gap-1">
            <label htmlFor={`split-cat-${row.key}`} className="text-sm">
              Categoria da parte {index + 1}
            </label>
            <select
              id={`split-cat-${row.key}`}
              value={row.categoryId}
              onChange={(e) => update(row.key, { categoryId: e.target.value })}
              className={FIELD_INPUT}
            >
              <option value="">Escolha…</option>
              {categories.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </select>
          </div>
          <div className="flex w-36 flex-col gap-1">
            <label htmlFor={`split-amount-${row.key}`} className="text-sm">
              Valor da parte {index + 1}
            </label>
            <input
              id={`split-amount-${row.key}`}
              inputMode="decimal"
              value={row.amount}
              onChange={(e) => update(row.key, { amount: e.target.value })}
              className={FIELD_INPUT}
            />
          </div>
          <Button
            variant="ghost"
            aria-label={`Remover parte ${index + 1}`}
            disabled={rows.length <= MIN_SPLITS}
            onClick={() => onChange(rows.filter((r) => r.key !== row.key))}
          >
            Remover
          </Button>
        </div>
      ))}
      <div className="flex flex-wrap items-center justify-between gap-2">
        <Button
          variant="secondary"
          size="sm"
          disabled={rows.length >= MAX_SPLITS}
          onClick={() => onChange([...rows, { key: nextKey(), categoryId: "", amount: "" }])}
        >
          Adicionar parte
        </Button>
        <p role="status" className="text-sm" data-testid="split-footer">
          {diff === 0 ? (
            matches ? "A divisão fecha com o valor." : "Informe valor em cada parte."
          ) : diff < 0 ? (
            <>
              Falta <MoneyValue cents={-diff} />
            </>
          ) : (
            <>
              Passou <MoneyValue cents={diff} />
            </>
          )}
        </p>
      </div>
    </fieldset>
  );
}
