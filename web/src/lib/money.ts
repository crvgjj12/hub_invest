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
  return `${negative ? "-" : ""}R$ ${reaisStr},${centavosStr}`;
}

const BRL_COMMA_PATTERN = /^([+-])?(?:(\d{1,3}(?:\.\d{3})*)|\d+)(?:,(\d{1,2}))?$/;
const BRL_DOT_DECIMAL_PATTERN = /^([+-])?(\d+)\.(\d{1,2})$/;

/**
 * Converte uma string monetária BRL (ex.: "1.234,56", "1234.56" ou "R$ 1.234,56") para centavos inteiros.
 * Retorna null se o formato for inválido ou exceder Number.MAX_SAFE_INTEGER.
 */
export function parseBRL(input: string): number | null {
  const cleaned = input.replace(/R\$/gi, "").replace(/[\s\u00a0]+/g, "");
  if (cleaned === "") return null;

  let sign = 1;
  let intPartRaw = "";
  let fracPartRaw = "";

  const commaMatch = BRL_COMMA_PATTERN.exec(cleaned);
  if (commaMatch) {
    sign = commaMatch[1] === "-" ? -1 : 1;
    const rawWithoutSign = cleaned.replace(/^[+-]/, "");
    const parts = rawWithoutSign.split(",");
    intPartRaw = (parts[0] ?? "").replace(/\./g, "");
    fracPartRaw = parts[1] ?? "";
  } else {
    const dotMatch = BRL_DOT_DECIMAL_PATTERN.exec(cleaned);
    if (!dotMatch) return null;
    sign = dotMatch[1] === "-" ? -1 : 1;
    intPartRaw = dotMatch[2] ?? "";
    fracPartRaw = dotMatch[3] ?? "";
  }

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