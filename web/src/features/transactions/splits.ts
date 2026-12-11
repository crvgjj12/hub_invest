/** Regras da divisão (R2), sempre em centavos inteiros. */
export const MIN_SPLITS = 2;
export const MAX_SPLITS = 20;

export interface SplitStatus {
  /** Total das partes menos o valor do lançamento: >0 passou, <0 falta. */
  diff: number;
  matches: boolean;
}

export function splitStatus(total: number, parts: number[]): SplitStatus {
  const sum = parts.reduce((acc, p) => acc + p, 0);
  const diff = sum - total;
  return { diff, matches: diff === 0 && parts.length >= MIN_SPLITS && parts.every((p) => p >= 1) };
}

/** R3: trim, minúsculas e espaços internos viram um só. */
export function normalizeTag(raw: string): string {
  return raw.trim().toLowerCase().replace(/\s+/g, " ");
}
