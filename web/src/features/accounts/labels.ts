import type { Account, Category } from "./api";

export const ACCOUNT_KIND_LABELS: Record<Account["kind"], string> = {
  checking: "Conta corrente",
  savings: "Poupança",
  cash: "Dinheiro",
  investment: "Investimentos",
  other: "Outra",
};

export const CATEGORY_KIND_LABELS: Record<Category["kind"], string> = {
  income: "Receita",
  expense: "Despesa",
};

export const CATEGORY_NATURE_LABELS: Record<Category["nature"], string> = {
  fixed: "Fixa",
  variable: "Variável",
};
