/**
 * Acessibilidade de erro de campo (Task #29 item 2), compartilhada entre Contas
 * e Categorias.
 *
 * O `Field` gera o id do erro a partir do `htmlFor`: "<id-do-campo>-error".
 * Aqui montamos o `aria-describedby` e levamos o foco ao primeiro campo
 * invalido na ordem visual do formulario.
 */

/** Ids que descrevem o campo: o erro (se houver) + ids extras (dica, aviso). */
export function describedBy(
  erros: Record<string, string>,
  campo: string,
  idDoCampo = `account-${campo}`,
  idsExtras: string[] = [],
): string | undefined {
  const ids: string[] = [];
  if (erros[campo]) ids.push(`${idDoCampo}-error`);
  ids.push(...idsExtras.filter(Boolean));
  return ids.length ? ids.join(" ") : undefined;
}

/**
 * Foca o primeiro campo invalido na ordem visual.
 * `idsPorCampo` mapeia o nome do erro para o id do elemento (alguns campos nao
 * seguem `account-<campo>`, como o saldo, que e' `account-opening`).
 */
export function focarPrimeiroInvalido(
  erros: Record<string, string>,
  ordem: string[],
  idsPorCampo: Record<string, string> = {},
): void {
  const campo = ordem.find((c) => erros[c]);
  if (!campo) return;
  const id = idsPorCampo[campo] ?? `account-${campo}`;
  // o input do saldo troca de no' com o modo discreto: procurar pelo id atual
  requestAnimationFrame(() => {
    const el = document.getElementById(id);
    if (el) (el as HTMLElement).focus();
  });
}
