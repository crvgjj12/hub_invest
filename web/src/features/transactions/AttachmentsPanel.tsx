import { useRef, useState } from "react";
import { Button } from "@/components/ui/Button";
import { LoadingSkeleton } from "@/components/ui/StateViews";
import { ApiError } from "@/api/errors";
import {
  type Attachment,
  downloadAttachment,
  friendlyError,
  useAttachments,
  useDeleteAttachment,
  useUploadAttachment,
} from "./api";
import {
  ALLOWED_ATTACHMENT_TYPES,
  MAX_ATTACHMENTS_PER_TRANSACTION,
  checkAttachmentFile,
  formatBytes,
} from "./attachments";

const CODIGOS: Record<string, string> = {
  anexo_tipo_invalido: "Tipo não aceito. Envie PDF, JPG ou PNG.",
  anexo_tamanho_invalido: "Arquivo acima de 5 MB. Escolha um arquivo menor.",
  anexo_limite_atingido: "Limite de anexos atingido (3 por lançamento, 50 MB no total).",
};

function uploadMessage(error: unknown): string {
  if (error instanceof ApiError) {
    const msg = CODIGOS[error.code];
    if (msg) return msg;
  }
  return friendlyError(error);
}

/** Anexos de um lançamento (R7): enviar, baixar e apagar. */
export function AttachmentsPanel({ transactionId }: { transactionId: string }) {
  const list = useAttachments(transactionId);
  const upload = useUploadAttachment(transactionId);
  const remove = useDeleteAttachment(transactionId);
  const [fileError, setFileError] = useState<string | null>(null);
  const [downloadError, setDownloadError] = useState<string | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);

  const items = list.data?.items ?? [];
  const used = items.reduce((total, a) => total + a.size, 0);
  const full = items.length >= MAX_ATTACHMENTS_PER_TRANSACTION;

  function onPick(file: File | undefined) {
    setFileError(null);
    upload.reset();
    if (!file) return;
    const check = checkAttachmentFile(file);
    if (!check.ok) {
      setFileError(check.message);
      if (inputRef.current) inputRef.current.value = "";
      return;
    }
    upload.mutate(file, {
      onSettled: () => {
        if (inputRef.current) inputRef.current.value = "";
      },
    });
  }

  async function onDownload(att: Attachment) {
    setDownloadError(null);
    try {
      await downloadAttachment(transactionId, att);
    } catch (error) {
      setDownloadError(friendlyError(error));
    }
  }

  const inputId = `anexo-${transactionId}`;
  return (
    <section aria-label="Anexos" className="space-y-2 border-t border-border pt-3">
      {list.isPending && <LoadingSkeleton lines={1} label="Carregando anexos" />}
      {list.isError && (
        <div role="alert" className="space-y-1 text-sm">
          <p className="text-fg">Não foi possível carregar os anexos. {friendlyError(list.error)}</p>
          <Button variant="secondary" size="sm" onClick={() => list.refetch()}>
            Tentar de novo
          </Button>
        </div>
      )}
      {list.isSuccess && (
        <>
          <p className="text-xs text-muted">
            {items.length} de {MAX_ATTACHMENTS_PER_TRANSACTION} anexos · {formatBytes(used)} usados neste
            lançamento
          </p>
          {items.length === 0 ? (
            <p className="text-sm text-muted">Nenhum anexo neste lançamento.</p>
          ) : (
            <ul aria-label="Lista de anexos" className="divide-y divide-border rounded-lg border border-border">
              {items.map((att) => (
                <li key={att.id} className="flex flex-wrap items-center justify-between gap-2 p-2 text-sm">
                  <span className="min-w-0 truncate text-fg">
                    {att.filename} <span className="text-xs text-muted">({formatBytes(att.size)})</span>
                  </span>
                  <span className="flex gap-2">
                    <Button variant="secondary" size="sm" onClick={() => onDownload(att)}>
                      Baixar<span className="sr-only"> {att.filename}</span>
                    </Button>
                    <Button
                      variant="destructive"
                      size="sm"
                      disabled={remove.isPending}
                      onClick={() => remove.mutate(att.id)}
                    >
                      Apagar<span className="sr-only"> {att.filename}</span>
                    </Button>
                  </span>
                </li>
              ))}
            </ul>
          )}
          <div className="space-y-1">
            <label htmlFor={inputId} className="block text-xs font-medium text-muted">
              Enviar anexo (PDF, JPG ou PNG, até 5 MB)
            </label>
            <input
              ref={inputRef}
              id={inputId}
              type="file"
              accept={ALLOWED_ATTACHMENT_TYPES.join(",")}
              disabled={full || upload.isPending}
              onChange={(e) => onPick(e.target.files?.[0])}
              className="block w-full text-sm text-fg"
            />
            {full && <p className="text-xs text-muted">Limite de 3 anexos atingido. Apague um para enviar outro.</p>}
          </div>
        </>
      )}
      {upload.isPending && <p className="text-xs text-muted">Enviando…</p>}
      <div aria-live="assertive">
        {fileError && <p role="alert" className="text-sm text-destructive">{fileError}</p>}
        {upload.isError && <p role="alert" className="text-sm text-destructive">{uploadMessage(upload.error)}</p>}
        {remove.isError && <p role="alert" className="text-sm text-destructive">{friendlyError(remove.error)}</p>}
        {downloadError && <p role="alert" className="text-sm text-destructive">{downloadError}</p>}
      </div>
    </section>
  );
}
