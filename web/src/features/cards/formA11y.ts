/** Liga o erro do campo (id "<idDoCampo>-error", gerado pelo Field) ao campo. */
export function erroDescrito(
  erros: Record<string, string>,
  campo: string,
  idDoCampo: string,
): string | undefined {
  return erros[campo] ? `${idDoCampo}-error` : undefined;
}

/** Foca o primeiro campo invalido na ordem visual do formulario. */
export function focarPrimeiro(erros: Record<string, string>, ordem: [string, string][]): void {
  const alvo = ordem.find(([campo]) => erros[campo]);
  if (!alvo) return;
  requestAnimationFrame(() => document.getElementById(alvo[1])?.focus());
}

/** Dia do mes valido (1..31) ou null. */
export function lerDia(texto: string): number | null {
  if (!/^\d{1,2}$/.test(texto.trim())) return null;
  const n = Number(texto.trim());
  return n >= 1 && n <= 31 ? n : null;
}

/** Hoje em YYYY-MM-DD no fuso local. */
export function hojeISO(agora = new Date()): string {
  const m = String(agora.getMonth() + 1).padStart(2, "0");
  const d = String(agora.getDate()).padStart(2, "0");
  return `${agora.getFullYear()}-${m}-${d}`;
}
