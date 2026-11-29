/**
 * Formata um valor inteiro em centavos para moeda BRL (pt-BR) sem aritmética de ponto flutuante.
 */
export function formatBRL(cents: number): string {
  if (!Number.isSafeInteger(cents)) {
    throw new RangeError("Valor em centavos deve ser um inteiro seguro");
  }
  const negative = cents < 0;
  const abs = Math.abs(cents);
  const centavos = abs % 100;
  const reais = (abs - centavos) / 100;
  const reaisStr = reais.toLocaleString("pt-BR");
  const centavosStr = String(centavos).padStart(2, "0");
  return `${negative ? "-" : ""}R$\u00a0${reaisStr},${centavosStr}`;
}

const BRL_PATTERN = /^([+-])?(?:(\d{1,3}(?:\.\d{3})*)|\d+)(?:,(\d{1,2}))?$/;

/**
 * Converte uma string monetária BRL (ex.: "1.234,56" ou "R$ 1.234,56") para centavos inteiros.
 * Retorna null se o formato for inválido ou exceder Number.MAX_SAFE_INTEGER.
 */
export function parseBRL(input: string): number | null {
  const cleaned = input.replace(/R\$/gi, "").replace(/[\s\u00a0]+/g, "");
  if (cleaned === "") return null;

  const match = BRL_PATTERN.exec(cleaned);
  if (!match) return null;

  const sign = match[1] === "-" ? -1 : 1;
  const rawWithoutSign = cleaned.replace(/^[+-]/, "");
  const parts = rawWithoutSign.split(",");
  const intPartRaw = (parts[0] ?? "").replace(/\./g, "");
  const fracPartRaw = parts[1] ?? "";

  if (intPartRaw === "") return null;

  const reais = Number(intPartRaw);
  const centavos = Number(fracPartRaw.padEnd(2, "0"));
  if (!Number.isSafeInteger(reais) || !Number.isSafeInteger(centavos)) {
    return null;
  }

  const total = reais * 100 + centavos;
  if (!Number.isSafeInteger(total)) return null;

  return total === 0 ? 0 : sign * total;
}
