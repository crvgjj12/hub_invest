import { useState } from "react";
import { useDiscreteMode } from "@/contexts/discreteMode";

/**
 * Campo de valor que respeita o modo discreto mesmo com o formulário aberto.
 * O valor do servidor nunca é copiado para o rascunho; um rascunho que nasceu
 * editando esse valor é descartado ao ocultar (padrão de AccountsSection).
 * Apagar o campo inteiro zera a origem: o que vier depois é da pessoa.
 */
export function useValorOculto(doServidor: string) {
  const { isDiscrete } = useDiscreteMode();
  const [digitado, setDigitado] = useState<string | null>(null);
  const [derivado, setDerivado] = useState(false);
  const [descartado, setDescartado] = useState(false);
  const [modoAnterior, setModoAnterior] = useState(isDiscrete);
  const [modoMudou, setModoMudou] = useState(false);

  // Ajuste durante o render, não em effect: o valor nunca chega a ser pintado.
  if (modoAnterior !== isDiscrete) {
    setModoAnterior(isDiscrete);
    setModoMudou(true);
    if (isDiscrete && derivado) {
      setDigitado(null);
      setDerivado(false);
      setDescartado(true);
    }
    if (!isDiscrete) setDescartado(false);
  }

  let dica: string | null = null;
  if (descartado) {
    dica =
      "O valor que você digitava foi apagado ao ocultar os valores. " +
      "O valor salvo não mudou. Digite de novo para alterar.";
  } else if (isDiscrete && doServidor !== "" && digitado === null) {
    dica = "Valor oculto; digite para alterar.";
  }

  return {
    valor: digitado ?? (isDiscrete ? "" : doServidor),
    dica,
    /** true depois de alternar o modo com o formulário aberto. */
    modoMudou,
    /** troca o nó do input: não sobra atributo value nem histórico de desfazer. */
    chaveDoCampo: isDiscrete ? "oculto" : "visivel",
    digitar(texto: string) {
      if (texto === "") setDerivado(false);
      else if (digitado === null && !isDiscrete && doServidor !== "") setDerivado(true);
      setDescartado(false);
      setDigitado(texto);
    },
    reiniciar() {
      setDigitado(null);
      setDerivado(false);
      setDescartado(false);
      setModoMudou(false);
    },
  };
}
