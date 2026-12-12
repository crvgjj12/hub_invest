/**
 * "2,5" / "2.50" (% a.m.) -> basis points inteiros (250), sem float.
 * Aceita ate 2 casas decimais; qualquer outra coisa devolve null.
 */
export function pctParaBps(texto: string): number | null {
  const m = /^(\d{1,3})(?:[.,](\d{1,2}))?$/.exec(texto.trim());
  if (!m) return null;
  const frac = (m[2] ?? "").padEnd(2, "0");
  return Number(m[1]) * 100 + Number(frac);
}
