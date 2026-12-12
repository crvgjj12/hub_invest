import { Button } from "@/components/ui/Button";
import { Dialog } from "@/components/ui/Dialog";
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
  if (!open) return null;

  const visiveis = candidatos.slice(0, MAX_CANDIDATOS);

  return (
    <Dialog title="Parece repetida" onClose={onCancel} focoInicial="titulo">
      <p className="text-sm text-muted">
        Já existe um lançamento parecido. Confira antes de salvar.
      </p>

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
    </Dialog>
  );
}
