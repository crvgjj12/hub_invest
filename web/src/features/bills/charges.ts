import { ApiError, friendlyError } from "@/api/errors";

/**
 * "2" -> 200, "2,5" -> 250, "0.75" -> 75 (basis points = centesimos de ponto percentual).
 * Aritmetica inteira, sem float. Null se o texto nao for um percentual com ate 2 casas.
 */
export function percentToBp(texto: string): number | null {
  const m = /^(\d{1,3})(?:[.,](\d{1,2}))?$/.exec(texto.trim());
  if (!m) return null;
  return Number(m[1]) * 100 + Number((m[2] ?? "").padEnd(2, "0"));
}

/** 250 -> "2,5"; 200 -> "2". */
export function bpToPercent(bp: number): string {
  const inteiro = Math.floor(bp / 100);
  const resto = bp % 100;
  if (resto === 0) return String(inteiro);
  return `${inteiro},${String(resto).padStart(2, "0").replace(/0$/, "")}`;
}

/** 1234 -> "12,34" (sem "R$", para campo editavel). */
export function centsToInput(cents: number): string {
  const c = cents % 100;
  return `${Math.floor(cents / 100)},${String(c).padStart(2, "0")}`;
}

/** Mensagem em texto para o dialogo: a do servidor (400/409), senao a amigavel. */
export function mensagemDoErro(error: unknown): string {
  if (error instanceof ApiError) {
    const campo = error.fields[0]?.message;
    return campo ?? error.serverMessage ?? friendlyError(error);
  }
  return friendlyError(error);
}

export const LIMITE_MULTA_BP = 2000;
export const LIMITE_JUROS_BP = 1000;
