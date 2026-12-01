import { useCallback, useState, type ReactNode } from "react";
import { AlertCircle, CheckCircle2, X } from "lucide-react";
import { ToastContext } from "@/contexts/toast";
import { cn } from "@/lib/cn";

interface ToastItem {
  id: number;
  message: string;
  tone: "success" | "error";
}

export function ToastProvider({ children }: { children: ReactNode }) {
  const [items, setItems] = useState<ToastItem[]>([]);

  const dismiss = useCallback((id: number) => {
    setItems((prev) => prev.filter((item) => item.id !== id));
  }, []);

  const notify = useCallback(
    (message: string, tone: "success" | "error" = "success") => {
      const id = Date.now() + Math.floor(Math.random() * 1000);
      setItems((prev) => [...prev, { id, message, tone }]);
      /* Erro NAO some sozinho: mensagem de falha precisa ser lida e resolvida.
         Sucesso continua saindo em 4s. */
      if (tone === "success") {
        window.setTimeout(() => {
          setItems((prev) => prev.filter((item) => item.id !== id));
        }, 4000);
      }
    },
    [],
  );

  return (
    <ToastContext.Provider value={{ notify }}>
      {children}
      {/* Unico container vivo, sempre montado. Os itens NAO tem role=status
          proprio: isso anunciava em dobro dentro da regiao aria-live. */}
      <div
        aria-live="polite"
        aria-atomic="false"
        className="fixed bottom-20 right-4 z-50 flex flex-col gap-2 sm:bottom-4 max-w-sm"
      >
        {items.map((item) => (
          <div
            key={item.id}
            data-toast-tone={item.tone}
            className={cn(
              "flex items-center gap-2 rounded-md border px-3 py-2 text-sm shadow-sm bg-surface text-fg",
              item.tone === "error" ? "border-destructive/50" : "border-accent/50",
            )}
          >
            {item.tone === "error" ? (
              <AlertCircle
                data-icon="alert-circle"
                className="h-4 w-4 shrink-0 text-destructive"
                aria-hidden="true"
              />
            ) : (
              <CheckCircle2
                data-icon="check"
                className="h-4 w-4 shrink-0 text-accent"
                aria-hidden="true"
              />
            )}
            <span className="flex-1">{item.message}</span>
            <button
              type="button"
              onClick={() => dismiss(item.id)}
              aria-label="Fechar aviso"
              className="inline-flex min-h-11 min-w-11 items-center justify-center rounded text-muted hover:text-fg cursor-pointer sm:min-h-6 sm:min-w-6"
            >
              <X className="h-3.5 w-3.5" aria-hidden="true" />
            </button>
          </div>
        ))}
      </div>
    </ToastContext.Provider>
  );
}
