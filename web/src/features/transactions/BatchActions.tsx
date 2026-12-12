import { useState } from "react";
import { Button } from "@/components/ui/Button";
import { Dialog } from "@/components/ui/Dialog";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { ApiError } from "@/api/errors";
import { friendlyError, useBatchTransactions, type Necessity } from "./api";
import { MAX_BATCH_IDS } from "./attachments";

interface BatchActionsProps {
  selectedIds: string[];
  onClear: () => void;
}

type Mode = "none" | "delete" | "edit";

/** Barra fixa de ação em lote (R6). Só some os itens da tela depois de o servidor confirmar (204). */
export function BatchActions({ selectedIds, onClear }: BatchActionsProps) {
  const [mode, setMode] = useState<Mode>("none");
  const [necessity, setNecessity] = useState<Necessity | "">("");
  const [tag, setTag] = useState("");
  const batch = useBatchTransactions();

  const count = selectedIds.length;
  const overLimit = count > MAX_BATCH_IDS;
  const failedIds =
    batch.error instanceof ApiError ? batch.error.fields.map((f) => f.field).filter(Boolean) : [];

  function close() {
    setMode("none");
    batch.reset();
  }

  function finish() {
    setMode("none");
    setNecessity("");
    setTag("");
    batch.reset();
    onClear();
  }

  function confirmDelete() {
    batch.mutate({ ids: selectedIds, op: "delete" }, { onSuccess: finish });
  }

  function confirmEdit() {
    const nome = tag.trim();
    const patch = {
      ...(necessity ? { necessity } : {}),
      ...(nome ? { addTags: [nome] } : {}),
    };
    if (Object.keys(patch).length === 0) return;
    batch.mutate({ ids: selectedIds, op: "update", patch }, { onSuccess: finish });
  }

  const erro = batch.isError && (
    <div role="alert" className="space-y-1 rounded-md border border-destructive p-2 text-sm">
      <p className="font-medium text-fg">Nada foi alterado. Os itens continuam selecionados.</p>
      <p className="text-muted">{friendlyError(batch.error)}</p>
      {failedIds.length > 0 && (
        <p className="break-all text-xs text-muted">
          Itens com problema ({failedIds.length}): {failedIds.join(", ")}
        </p>
      )}
    </div>
  );

  return (
    <>
      <div
        role="region"
        aria-label="Ações em lote"
        className="sticky bottom-0 z-40 flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border bg-surface-elevated p-3 shadow-lg"
      >
        <p aria-live="polite" className="text-sm font-medium text-fg">
          {count} {count === 1 ? "selecionado" : "selecionados"}
        </p>
        <div className="flex flex-wrap items-center gap-2">
          {overLimit && (
            <p role="alert" className="text-xs text-destructive">
              Limite de {MAX_BATCH_IDS} itens por lote. Desmarque alguns.
            </p>
          )}
          <Button variant="secondary" size="sm" disabled={overLimit} onClick={() => setMode("edit")}>
            Editar
          </Button>
          <Button variant="destructive" size="sm" disabled={overLimit} onClick={() => setMode("delete")}>
            Apagar
          </Button>
          <Button variant="ghost" size="sm" onClick={onClear}>
            Limpar seleção
          </Button>
        </div>
      </div>

      {mode === "delete" && (
        <Dialog focoInicial="titulo" title={`Apagar ${count} ${count === 1 ? "lançamento" : "lançamentos"}?`} onClose={close}>
          <p className="text-sm text-muted">
            Os {count} itens selecionados serão apagados. A operação vale para todos ou para nenhum.
          </p>
          {erro}
          <div className="flex justify-end gap-2">
            <Button variant="secondary" size="sm" onClick={close} disabled={batch.isPending}>
              Cancelar
            </Button>
            <Button variant="destructive" size="sm" onClick={confirmDelete} disabled={batch.isPending}>
              {batch.isPending ? "Apagando…" : `Apagar ${count}`}
            </Button>
          </div>
        </Dialog>
      )}

      {mode === "edit" && (
        <Dialog title={`Editar ${count} ${count === 1 ? "lançamento" : "lançamentos"}`} onClose={close}>
          <div className="space-y-1">
            <label htmlFor="lote-necessidade" className="block text-xs font-medium text-muted">
              Necessidade
            </label>
            <select
              id="lote-necessidade"
              value={necessity}
              onChange={(e) => setNecessity(e.target.value as Necessity | "")}
              className={FIELD_INPUT}
            >
              <option value="">Não alterar</option>
              <option value="essencial">Essencial</option>
              <option value="superfluo">Supérfluo</option>
            </select>
          </div>
          <div className="space-y-1">
            <label htmlFor="lote-tag" className="block text-xs font-medium text-muted">
              Adicionar tag
            </label>
            <input
              id="lote-tag"
              value={tag}
              maxLength={30}
              onChange={(e) => setTag(e.target.value)}
              className={FIELD_INPUT}
            />
          </div>
          {erro}
          <div className="flex justify-end gap-2">
            <Button variant="secondary" size="sm" onClick={close} disabled={batch.isPending}>
              Cancelar
            </Button>
            <Button
              size="sm"
              onClick={confirmEdit}
              disabled={batch.isPending || (!necessity && !tag.trim())}
            >
              {batch.isPending ? "Salvando…" : "Aplicar"}
            </Button>
          </div>
        </Dialog>
      )}
    </>
  );
}
