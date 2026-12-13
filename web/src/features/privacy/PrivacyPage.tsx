import { useState } from "react";
import { friendlyError } from "@/api/errors";
import { Button } from "@/components/ui/Button";
import { Card } from "@/components/ui/Card";
import { Dialog } from "@/components/ui/Dialog";
import { useToast } from "@/contexts/toast";
import { downloadAttachment } from "@/features/transactions/api";
import { formatBytes } from "@/features/transactions/attachments";
import { DeleteAccountCard } from "./DeleteAccountCard";
import { useExportData, type ExportAttachment, type UserDataExport } from "./api";

const EXTENSOES: Record<string, string> = {
  "application/pdf": "pdf",
  "image/jpeg": "jpg",
  "image/png": "png",
};

/** O export não traz o nome original do anexo: monta um nome neutro. */
function nomeDoAnexo(att: ExportAttachment, numero: number): string {
  return `anexo-${numero}.${EXTENSOES[att.contentType] ?? "bin"}`;
}

function salvarExport(data: UserDataExport) {
  const hoje = new Date();
  const dia = [hoje.getFullYear(), hoje.getMonth() + 1, hoje.getDate()]
    .map((parte) => String(parte).padStart(2, "0"))
    .join("-");
  const url = URL.createObjectURL(
    new Blob([JSON.stringify(data, null, 2)], { type: "application/json" }),
  );
  const link = document.createElement("a");
  link.href = url;
  link.download = `hub_invest-dados-${dia}.json`;
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}

export default function PrivacyPage() {
  const exportData = useExportData();
  const { notify } = useToast();
  const [confirmando, setConfirmando] = useState(false);
  const [anexos, setAnexos] = useState<ExportAttachment[]>([]);
  const [erro, setErro] = useState<string | null>(null);
  const [erroAnexo, setErroAnexo] = useState<string | null>(null);
  const [preparando, setPreparando] = useState(false);

  async function baixar() {
    setConfirmando(false);
    setErro(null);
    setPreparando(true);
    try {
      const data = await exportData.mutateAsync();
      salvarExport(data);
      setAnexos(data.attachments ?? []);
      notify("Arquivo baixado.");
    } catch (error) {
      setErro(friendlyError(error));
    } finally {
      // Só a lista de anexos fica na tela; o resto do export é descartado.
      exportData.reset();
      setPreparando(false);
    }
  }

  async function baixarAnexo(att: ExportAttachment, numero: number) {
    setErroAnexo(null);
    try {
      await downloadAttachment(att.transactionId, {
        id: att.id,
        filename: nomeDoAnexo(att, numero),
        contentType: att.contentType as "application/pdf",
        size: att.size,
        createdAt: att.createdAt,
      });
    } catch (error) {
      setErroAnexo(friendlyError(error));
    }
  }

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight">Privacidade</h1>
        <p className="text-sm text-muted">Seus dados são seus (LGPD).</p>
      </div>

      <Card className="space-y-3 p-5">
        <h2 className="text-lg font-semibold">Baixar meus dados</h2>
        <p className="text-sm text-muted">
          Um arquivo com contas, lançamentos, cartões e demais registros da sua conta.
        </p>
        {/* aria-disabled em vez de disabled: o foco volta para cá quando o diálogo fecha. */}
        <Button
          className="min-h-11 sm:min-h-11"
          aria-disabled={preparando}
          onClick={() => !preparando && setConfirmando(true)}
        >
          Baixar meus dados
        </Button>
        <p role="status" className="text-sm text-muted">
          {preparando ? "Preparando arquivo..." : ""}
        </p>
        {erro && (
          <div role="alert" className="space-y-2">
            <p className="text-sm text-destructive">{erro}</p>
            <Button variant="secondary" className="min-h-11 sm:min-h-11" onClick={baixar}>
              Tentar de novo
            </Button>
          </div>
        )}
      </Card>

      {anexos.length > 0 && (
        <Card className="space-y-3 p-5">
          <h2 className="text-lg font-semibold">Seus anexos ({anexos.length})</h2>
          <p className="text-sm text-muted">
            O arquivo de dados não inclui os anexos em si: baixe cada um aqui.
          </p>
          <ul className="divide-y divide-border">
            {anexos.map((att, indice) => (
              <li key={att.id} className="flex items-center justify-between gap-3 py-2">
                <span className="min-w-0 text-sm">
                  <span className="block truncate">{nomeDoAnexo(att, indice + 1)}</span>
                  <span className="text-muted">{formatBytes(att.size)}</span>
                  {/* Sem downloadPath (lançamento na lixeira) o download responde 404. */}
                  {!att.downloadPath && (
                    <span className="block text-muted">
                      Indisponível: o lançamento está na lixeira.
                    </span>
                  )}
                </span>
                {att.downloadPath && (
                  <Button
                    variant="secondary"
                    className="min-h-11 sm:min-h-11"
                    aria-label={`Baixar ${nomeDoAnexo(att, indice + 1)}`}
                    onClick={() => baixarAnexo(att, indice + 1)}
                  >
                    Baixar
                  </Button>
                )}
              </li>
            ))}
          </ul>
          {erroAnexo && (
            <p role="alert" className="text-sm text-destructive">
              {erroAnexo}
            </p>
          )}
        </Card>
      )}

      <DeleteAccountCard />

      {confirmando && (
        <Dialog title="Baixar meus dados" focoInicial="titulo" onClose={() => setConfirmando(false)}>
          <p className="text-sm">
            O arquivo é texto aberto: quem abrir vê seus gastos. Guarde em lugar seguro e apague
            depois de usar.
          </p>
          <div className="flex justify-end gap-2">
            <Button
              variant="secondary"
              className="min-h-11 sm:min-h-11"
              onClick={() => setConfirmando(false)}
            >
              Cancelar
            </Button>
            <Button className="min-h-11 sm:min-h-11" onClick={baixar}>
              Baixar
            </Button>
          </div>
        </Dialog>
      )}
    </div>
  );
}
