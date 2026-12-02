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
