import { useId, useRef, type ReactNode } from "react";
import { useFocoModal } from "./useFocoModal";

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
  const handleKeyDown = useFocoModal(boxRef, onClose, (box) => {
    // O h2 só é focável (tabindex) quando focoInicial="titulo".
    const titulo = tituloRef.current?.hasAttribute("tabindex") ? tituloRef.current : null;
    return titulo ?? box.querySelector<HTMLElement>("input, select, textarea");
  });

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
