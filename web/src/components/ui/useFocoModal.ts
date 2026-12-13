import { useEffect, useRef, type KeyboardEvent, type RefObject } from "react";

const FOCAVEIS =
  'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])';

/**
 * Foco de uma janela modal: foca o item inicial ao montar, prende Tab/Shift+Tab, fecha no Esc
 * e devolve o foco a quem abriu ao desmontar. Devolve o onKeyDown da caixa.
 * O componente que usa deve ser montado só enquanto a janela estiver aberta.
 */
export function useFocoModal(
  boxRef: RefObject<HTMLElement | null>,
  onClose: () => void,
  escolherInicial?: (box: HTMLElement) => HTMLElement | null,
) {
  const onCloseRef = useRef(onClose);
  useEffect(() => {
    onCloseRef.current = onClose;
  }, [onClose]);
  const inicialRef = useRef(escolherInicial);

  useEffect(() => {
    const anterior = document.activeElement as HTMLElement | null;
    const box = boxRef.current;
    const primeiro = box ? inicialRef.current?.(box) : null;
    (primeiro ?? box?.querySelector<HTMLElement>(FOCAVEIS) ?? box)?.focus();
    return () => anterior?.focus?.();
  }, [boxRef]);

  return function handleKeyDown(event: KeyboardEvent<HTMLElement>) {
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
    // Fora da lista (a própria caixa ou um título com tabindex -1) conta como início.
    const antesDoPrimeiro =
      ativo === boxRef.current || (ativo instanceof HTMLElement && ativo.matches('h2[tabindex="-1"]'));
    if (event.shiftKey && (ativo === primeiro || antesDoPrimeiro)) {
      event.preventDefault();
      ultimo.focus();
    } else if (!event.shiftKey && ativo === ultimo) {
      event.preventDefault();
      primeiro.focus();
    }
  };
}
