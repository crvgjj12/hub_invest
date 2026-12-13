import { useState, type FormEvent } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { ApiError, friendlyError } from "@/api/errors";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Dialog } from "@/components/ui/Dialog";
import { FIELD_INPUT } from "@/components/ui/fieldStyles";
import { useAuth } from "@/contexts/auth";
import { useToast } from "@/contexts/toast";
import type { components } from "@/api/schema.gen";
import { FRASE_DE_EXCLUSAO, useDeleteAccount } from "./api";

const ALVO = "min-h-11 sm:min-h-11";

export function DeleteAccountCard() {
  const excluir = useDeleteAccount();
  const queryClient = useQueryClient();
  const { lockSession } = useAuth();
  const { notify } = useToast();
  const [aberto, setAberto] = useState(false);
  const [frase, setFrase] = useState("");
  const [erro, setErro] = useState<string | null>(null);
  const [precisaEntrar, setPrecisaEntrar] = useState(false);
  const [excluindo, setExcluindo] = useState(false);

  function abrir() {
    setFrase("");
    setErro(null);
    setPrecisaEntrar(false);
    setAberto(true);
  }

  function fechar() {
    if (!excluindo) setAberto(false);
  }

  async function enviar(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (excluindo || frase !== FRASE_DE_EXCLUSAO) return;
    setErro(null);
    setPrecisaEntrar(false);
    setExcluindo(true);
    try {
      await excluir.mutateAsync();
      // Ler antes de limpar o cache.
      const config =
        queryClient.getQueryData<components["schemas"]["PublicConfig"]>(["public-config"]);
      if (config?.loginRemoval) {
        notify("Seus dados foram apagados e seu login também.");
      } else {
        // Fica na tela até fechar: ainda há uma providência a tomar.
        notify(
          "Seus dados foram apagados. Seu login ainda existe. Peça a remoção a quem administra o app.",
          "error",
        );
      }
      queryClient.clear();
      await lockSession("manual");
    } catch (error) {
      const codigo = error instanceof ApiError ? error.code : "";
      if (codigo === "reauth_necessaria") {
        setPrecisaEntrar(true);
        setErro("Por segurança, entre de novo e repita.");
      } else if (codigo === "login_nao_removido") {
        // Os dados já sumiram do servidor: nada deles pode ficar em cache.
        queryClient.removeQueries({ predicate: (q) => q.queryKey[0] !== "public-config" });
        setErro("Seus dados foram apagados, mas o login não. Tente de novo.");
      } else {
        setErro(friendlyError(error));
      }
      setExcluindo(false);
    }
  }

  return (
    <Card className="space-y-3 border-destructive/50 p-5">
      <h2 className="text-lg font-semibold text-destructive">Excluir minha conta</h2>
      <p className="text-sm">
        Apaga contas, transações, cartões, metas, regras, importações e anexos. Não dá para
        desfazer.
      </p>
      <p className="text-sm text-muted">
        Antes, baixe seus dados acima. Cópias de segurança do provedor e arquivos que você baixou
        não são alcançados.
      </p>
      <Button variant="destructive" className={ALVO} onClick={abrir}>
        Excluir minha conta
      </Button>

      {aberto && (
        <Dialog title="Excluir minha conta" onClose={fechar}>
          <form className="space-y-4" onSubmit={enviar}>
            <p className="text-sm">
              Esta ação apaga todos os seus dados. Não dá para desfazer.
            </p>
            <div className="flex flex-col gap-1">
              <label htmlFor="excluir-frase" className="text-sm font-medium">
                Digite {FRASE_DE_EXCLUSAO}
              </label>
              <input
                id="excluir-frase"
                className={`${FIELD_INPUT} min-h-11`}
                autoComplete="off"
                autoCapitalize="characters"
                spellCheck={false}
                value={frase}
                onChange={(e) => setFrase(e.target.value)}
                aria-describedby={erro ? "excluir-erro" : undefined}
              />
            </div>
            {erro && (
              <p id="excluir-erro" role="alert" className="text-sm text-destructive">
                {erro}
              </p>
            )}
            {precisaEntrar && (
              <Button className={ALVO} onClick={() => void lockSession("manual")}>
                Entrar de novo
              </Button>
            )}
            <div className="flex flex-wrap justify-end gap-2">
              <Button variant="secondary" className={ALVO} onClick={fechar} disabled={excluindo}>
                Cancelar
              </Button>
              <Button
                type="submit"
                variant="destructive"
                className={ALVO}
                disabled={excluindo || frase !== FRASE_DE_EXCLUSAO}
              >
                {excluindo ? "Excluindo..." : "Excluir tudo"}
              </Button>
            </div>
          </form>
        </Dialog>
      )}
    </Card>
  );
}
