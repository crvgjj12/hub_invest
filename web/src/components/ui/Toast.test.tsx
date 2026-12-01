import { act, cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { ToastProvider } from "@/components/ui/Toast";
import { useToast } from "@/contexts/toast";

/**
 * Task #29 — item 4: avisos (toast) acessiveis.
 * - erro com icone AlertCircle (nao o mesmo check do sucesso);
 * - um UNICO container vivo sempre montado, sem role=status aninhado;
 * - erro nao some sozinho; sucesso continua 4s;
 * - botao fechar com alvo 44px abaixo de sm e no minimo 24px acima.
 */

function Disparar() {
  const toast = useToast();
  return (
    <>
      <button type="button" onClick={() => toast.notify("Deu ruim.", "error")}>erro</button>
      <button type="button" onClick={() => toast.notify("Deu bom.", "success")}>sucesso</button>
    </>
  );
}

function renderProvider() {
  return render(
    <ToastProvider>
      <Disparar />
    </ToastProvider>,
  );
}

afterEach(() => {
  cleanup();
  vi.useRealTimers();
});

describe("toast acessivel (Task #29 item 4)", () => {
  it("erro usa icone AlertCircle e sucesso usa check", async () => {
    const { container } = renderProvider();
    fireEvent.click(screen.getByRole("button", { name: "erro" }));
    await screen.findByText("Deu ruim.");
    // o lucide renderiza classe por icone; o nome do icone fica no atributo
    const erro = container.querySelector('[data-toast-tone="error"]');
    expect(erro?.querySelector('[data-icon="alert-circle"]')).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "sucesso" }));
    await screen.findByText("Deu bom.");
    const ok = container.querySelector('[data-toast-tone="success"]');
    expect(ok?.querySelector('[data-icon="check"]')).toBeTruthy();
    expect(ok?.querySelector('[data-icon="alert-circle"]')).toBeNull();
  });

  it("ha um unico container vivo, sem role=status aninhado por item", async () => {
    const { container } = renderProvider();
    fireEvent.click(screen.getByRole("button", { name: "erro" }));
    await screen.findByText("Deu ruim.");

    const vivos = container.querySelectorAll("[aria-live]");
    expect(vivos).toHaveLength(1);
    // nenhum item pode ter role=status proprio dentro da regiao viva
    expect(vivos[0]?.querySelectorAll('[role="status"]').length).toBe(0);
  });

  it("erro NAO some sozinho; sucesso some em 4s", async () => {
    vi.useFakeTimers();
    renderProvider();
    fireEvent.click(screen.getByRole("button", { name: "erro" }));
    fireEvent.click(screen.getByRole("button", { name: "sucesso" }));
    expect(screen.getByText("Deu ruim.")).toBeTruthy();
    expect(screen.getByText("Deu bom.")).toBeTruthy();

    act(() => {
      vi.advanceTimersByTime(4500);
    });

    expect(screen.queryByText("Deu bom.")).toBeNull();
    expect(screen.getByText("Deu ruim.")).toBeTruthy();
  });

  it("o botao de fechar tem alvo de 44px no celular e 24px no minimo", async () => {
    renderProvider();
    fireEvent.click(screen.getByRole("button", { name: "erro" }));
    await screen.findByText("Deu ruim.");
    const fechar = screen.getByRole("button", { name: /fechar aviso/i });
    const classes = fechar.className;
    expect(classes).toMatch(/min-h-11/);
    expect(classes).toMatch(/min-w-11/);
    // acima de sm o alvo pode encolher, mas nunca abaixo de 24px
    expect(classes).toMatch(/sm:min-h-6|sm:min-w-6/);
  });
});
