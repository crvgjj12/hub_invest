import { useState } from "react";
import { Button } from "@/components/ui/Button";
import { EmptyState, ErrorState, LoadingSkeleton } from "@/components/ui/StateViews";
import { importError, useBatches, useUndoBatch } from "./api";

export function BatchList() {
  const batches = useBatches();
  const undo = useUndoBatch();
  const [armed, setArmed] = useState<string | null>(null);
  const items = batches.data?.pages.flatMap((p) => p.items) ?? [];

  function click(id: string) {
    if (armed !== id) {
      setArmed(id);
      return;
    }
    setArmed(null);
    undo.mutate(id);
  }

  return (
    <section aria-labelledby="batches-title" className="space-y-3">
      <h2 id="batches-title" className="text-lg font-semibold">
        Lotes importados
      </h2>
      <p role="status" className="sr-only">
        {undo.isSuccess ? "Lote desfeito." : ""}
      </p>
      {undo.isError && (
        <p role="alert" className="text-sm text-destructive">
          {importError(undo.error)}
        </p>
      )}
      {batches.isPending ? (
        <LoadingSkeleton label="Carregando lotes…" />
      ) : batches.isError && items.length === 0 ? (
        <ErrorState message={importError(batches.error)} onRetry={() => void batches.refetch()} />
      ) : items.length === 0 ? (
        <EmptyState
          title="Nenhum lote ainda"
          description="Os extratos importados aparecem aqui e podem ser desfeitos."
        />
      ) : (
        <ul className="divide-y divide-border rounded-lg border border-border">
          {items.map((batch) => (
            <li key={batch.id} className="flex flex-wrap items-center justify-between gap-2 p-3">
              <div className="min-w-0 text-sm">
                <p className="font-medium break-all">{batch.fileName}</p>
                <p className="text-muted">
                  {batch.format.toUpperCase()} · {batch.itemCount} lançamento(s) ·{" "}
                  {new Date(batch.createdAt).toLocaleDateString("pt-BR")}
                </p>
              </div>
              {batch.undoneAt ? (
                <span className="text-sm text-muted">Desfeito</span>
              ) : (
                <Button
                  size="sm"
                  variant={armed === batch.id ? "destructive" : "secondary"}
                  disabled={undo.isPending}
                  onClick={() => click(batch.id)}
                  onBlur={() => setArmed(null)}
                  onKeyDown={(e) => e.key === "Escape" && setArmed(null)}
                  aria-label={`${armed === batch.id ? "Confirmar: desfazer" : "Desfazer"} lote ${batch.fileName}`}
                >
                  {armed === batch.id ? "Clique de novo para desfazer" : "Desfazer lote"}
                </Button>
              )}
            </li>
          ))}
        </ul>
      )}
      {batches.hasNextPage && (
        <Button
          variant="secondary"
          disabled={batches.isFetchingNextPage}
          onClick={() => void batches.fetchNextPage()}
        >
          Carregar mais
        </Button>
      )}
    </section>
  );
}
