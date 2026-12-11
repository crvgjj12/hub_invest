export const MAX_ATTACHMENT_BYTES = 5 * 1024 * 1024;
export const MAX_ATTACHMENTS_PER_TRANSACTION = 3;
export const MAX_BATCH_IDS = 200;
export const ALLOWED_ATTACHMENT_TYPES = ["application/pdf", "image/jpeg", "image/png"] as const;

export type AttachmentCheck = { ok: true } | { ok: false; message: string };

/** Confere o arquivo ANTES de enviar: tipo e tamanho (o servidor confere de novo). */
export function checkAttachmentFile(file: { type: string; size: number }): AttachmentCheck {
  if (!(ALLOWED_ATTACHMENT_TYPES as readonly string[]).includes(file.type)) {
    return { ok: false, message: "Tipo não aceito. Envie PDF, JPG ou PNG." };
  }
  if (file.size > MAX_ATTACHMENT_BYTES) {
    return { ok: false, message: "Arquivo acima de 5 MB. Escolha um arquivo menor." };
  }
  return { ok: true };
}

export function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}
