import { useEffect, useId, useRef, type KeyboardEvent, type ReactNode } from "react";

const FOCAVEIS =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

interface DialogProps {
  title: string;
  onClose: () => void;
  children: ReactNode;
  /** "titulo" evita que o foco inicial caia num botão (janelas de confirmação). */
  focoInicial?: "campo" | "titulo";
}

/**
 * Dialogo modal acessivel: role="dialog" + aria-modal, titulo ligado por aria-labelledby,
 * foco preso (Tab/Shift+Tab ciclam), Esc fecha e o foco volta para quem abriu.
 */
export function Dialog({ title, onClose, children, focoInicial = "campo" }: DialogProps) {
  const titleId = useId();
  const boxRef = useRef<HTMLDivElement>(null);
  const tituloRef = useRef<HTMLHeadingElement>(null);
  const onCloseRef = useRef(onClose);
  useEffect(() => {
    onCloseRef.current = onClose;
  }, [onClose]);

  useEffect(() => {
    const anterior = document.activeElement as HTMLElement | null;
    const box = boxRef.current;
    // O h2 só é focável (tabindex) quando focoInicial="titulo".
    const titulo = tituloRef.current?.hasAttribute("tabindex") ? tituloRef.current : null;
    const primeiro = titulo ?? box?.querySelector<HTMLElement>("input, select, textarea");
    (primeiro ?? box?.querySelector<HTMLElement>(FOCAVEIS) ?? box)?.focus();
    return () => anterior?.focus?.();
  }, []);

  function handleKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    if (event.key === "Escape") {
      event.stopPropagation();
      onCloseRef.current();
      return;
    }
    if (event.key !== "Tab") return;
    const itens = Array.from(boxRef.current?.querySelectorAll<HTMLElement>(FOCAVEIS) ?? []);
    if (itens.length === 0) {
      event.preventDefault();
      return;
    }
    const primeiro = itens[0]!;
    const ultimo = itens[itens.length - 1]!;
    const ativo = document.activeElement;
    if (event.shiftKey && (ativo === primeiro || ativo === boxRef.current || ativo === tituloRef.current)) {
      event.preventDefault();
      ultimo.focus();
    } else if (!event.shiftKey && ativo === ultimo) {
      event.preventDefault();
      primeiro.focus();
    }
  }

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/50 p-4">
      <div
        ref={boxRef}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        tabIndex={-1}
        onKeyDown={handleKeyDown}
        className="w-full max-w-md space-y-4 rounded-lg border border-border bg-surface-elevated p-5 shadow-lg"
      >
        <h2
          id={titleId}
          ref={tituloRef}
          tabIndex={focoInicial === "titulo" ? -1 : undefined}
          className="text-lg font-semibold"
        >
          {title}
        </h2>
        {children}
      </div>
    </div>
  );
}
