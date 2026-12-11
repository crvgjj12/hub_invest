import { useCallback, useState } from "react";
import { checarDuplicadas, type DuplicateCandidate, type DuplicateCheckInput } from "./api";

export interface DuplicateCheckResult {
  candidatos: DuplicateCandidate[];
}

/**
 * Checagem de transação repetida com falha aberta: rede fora ou rota 501
 * devolvem lista vazia em vez de lançar, para a checagem nunca impedir salvar.
 */
export function useDuplicateCheck() {
  const [verificando, setVerificando] = useState(false);

  const verificar = useCallback(async (entrada: DuplicateCheckInput): Promise<DuplicateCheckResult> => {
    setVerificando(true);
    try {
      return { candidatos: await checarDuplicadas(entrada) };
    } catch {
      return { candidatos: [] };
    } finally {
      setVerificando(false);
    }
  }, []);

  return { verificar, verificando };
}
