import { useState, type ReactNode } from "react";
import { DiscreteModeContext } from "./discreteMode";

export function DiscreteModeProvider({ children }: { children: ReactNode }) {
  const [isDiscrete, setDiscrete] = useState(false);

  const toggleDiscrete = () => setDiscrete((prev) => !prev);

  return (
    <DiscreteModeContext.Provider value={{ isDiscrete, toggleDiscrete, setDiscrete }}>
      {children}
    </DiscreteModeContext.Provider>
  );
}
