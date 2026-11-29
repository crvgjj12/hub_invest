import { createContext, useContext } from "react";

export interface DiscreteModeContextValue {
  isDiscrete: boolean;
  toggleDiscrete: () => void;
  setDiscrete: (value: boolean) => void;
}

export const DiscreteModeContext = createContext<DiscreteModeContextValue | null>(null);

export function useDiscreteMode(): DiscreteModeContextValue {
  const ctx = useContext(DiscreteModeContext);
  if (!ctx) throw new Error("useDiscreteMode deve ser usado dentro de DiscreteModeProvider");
  return ctx;
}
