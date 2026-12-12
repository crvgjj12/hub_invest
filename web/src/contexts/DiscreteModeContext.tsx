import { useState, type ReactNode } from "react";
import { DiscreteModeContext } from "./discreteMode";

const CHAVE = "hub_invest_discreto";

function lerDiscreto(): boolean {
  try {
    return localStorage.getItem(CHAVE) === "1";
  } catch {
    return false;
  }
}

export function DiscreteModeProvider({ children }: { children: ReactNode }) {
  // Lido já no primeiro desenho: num efeito, os valores piscariam na tela.
  const [isDiscrete, setEstado] = useState(lerDiscreto);

  // Só grava quando a pessoa escolhe: abrir a tela não toca no armazenamento.
  const setDiscrete = (valor: boolean) => {
    setEstado(valor);
    try {
      localStorage.setItem(CHAVE, valor ? "1" : "0");
    } catch {
      // Sem armazenamento: a preferência vale só até recarregar.
    }
  };

  const toggleDiscrete = () => setDiscrete(!isDiscrete);

  return (
    <DiscreteModeContext.Provider value={{ isDiscrete, toggleDiscrete, setDiscrete }}>
      {children}
    </DiscreteModeContext.Provider>
  );
}
