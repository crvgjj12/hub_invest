import { useEffect, useRef } from "react";
import { Button } from "@/components/ui/Button";
import { MoneyValue } from "@/components/ui/MoneyValue";
import type { DuplicateCandidate } from "./api";

export interface DuplicateWarningDialogProps {
  open: boolean;
  candidatos: DuplicateCandidate[];
  onConfirm: () => void;
  onCancel: () => void;
}

const MAX_CANDIDATOS = 5;

/**
 * Aviso de transação repetida. Só avisa: o salvamento acontece no clique em
 * "Salvar mesmo assim" (onConfirm), nunca ao abrir.
 */
export function DuplicateWarningDialog({
  open,
  candidatos,
  onConfirm,
  onCancel,
}: DuplicateWarningDialogProps) {
  const tituloRef = useRef<HTMLHeadingElement>(null);

  useEffect(() => {
    if (!open) return;
    tituloRef.current?.focus();

    function aoTeclar(evento: KeyboardEvent) {
      if (evento.key === "Escape") onCancel();
    }
    document.addEventListener("keydown", aoTeclar);
    return () => document.removeEventListener("keydown", aoTeclar);
  }, [open, onCancel]);

  if (!open) return null;

  const visiveis = candidatos.slice(0, MAX_CANDIDATOS);

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="duplicada-titulo"
        className="w-full max-w-md space-y-3 rounded-lg border border-border bg-surface p-4 shadow-lg"
      >
        <div className="space-y-1">
          <h2
            id="duplicada-titulo"
            ref={tituloRef}
            tabIndex={-1}
            className="text-lg font-semibold text-fg"
          >
            Parece repetida
          </h2>
          <p className="text-sm text-muted">
            Já existe um lançamento parecido. Confira antes de salvar.
          </p>
        </div>

        <ul
          aria-label="Lançamentos parecidos"
          className="divide-y divide-border rounded-lg border border-border"
        >
          {visiveis.map((candidato) => (
            <li
              key={candidato.id}
              className="flex items-center justify-between gap-3 p-2 text-sm"
            >
              <span className="min-w-0">
                <span className="block truncate text-fg">
                  {candidato.description?.trim() || "Sem descrição"}
                </span>
                <span className="block text-xs text-muted">Data: {candidato.date}</span>
              </span>
              <MoneyValue cents={candidato.amount} className="font-semibold" />
            </li>
          ))}
        </ul>

        <div className="flex justify-end gap-2">
          <Button variant="secondary" size="sm" onClick={onCancel}>
            Voltar
          </Button>
          <Button size="sm" onClick={onConfirm}>
            Salvar mesmo assim
          </Button>
        </div>
      </div>
    </div>
  );
}
