import type { TransactionKind, TransactionStatus } from "./api";

export const TRANSACTION_KIND_LABELS: Record<TransactionKind, string> = {
  income: "Receita",
  expense: "Despesa",
  refund: "Estorno",
  transfer: "Transferência",
};

export const TRANSACTION_STATUS_LABELS: Record<TransactionStatus, string> = {
  posted: "Efetivada",
  planned: "Planejada",
};

/** Formata data ISO (YYYY-MM-DD) para DD/MM/AAAA em pt-BR. */
export function formatDatePtBR(isoDate: string): string {
  const match = /^(\d{4})-(\d{2})-(\d{2})/.exec(isoDate.trim());
  if (!match) return isoDate;
  return `${match[3]}/${match[2]}/${match[1]}`;
}
