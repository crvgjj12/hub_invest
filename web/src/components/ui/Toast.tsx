import { useCallback, useState, type ReactNode } from "react";
import { CheckCircle2, X } from "lucide-react";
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

  const notify = useCallback((message: string, tone: "success" | "error" = "success") => {
    const id = Date.now() + Math.floor(Math.random() * 1000);
    setItems((prev) => [...prev, { id, message, tone }]);
    window.setTimeout(() => {
      setItems((prev) => prev.filter((item) => item.id !== id));
    }, 4000);
  }, []);

  return (
    <ToastContext.Provider value={{ notify }}>
      {children}
      <div
        aria-live="polite"
        aria-atomic="true"
        className="fixed bottom-20 right-4 z-50 flex flex-col gap-2 sm:bottom-4 max-w-sm"
      >
        {items.map((item) => (
          <div
            key={item.id}
            role="status"
            className={cn(
              "flex items-center gap-2 rounded-md border px-3 py-2 text-sm shadow-sm bg-surface text-fg",
              item.tone === "error" ? "border-destructive/50" : "border-accent/50",
            )}
          >
            <CheckCircle2
              className={cn(
                "h-4 w-4 shrink-0",
                item.tone === "error" ? "text-destructive" : "text-accent",
              )}
              aria-hidden="true"
            />
            <span className="flex-1">{item.message}</span>
            <button
              type="button"
              onClick={() => dismiss(item.id)}
              aria-label="Fechar aviso"
              className="rounded p-1 text-muted hover:text-fg cursor-pointer"
            >
              <X className="h-3.5 w-3.5" aria-hidden="true" />
            </button>
          </div>
        ))}
      </div>
    </ToastContext.Provider>
  );
}
