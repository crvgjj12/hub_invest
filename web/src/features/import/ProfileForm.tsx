import { useState, type FormEvent } from "react";
import { Button } from "@/components/ui/Button";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { importError, useCreateProfile, type ImportProfile, type ImportProfileCreate } from "./api";

const COLUMNS = [
  { key: "dateColumn", label: "Coluna da data", required: true },
  { key: "amountColumn", label: "Coluna do valor", required: true },
  { key: "descriptionColumn", label: "Coluna da descrição", required: true },
  { key: "kindColumn", label: "Coluna do tipo (opcional)", required: false },
  { key: "fitidColumn", label: "Coluna do identificador (opcional)", required: false },
] as const;

export function ProfileForm({
  headerColumns,
  onCreated,
}: {
  headerColumns: string[];
  onCreated: (profile: ImportProfile) => void;
}) {
  const create = useCreateProfile();
  const [error, setError] = useState<string | null>(null);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError(null);
    const data = new FormData(event.currentTarget);
    const text = (key: string) => String(data.get(key) ?? "").trim();
    const body: ImportProfileCreate = {
      name: text("name"),
      format: "csv",
      delimiter: String(data.get("delimiter")),
      decimalSep: data.get("decimalSep") === "." ? "." : ",",
      // O navegador já entrega o texto em UTF-8 (ver readStatement.ts).
      encoding: "utf-8",
    };
    for (const column of COLUMNS) {
      const value = text(column.key);
      if (value) body[column.key] = value;
    }
    try {
      onCreated(await create.mutateAsync(body));
    } catch (e) {
      setError(importError(e));
    }
  }

  return (
    <form
      onSubmit={submit}
      aria-label="Novo perfil CSV"
      className="grid gap-3 rounded-lg border border-border p-4 sm:grid-cols-2"
    >
      <label className="space-y-1 text-sm font-medium">
        <span>Nome do perfil</span>
        <input name="name" required maxLength={80} className={FIELD_INPUT} />
      </label>
      {COLUMNS.map((column) => (
        <label key={column.key} className="space-y-1 text-sm font-medium">
          <span>{column.label}</span>
          <input
            name={column.key}
            required={column.required}
            maxLength={40}
            list="csv-columns"
            className={FIELD_INPUT}
          />
        </label>
      ))}
      <datalist id="csv-columns">
        {headerColumns.map((name) => (
          <option key={name} value={name} />
        ))}
      </datalist>
      <label className="space-y-1 text-sm font-medium">
        <span>Separador de colunas</span>
        <select name="delimiter" defaultValue=";" className={FIELD_INPUT}>
          <option value=";">Ponto e vírgula (;)</option>
          <option value=",">Vírgula (,)</option>
          <option value={"\t"}>Tabulação</option>
        </select>
      </label>
      <label className="space-y-1 text-sm font-medium">
        <span>Separador decimal</span>
        <select name="decimalSep" defaultValue="," className={FIELD_INPUT}>
          <option value=",">Vírgula (1.234,56)</option>
          <option value=".">Ponto (1,234.56)</option>
        </select>
      </label>
      {error && (
        <p role="alert" className="text-sm text-destructive sm:col-span-2">
          {error}
        </p>
      )}
      <div className="sm:col-span-2">
        <Button type="submit" variant="secondary" disabled={create.isPending}>
          {create.isPending ? "Salvando…" : "Salvar perfil"}
        </Button>
      </div>
    </form>
  );
}
