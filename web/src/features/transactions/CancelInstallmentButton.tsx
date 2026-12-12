import { useState } from "react";
import { Button } from "@/components/ui/Button";
import { friendlyError, isNotFound } from "@/api/errors";
import { useCancelInstallments } from "../cards/installmentsApi";

/** Cancela o plano parcelado inteiro; parcelas já pagas permanecem. */
export function CancelInstallmentButton({ planId, label }: { planId: string; label: string }) {
  const cancel = useCancelInstallments();
  const [confirming, setConfirming] = useState(false);
  const [message, setMessage] = useState<{ tone: "ok" | "erro"; text: string } | null>(null);

  async function handleCancel() {
    try {
      await cancel.mutateAsync(planId);
      setMessage({ tone: "ok", text: "Parcelamento cancelado." });
    } catch (error) {
      setMessage({
        tone: "erro",
        text: isNotFound(error) ? "Este parcelamento já não está disponível." : friendlyError(error),
      });
    } finally {
      setConfirming(false);
    }
  }

  if (confirming) {
    return (
      <div role="group" aria-label={`Cancelar parcelamento de ${label}?`} className="space-y-2">
        <p className="text-xs text-muted">
          Cancela as parcelas ainda não pagas deste plano. As parcelas já pagas permanecem.
        </p>
        <div className="flex gap-2">
          <Button variant="destructive" size="sm" className="min-h-11" onClick={handleCancel} disabled={cancel.isPending}>
            {cancel.isPending ? "Cancelando…" : "Confirmar cancelamento"}
          </Button>
          <Button variant="ghost" size="sm" className="min-h-11" onClick={() => setConfirming(false)} disabled={cancel.isPending}>
            Voltar
          </Button>
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-1">
      <Button
        variant="ghost"
        size="sm"
        className="min-h-11"
        aria-label={`Cancelar parcelamento de ${label}`}
        onClick={() => {
          setMessage(null);
          setConfirming(true);
        }}
      >
        Cancelar parcelamento
      </Button>
      {message && (
        <p role={message.tone === "erro" ? "alert" : "status"} className={message.tone === "erro" ? "text-sm text-destructive" : "text-sm text-muted"}>
          {message.text}
        </p>
      )}
    </div>
  );
}
