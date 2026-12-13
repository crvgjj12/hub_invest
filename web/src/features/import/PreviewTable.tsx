import { useEffect, useRef, useState } from "react";
import type { components } from "@/api/schema.gen";
import { Button } from "@/components/ui/Button";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { MoneyValue } from "@/components/ui/MoneyValue";
import type { ImportConfirmInput, ImportPreview } from "./api";

type Category = components["schemas"]["Category"];
type Item = ImportConfirmInput["itens"][number];

const formatDate = (iso: string) => iso.split("-").reverse().join("/");

export function PreviewTable({
  preview,
  categories,
  busy,
  onConfirm,
  onCancel,
}: {
  preview: ImportPreview;
  categories: Category[];
  busy: boolean;
  onConfirm: (items: Item[]) => void;
  onCancel: () => void;
}) {
  // Duplicada o servidor pula de qualquer jeito: nasce desmarcada e travada.
  const [skipped, setSkipped] = useState<Set<number>>(new Set());
  const [chosen, setChosen] = useState<Record<number, string>>({});
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => heading.current?.focus(), []);

  const selected = preview.linhas.filter((l) => !l.duplicate && !skipped.has(l.lineNumber));
  const categoryOf = (line: ImportPreview["linhas"][number]) =>
    chosen[line.lineNumber] ?? line.categoryId ?? line.suggestedCategoryId ?? "";

  function toggle(line: number) {
    setSkipped((current) => {
      const next = new Set(current);
      if (!next.delete(line)) next.add(line);
      return next;
    });
  }

  function confirm() {
    onConfirm(
      selected.map((line) => {
        const categoryId = categoryOf(line);
        return {
          occurredOn: line.occurredOn,
          amount: line.amount,
          description: line.description,
          ...(line.kind ? { kind: line.kind } : {}),
          ...(categoryId ? { categoryId } : {}),
          ...(line.fitid ? { fitid: line.fitid } : {}),
        };
      }),
    );
  }

  const { novas, duplicadas, avisosManuais } = preview.resumo;

  return (
    <section aria-labelledby="preview-title" className="space-y-3">
      <h2 id="preview-title" ref={heading} tabIndex={-1} className="text-lg font-semibold">
        Prévia do extrato
      </h2>
      <p role="status" className="text-sm text-muted">
        Novas: {novas} · Duplicadas: {duplicadas} · Avisos manuais: {avisosManuais}
      </p>
      <div className="overflow-x-auto rounded-lg border border-border">
        <table className="w-full min-w-[40rem] text-sm">
          <caption className="sr-only">Linhas do extrato para conferência</caption>
          <thead>
            <tr className="border-b border-border text-left text-muted">
              {["Importar", "Data", "Descrição", "Valor", "Categoria"].map((title) => (
                <th key={title} scope="col" className="p-3 font-medium">
                  {title}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {preview.linhas.map((line) => {
              const name = `linha ${line.lineNumber}, ${line.description}`;
              return (
                <tr key={line.lineNumber} className="border-b border-border last:border-0">
                  <td className="p-3">
                    <input
                      type="checkbox"
                      className="h-5 w-5 accent-accent"
                      aria-label={`Importar ${name}`}
                      checked={!line.duplicate && !skipped.has(line.lineNumber)}
                      disabled={line.duplicate || busy}
                      onChange={() => toggle(line.lineNumber)}
                    />
                  </td>
                  <td className="p-3 tabular-nums">{formatDate(line.occurredOn)}</td>
                  <td className="p-3">
                    {line.description}
                    {line.duplicate && (
                      <span className="block text-xs text-muted">Duplicada: já importada</span>
                    )}
                    {line.manualWarning && (
                      <span className="block text-xs font-medium">
                        Aviso: parece com um lançamento manual
                      </span>
                    )}
                  </td>
                  <td className="p-3 whitespace-nowrap">
                    <span className="block text-xs text-muted">
                      {line.kind === "expense" ? "Saída" : "Entrada"}
                    </span>
                    <MoneyValue cents={line.amount} />
                  </td>
                  <td className="p-3">
                    <select
                      aria-label={`Categoria da ${name}`}
                      className={FIELD_INPUT}
                      value={categoryOf(line)}
                      disabled={line.duplicate || busy}
                      onChange={(e) =>
                        setChosen((c) => ({ ...c, [line.lineNumber]: e.target.value }))
                      }
                    >
                      <option value="">Sem categoria</option>
                      {categories
                        .filter((c) => !line.kind || c.kind === line.kind)
                        .map((c) => (
                          <option key={c.id} value={c.id}>
                            {c.name}
                          </option>
                        ))}
                    </select>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
      <div className="flex flex-wrap gap-2">
        <Button onClick={confirm} disabled={busy || selected.length === 0}>
          {busy ? "Importando…" : `Confirmar importação (${selected.length})`}
        </Button>
        <Button variant="ghost" onClick={onCancel} disabled={busy}>
          Cancelar
        </Button>
      </div>
    </section>
  );
}
