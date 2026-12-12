import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { useState } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DiscreteModeProvider } from "@/contexts/DiscreteModeContext";
import { BatchActions } from "./BatchActions";
import { DuplicateWarningDialog } from "./DuplicateWarningDialog";

const apiMock = vi.hoisted(() => ({ GET: vi.fn(), POST: vi.fn(), DELETE: vi.fn() }));
vi.mock("@/api/client", () => ({ apiClient: apiMock }));

/** Como na página: a barra some quando a seleção é limpa. */
function Lote() {
  const [ids, setIds] = useState(["a", "b"]);
  if (ids.length === 0) return null;
  return <BatchActions selectedIds={ids} onClear={() => setIds([])} />;
}

function renderLote() {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <Lote />
    </QueryClientProvider>,
  );
}

function abrir(nome: string) {
  const botao = screen.getByRole("button", { name: nome });
  botao.focus();
  fireEvent.click(botao);
  return botao;
}

const tab = (shiftKey = false) => fireEvent.keyDown(document.activeElement!, { key: "Tab", shiftKey });
const esc = () => fireEvent.keyDown(document.activeElement!, { key: "Escape" });

describe("janelas de lote e de repetida usam o Dialog comum", () => {
  beforeEach(() => vi.clearAllMocks());
  afterEach(() => cleanup());

  it("Apagar: foco no título, Tab preso, Esc fecha e o foco volta", () => {
    renderLote();
    const opener = abrir("Apagar");
    const titulo = screen.getByRole("heading", { name: "Apagar 2 lançamentos?" });
    expect(titulo).toHaveFocus();
    tab(true);
    const ultimo = screen.getByRole("button", { name: "Apagar 2" });
    expect(ultimo).toHaveFocus();
    tab();
    expect(screen.getByRole("button", { name: "Cancelar" })).toHaveFocus();
    esc();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(opener).toHaveFocus();
  });

  it("Editar: foco no campo, Tab preso, Esc fecha e o foco volta", () => {
    renderLote();
    const opener = abrir("Editar");
    const campo = screen.getByLabelText("Necessidade");
    expect(campo).toHaveFocus();
    fireEvent.change(campo, { target: { value: "essencial" } });
    tab(true);
    const ultimo = screen.getByRole("button", { name: "Aplicar" });
    expect(ultimo).toHaveFocus();
    tab();
    expect(campo).toHaveFocus();
    esc();
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
    expect(opener).toHaveFocus();
  });

  it("apagar o lote remove o botão que abriu sem dar erro", async () => {
    apiMock.POST.mockResolvedValue({ response: new Response(null, { status: 204 }) });
    renderLote();
    abrir("Apagar");
    fireEvent.click(screen.getByRole("button", { name: "Apagar 2" }));
    await waitFor(() => expect(screen.queryByRole("region")).not.toBeInTheDocument());
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("Repetida: Tab preso, Esc cancela uma vez só e o foco volta", () => {
    const aoCancelar = vi.fn();
    function Caso() {
      const [aberto, setAberto] = useState(false);
      return (
        <DiscreteModeProvider>
          <button onClick={() => setAberto(true)}>Abrir</button>
          <DuplicateWarningDialog
            open={aberto}
            candidatos={[]}
            onConfirm={() => {}}
            onCancel={() => {
              aoCancelar();
              setAberto(false);
            }}
          />
        </DiscreteModeProvider>
      );
    }
    render(<Caso />);
    const opener = abrir("Abrir");
    expect(screen.getByRole("heading", { name: "Parece repetida" })).toHaveFocus();
    tab(true);
    expect(screen.getByRole("button", { name: "Salvar mesmo assim" })).toHaveFocus();
    tab();
    expect(screen.getByRole("button", { name: "Voltar" })).toHaveFocus();
    esc();
    expect(aoCancelar).toHaveBeenCalledTimes(1);
    expect(opener).toHaveFocus();
  });
});
